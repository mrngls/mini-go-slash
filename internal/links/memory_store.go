package links

type MemoryStore struct {
	links map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		links: make(map[string]string),
	}
}

func (s *MemoryStore) Insert(alias, destination string) error {
	_, exists := s.links[alias]
	if exists {
		return ErrAliasAlreadyUsed
	}
	s.links[alias] = destination
	return nil
}

func (s *MemoryStore) Find(alias string) (string, error) {
	destination, exists := s.links[alias]
	if !exists {
		return "", ErrLinkNotFound
	}
	return destination, nil
}
