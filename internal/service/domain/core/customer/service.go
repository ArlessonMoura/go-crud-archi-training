package customer

import (
	"context"
	"errors"
	"time"

	"github.com/ArlessonMoura/go-crud-archi-training/dto"
	"github.com/google/uuid"
)

var (
	ErrForbidden = errors.New("forbidden")
	ErrNotFound  = errors.New("customer not found")
)

type UserRole string

const (
	RoleUser  UserRole = "USER"
	RoleAdmin UserRole = "ADMIN"
)

type Service struct {
	repo IRepository
}

func NewService(repo IRepository) *Service {
	return &Service{repo: repo}
}

// ADMIN: lista todos
// USER: lista apenas os próprios
func (s *Service) List(
	ctx context.Context,
	requesterID string,
	role UserRole,
) ([]dto.CustomerDTO, error) {

	var ownerID string
	if role == RoleAdmin {
		// Admin pode listar todos
		ownerID = ""
	} else {
		// USER lista apenas os próprios
		ownerID = requesterID
	}

	customers, err := s.repo.ListByOwner(ctx, ownerID)
	if err != nil {
		return nil, err
	}

	result := make([]dto.CustomerDTO, 0, len(customers))
	for _, c := range customers {
		result = append(result, dto.CustomerDTO{
			ID:        c.ID,
			Name:      c.Name,
			Email:     c.Email,
			Phone:     c.Phone,
			Active:    c.Active,
			OwnerID:   c.OwnerID,
			CreatedAt: time.Unix(c.CreatedAt, 0),
			UpdatedAt: time.Unix(c.UpdatedAt, 0),
		})
	}

	return result, nil
}

func (s *Service) GetByID(
	ctx context.Context,
	id string,
	requesterID string,
	role UserRole,
) (dto.CustomerDTO, error) {

	customer, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return dto.CustomerDTO{}, ErrNotFound
	}

	if role != RoleAdmin && customer.OwnerID != requesterID {
		return dto.CustomerDTO{}, ErrForbidden
	}

	return dto.CustomerDTO{
		ID:        customer.ID,
		Name:      customer.Name,
		Email:     customer.Email,
		Phone:     customer.Phone,
		Active:    customer.Active,
		OwnerID:   customer.OwnerID,
		CreatedAt: time.Unix(customer.CreatedAt, 0),
		UpdatedAt: time.Unix(customer.UpdatedAt, 0),
	}, nil
}

func (s *Service) Create(
	ctx context.Context,
	input dto.CreateCustomerDTO,
	requesterID string,
	role UserRole,
) (string, error) {

	// USER e ADMIN podem criar customer
	customer := Customer{
		ID:        uuid.New().String(),
		Name:      input.Name,
		Email:     input.Email,
		Phone:     input.Phone,
		OwnerID:   requesterID,
		Active:    true,
		CreatedAt: 0,
		UpdatedAt: 0,
	}

	if err := s.repo.Create(ctx, customer); err != nil {
		return "", err
	}

	return customer.ID, nil
}

func (s *Service) Update(
	ctx context.Context,
	id string,
	input dto.UpdateCustomerDTO,
	requesterID string,
	role UserRole,
) error {

	customer, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return ErrNotFound
	}

	if role != RoleAdmin && customer.OwnerID != requesterID {
		return ErrForbidden
	}

	if input.Name != nil {
		customer.Name = *input.Name
	}
	if input.Email != nil {
		customer.Email = *input.Email
	}
	if input.Phone != nil {
		customer.Phone = *input.Phone
	}
	if input.Active != nil {
		customer.Active = *input.Active
	}

	return s.repo.Update(ctx, customer)
}

func (s *Service) Delete(
	ctx context.Context,
	id string,
	requesterID string,
	role UserRole,
) error {

	customer, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return ErrNotFound
	}

	if role != RoleAdmin && customer.OwnerID != requesterID {
		return ErrForbidden
	}

	return s.repo.Delete(ctx, id)
}
