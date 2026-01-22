package customer

import (
	"context"

	"github.com/ArlessonMoura/go-crud-archi-training/dto"
)

type UserRole string

const (
	RoleUser  UserRole = "USER"
	RoleAdmin UserRole = "ADMIN"
)


/*
CustomerService:
- ADMIN pode acessar todos os clientes
- USER só acessa clientes próprios
*/
type ICustomerService interface {
	List(ctx context.Context, requesterID string, requesterRole UserRole) ([]dto.CustomerDTO, error)
	GetByID(ctx context.Context, id string, requesterID string, requesterRole UserRole) (dto.CustomerDTO, error)
	Create(ctx context.Context, input dto.CreateCustomerDTO, requesterID string, requesterRole UserRole) (string, error)
	Update(ctx context.Context, id string, input dto.UpdateCustomerDTO, requesterID string, requesterRole UserRole) error
	Delete(ctx context.Context, id string, requesterID string, requesterRole UserRole) error
}
