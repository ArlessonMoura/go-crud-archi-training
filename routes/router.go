package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/ArlessonMoura/go-crud-archi-training/pkg/handler/domain/customer"
	"github.com/ArlessonMoura/go-crud-archi-training/pkg/handler/domain/user"
)


func SetupRouter(
	userHandler *user.Handler,
	customerHandler *customer.Handler,
) *gin.Engine {

	r := gin.Default()

	// Health check (sem /api)
	//RegisterHealthRoutes(r)

	api := r.Group("/api")
	{
		RegisterUserRoutes(api, userHandler)
		RegisterCustomerRoutes(api, customerHandler)
	}

	return r
}
