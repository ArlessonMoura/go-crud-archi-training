package main

import (
	"fmt"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/ArlessonMoura/go-crud-archi-training/pkg/handler/domain/core/customer"
	"github.com/ArlessonMoura/go-crud-archi-training/pkg/handler/domain/core/user"
	"github.com/ArlessonMoura/go-crud-archi-training/pkg/models"
	"github.com/ArlessonMoura/go-crud-archi-training/routes"
)

func main() {
	// Inicializar banco de dados
	db, err := gorm.Open(sqlite.Open("agenda.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Erro ao conectar ao banco de dados: %v", err)
	}

	// Auto migrate models
	if err := db.AutoMigrate(&models.UserModel{}, &models.CustomerModel{}); err != nil {
		log.Fatalf("Erro ao executar migrations: %v", err)
	}

	// Instanciar handlers
	userHandler := user.InitHandler(db)
	customerHandler := customer.InitHandler(db)

	// Configurar roteador com os handlers
	router := routes.SetupRouter(userHandler, customerHandler)

	// Iniciar servidor
	port := ":8080"
	fmt.Printf("Servidor iniciado em http://localhost%s\n", port)
	if err := router.Run(port); err != nil {
		log.Fatalf("Erro ao iniciar o servidor: %v", err)
	}
}
