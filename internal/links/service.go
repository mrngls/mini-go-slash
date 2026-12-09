package links

import "errors"

var ErrAliasAlreadyUsed = errors.New("alias already used")

var ErrLinkNotFound = errors.New("link does not exist")

type Service struct {
	links map[string]string
}

func NewService() *Service {
	return &Service{
		links: make(map[string]string),
	}
}

func (s *Service) Create(alias, destination string) error {
	aliasError := validateAlias(alias)
	if aliasError != nil {
		return aliasError
	}
	_, exists := s.links[alias]
	if exists {
		return ErrAliasAlreadyUsed
	}
	destError := validateDestination(destination)
	if destError != nil {
		return destError
	}
	s.links[alias] = destination
	return nil
}

func (s *Service) Resolve(alias string) (string, error) {
	destinatin, exists := s.links[alias]
	if !exists {
		return "", ErrLinkNotFound
	}
	return destinatin, nil
}
