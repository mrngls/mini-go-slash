package storage

import (
	"slices"
	"strings"
	"sync"

	"github.com/mrngls/mini-go-slash/internal/links"
)

var _ links.Store = (*MemoryStore)(nil)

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
		return links.ErrAliasAlreadyUsed
	}
	s.links[alias] = destination
	return nil
}

func (s *MemoryStore) Find(alias string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	destination, exists := s.links[alias]
	if !exists {
		return "", links.ErrLinkNotFound
	}
	return destination, nil
}

func (s *MemoryStore) Update(alias, destination string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.links[alias]
	if !exists {
		return links.ErrLinkNotFound
	}
	s.links[alias] = destination
	return nil
}

func (s *MemoryStore) Delete(alias string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.links[alias]
	if !exists {
		return links.ErrLinkNotFound
	}
	delete(s.links, alias)
	return nil
}

func (s *MemoryStore) List() ([]links.Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := []links.Link{}
	for alias, destination := range s.links {
		items = append(items, links.Link{Alias: alias, Destination: destination})
	}
	slices.SortFunc(items, func(a, b links.Link) int {
		return strings.Compare(a.Alias, b.Alias)
	})
	return items, nil
}
