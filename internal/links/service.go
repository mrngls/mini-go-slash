package links

import (
	"context"
	"errors"
)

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

func (s *Service) Create(ctx context.Context, alias, destination string) error {
	aliasError := validateAlias(alias)
	if aliasError != nil {
		return aliasError
	}
	destError := validateDestination(destination)
	if destError != nil {
		return destError
	}
	err := s.store.Insert(ctx, alias, destination)
	return err
}

func (s *Service) Resolve(ctx context.Context, alias string) (string, error) {
	destinatin, err := s.store.Find(ctx, alias)
	return destinatin, err
}

func (s *Service) Get(ctx context.Context, alias string) (Link, error) {
	destination, err := s.store.Find(ctx, alias)
	if err != nil {
		return Link{}, err
	}
	return Link{Alias: alias, Destination: destination}, nil
}

func (s *Service) List(ctx context.Context) ([]Link, error) {
	return s.store.List(ctx)
}

func (s *Service) Update(ctx context.Context, alias, destination string) error {
	aliasError := validateAlias(alias)
	if aliasError != nil {
		return aliasError
	}
	destError := validateDestination(destination)
	if destError != nil {
		return destError
	}
	err := s.store.Update(ctx, alias, destination)
	return err
}

func (s *Service) Delete(ctx context.Context, alias string) error {
	aliasError := validateAlias(alias)
	if aliasError != nil {
		return aliasError
	}
	err := s.store.Delete(ctx, alias)
	return err
}
