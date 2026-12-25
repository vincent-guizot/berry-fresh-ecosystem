package commerce

import (
	"fmt"

	"berryfresh/core/internal/constants"
)

const (
	defaultWarehouseID    = "b0000000-0000-0000-0000-000000000001"
	fallbackWarehouseID   = "20000000-0000-0000-0000-000000000001"
	fallbackCustomerID    = "70000000-0000-0000-0000-000000000001"
	fallbackUOMID         = "d0000000-0000-0000-0000-000000000001"
	coldChainDeliveryFee  = int64(25000)
	fallbackUnitPriceIDR  = int64(38000)
)

// DomainError carries HTTP status and canonical error code from service/repository layers.
type DomainError struct {
	Status  int
	Code    string
	Message string
}

func (e *DomainError) Error() string {
	return e.Message
}

func badRequest(message string) *DomainError {
	return &DomainError{Status: 400, Code: constants.ErrCodeBadRequest, Message: message}
}

func validationErr(message string) *DomainError {
	return &DomainError{Status: 400, Code: constants.ErrCodeValidation, Message: message}
}

func notFound(message string) *DomainError {
	return &DomainError{Status: 404, Code: constants.ErrCodeNotFound, Message: message}
}

func internalErr(message string, err error) *DomainError {
	msg := message
	if err != nil {
		msg = fmt.Sprintf("%s: %v", message, err)
	}
	return &DomainError{Status: 500, Code: constants.ErrCodeInternal, Message: msg}
}

type OrderCheckoutItemInput struct {
	ProductID      string `json:"product_id"`
	ProductName    string `json:"product_name,omitempty"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents,omitempty"`
	LineTotalCents int64  `json:"line_total_cents,omitempty"`
}

type OrderCheckoutRequest struct {
	CustomerName     string                   `json:"customer_name"`
	CustomerPhone    string                   `json:"customer_phone"`
	CustomerEmail    string                   `json:"customer_email"`
	DeliveryAddress  string                   `json:"delivery_address"`
	City             string                   `json:"city"`
	PostalCode       string                   `json:"postal_code"`
	PaymentMethod    string                   `json:"payment_method"` // 'QRIS', 'BANK_TRANSFER'
	SubtotalCents    int64                    `json:"subtotal_cents,omitempty"`
	DeliveryFeeCents int64                    `json:"delivery_fee_cents,omitempty"`
	TotalAmountCents int64                    `json:"total_amount_cents,omitempty"`
	Items            []OrderCheckoutItemInput `json:"items"`
}

type OrderItemDetail struct {
	ProductID      string  `json:"product_id"`
	ProductName    string  `json:"product_name"`
	BatchCode      string  `json:"batch_code"`
	Quantity       float64 `json:"quantity"`
	UnitPriceCents int64   `json:"unit_price_cents"`
	LineTotalCents int64   `json:"line_total_cents"`
}

type CancelOrderRequest struct {
	Reason string `json:"reason"`
}

type RefundOrderRequest struct {
	Reason  string `json:"reason"`
	Restock bool   `json:"restock"`
}

type FulfillmentRequest struct {
	Status string `json:"status"` // PACKING, IN_TRANSIT, DELIVERED
	Notes  string `json:"notes"`
}
