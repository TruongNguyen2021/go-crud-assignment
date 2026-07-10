package app

import (
	"go-crud-assignment/internal/handlers"
	"go-crud-assignment/internal/infrastructure"
	"go-crud-assignment/internal/repositories"
	"go-crud-assignment/internal/routes"
	"go-crud-assignment/internal/services"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func Run() {
	loadEnv()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	db, err := infrastructure.ConnectDB(dsn)
	if err != nil {
		log.Fatalf("startup failed: %v", err)
	}
	defer db.Close()

	productRepository := repositories.NewProductRepository(db)
	productService := services.NewProductService(productRepository)
	productHandler := handlers.NewProductHandler(productService)

	h := &routes.Handlers{
		Product: productHandler,
	}

	r := routes.SetupRouter(h)

	port := os.Getenv("PORT")
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func loadEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, relying on system environment variables")
	}
}
