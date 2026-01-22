package routes

import (
	"github.com/ArlessonMoura/go-crud-archi-training/pkg/handler/domain/core/customer"
	"github.com/gin-gonic/gin"
)

// RegisterCustomerRoutes registers customer CRUD routes
func RegisterCustomerRoutes(rg *gin.RouterGroup, h *customer.Handler) {
	r := rg.Group("/customers")

	r.POST("", h.Create)
	r.GET("", h.List)
	r.GET("/:id", h.GetByID)
	r.PUT("/:id", h.Update)
	r.DELETE("/:id", h.Delete)
}
