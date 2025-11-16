package core

type UserRepository interface {
	Save(user User) error
	FindById(id string) (User, error)
	FindByName(name string) ([]User, error)
}
