package commerce

import (
	"context"
	"fmt"
	"time"

	"berryfresh/core/internal/constants"

	"github.com/gofiber/fiber/v3"
)

// Service orchestrates validation, pricing rules, and isolated fallback behavior for commerce.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CheckoutOrder(ctx context.Context, req OrderCheckoutRequest) (fiber.Map, error) {
	if len(req.Items) == 0 {
		return nil, validationErr("Invalid order payload: items are required")
	}
	if req.CustomerName == "" || req.CustomerPhone == "" || req.DeliveryAddress == "" {
		return nil, validationErr("Customer name, phone, and delivery address are required")
	}
	for idx, item := range req.Items {
		if item.Quantity <= 0 {
			return nil, validationErr(fmt.Sprintf("Item %d: Quantity must be greater than zero", idx+1))
		}
	}
	if req.PaymentMethod != "BANK_TRANSFER" {
		req.PaymentMethod = "QRIS"
	}

	orderNumber := fmt.Sprintf("BF-ORD-%s-%04d", time.Now().Format("20060102"), time.Now().UnixNano()%10000)

	if s.repo.hasPool() {
		return s.repo.CheckoutOrder(ctx, req, orderNumber)
	}

	var subtotal int64
	for _, item := range req.Items {
		unitPrice := item.UnitPriceCents
		if unitPrice <= 0 {
			unitPrice = fallbackUnitPriceIDR
		}
		subtotal += unitPrice * int64(item.Quantity)
	}
	total := subtotal + coldChainDeliveryFee

	return fiber.Map{
		"order_number":       orderNumber,
		"status":             "PENDING_PAYMENT",
		"customer_name":      req.CustomerName,
		"delivery_address":   req.DeliveryAddress,
		"payment_method":     req.PaymentMethod,
		"subtotal_cents":     subtotal,
		"delivery_fee_cents": coldChainDeliveryFee,
		"total_amount_cents": total,
		"items_count":        len(req.Items),
		"created_at":         time.Now().Format(time.RFC3339),
		"qr_code_url":        fmt.Sprintf("https://api.qrserver.com/v1/create-qr-code/?size=250x250&data=BF-PAY-%s", orderNumber),
		"virtual_account":    fmt.Sprintf("88012%010d", time.Now().Unix()%1000000000),
		"bank_name":          "BCA Virtual Account",
	}, nil
}

func (s *Service) PayOrder(ctx context.Context, orderID string) (string, fiber.Map, error) {
	if s.repo.hasPool() {
		return s.repo.PayOrder(ctx, orderID)
	}
	return "Payment confirmed! Order dispatched to Central Warehouse for FEFO picking.", fiber.Map{
		"order_id": orderID,
		"status":   "PAID",
	}, nil
}

func (s *Service) GetOrderByNumber(ctx context.Context, orderNum string) (fiber.Map, error) {
	if s.repo.hasPool() {
		return s.repo.GetOrderByNumber(ctx, orderNum)
	}
	return nil, notFound("Order not found")
}

func (s *Service) ListOrders(ctx context.Context, status, search string, limit, offset int) ([]fiber.Map, int, int, int) {
	if limit <= 0 || limit > constants.MaxPageLimit {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	if s.repo.hasPool() {
		orders, total, err := s.repo.ListOrders(ctx, status, search, limit, offset)
		if err == nil {
			return orders, total, limit, offset
		}
	}
	return []fiber.Map{}, 0, limit, offset
}

func (s *Service) CancelOrder(ctx context.Context, orderID, reason string) (string, fiber.Map, error) {
	if reason == "" {
		reason = "Dibatalkan oleh pelanggan"
	}
	if s.repo.hasPool() {
		return s.repo.CancelOrder(ctx, orderID, reason)
	}
	return "Order cancelled (mock mode)", fiber.Map{
		"order_id": orderID,
		"status":   "CANCELLED",
	}, nil
}

func (s *Service) RefundOrder(ctx context.Context, orderID, reason string, restock bool) (string, fiber.Map, error) {
	if reason == "" {
		reason = "Pengembalian dana pelanggan (Refund)"
	}
	if s.repo.hasPool() {
		return s.repo.RefundOrder(ctx, orderID, reason, restock)
	}
	return "Order refunded (mock mode)", fiber.Map{
		"order_id": orderID,
		"status":   "REFUNDED",
	}, nil
}

func (s *Service) UpdateFulfillment(ctx context.Context, orderID, nextStatus, notes string) (string, fiber.Map, error) {
	if nextStatus != "PACKING" && nextStatus != "IN_TRANSIT" && nextStatus != "DELIVERED" {
		return "", nil, validationErr("Status fulfillment tidak valid. Pilihan: PACKING, IN_TRANSIT, DELIVERED")
	}
	if s.repo.hasPool() {
		return s.repo.UpdateFulfillment(ctx, orderID, nextStatus, notes)
	}
	return "Fulfillment status updated (mock mode)", fiber.Map{
		"order_id": orderID,
		"status":   nextStatus,
	}, nil
}
