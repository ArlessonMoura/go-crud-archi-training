package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/ArlessonMoura/go-crud-archi-training/internal/common"
	"github.com/ArlessonMoura/go-crud-archi-training/pkg/handler/domain/core/customer"
	"github.com/ArlessonMoura/go-crud-archi-training/pkg/handler/domain/core/user"
)

func SetupRouter(
	userHandler *user.Handler,
	customerHandler *customer.Handler,
) *gin.Engine {

	r := gin.Default()

	// Apply auth middleware globally
	r.Use(common.AuthMiddleware())

	// Health check (sem /api)
	//RegisterHealthRoutes(r)

	api := r.Group("/api")
	{
		RegisterUserRoutes(api, userHandler)
		RegisterCustomerRoutes(api, customerHandler)
	}

	return r
}
