package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/rpc"
	"sync"
	"time"

	"github.com/suki2811/synapsedb/internal/cluster"
	rpcInternal "github.com/suki2811/synapsedb/internal/rpc"
)

type NodeStats struct {
	latencyEWMA float64
	lastUpdate  time.Time
}

type Metrics struct {
	sync.Mutex
	TotalRequests int64   `json:"total_requests"`
	TotalErrors   int64   `json:"total_errors"`
	AvgLatency    float64 `json:"avg_latency"`
}

type Gateway struct {
	sync.Mutex
	ring        *cluster.HashRing
	nodeClients map[string]*rpc.Client
	nodeHealth  map[string]bool
	nodeStats   map[string]*NodeStats
	metrics     *Metrics
}

func NewGateway(replicas int) *Gateway {
	return &Gateway{
		ring:        cluster.NewHashRing(replicas),
		nodeClients: make(map[string]*rpc.Client),
		nodeHealth:  make(map[string]bool),
		nodeStats:   make(map[string]*NodeStats),
		metrics:     &Metrics{},
	}
}

func (g *Gateway) AddNode(addr string) {
	g.Lock()
	g.nodeHealth[addr] = false // Start as unhealthy until dial succeeds
	g.nodeStats[addr] = &NodeStats{latencyEWMA: 0}
	g.ring.AddNode(addr)
	g.Unlock()

	go func() {
		client, err := rpc.Dial("tcp", addr)
		if err != nil {
			log.Printf("initial dial to node %s failed: %v", addr, err)
			return
		}
		g.Lock()
		g.nodeClients[addr] = client
		g.nodeHealth[addr] = true
		g.Unlock()
		log.Printf("Successfully connected to node: %s", addr)
	}()
}

func (g *Gateway) updateNodeLatency(addr string, latency time.Duration) {
	g.Lock()
	defer g.Unlock()
	stats := g.nodeStats[addr]
	if stats == nil {
		return
	}
	alpha := 0.2
	if stats.latencyEWMA == 0 {
		stats.latencyEWMA = float64(latency.Milliseconds())
	} else {
		stats.latencyEWMA = alpha*float64(latency.Milliseconds()) + (1-alpha)*stats.latencyEWMA
	}
	stats.lastUpdate = time.Now()
}

func (g *Gateway) getClient(addr string) (*rpc.Client, error) {
	g.Lock()
	defer g.Unlock()
	client, ok := g.nodeClients[addr]
	if !ok || client == nil {
		// Attempt to reconnect
		c, err := rpc.Dial("tcp", addr)
		if err != nil {
			return nil, err
		}
		g.nodeClients[addr] = c
		return c, nil
	}
	return client, nil
}

func (g *Gateway) HandleKV(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		return
	}

	start := time.Now()
	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "missing key", http.StatusBadRequest)
		return
	}

	// GET N nodes for replication
	replicationFactor := 2
	targetNodes := g.ring.GetNodesForKey(key, replicationFactor)
	
	// Filtering out dead nodes
	healthyNodes := make([]string, 0)
	g.Lock()
	for _, addr := range targetNodes {
		if g.nodeHealth[addr] {
			healthyNodes = append(healthyNodes, addr)
		}
	}
	g.Unlock()

	if len(healthyNodes) == 0 {
		http.Error(w, "no healthy nodes available", http.StatusServiceUnavailable)
		g.recordMetrics(0, true)
		return
	}

	// Smart Routing: For GET, pick the node with lowest EWMA latency
	routingNode := healthyNodes[0]
	if r.Method == http.MethodGet && len(healthyNodes) > 1 {
		g.Lock()
		minLat := g.nodeStats[healthyNodes[0]].latencyEWMA
		for _, addr := range healthyNodes {
			if g.nodeStats[addr].latencyEWMA < minLat {
				minLat = g.nodeStats[addr].latencyEWMA
				routingNode = addr
			}
		}
		g.Unlock()
	}

	var reply rpcInternal.Response
	var err error

	if r.Method == http.MethodPost {
		var kv rpcInternal.Args
		if err := json.NewDecoder(r.Body).Decode(&kv); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		kv.Key = key
		// Synchronous Replication: Write to all healthy replicas
		var wg sync.WaitGroup
		errors := make(chan error, len(healthyNodes))
		for _, addr := range healthyNodes {
			wg.Add(1)
			go func(a string) {
				defer wg.Done()
				client, e := g.getClient(a)
				if e != nil {
					errors <- e
					return
				}
				var r rpcInternal.Response
				e = client.Call("KVService.Set", &kv, &r)
				if e != nil {
					errors <- e
				}
			}(addr)
		}
		wg.Wait()
		close(errors)
		if len(errors) > 0 {
			err = <-errors
		} else {
			reply.Success = true
		}
	} else {
		client, e := g.getClient(routingNode)
		if e != nil {
			err = e
		} else {
			args := &rpcInternal.Args{Key: key}
			if r.Method == http.MethodGet {
				err = client.Call("KVService.Get", args, &reply)
			} else if r.Method == http.MethodDelete {
				err = client.Call("KVService.Delete", args, &reply)
			}
		}
	}

	latency := time.Since(start)
	g.updateNodeLatency(routingNode, latency)
	g.recordMetrics(latency, err != nil)

	if err != nil {
		log.Printf("Operation error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(reply)
}

func (g *Gateway) recordMetrics(latency time.Duration, isError bool) {
	g.metrics.Lock()
	defer g.metrics.Unlock()
	g.metrics.TotalRequests++
	if isError {
		g.metrics.TotalErrors++
	}
	// Simple moving average for metrics
	alpha := 0.1
	g.metrics.AvgLatency = alpha*float64(latency.Milliseconds()) + (1-alpha)*g.metrics.AvgLatency
}

func (g *Gateway) HandleMetrics(w http.ResponseWriter, r *http.Request) {
	g.metrics.Lock()
	defer g.metrics.Unlock()
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(g.metrics)
}

func (g *Gateway) StartHealthChecks() {
	ticker := time.NewTicker(5 * time.Second)
	go func() {
		for range ticker.C {
			nodes := g.ring.GetNodes()
			for _, addr := range nodes {
				go g.checkHealth(addr)
			}
		}
	}()
}

func (g *Gateway) checkHealth(addr string) {
	client, err := rpc.Dial("tcp", addr)
	g.Lock()
	defer g.Unlock()
	if err != nil {
		if g.nodeHealth[addr] {
			log.Printf("Node %s is DOWN", addr)
			g.nodeHealth[addr] = false
			// In a real system, we might remove the node or trigger rebalancing
		}
	} else {
		if !g.nodeHealth[addr] {
			log.Printf("Node %s is UP", addr)
			g.nodeHealth[addr] = true
		}
		client.Close()
	}
}

func (g *Gateway) HandleClusterState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	g.Lock()
	defer g.Unlock()
	
	state := struct {
		Nodes  []string `json:"nodes"`
		Health map[string]bool `json:"health"`
	}{
		Nodes:  g.ring.GetNodes(),
		Health: g.nodeHealth,
	}
	json.NewEncoder(w).Encode(state)
}

func main() {
	port := flag.String("port", "8000", "Gateway port")
	flag.Parse()

	gw := NewGateway(10) // 10 virtual nodes per physical node
	
	// Initial nodes (simulated)
	initialNodes := []string{"localhost:8001", "localhost:8002", "localhost:8003"}
	for _, addr := range initialNodes {
		gw.AddNode(addr)
	}

	gw.StartHealthChecks()

	http.HandleFunc("/kv", gw.HandleKV)
	http.HandleFunc("/cluster", gw.HandleClusterState)
	http.HandleFunc("/metrics", gw.HandleMetrics)
	http.HandleFunc("/chaos/kill", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		nodes := gw.ring.GetNodes()
		if len(nodes) > 0 {
			target := nodes[0] // Just kill the first one for the demo
			gw.Lock()
			gw.nodeHealth[target] = false
			gw.Unlock()
			log.Printf("CHAOS: Killing node %s", target)
			json.NewEncoder(w).Encode(map[string]string{"killed": target})
		}
	})

	log.Printf("Gateway started at :%s", *port)
	log.Fatal(http.ListenAndServe(":"+*port, nil))
}
