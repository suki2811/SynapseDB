package rpc

import (
	"github.com/suki2811/synapsedb/internal/storage"
)

// Args represents the arguments for KV operations.
type Args struct {
	Key   string
	Value string
}

// Response represents the result of a KV operation.
type Response struct {
	Value   string
	Success bool
}

// KVService provides RPC methods for the KV store.
type KVService struct {
	Store *storage.KVStore
}

// Get handles the GET RPC call.
func (s *KVService) Get(args *Args, reply *Response) error {
	val, ok := s.Store.Get(args.Key)
	reply.Value = val
	reply.Success = ok
	return nil
}

// Set handles the SET RPC call.
func (s *KVService) Set(args *Args, reply *Response) error {
	err := s.Store.Set(args.Key, args.Value)
	if err != nil {
		reply.Success = false
		return err
	}
	reply.Success = true
	return nil
}

// Delete handles the DELETE RPC call.
func (s *KVService) Delete(args *Args, reply *Response) error {
	err := s.Store.Delete(args.Key)
	if err != nil {
		reply.Success = false
		return err
	}
	reply.Success = true
	return nil
}
