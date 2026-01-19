package handler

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
UserService:
- ADMIN pode listar, editar e deletar qualquer usuário
- USER não pode acessar outros usuários
*/
type IUserService interface {
	List(ctx context.Context, requesterRole UserRole) (dto.UserDTO, error)
	GetByID(ctx context.Context, id string, requesterID string, requesterRole UserRole) (dto.UserDTO, error)
	Update(ctx context.Context, id string, input dto.UpdateUserDTO, requesterID string, requesterRole UserRole) error
	Delete(ctx context.Context, id string, requesterID string, requesterRole UserRole) error
}

/*
CustomerService:
- ADMIN pode acessar todos os clientes
- USER só acessa clientes próprios
*/
type ICustomerService interface {
	List(ctx context.Context, requesterID string, requesterRole UserRole) (dto.CustomerDTO, error)
	GetByID(ctx context.Context, id string, requesterID string, requesterRole UserRole) (dto.CustomerDTO, error)
	Update(ctx context.Context, id string, input dto.UpdateCustomerDTO, requesterID string, requesterRole UserRole) error
	Delete(ctx context.Context, id string, requesterID string, requesterRole UserRole) error
}
