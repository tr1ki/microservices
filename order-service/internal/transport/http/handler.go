package http

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"order-service/internal/domain"
	"order-service/internal/repository"
	"order-service/internal/usecase"
)

type Handler struct {
	uc *usecase.OrderUsecase
}

func NewHandler(uc *usecase.OrderUsecase) *Handler {
	return &Handler{uc: uc}
}

type createOrderRequest struct {
	AmountCents int64 `json:"amount_cents"`
}

type orderResponse struct {
	ID            int64  `json:"id"`
	AmountCents   int64  `json:"amount_cents"`
	Status        string `json:"status"`
	PaymentStatus string `json:"payment_status"`
	CreatedAt     string `json:"created_at"`
}

func (h *Handler) Register(r *gin.Engine) {
	r.POST("/orders", h.createOrder)
	r.GET("/orders/recent", h.getRecentOrders)
	r.GET("/orders/:id", h.getOrder)
}

func (h *Handler) createOrder(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if req.AmountCents <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "amount_cents must be > 0"})
		return
	}

	o, err := h.uc.CreateOrder(c.Request.Context(), req.AmountCents)
	if err != nil {
		if errors.Is(err, repository.ErrPaymentTimeout) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "payment timeout"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal"})
		return
	}

	c.JSON(http.StatusCreated, orderResponse{ID: o.ID, AmountCents: o.AmountCents, Status: o.Status, PaymentStatus: o.PaymentStatus, CreatedAt: o.CreatedAt.UTC().Format(time.RFC3339)})
}

func (h *Handler) getOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	o, err := h.uc.GetOrder(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal"})
		return
	}
	c.JSON(http.StatusOK, orderResponse{ID: o.ID, AmountCents: o.AmountCents, Status: o.Status, PaymentStatus: o.PaymentStatus, CreatedAt: o.CreatedAt.UTC().Format(time.RFC3339)})
}

func (h *Handler) getRecentOrders(c *gin.Context) {
	limitStr := c.Query("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a number"})
		return
	}
	if limit <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be > 0"})
		return
	}
	if limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be <= 100"})
		return
	}

	orders, err := h.uc.GetRecentOrders(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal"})
		return
	}

	resp := make([]orderResponse, 0, len(orders))
	for _, o := range orders {
		resp = append(resp, orderResponse{ID: o.ID, AmountCents: o.AmountCents, Status: o.Status, PaymentStatus: o.PaymentStatus, CreatedAt: o.CreatedAt.UTC().Format(time.RFC3339)})
	}
	c.JSON(http.StatusOK, resp)
}
