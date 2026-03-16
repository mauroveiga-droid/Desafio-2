package main

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type AuthService struct {
	users    map[string]User
	sessions map[string]string
}

func NewAuthService() *AuthService {
	service := &AuthService{
		users:    make(map[string]User),
		sessions: make(map[string]string),
	}

	admin := User{
		ID:        uuid.NewString(),
		Username:  "admin",
		Password:  "password123",
		CreatedAt: time.Now(),
	}

	service.users[admin.Username] = admin

	return service
}

func (s *AuthService) Register(username, password string) error {

	if len(username) < 4 {
		return errors.New("username too short")
	}

	if _, exists := s.users[username]; exists {
		return errors.New("user already exists")
	}

	user := User{
		ID:        uuid.NewString(),
		Username:  username,
		Password:  password,
		CreatedAt: time.Now(),
	}

	s.users[username] = user

	return nil
}

func (s *AuthService) Login(username, password string) (string, error) {

	user, exists := s.users[username]

	if !exists || user.Password != password {
		return "", errors.New("invalid credentials")
	}

	token := uuid.NewString()

	s.sessions[token] = username

	return token, nil
}

func (s *AuthService) GetUserByToken(token string) (*User, error) {

	username, exists := s.sessions[token]

	if !exists {
		return nil, errors.New("invalid token")
	}

	user := s.users[username]

	return &user, nil
}
