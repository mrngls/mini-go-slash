package links

import (
	"slices"
	"strings"
	"sync"
)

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

func (s *MemoryStore) Update(alias, destination string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, exists := s.links[alias]
	if !exists {
		return ErrLinkNotFound
	}
	s.links[alias] = destination
	return nil
}

func (s *MemoryStore) Delete(alias string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, exists := s.links[alias]
	if !exists {
		return ErrLinkNotFound
	}
	delete(s.links, alias)
	return nil
}

func (s *MemoryStore) List() ([]Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	items := []Link{}
	for alias, destination := range s.links {
		items = append(items, Link{alias, destination})
	}
	slices.SortFunc(items, func(a, b Link) int {
		return strings.Compare(a.Alias, b.Alias)
	})
	return items, nil
}
