package links

import "errors"

var ErrAliasAlreadyUsed = errors.New("alias already used")

var ErrLinkNotFound = errors.New("link does not exist")

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) Create(alias, destination string) error {
	aliasError := validateAlias(alias)
	if aliasError != nil {
		return aliasError
	}
	destError := validateDestination(destination)
	if destError != nil {
		return destError
	}
	err := s.store.Insert(alias, destination)
	return err
}

func (s *Service) Resolve(alias string) (string, error) {
	destinatin, err := s.store.Find(alias)
	return destinatin, err
}

func (s *Service) Get(alias string) (Link, error) {
	destination, err := s.store.Find(alias)
	if err != nil {
		return Link{}, err
	}
	return Link{Alias: alias, Destination: destination}, nil
}

func (s *Service) List() ([]Link, error) {
	return s.store.List()
}

func (s *Service) Update(alias, destination string) error {
	aliasError := validateAlias(alias)
	if aliasError != nil {
		return aliasError
	}
	destError := validateDestination(destination)
	if destError != nil {
		return destError
	}
	err := s.store.Update(alias, destination)
	return err
}

func (s *Service) Delete(alias string) error {
	aliasError := validateAlias(alias)
	if aliasError != nil {
		return aliasError
	}
	err := s.store.Delete(alias)
	return err
}
