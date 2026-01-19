package customer

import (
	"gorm.io/gorm"

	customerService "github.com/ArlessonMoura/go-crud-archi-training/internal/service/domain/customer/service"
	customerStorage "github.com/ArlessonMoura/go-crud-archi-training/internal/storage/sqlite/customer/service"
)


func InitHandler(db *gorm.DB) *Handler {
	repo := customerStorage.NewRepository(db)
	svc := customerService.NewService(repo)

	return NewHandler(svc)
}
