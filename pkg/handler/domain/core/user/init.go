package user

import (
	"gorm.io/gorm"

	userService "github.com/ArlessonMoura/go-crud-archi-training/internal/service/domain/core/user"
	userStorage "github.com/ArlessonMoura/go-crud-archi-training/internal/storage/sqlite/core/user"
)


func InitHandler(db *gorm.DB) *Handler {
	repo := userStorage.NewRepository(db)
	svc := userService.NewService(repo)

	return NewHandler(svc)
}
