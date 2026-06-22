package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	delivery "github.com/Juancesar123/testgolang/internal/delivery/http"
	"github.com/Juancesar123/testgolang/internal/delivery/http/handler"
	pgRepo "github.com/Juancesar123/testgolang/internal/repository/mysql"
	"github.com/Juancesar123/testgolang/internal/usecase"
	"github.com/Juancesar123/testgolang/pkg/database"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system environment")
	}

	db, err := database.NewPostgreSQL()
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	customerRepo := pgRepo.NewCustomerRepository(db)
	familyRepo := pgRepo.NewFamilyRepository(db)
	nationalityRepo := pgRepo.NewNationalityRepository(db)

	customerUC := usecase.NewCustomerUseCase(customerRepo, familyRepo, nationalityRepo)
	nationalityUC := usecase.NewNationalityUseCase(nationalityRepo)

	customerH := handler.NewCustomerHandler(customerUC)
	nationalityH := handler.NewNationalityHandler(nationalityUC)

	router := delivery.NewRouter(customerH, nationalityH)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running at http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal(err)
	}
}
