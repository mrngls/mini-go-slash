package links

import "context"

type Store interface {
	Insert(ctx context.Context, alias, destination string) error
	Find(ctx context.Context, alias string) (string, error)
	List(ctx context.Context) ([]Link, error)
	Update(ctx context.Context, alias, destination string) error
	Delete(ctx context.Context, alias string) error
}
