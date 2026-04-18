package storage

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

// KVStore is a thread-safe in-memory key-value store with WAL.
type KVStore struct {
	sync.RWMutex
	data map[string]string
	wal  *os.File
}

// NewKVStore creates a new KVStore instance.
func NewKVStore(walPath string) (*KVStore, error) {
	f, err := os.OpenFile(walPath, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open WAL: %w", err)
	}

	store := &KVStore{
		data: make(map[string]string),
		wal:  f,
	}

	if err := store.recover(); err != nil {
		return nil, fmt.Errorf("failed to recover from WAL: %w", err)
	}

	return store, nil
}

// Set stores a key-value pair and logs it to the WAL.
func (s *KVStore) Set(key, value string) error {
	s.Lock()
	defer s.Unlock()

	// Log to WAL first (Write-Ahead)
	if _, err := s.wal.WriteString(fmt.Sprintf("SET %s %s\n", key, value)); err != nil {
		return fmt.Errorf("failed to write to WAL: %w", err)
	}
	if err := s.wal.Sync(); err != nil {
		return fmt.Errorf("failed to sync WAL: %w", err)
	}

	s.data[key] = value
	return nil
}

// Get retrieves a value for a given key.
func (s *KVStore) Get(key string) (string, bool) {
	s.RLock()
	defer s.RUnlock()

	val, ok := s.data[key]
	return val, ok
}

// Delete removes a key and logs it to the WAL.
func (s *KVStore) Delete(key string) error {
	s.Lock()
	defer s.Unlock()

	if _, err := s.wal.WriteString(fmt.Sprintf("DEL %s\n", key)); err != nil {
		return fmt.Errorf("failed to write to WAL: %w", err)
	}
	if err := s.wal.Sync(); err != nil {
		return fmt.Errorf("failed to sync WAL: %w", err)
	}

	delete(s.data, key)
	return nil
}

// recover loads the state from the WAL.
func (s *KVStore) recover() error {
	s.wal.Seek(0, 0)
	scanner := bufio.NewScanner(s.wal)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, " ", 3)
		if len(parts) < 2 {
			continue
		}

		op := parts[0]
		key := parts[1]

		switch op {
		case "SET":
			if len(parts) == 3 {
				s.data[key] = parts[2]
			}
		case "DEL":
			delete(s.data, key)
		}
	}
	
	// Move file pointer to end for future appends
	s.wal.Seek(0, 2)
	return scanner.Err()
}

// Close closes the WAL file.
func (s *KVStore) Close() error {
	return s.wal.Close()
}
