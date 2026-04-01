package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"payment-service/internal/repository"
	httpTransport "payment-service/internal/transport/http"
	"payment-service/internal/usecase"
)

func main() {
	dsn := os.Getenv("DB_URL")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	if dsn == "" {
		log.Fatal("DB_URL is required")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repository.NewPaymentRepository(db)
	uc := usecase.NewPaymentUsecase(repo)

	r := gin.Default()
	h := httpTransport.NewHandler(uc)
	h.Register(r)

	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
