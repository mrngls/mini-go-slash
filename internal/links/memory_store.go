package links

import "sync"

type MemoryStore struct {
	mu    sync.RWMutex
	links map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		links: make(map[string]string),
	}
}

func (s *MemoryStore) Insert(alias, destination string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.links[alias]
	if exists {
		return ErrAliasAlreadyUsed
	}
	s.links[alias] = destination
	return nil
}

func (s *MemoryStore) Find(alias string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	destination, exists := s.links[alias]
	if !exists {
		return "", ErrLinkNotFound
	}
	return destination, nil
}
