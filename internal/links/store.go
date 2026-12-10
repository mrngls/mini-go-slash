package links

type Store interface {
	Insert(alias, destination string) error
	Find(alias string) (string, error)
	List() ([]Link, error)
	Update(alias, destination string) error
	Delete(alias string) error
}
