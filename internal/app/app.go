package app

import (
	"database/sql"
	"errors"
	"go-crud-assignment/internal/handlers"
	"go-crud-assignment/internal/infrastructure"
	"go-crud-assignment/internal/repositories"
	"go-crud-assignment/internal/routes"
	"go-crud-assignment/internal/services"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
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

	startMigration(db)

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

func startMigration(db *sql.DB) {

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Fatalf("Could not create database driver: %v", err)
	}

	// "file://db/migrations" points to the local folder containing .sql files
	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"postgres",
		driver,
	)
	if err != nil {
		log.Fatalf("Could not initialize migrate instance: %v", err)
	}

	// Run 'Up' to apply all pending migrations
	log.Println("Running database migrations...")
	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Println("Database schema is already up to date.")
		} else {
			log.Fatalf("Migration failed: %v", err)
		}
	} else {
		log.Println("Migrations applied successfully!")
	}
}
