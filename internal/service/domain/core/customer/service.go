package customer

import (
	"context"
	"errors"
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

type CreateCustomerInput struct {
	Name  string
	Email string
}

type UpdateCustomerInput struct {
	Name   *string
	Email  *string
	Active *bool
}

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
) ([]Customer, error) {

	if role == RoleAdmin {
		// Admin pode listar todos
		return s.repo.ListByOwner(ctx, "")
	}

	return s.repo.ListByOwner(ctx, requesterID)
}

func (s *Service) GetByID(
	ctx context.Context,
	id string,
	requesterID string,
	role UserRole,
) (Customer, error) {

	customer, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return Customer{}, ErrNotFound
	}

	if role != RoleAdmin && customer.OwnerID != requesterID {
		return Customer{}, ErrForbidden
	}

	return customer, nil
}

func (s *Service) Create(
	ctx context.Context,
	input CreateCustomerInput,
	requesterID string,
	role UserRole,
) error {

	// USER e ADMIN podem criar customer
	customer := Customer{
		ID:      "", // gerado no storage
		Name:    input.Name,
		Email:   input.Email,
		OwnerID: requesterID,
		Active:  true,
	}

	return s.repo.Create(ctx, customer)
}

func (s *Service) Update(
	ctx context.Context,
	id string,
	input UpdateCustomerInput,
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
