package service

import (
	"auth-app-mvc/internal/model"
	"auth-app-mvc/internal/repository"
	"regexp"

	"golang.org/x/crypto/bcrypt"
)

var emailRegex = regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,4}$`)

// UserService defines the interface for user-related business logic.
type UserService interface {
	Register(username, email, password string) error
	Login(email, password string) (*model.User, error)
	GetUserByID(id int) (*model.User, error)
	GetPaginatedUsers(page, limit int) ([]model.User, int, error)
	UpdateProfile(id int, username, email, password string) error
	DeleteUser(id int) error
}

type userService struct {
	repo repository.UserRepository
}

// NewUserService creates a new user service.
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) Register(username, email, password string) error {
	// Validation
	if len(username) < 3 || !emailRegex.MatchString(email) || len(password) < 6 {
		return model.ErrInvalidInput
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &model.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hashedPassword),
	}

	return s.repo.Create(user)
}

func (s *userService) Login(email, password string) (*model.User, error) {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return nil, model.ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, model.ErrInvalidCredentials
	}

	return user, nil
}

func (s *userService) GetUserByID(id int) (*model.User, error) {
	return s.repo.FindByID(id)
}

func (s *userService) GetPaginatedUsers(page, limit int) ([]model.User, int, error) {
	offset := (page - 1) * limit
	users, err := s.repo.FindPaginated(limit, offset)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.Count()
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (s *userService) UpdateProfile(id int, username, email, password string) error {
	if len(username) < 3 || !emailRegex.MatchString(email) || (password != "" && len(password) < 6) {
		return model.ErrInvalidInput
	}

	user := &model.User{
		ID:       id,
		Username: username,
		Email:    email,
	}

	if password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user.PasswordHash = string(hashedPassword)
	}

	return s.repo.Update(user)
}

func (s *userService) DeleteUser(id int) error {
	return s.repo.Delete(id)
}

// Adding custom errors to the model package
// You can create a new file `internal/model/errors.go` for this
var (
	ErrInvalidInput       = &model.AppError{Message: "Invalid input provided"}
	ErrInvalidCredentials = &model.AppError{Message: "Invalid email or password"}
)
