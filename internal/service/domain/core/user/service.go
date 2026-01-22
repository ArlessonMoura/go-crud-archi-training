package user

import (
	"context"
	"errors"

	"github.com/ArlessonMoura/go-crud-archi-training/dto"
	"github.com/ArlessonMoura/go-crud-archi-training/pkg/models"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNotFound  = errors.New("user not found")
	ErrForbidden = errors.New("forbidden")
)

type UserRole string

const (
	RoleUser  UserRole = "USER"
	RoleAdmin UserRole = "ADMIN"
)

type Service struct {
	repo IUserRepository
}

func NewService(repo IUserRepository) *Service {
	return &Service{repo: repo}
}

/*
List:
- ADMIN → lista todos
- USER  → lista apenas a si mesmo
*/
func (s *Service) List(
	ctx context.Context,
	requesterID string,
	requesterRole UserRole,
) ([]dto.UserDTO, error) {

	var users []models.UserModel
	var err error

	if requesterRole == RoleAdmin {
		users, err = s.repo.List(ctx)
	} else {
		user, e := s.repo.GetByID(ctx, requesterID)
		if e != nil || user == nil {
			return nil, ErrNotFound
		}
		users = []models.UserModel{*user}
	}

	if err != nil {
		return nil, err
	}

	result := make([]dto.UserDTO, 0, len(users))
	for _, u := range users {
		result = append(result, dto.UserDTO{
			ID:        u.ID,
			Name:      u.Name,
			Email:     u.Email,
			Role:      string(u.Role),
			Active:    u.Active,
			CreatedAt: u.CreatedAt,
			UpdatedAt: u.UpdatedAt,
		})
	}

	return result, nil
}

/*
GetByID:
- ADMIN → qualquer usuário
- USER  → apenas a si mesmo
*/
func (s *Service) GetByID(
	ctx context.Context,
	id string,
	requesterID string,
	requesterRole UserRole,
) (dto.UserDTO, error) {

	if requesterRole != RoleAdmin && id != requesterID {
		return dto.UserDTO{}, ErrForbidden
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return dto.UserDTO{}, ErrNotFound
	}

	return dto.UserDTO{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      string(user.Role),
		Active:    user.Active,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

/*
Update:
- ADMIN → qualquer usuário
- USER  → apenas a si mesmo
- Apenas ADMIN pode alterar Role
*/
func (s *Service) Update(
	ctx context.Context,
	id string,
	input dto.UpdateUserDTO,
	requesterID string,
	requesterRole UserRole,
) error {

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return ErrNotFound
	}

	if requesterRole != RoleAdmin && user.ID != requesterID {
		return ErrForbidden
	}

	if input.Name != nil {
		user.Name = *input.Name
	}

	if input.Email != nil {
		user.Email = *input.Email
	}

	if input.Active != nil {
		user.Active = *input.Active
	}

	if input.Role != nil && requesterRole == RoleAdmin {
		user.Role = models.UserRole(*input.Role)
	}

	return s.repo.Update(ctx, user)
}

/*
Delete:
- ADMIN → qualquer usuário
- USER  → apenas a si mesmo
*/
func (s *Service) Delete(
	ctx context.Context,
	id string,
	requesterID string,
	requesterRole UserRole,
) error {

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return ErrNotFound
	}

	if requesterRole != RoleAdmin && user.ID != requesterID {
		return ErrForbidden
	}

	return s.repo.Delete(ctx, id)
}

/*
Create:
- Qualquer um pode criar um novo usuário
*/
func (s *Service) Create(
	ctx context.Context,
	input dto.CreateUserDTO,
) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	user := &models.UserModel{
		ID:       uuid.New().String(),
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hashedPassword),
		Role:     models.UserRole(input.Role),
		Active:   true,
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return "", err
	}

	return user.ID, nil
}
