package service

import (
	"errors"

	"x/model"
	"x/repository"
)

type UserService struct {
	repository repository.UserRepository
}

func NewUserService(repository repository.UserRepository) *UserService {
	return &UserService{repository: repository}
}

func (s *UserService) GetByID(id int) (*model.User, error) {
	if id <= 0 {
		return nil, errors.New("invalid user id")
	}
	return s.repository.GetUserByID(id)
}

func (s *UserService) GetAll() ([]model.User, error) {
	return s.repository.GetUsers()
}

func (s *UserService) Create(input model.User) (*model.User, error) {
	if input.Name == "" || input.Email == "" {
		return nil, errors.New("name and email are required")
	}
	if err := s.repository.CreateUser(&input); err != nil {
		return nil, err
	}
	return &input, nil
}
