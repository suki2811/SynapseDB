package main

import (
	"flag"
	"log"
	"net"
	"net/rpc"
	"os"
	"path/filepath"

	s_rpc "github.com/suki2811/synapsedb/internal/rpc"
	"github.com/suki2811/synapsedb/internal/storage"
)

func main() {
	port := flag.String("port", "8001", "Port to listen on")
	dataDir := flag.String("data", "data", "Directory for WAL storage")
	flag.Parse()

	// Ensure data directory exists
	if err := os.MkdirAll(*dataDir, 0755); err != nil {
		log.Fatalf("Failed to create data dir: %v", err)
	}

	walPath := filepath.Join(*dataDir, "node-"+*port+".wal")
	store, err := storage.NewKVStore(walPath)
	if err != nil {
		log.Fatalf("Failed to initialize KVStore: %v", err)
	}
	defer store.Close()

	kvService := &s_rpc.KVService{Store: store}
	rpc.Register(kvService)

	listener, err := net.Listen("tcp", ":"+*port)
	if err != nil {
		log.Fatalf("Failed to start listener: %v", err)
	}
	defer listener.Close()

	log.Printf("Node started at :%s (WAL: %s)", *port, walPath)
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept error: %v", err)
			continue
		}
		go rpc.ServeConn(conn)
	}
}
