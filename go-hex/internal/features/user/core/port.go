package core

type UserRepository interface {
	Save(user User) error
	FindByID(id string) (*User, error)
	FindByName(name string) ([]*User, error)
}
