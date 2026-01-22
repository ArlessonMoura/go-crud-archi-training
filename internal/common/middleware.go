package common

import (
	"github.com/gin-gonic/gin"
)

// AuthMiddleware extracts userID and role from headers
// Para este exemplo simplificado, vamos usar headers customizados
// Em produção, seria JWT
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetHeader("X-User-ID")
		userRole := c.GetHeader("X-User-Role")

		// Se não estão nos headers, podemos usar valores padrão para testes
		if userID == "" {
			userID = "test-user"
		}
		if userRole == "" {
			userRole = "USER"
		}

		c.Set("userID", userID)
		c.Set("role", userRole)

		c.Next()
	}
}
