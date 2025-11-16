package core

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo}
}

func generateID() string {
	return "some-di"
}

func (s *UserService) Register(name string, email string) (User, error) {

	user := User{
		ID:    generateID(),
		Name:  name,
		Email: email,
	}
	// service can write to ports (repositories)
	err := s.repo.Save(user)
	return user, err
}
