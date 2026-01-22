package customer

import "context"

// Customer representa o modelo de domínio
type Customer struct {
	ID        string
	Name      string
	Email     string
	Phone     string
	OwnerID   string // user dono do customer
	Active    bool
	CreatedAt int64
	UpdatedAt int64
}

// Repository port — definido pelo domínio, implementado pelo storage
type IRepository interface {
	ListByOwner(ctx context.Context, ownerID string) ([]Customer, error)
	GetByID(ctx context.Context, id string) (Customer, error)
	Create(ctx context.Context, customer Customer) error
	Update(ctx context.Context, customer Customer) error
	Delete(ctx context.Context, id string) error
}
