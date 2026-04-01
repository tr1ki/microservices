package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"payment-service/internal/domain"
	"payment-service/internal/usecase"
)

type Handler struct {
	uc *usecase.PaymentUsecase
}

func NewHandler(uc *usecase.PaymentUsecase) *Handler {
	return &Handler{uc: uc}
}

type createPaymentRequest struct {
	OrderID     int64 `json:"order_id"`
	AmountCents int64 `json:"amount_cents"`
}

type paymentResponse struct {
	ID          int64  `json:"id"`
	OrderID     int64  `json:"order_id"`
	AmountCents int64  `json:"amount_cents"`
	Status      string `json:"status"`
}

type createPaymentResponse struct {
	Status string `json:"status"`
}

func (h *Handler) Register(r *gin.Engine) {
	r.POST("/payments", h.createPayment)
	r.GET("/payments/:id", h.getPayment)
}

func (h *Handler) createPayment(c *gin.Context) {
	var req createPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if req.OrderID <= 0 || req.AmountCents <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "order_id and amount_cents must be > 0"})
		return
	}

	p, err := h.uc.CreatePayment(c.Request.Context(), req.OrderID, req.AmountCents)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal"})
		return
	}

	c.JSON(http.StatusCreated, createPaymentResponse{Status: p.Status})
}

func (h *Handler) getPayment(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	p, err := h.uc.GetPayment(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal"})
		return
	}

	c.JSON(http.StatusOK, paymentResponse{ID: p.ID, OrderID: p.OrderID, AmountCents: p.AmountCents, Status: p.Status})
}
