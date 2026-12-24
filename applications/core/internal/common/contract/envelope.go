package contract

import (
	"math"
	"strings"

	"berryfresh/core/internal/constants"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// ErrorBody represents the structured error object in API responses.
type ErrorBody struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// PaginationMeta contains standard pagination fields under meta.pagination.
type PaginationMeta struct {
	Page        int  `json:"page"`
	Limit       int  `json:"limit"`
	Total       int  `json:"total"`
	TotalPages  int  `json:"totalPages"`
	HasNextPage bool `json:"hasNextPage"`
	HasPrevPage bool `json:"hasPrevPage"`
}

// Envelope is the canonical 6-key response structure across all endpoints.
type Envelope struct {
	Success   bool        `json:"success"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data"`
	Meta      interface{} `json:"meta"`
	Error     *ErrorBody  `json:"error"`
	RequestID string      `json:"requestId"`
}

// RequestIDMiddleware ensures every request carries a correlation X-Request-Id header.
func RequestIDMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		reqID := strings.TrimSpace(c.Get(constants.HeaderRequestID))
		if reqID == "" || len(reqID) > 128 {
			reqID = uuid.NewString()
		}
		c.Locals(constants.LocalRequestIDKey, reqID)
		c.Set(constants.HeaderRequestID, reqID)
		return c.Next()
	}
}

// GetRequestID retrieves the correlation ID attached to the current request context.
func GetRequestID(c fiber.Ctx) string {
	if reqID, ok := c.Locals(constants.LocalRequestIDKey).(string); ok && reqID != "" {
		return reqID
	}
	reqID := uuid.NewString()
	c.Locals(constants.LocalRequestIDKey, reqID)
	c.Set(constants.HeaderRequestID, reqID)
	return reqID
}

// BuildPagination computes a canonical pagination metadata object.
func BuildPagination(page, limit, total int) PaginationMeta {
	if limit <= 0 {
		limit = constants.DefaultPageLimit
	}
	if limit > constants.MaxPageLimit {
		limit = constants.MaxPageLimit
	}
	if page <= 0 {
		page = constants.DefaultPage
	}
	if total < 0 {
		total = 0
	}
	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	}
	return PaginationMeta{
		Page:        page,
		Limit:       limit,
		Total:       total,
		TotalPages:  totalPages,
		HasNextPage: totalPages > 0 && page < totalPages,
		HasPrevPage: page > 1,
	}
}

// PaginationFromOffset derives page metadata for endpoints accepting limit/offset.
func PaginationFromOffset(offset, limit, total int) PaginationMeta {
	if limit <= 0 {
		limit = constants.DefaultPageLimit
	}
	if offset < 0 {
		offset = 0
	}
	page := (offset / limit) + 1
	return BuildPagination(page, limit, total)
}

// SendSuccess writes a standardized 6-key success envelope.
func SendSuccess(c fiber.Ctx, status int, message string, data interface{}, meta interface{}) error {
	if message == "" {
		message = constants.MsgOK
	}
	return c.Status(status).JSON(Envelope{
		Success:   true,
		Message:   message,
		Data:      data,
		Meta:      meta,
		Error:     nil,
		RequestID: GetRequestID(c),
	})
}

// OK writes HTTP 200 with the standardized envelope.
func OK(c fiber.Ctx, message string, data interface{}, meta interface{}) error {
	return SendSuccess(c, fiber.StatusOK, message, data, meta)
}

// Created writes HTTP 201 with the standardized envelope.
func Created(c fiber.Ctx, message string, data interface{}, meta interface{}) error {
	if message == "" {
		message = constants.MsgCreated
	}
	return SendSuccess(c, fiber.StatusCreated, message, data, meta)
}

// SendError writes a standardized 6-key error envelope.
func SendError(c fiber.Ctx, status int, code, message string, details interface{}) error {
	if code == "" {
		code = statusToErrorCode(status)
	}
	if message == "" {
		message = "Request could not be processed"
	}
	return c.Status(status).JSON(Envelope{
		Success: false,
		Message: message,
		Data:    nil,
		Meta:    nil,
		Error: &ErrorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
		RequestID: GetRequestID(c),
	})
}

func statusToErrorCode(status int) string {
	switch status {
	case fiber.StatusBadRequest:
		return constants.ErrCodeBadRequest
	case fiber.StatusUnauthorized:
		return constants.ErrCodeUnauthorized
	case fiber.StatusForbidden:
		return constants.ErrCodeForbidden
	case fiber.StatusNotFound:
		return constants.ErrCodeNotFound
	case fiber.StatusConflict:
		return constants.ErrCodeConflict
	case fiber.StatusUnprocessableEntity:
		return constants.ErrCodeValidation
	case fiber.StatusServiceUnavailable:
		return constants.ErrCodeUnavailable
	default:
		return constants.ErrCodeInternal
	}
}
