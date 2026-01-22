package user

import (
	"context"

	"github.com/ArlessonMoura/go-crud-archi-training/pkg/models"
)

type IUserRepository interface {
	Create(ctx context.Context, user *models.UserModel) (string, error)
	List(ctx context.Context) ([]models.UserModel, error)
	GetByID(ctx context.Context, id string) (*models.UserModel, error)
	Update(ctx context.Context, user *models.UserModel) error
	Delete(ctx context.Context, id string) error
}
