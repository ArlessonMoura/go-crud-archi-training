package routes

import (
	"github.com/ArlessonMoura/go-crud-archi-training/pkg/handler/domain/core/user"
	"github.com/gin-gonic/gin"
)

// RegisterUserRoutes registers user CRUD routes
func RegisterUserRoutes(rg *gin.RouterGroup, h *user.Handler) {
	r := rg.Group("/users")

	r.POST("", h.Create)
	r.GET("", h.List)
	r.GET("/:id", h.GetByID)
	r.PUT("/:id", h.Update)
	r.DELETE("/:id", h.Delete)
}
