package links

import "errors"

var ErrAliasAlreadyUsed = errors.New("alias already used")

var ErrInvalidAlias = errors.New("invalid alias")

type Service struct {
	links map[string]string
}

func NewService() *Service {
	return &Service{
		links: make(map[string]string),
	}
}

func (s *Service) Create(alias, destination string) error {
	_, exists := s.links[alias]
	if exists {
		return ErrAliasAlreadyUsed
	}
	s.links[alias] = destination
	return nil
}

func (s *Service) Resolve(alias string) (string, error) {
	destinatin, exists := s.links[alias]
	if !exists {
		return "", ErrInvalidAlias
	}
	return destinatin, nil
}
