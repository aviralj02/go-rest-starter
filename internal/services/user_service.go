package services

import (
	"go-rest-starter/internal/models"
	"go-rest-starter/internal/repositories"
	"errors"

	"gorm.io/gorm"
)

type CreateUserInput struct {
	Name  string `json:"name"  binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

type UpdateUserInput struct {
	Name  string `json:"name"`
	Email string `json:"email" binding:"omitempty,email"`
}

type UserService interface {
	GetAll() ([]models.User, error)
	GetByID(id uint) (*models.User, error)
	Create(input CreateUserInput) (*models.User, error)
	Update(id uint, input UpdateUserInput) (*models.User, error)
	Delete(id uint) error
}

type userService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetAll() ([]models.User, error) {
	return s.repo.FindAll()
}

func (s *userService) GetByID(id uint) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	return user, err
}

func (s *userService) Create(input CreateUserInput) (*models.User, error) {
	existing, err := s.repo.FindByEmail(input.Email)
	if err == nil && existing != nil {
		return nil, errors.New("email already in use")
	}

	user := &models.User{
		Name:  input.Name,
		Email: input.Email,
	}
	if err := s.repo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) Update(id uint, input UpdateUserInput) (*models.User, error) {
	user, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	if input.Name != "" {
		user.Name = input.Name
	}
	if input.Email != "" {
		user.Email = input.Email
	}

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) Delete(id uint) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}
