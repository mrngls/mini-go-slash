package links

type Store interface {
	Insert(alias, destination string) error
	Find(alias string) (string, error)
}
