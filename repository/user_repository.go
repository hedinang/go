package repository

import (
	"errors"
	"sync"
	"x/model"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	GetUserByID(id int) (*model.User, error)
	GetUsers() ([]model.User, error)
	CreateUser(user *model.User) error
}

type MemoryUserRepository struct {
	mu     sync.RWMutex
	users  map[int]model.User
	nextID int
}

func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{
		users:  make(map[int]model.User),
		nextID: 1,
	}
}

func (r *MemoryUserRepository) GetUserByID(id int) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return &user, nil
}

func (r *MemoryUserRepository) GetUsers() ([]model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	users := make([]model.User, 0, len(r.users))
	for _, user := range r.users {
		users = append(users, user)
	}
	return users, nil
}

func (r *MemoryUserRepository) CreateUser(user *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if user.Name == "" || user.Email == "" {
		return errors.New("name and email are required")
	}
	user.ID = r.nextID
	r.nextID++
	r.users[user.ID] = *user
	return nil
}
