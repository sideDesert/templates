package core

import logger "github.com/sideDesert/go-hex/internal/pkg/logger"

type UserService struct {
	repo   UserRepository
	logger logger.Logger
}

func NewUserService(repo UserRepository, logger logger.Logger) *UserService {
	return &UserService{repo, logger}
}

func generateID() string {
	return "m3Osdi"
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
