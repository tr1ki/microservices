package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"order-service/internal/repository"
	httpTransport "order-service/internal/transport/http"
	"order-service/internal/usecase"
)

func main() {
	dsn := os.Getenv("DB_URL")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	if dsn == "" {
		log.Fatal("DB_URL is required")
	}
	paymentURL := os.Getenv("PAYMENT_SERVICE_URL")
	if paymentURL == "" {
		log.Fatal("PAYMENT_SERVICE_URL is required")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	orderRepo := repository.NewOrderRepository(db)
	paymentClient := repository.NewPaymentClient(paymentURL)
	uc := usecase.NewOrderUsecase(orderRepo, paymentClient)

	r := gin.Default()
	h := httpTransport.NewHandler(uc)
	h.Register(r)

	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
