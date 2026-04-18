package cluster

import (
	"fmt"
	"hash/crc32"
	"sort"
	"sync"
)

// HashRing manages the distribution of keys across a set of nodes.
type HashRing struct {
	sync.RWMutex
	replicas int               // number of virtual nodes per physical node
	keys     []uint32          // sorted list of virtual node hashes
	nodes    map[uint32]string // map from virtual node hash to physical node address
}

// NewHashRing creates a new HashRing instance.
func NewHashRing(replicas int) *HashRing {
	return &HashRing{
		replicas: replicas,
		nodes:    make(map[uint32]string),
	}
}

// AddNode adds a new physical node to the ring.
func (h *HashRing) AddNode(nodeAddr string) {
	h.Lock()
	defer h.Unlock()

	for i := 0; i < h.replicas; i++ {
		// Create a unique key for each virtual node
		vNodeKey := fmt.Sprintf("%s-%d", nodeAddr, i)
		hash := crc32.ChecksumIEEE([]byte(vNodeKey))
		h.nodes[hash] = nodeAddr
		h.keys = append(h.keys, hash)
	}

	sort.Slice(h.keys, func(i, j int) bool {
		return h.keys[i] < h.keys[j]
	})
}

// RemoveNode removes a physical node from the ring.
func (h *HashRing) RemoveNode(nodeAddr string) {
	h.Lock()
	defer h.Unlock()

	newKeys := make([]uint32, 0)
	for i := 0; i < h.replicas; i++ {
		vNodeKey := fmt.Sprintf("%s-%d", nodeAddr, i)
		hash := crc32.ChecksumIEEE([]byte(vNodeKey))
		delete(h.nodes, hash)
	}

	// Rebuild keys slice
	for hash := range h.nodes {
		newKeys = append(newKeys, hash)
	}
	sort.Slice(newKeys, func(i, j int) bool {
		return newKeys[i] < newKeys[j]
	})
	h.keys = newKeys
}

// GetNode returns the physical node address for a given key.
func (h *HashRing) GetNode(key string) string {
	nodes := h.GetNodesForKey(key, 1)
	if len(nodes) == 0 {
		return ""
	}
	return nodes[0]
}

// GetNodesForKey returns the N nodes responsible for a key (Primary + Replicas).
func (h *HashRing) GetNodesForKey(key string, count int) []string {
	h.RLock()
	defer h.RUnlock()

	if len(h.keys) == 0 {
		return nil
	}

	hash := crc32.ChecksumIEEE([]byte(key))
	idx := sort.Search(len(h.keys), func(i int) bool {
		return h.keys[i] >= hash
	})

	result := make([]string, 0, count)
	seen := make(map[string]struct{})

	for i := 0; i < len(h.keys) && len(result) < count; i++ {
		currIdx := (idx + i) % len(h.keys)
		node := h.nodes[h.keys[currIdx]]
		if _, ok := seen[node]; !ok {
			result = append(result, node)
			seen[node] = struct{}{}
		}
	}

	return result
}

// GetNodes returns all physical nodes in the ring.
func (h *HashRing) GetNodes() []string {
	h.RLock()
	defer h.RUnlock()

	uniqueNodes := make(map[string]struct{})
	for _, node := range h.nodes {
		uniqueNodes[node] = struct{}{}
	}

	nodes := make([]string, 0, len(uniqueNodes))
	for node := range uniqueNodes {
		nodes = append(nodes, node)
	}
	return nodes
}
