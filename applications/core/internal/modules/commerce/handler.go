package commerce

import (
	"context"
	"errors"
	"strconv"
	"time"

	"berryfresh/core/internal/common/contract"
	"berryfresh/core/internal/constants"
	"berryfresh/core/internal/database"
	"berryfresh/core/internal/outbox"

	"github.com/gofiber/fiber/v3"
)

// CommerceHandler binds HTTP requests, delegates to Service, and writes canonical envelopes.
type CommerceHandler struct {
	service *Service
}

func NewCommerceHandler(db *database.Database, outboxSvc *outbox.OutboxService) *CommerceHandler {
	repo := NewRepository(db, outboxSvc)
	return &CommerceHandler{service: NewService(repo)}
}

func writeError(c fiber.Ctx, err error) error {
	var domainErr *DomainError
	if errors.As(err, &domainErr) {
		return contract.SendError(c, domainErr.Status, domainErr.Code, domainErr.Message, nil)
	}
	return contract.SendError(c, fiber.StatusInternalServerError, constants.ErrCodeInternal, err.Error(), nil)
}

func (h *CommerceHandler) CheckoutOrder(c fiber.Ctx) error {
	var req OrderCheckoutRequest
	if err := c.Bind().Body(&req); err != nil {
		return contract.SendError(c, fiber.StatusBadRequest, constants.ErrCodeValidation, "Invalid order payload: items are required", nil)
	}

	ctx, cancel := context.WithTimeout(c.Context(), 10*time.Second)
	defer cancel()

	data, err := h.service.CheckoutOrder(ctx, req)
	if err != nil {
		return writeError(c, err)
	}
	return contract.Created(c, "Order created successfully", data, nil)
}

func (h *CommerceHandler) PayOrder(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	msg, data, err := h.service.PayOrder(ctx, c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}
	return contract.OK(c, msg, data, nil)
}

func (h *CommerceHandler) GetOrderByNumber(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	data, err := h.service.GetOrderByNumber(ctx, c.Params("orderNumber"))
	if err != nil {
		return writeError(c, err)
	}
	return contract.OK(c, "Order retrieved successfully", data, nil)
}

func (h *CommerceHandler) GetOrders(c fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	orders, total, safeLimit, safeOffset := h.service.ListOrders(ctx, c.Query("status"), c.Query("search"), limit, offset)
	pagination := contract.PaginationFromOffset(safeOffset, safeLimit, total)
	return contract.OK(c, "Orders retrieved successfully", orders, fiber.Map{
		"pagination": pagination,
		"count":      len(orders),
	})
}

func (h *CommerceHandler) CancelOrder(c fiber.Ctx) error {
	var req CancelOrderRequest
	_ = c.Bind().Body(&req)

	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	msg, data, err := h.service.CancelOrder(ctx, c.Params("id"), req.Reason)
	if err != nil {
		return writeError(c, err)
	}
	return contract.OK(c, msg, data, nil)
}

func (h *CommerceHandler) RefundOrder(c fiber.Ctx) error {
	var req RefundOrderRequest
	_ = c.Bind().Body(&req)

	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	msg, data, err := h.service.RefundOrder(ctx, c.Params("id"), req.Reason, req.Restock)
	if err != nil {
		return writeError(c, err)
	}
	return contract.OK(c, msg, data, nil)
}

func (h *CommerceHandler) UpdateFulfillment(c fiber.Ctx) error {
	var req FulfillmentRequest
	if err := c.Bind().Body(&req); err != nil {
		return contract.SendError(c, fiber.StatusBadRequest, constants.ErrCodeBadRequest, "Format request tidak valid", nil)
	}

	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	msg, data, err := h.service.UpdateFulfillment(ctx, c.Params("id"), req.Status, req.Notes)
	if err != nil {
		return writeError(c, err)
	}
	return contract.OK(c, msg, data, nil)
}
