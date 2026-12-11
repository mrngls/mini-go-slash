package storage

import (
	"context"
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

func (s *MemoryStore) Insert(_ context.Context, alias, destination string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.links[alias]
	if exists {
		return links.ErrAliasAlreadyUsed
	}
	s.links[alias] = destination
	return nil
}

func (s *MemoryStore) Find(_ context.Context, alias string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	destination, exists := s.links[alias]
	if !exists {
		return "", links.ErrLinkNotFound
	}
	return destination, nil
}

func (s *MemoryStore) Update(_ context.Context, alias, destination string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.links[alias]
	if !exists {
		return links.ErrLinkNotFound
	}
	s.links[alias] = destination
	return nil
}

func (s *MemoryStore) Delete(_ context.Context, alias string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.links[alias]
	if !exists {
		return links.ErrLinkNotFound
	}
	delete(s.links, alias)
	return nil
}

func (s *MemoryStore) List(_ context.Context) ([]links.Link, error) {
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
