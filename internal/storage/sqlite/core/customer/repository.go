package customer

import (
	"context"

	"github.com/ArlessonMoura/go-crud-archi-training/internal/service/domain/core/customer"
	"github.com/ArlessonMoura/go-crud-archi-training/pkg/models"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListByOwner(ctx context.Context, ownerID string) ([]customer.Customer, error) {
	var customerModels []models.CustomerModel

	query := r.db.WithContext(ctx)
	if ownerID != "" {
		query = query.Where("user_id = ?", ownerID)
	}

	if err := query.Find(&customerModels).Error; err != nil {
		return nil, err
	}

	result := make([]customer.Customer, 0, len(customerModels))
	for _, cm := range customerModels {
		result = append(result, customer.Customer{
			ID:        cm.ID,
			Name:      cm.Name,
			Email:     cm.Email,
			Phone:     cm.Phone,
			OwnerID:   cm.UserID,
			Active:    cm.Active,
			CreatedAt: cm.CreatedAt.Unix(),
			UpdatedAt: cm.UpdatedAt.Unix(),
		})
	}

	return result, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (customer.Customer, error) {
	var cm models.CustomerModel
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&cm).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return customer.Customer{}, customer.ErrNotFound
		}
		return customer.Customer{}, err
	}

	return customer.Customer{
		ID:        cm.ID,
		Name:      cm.Name,
		Email:     cm.Email,
		Phone:     cm.Phone,
		OwnerID:   cm.UserID,
		Active:    cm.Active,
		CreatedAt: cm.CreatedAt.Unix(),
		UpdatedAt: cm.UpdatedAt.Unix(),
	}, nil
}

func (r *Repository) Create(ctx context.Context, c customer.Customer) error {
	cm := models.CustomerModel{
		ID:     c.ID,
		UserID: c.OwnerID,
		Name:   c.Name,
		Email:  c.Email,
		Phone:  c.Phone,
		Active: c.Active,
	}
	return r.db.WithContext(ctx).Create(&cm).Error
}

func (r *Repository) Update(ctx context.Context, c customer.Customer) error {
	cm := models.CustomerModel{
		ID:     c.ID,
		UserID: c.OwnerID,
		Name:   c.Name,
		Email:  c.Email,
		Phone:  c.Phone,
		Active: c.Active,
	}
	return r.db.WithContext(ctx).Model(&cm).Updates(cm).Error
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&models.CustomerModel{}).Error
}
