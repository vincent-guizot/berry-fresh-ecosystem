package commerce

import (
	"context"
	"fmt"
	"log"
	"time"

	"berryfresh/core/internal/database"
	"berryfresh/core/internal/outbox"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
)

// Repository encapsulates PostgreSQL ACID transactions and outbox publishing for commerce.
type Repository struct {
	db     *database.Database
	outbox *outbox.OutboxService
}

func NewRepository(db *database.Database, outbox *outbox.OutboxService) *Repository {
	return &Repository{db: db, outbox: outbox}
}

func (r *Repository) hasPool() bool {
	return r.db != nil && r.db.Pool != nil
}

func (r *Repository) recordEvent(ctx context.Context, tx pgx.Tx, eventType, aggType, aggID string, payload map[string]interface{}) error {
	if r.outbox == nil {
		return nil
	}
	return r.outbox.RecordEventIn(ctx, tx, eventType, aggType, aggID, payload)
}

func (r *Repository) CheckoutOrder(ctx context.Context, req OrderCheckoutRequest, orderNumber string) (fiber.Map, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, internalErr("Failed to start checkout transaction", nil)
	}
	defer tx.Rollback(ctx)

	var calculatedSubtotal int64
	itemBatchMap := make(map[string]string)

	for idx, item := range req.Items {
		var prodID, primaryUOM, prodName string
		var basePriceCents int64

		err := tx.QueryRow(ctx, `
			SELECT p.id::text, p.name, p.primary_uom_id::text, COALESCE(pp.base_price_cents, 0)
			FROM catalog.products p
			LEFT JOIN catalog.product_prices pp ON pp.product_id = p.id AND pp.channel = 'ECOMMERCE' AND pp.is_active = TRUE
			WHERE p.id::text = $1 OR p.sku = $1 OR p.barcode = $1
			LIMIT 1
		`, item.ProductID).Scan(&prodID, &prodName, &primaryUOM, &basePriceCents)
		if err != nil {
			return nil, validationErr(fmt.Sprintf("Item %d: Product '%s' not found in master catalog", idx+1, item.ProductID))
		}

		lineTotal := basePriceCents * int64(item.Quantity)
		calculatedSubtotal += lineTotal
		req.Items[idx].ProductID = prodID
		req.Items[idx].ProductName = prodName
		req.Items[idx].UnitPriceCents = basePriceCents
		req.Items[idx].LineTotalCents = lineTotal

		var balanceID, batchID string
		var availQty float64

		err = tx.QueryRow(ctx, `
			SELECT sb.id::text, b.id::text, sb.quantity_available_base
			FROM inventory.stock_balances sb
			JOIN traceability.batches b ON b.id = sb.batch_id
			WHERE sb.facility_id::text = $1 AND sb.product_id::text = $2
			  AND b.status = 'ACTIVE' AND b.quality_grade = 'GRADE_A'
			  AND sb.quantity_available_base >= $3
			ORDER BY b.best_before_date ASC
			LIMIT 1
			FOR UPDATE OF sb
		`, defaultWarehouseID, prodID, float64(item.Quantity)).Scan(&balanceID, &batchID, &availQty)

		if err != nil {
			err = tx.QueryRow(ctx, `
				SELECT sb.id::text, b.id::text, sb.quantity_available_base
				FROM inventory.stock_balances sb
				JOIN traceability.batches b ON b.id = sb.batch_id
				WHERE sb.facility_id::text = $1 AND sb.product_id::text = $2
				  AND b.status = 'ACTIVE' AND sb.quantity_available_base >= $3
				ORDER BY b.best_before_date ASC
				LIMIT 1
				FOR UPDATE OF sb
			`, defaultWarehouseID, prodID, float64(item.Quantity)).Scan(&balanceID, &batchID, &availQty)
		}

		if err != nil || balanceID == "" {
			return nil, validationErr(fmt.Sprintf("Item %d: insufficient available stock", idx+1))
		}
		if balanceID != "" {
			if batchID != "" {
				itemBatchMap[prodID] = batchID
			}
			_, _ = tx.Exec(ctx, `
				UPDATE inventory.stock_balances
				SET quantity_reserved_base = quantity_reserved_base + $1, updated_at = NOW()
				WHERE id::text = $2
			`, float64(item.Quantity), balanceID)

			_, _ = tx.Exec(ctx, `
				INSERT INTO inventory.stock_reservations (
					stock_balance_id, channel, reference_id, quantity_reserved_base, expires_at, status
				) VALUES ($1, 'ECOMMERCE', $2, $3, NOW() + INTERVAL '30 minutes', 'ACTIVE')
			`, balanceID, orderNumber, float64(item.Quantity))
		}
	}

	totalAmountCents := calculatedSubtotal + coldChainDeliveryFee

	var customerID string
	err = tx.QueryRow(ctx, `
		SELECT id::text FROM commerce.customers WHERE phone = $1 OR email = $2 LIMIT 1
	`, req.CustomerPhone, req.CustomerEmail).Scan(&customerID)
	if err != nil {
		err = tx.QueryRow(ctx, `
			INSERT INTO commerce.customers (full_name, email, phone)
			VALUES ($1, $2, $3)
			RETURNING id::text
		`, req.CustomerName, req.CustomerEmail, req.CustomerPhone).Scan(&customerID)
		if err != nil {
			customerID = fallbackCustomerID
		}
	}

	var addressID string
	_ = tx.QueryRow(ctx, `
		INSERT INTO commerce.customer_addresses (
			customer_id, recipient_name, phone, street_address, city, province, postal_code, is_default
		) VALUES ($1, $2, $3, $4, $5, 'DKI Jakarta', $6, TRUE)
		RETURNING id::text
	`, customerID, req.CustomerName, req.CustomerPhone, req.DeliveryAddress, req.City, req.PostalCode).Scan(&addressID)

	var orderID string
	err = tx.QueryRow(ctx, `
		INSERT INTO commerce.orders (
			order_number, customer_id, delivery_address_id, status,
			subtotal_cents, delivery_fee_cents, total_amount_cents, payment_method
		) VALUES ($1, $2, $3, 'PENDING_PAYMENT', $4, $5, $6, $7)
		RETURNING id::text
	`, orderNumber, customerID, addressID, calculatedSubtotal, coldChainDeliveryFee, totalAmountCents, req.PaymentMethod).Scan(&orderID)
	if err != nil {
		return nil, internalErr("Failed to create order record", err)
	}

	for _, item := range req.Items {
		var uomID string
		_ = tx.QueryRow(ctx, "SELECT primary_uom_id::text FROM catalog.products WHERE id::text = $1", item.ProductID).Scan(&uomID)
		if uomID == "" {
			uomID = fallbackUOMID
		}

		if bID := itemBatchMap[item.ProductID]; bID != "" {
			_, _ = tx.Exec(ctx, `
				INSERT INTO commerce.order_items (
					order_id, product_id, batch_id, ordered_quantity, uom_id, unit_price_cents, line_total_cents
				) VALUES ($1, $2, $3, $4, $5, $6, $7)
			`, orderID, item.ProductID, bID, float64(item.Quantity), uomID, item.UnitPriceCents, item.LineTotalCents)
		} else {
			_, _ = tx.Exec(ctx, `
				INSERT INTO commerce.order_items (
					order_id, product_id, ordered_quantity, uom_id, unit_price_cents, line_total_cents
				) VALUES ($1, $2, $3, $4, $5, $6)
			`, orderID, item.ProductID, float64(item.Quantity), uomID, item.UnitPriceCents, item.LineTotalCents)
		}
	}

	if err := r.recordEvent(ctx, tx, "order.created", "order", orderNumber, map[string]interface{}{
		"order_id":       orderID,
		"order_number":   orderNumber,
		"customer_name":  req.CustomerName,
		"total_amount":   totalAmountCents,
		"delivery_fee":   coldChainDeliveryFee,
		"payment_method": req.PaymentMethod,
		"warehouse_id":   defaultWarehouseID,
		"created_at":     time.Now().Format(time.RFC3339),
	}); err != nil {
		return nil, internalErr("Failed to record order event", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, internalErr("Failed to commit order checkout", nil)
	}

	return fiber.Map{
		"order_id":           orderID,
		"order_number":       orderNumber,
		"status":             "PENDING_PAYMENT",
		"customer_name":      req.CustomerName,
		"delivery_address":   req.DeliveryAddress,
		"payment_method":     req.PaymentMethod,
		"subtotal_cents":     calculatedSubtotal,
		"delivery_fee_cents": coldChainDeliveryFee,
		"total_amount_cents": totalAmountCents,
		"items":              req.Items,
		"items_count":        len(req.Items),
		"created_at":         time.Now().Format(time.RFC3339),
		"qr_code_url":        fmt.Sprintf("https://api.qrserver.com/v1/create-qr-code/?size=250x250&data=BF-PAY-%s", orderNumber),
		"virtual_account":    fmt.Sprintf("88012%010d", time.Now().Unix()%1000000000),
		"bank_name":          "BCA Virtual Account",
	}, nil
}

func (r *Repository) PayOrder(ctx context.Context, orderID string) (string, fiber.Map, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return "", nil, internalErr("Failed to start payment transaction", nil)
	}
	defer tx.Rollback(ctx)

	var id, orderNum, status string
	var totalAmount int64
	err = tx.QueryRow(ctx, `
		SELECT id::text, order_number, status, total_amount_cents
		FROM commerce.orders
		WHERE (id::text = $1 OR order_number = $1)
		FOR UPDATE
	`, orderID).Scan(&id, &orderNum, &status, &totalAmount)
	if err != nil {
		return "", nil, notFound("Order not found")
	}

	if status == "PAID" {
		return "Order is already paid", fiber.Map{
			"order_id":     id,
			"order_number": orderNum,
			"status":       "PAID",
		}, nil
	}

	if status != "PENDING_PAYMENT" {
		return "", nil, badRequest("Only pending orders can be paid")
	}
	_, err = tx.Exec(ctx, `
		UPDATE commerce.orders
		SET status = 'PAID', paid_at = NOW(), updated_at = NOW()
		WHERE id::text = $1
	`, id)
	if err != nil {
		return "", nil, internalErr("Failed to update payment", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT sr.id::text, sr.stock_balance_id::text, sr.quantity_reserved_base,
		       sb.product_id::text, sb.batch_id::text, sb.quantity_on_hand_base
		FROM inventory.stock_reservations sr
		JOIN inventory.stock_balances sb ON sb.id = sr.stock_balance_id
		WHERE sr.reference_id = $1 AND sr.status = 'ACTIVE'
	`, orderNum)

	if err == nil {
		type resItem struct {
			resID, sbID, prodID, batchID string
			qty, onHand                  float64
		}
		var resItems []resItem
		for rows.Next() {
			var it resItem
			if err := rows.Scan(&it.resID, &it.sbID, &it.qty, &it.prodID, &it.batchID, &it.onHand); err == nil {
				resItems = append(resItems, it)
			}
		}
		rows.Close()

		for _, it := range resItems {
			newOnHand := it.onHand - it.qty
			if newOnHand < 0 {
				newOnHand = 0
			}

			_, _ = tx.Exec(ctx, `
				UPDATE inventory.stock_balances
				SET quantity_on_hand_base = $1,
				    quantity_reserved_base = GREATEST(0, quantity_reserved_base - $2),
				    updated_at = NOW()
				WHERE id::text = $3
			`, newOnHand, it.qty, it.sbID)

			_, _ = tx.Exec(ctx, `
				UPDATE inventory.stock_reservations
				SET status = 'COMMITTED'
				WHERE id::text = $1
			`, it.resID)

			_, _ = tx.Exec(ctx, `
				UPDATE traceability.batches
				SET remaining_quantity_base = GREATEST(0, remaining_quantity_base - $1), updated_at = NOW()
				WHERE id::text = $2
			`, it.qty, it.batchID)

			_, _ = tx.Exec(ctx, `
				INSERT INTO inventory.stock_movements (
					movement_type, product_id, batch_id, quantity_change_base,
					running_balance_base, reference_type, reference_id, notes
				) VALUES ('ECOMMERCE_SALE', $1, $2, $3, $4, 'ecommerce_order', $5, 'Fulfilled via cold-chain express')
			`, it.prodID, it.batchID, -it.qty, newOnHand, orderNum)
		}
	}

	if err := r.recordEvent(ctx, tx, "payment.success", "order", orderNum, map[string]interface{}{
		"order_id":     id,
		"order_number": orderNum,
		"total_amount": totalAmount,
		"paid_at":      time.Now().Format(time.RFC3339),
		"status":       "PAID",
	}); err != nil {
		return "", nil, internalErr("Failed to record order event", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", nil, internalErr("Failed to commit payment confirmation", nil)
	}

	return "Payment confirmed! Order dispatched to Central Warehouse for cold-chain picking.", fiber.Map{
		"order_id":     id,
		"order_number": orderNum,
		"status":       "PAID",
	}, nil
}

func (r *Repository) GetOrderByNumber(ctx context.Context, orderNum string) (fiber.Map, error) {
	var id, status, customerName, customerPhone, customerEmail, paymentMethod, deliveryAddress string
	var subtotal, deliveryFee, total, refundAmount int64
	var refundReason string
	var createdAt, paidAt, refundedAt *string

	err := r.db.Pool.QueryRow(ctx, `
		SELECT o.id::text, o.order_number, o.status,
		       c.full_name, COALESCE(c.phone, ''), COALESCE(c.email, ''),
		       COALESCE(ca.street_address || ', ' || ca.city || ', ' || ca.province || ' ' || ca.postal_code, 'Alamat Default'),
		       o.payment_method, o.subtotal_cents, o.delivery_fee_cents, o.total_amount_cents,
		       COALESCE(o.refund_amount_cents, 0), COALESCE(o.refund_reason, ''),
		       o.created_at::text, o.paid_at::text, o.refunded_at::text
		FROM commerce.orders o
		JOIN commerce.customers c ON c.id = o.customer_id
		LEFT JOIN commerce.customer_addresses ca ON ca.id = o.delivery_address_id
		WHERE o.order_number = $1 OR o.id::text = $1
		LIMIT 1
	`, orderNum).Scan(
		&id, &orderNum, &status,
		&customerName, &customerPhone, &customerEmail,
		&deliveryAddress,
		&paymentMethod, &subtotal, &deliveryFee, &total,
		&refundAmount, &refundReason,
		&createdAt, &paidAt, &refundedAt,
	)
	if err != nil {
		return nil, notFound("Order not found")
	}

	var items []OrderItemDetail
	rows, itemErr := r.db.Pool.Query(ctx, `
		SELECT oi.product_id::text, p.name, COALESCE(b.batch_code, '-'),
		       oi.ordered_quantity, oi.unit_price_cents, oi.line_total_cents
		FROM commerce.order_items oi
		JOIN catalog.products p ON p.id = oi.product_id
		LEFT JOIN traceability.batches b ON b.id = oi.batch_id
		WHERE oi.order_id::text = $1
	`, id)
	if itemErr == nil {
		for rows.Next() {
			var item OrderItemDetail
			if err := rows.Scan(&item.ProductID, &item.ProductName, &item.BatchCode, &item.Quantity, &item.UnitPriceCents, &item.LineTotalCents); err == nil {
				items = append(items, item)
			}
		}
		rows.Close()
	}

	return fiber.Map{
		"order_id":            id,
		"order_number":        orderNum,
		"status":              status,
		"customer_name":       customerName,
		"customer_phone":      customerPhone,
		"customer_email":      customerEmail,
		"delivery_address":    deliveryAddress,
		"payment_method":      paymentMethod,
		"subtotal_cents":      subtotal,
		"delivery_fee_cents":  deliveryFee,
		"total_amount_cents":  total,
		"refund_amount_cents": refundAmount,
		"refund_reason":       refundReason,
		"created_at":          createdAt,
		"paid_at":             paidAt,
		"refunded_at":         refundedAt,
		"items":               items,
		"items_count":         len(items),
		"qr_code_url":         fmt.Sprintf("https://api.qrserver.com/v1/create-qr-code/?size=250x250&data=BF-PAY-%s", orderNum),
		"virtual_account":     fmt.Sprintf("88012%010d", time.Now().Unix()%1000000000),
		"bank_name":           "BCA Virtual Account",
	}, nil
}

func (r *Repository) ListOrders(ctx context.Context, status, search string, limit, offset int) ([]fiber.Map, int, error) {
	where := "WHERE 1=1"
	var args []interface{}
	argIdx := 1

	if status != "" && status != "ALL" {
		where += fmt.Sprintf(" AND o.status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}
	if search != "" {
		where += fmt.Sprintf(" AND (o.order_number ILIKE $%d OR c.full_name ILIKE $%d OR c.phone ILIKE $%d)", argIdx, argIdx, argIdx)
		args = append(args, "%"+search+"%")
		argIdx++
	}

	var totalCount int
	countQuery := `
		SELECT COUNT(*)
		FROM commerce.orders o
		JOIN commerce.customers c ON c.id = o.customer_id
	` + where
	_ = r.db.Pool.QueryRow(ctx, countQuery, args...).Scan(&totalCount)

	listQuery := fmt.Sprintf(`
		SELECT o.id::text, o.order_number, o.status, c.full_name, COALESCE(c.phone, ''),
		       COALESCE(ca.street_address, 'Alamat Default') AS address,
		       o.payment_method, o.subtotal_cents, o.delivery_fee_cents, o.total_amount_cents,
		       COALESCE(o.refund_amount_cents, 0), COALESCE(o.refund_reason, ''),
		       o.paid_at::text, o.refunded_at::text, o.created_at::text,
		       (SELECT COUNT(*) FROM commerce.order_items WHERE order_id = o.id) AS item_count
		FROM commerce.orders o
		JOIN commerce.customers c ON c.id = o.customer_id
		LEFT JOIN commerce.customer_addresses ca ON ca.id = o.delivery_address_id
		%s
		ORDER BY o.created_at DESC LIMIT $%d OFFSET $%d
	`, where, argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := r.db.Pool.Query(ctx, listQuery, args...)
	if err != nil {
		return []fiber.Map{}, 0, err
	}
	defer rows.Close()

	orders := make([]fiber.Map, 0)
	for rows.Next() {
		var id, orderNum, st, custName, phone, address, payMethod string
		var subtotal, deliveryFee, total, refundAmount int64
		var refundReason string
		var paidAt, refundedAt, createdAt *string
		var itemCount int

		if err := rows.Scan(
			&id, &orderNum, &st, &custName, &phone, &address,
			&payMethod, &subtotal, &deliveryFee, &total,
			&refundAmount, &refundReason,
			&paidAt, &refundedAt, &createdAt, &itemCount,
		); err == nil {
			orders = append(orders, fiber.Map{
				"id":                  id,
				"order_number":        orderNum,
				"status":              st,
				"customer_name":       custName,
				"customer_phone":      phone,
				"delivery_address":    address,
				"payment_method":      payMethod,
				"subtotal_cents":      subtotal,
				"delivery_fee_cents":  deliveryFee,
				"total_amount_cents":  total,
				"refund_amount_cents": refundAmount,
				"refund_reason":       refundReason,
				"paid_at":             paidAt,
				"refunded_at":         refundedAt,
				"created_at":          createdAt,
				"item_count":          itemCount,
			})
		}
	}

	if totalCount == 0 {
		totalCount = len(orders)
	}
	return orders, totalCount, nil
}

func (r *Repository) CancelOrder(ctx context.Context, orderID, reason string) (string, fiber.Map, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return "", nil, internalErr("Failed to start cancellation transaction", nil)
	}
	defer tx.Rollback(ctx)

	var id, orderNum, status string
	err = tx.QueryRow(ctx, `
		SELECT id::text, order_number, status
		FROM commerce.orders
		WHERE id::text = $1 OR order_number = $1
		FOR UPDATE
	`, orderID).Scan(&id, &orderNum, &status)
	if err != nil {
		return "", nil, notFound("Order not found")
	}

	if status == "CANCELLED" {
		return "Order is already cancelled", fiber.Map{
			"order_id":     id,
			"order_number": orderNum,
			"status":       "CANCELLED",
		}, nil
	}

	if status != "PENDING_PAYMENT" {
		return "", nil, badRequest(fmt.Sprintf("Pesanan dengan status '%s' tidak dapat dibatalkan langsung. Gunakan alur Refund untuk pesanan yang sudah dibayar.", status))
	}

	rows, err := tx.Query(ctx, `
		SELECT id::text, stock_balance_id::text, quantity_reserved_base
		FROM inventory.stock_reservations
		WHERE reference_id = $1 AND status = 'ACTIVE'
		FOR UPDATE
	`, orderNum)
	if err == nil {
		type resItem struct {
			id, balanceID string
			qty           float64
		}
		var resItems []resItem
		for rows.Next() {
			var it resItem
			if err := rows.Scan(&it.id, &it.balanceID, &it.qty); err == nil {
				resItems = append(resItems, it)
			}
		}
		rows.Close()

		for _, it := range resItems {
			_, _ = tx.Exec(ctx, `
				UPDATE inventory.stock_balances
				SET quantity_reserved_base = GREATEST(0, quantity_reserved_base - $1), updated_at = NOW()
				WHERE id::text = $2
			`, it.qty, it.balanceID)

			_, _ = tx.Exec(ctx, `
				UPDATE inventory.stock_reservations
				SET status = 'RELEASED'
				WHERE id::text = $1
			`, it.id)
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE commerce.orders
		SET status = 'CANCELLED', refund_reason = $1, updated_at = NOW()
		WHERE id::text = $2
	`, reason, id)
	if err != nil {
		return "", nil, internalErr("Failed to update order status", nil)
	}

	if err := r.recordEvent(ctx, tx, "order.cancelled", "order", orderNum, map[string]interface{}{
		"order_id":     id,
		"order_number": orderNum,
		"reason":       reason,
		"status":       "CANCELLED",
	}); err != nil {
		return "", nil, internalErr("Failed to record order event", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", nil, internalErr("Failed to commit order cancellation", nil)
	}

	return "Order berhasil dibatalkan dan alokasi reservasi stok telah dibebaskan.", fiber.Map{
		"order_id":     id,
		"order_number": orderNum,
		"status":       "CANCELLED",
	}, nil
}

func (r *Repository) RefundOrder(ctx context.Context, orderID, reason string, restock bool) (string, fiber.Map, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return "", nil, internalErr("Failed to start refund transaction", nil)
	}
	defer tx.Rollback(ctx)

	var id, orderNum, status string
	var totalAmount int64
	err = tx.QueryRow(ctx, `
		SELECT id::text, order_number, status, total_amount_cents
		FROM commerce.orders
		WHERE id::text = $1 OR order_number = $1
		FOR UPDATE
	`, orderID).Scan(&id, &orderNum, &status, &totalAmount)
	if err != nil {
		return "", nil, notFound("Order not found")
	}

	if status == "REFUNDED" {
		return "Order is already refunded", fiber.Map{
			"order_id":     id,
			"order_number": orderNum,
			"status":       "REFUNDED",
		}, nil
	}
	if status == "PENDING_PAYMENT" {
		return "", nil, badRequest("Pesanan belum dibayar. Gunakan /cancel untuk membatalkan pesanan yang belum dibayar.")
	}
	if status == "CANCELLED" {
		return "", nil, badRequest("Pesanan sudah dibatalkan sebelumnya sebelum pembayaran.")
	}

	var centralWarehouseID string
	_ = tx.QueryRow(ctx, `SELECT id::text FROM governance.facilities WHERE code = 'WH-JKT-MAIN' LIMIT 1`).Scan(&centralWarehouseID)
	if centralWarehouseID == "" {
		centralWarehouseID = fallbackWarehouseID
	}

	rows, err := tx.Query(ctx, `
		SELECT product_id::text, COALESCE(batch_id::text, ''), ordered_quantity
		FROM commerce.order_items
		WHERE order_id::text = $1
	`, id)
	if err == nil {
		type orderItem struct {
			productID, batchID string
			qty                float64
		}
		var items []orderItem
		for rows.Next() {
			var it orderItem
			if err := rows.Scan(&it.productID, &it.batchID, &it.qty); err == nil {
				items = append(items, it)
			}
		}
		rows.Close()

		for _, it := range items {
			if it.batchID == "" {
				_ = tx.QueryRow(ctx, `
					SELECT id::text FROM traceability.batches
					WHERE product_id::text = $1 AND status = 'ACTIVE'
					ORDER BY best_before_date ASC LIMIT 1
				`, it.productID).Scan(&it.batchID)
			}
			if it.batchID == "" {
				_ = tx.QueryRow(ctx, `SELECT id::text FROM traceability.batches LIMIT 1`).Scan(&it.batchID)
			}

			if restock {
				var newOnHand float64
				err = tx.QueryRow(ctx, `
					UPDATE inventory.stock_balances
					SET quantity_on_hand_base = quantity_on_hand_base + $1, updated_at = NOW()
					WHERE product_id::text = $2 AND facility_id::text = $3
					RETURNING quantity_on_hand_base
				`, it.qty, it.productID, centralWarehouseID).Scan(&newOnHand)
				if err != nil {
					_ = tx.QueryRow(ctx, `
						UPDATE inventory.stock_balances
						SET quantity_on_hand_base = quantity_on_hand_base + $1, updated_at = NOW()
						WHERE product_id::text = $2
						RETURNING quantity_on_hand_base
					`, it.qty, it.productID).Scan(&newOnHand)
				}

				if it.batchID != "" {
					_, _ = tx.Exec(ctx, `
						UPDATE traceability.batches
						SET remaining_quantity_base = remaining_quantity_base + $1, updated_at = NOW()
						WHERE id::text = $2
					`, it.qty, it.batchID)
				}

				_, err = tx.Exec(ctx, `
					INSERT INTO inventory.stock_movements (
						movement_type, facility_id, product_id, batch_id,
						quantity_change_base, running_balance_base, reference_type, reference_id, notes
					) VALUES ('RETURN', $1, $2, $3, $4, $5, 'order_refund', $6, $7)
				`, centralWarehouseID, it.productID, it.batchID, it.qty, newOnHand, orderNum, reason)
				if err != nil {
					log.Printf("[RefundOrder] Return movement error: %v", err)
				}
			} else {
				var currentOnHand float64
				_ = tx.QueryRow(ctx, `
					SELECT quantity_on_hand_base FROM inventory.stock_balances
					WHERE product_id::text = $1 AND facility_id::text = $2 LIMIT 1
				`, it.productID, centralWarehouseID).Scan(&currentOnHand)

				_, err = tx.Exec(ctx, `
					INSERT INTO inventory.stock_movements (
						movement_type, facility_id, product_id, batch_id,
						quantity_change_base, running_balance_base, reference_type, reference_id, notes
					) VALUES ('SPOILAGE', $1, $2, $3, $4, $5, 'order_spoilage_writeoff', $6, $7)
				`, centralWarehouseID, it.productID, it.batchID, -it.qty, currentOnHand, orderNum, fmt.Sprintf("[Spoilage Write-Off] %s", reason))
				if err != nil {
					log.Printf("[RefundOrder] Spoilage movement error: %v", err)
				}
			}
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE commerce.orders
		SET status = 'REFUNDED', refund_amount_cents = total_amount_cents,
		    refund_reason = $1, refunded_at = NOW(), updated_at = NOW()
		WHERE id::text = $2
	`, reason, id)
	if err != nil {
		log.Printf("[RefundOrder] Error updating order status: %v", err)
		return "", nil, internalErr("Failed to update order to refunded", err)
	}

	if err := r.recordEvent(ctx, tx, "order.refunded", "order", orderNum, map[string]interface{}{
		"order_id":      id,
		"order_number":  orderNum,
		"refund_amount": totalAmount,
		"restocked":     restock,
		"reason":        reason,
		"status":        "REFUNDED",
	}); err != nil {
		return "", nil, internalErr("Failed to record order event", err)
	}

	if err := tx.Commit(ctx); err != nil {
		log.Printf("[RefundOrder] Error committing tx: %v", err)
		return "", nil, internalErr("Failed to commit refund transaction", err)
	}

	return "Pesanan berhasil di-refund. Dana dikembalikan dan audit stok telah dicatat.", fiber.Map{
		"order_id":            id,
		"order_number":        orderNum,
		"status":              "REFUNDED",
		"refund_amount_cents": totalAmount,
		"restocked":           restock,
	}, nil
}

func (r *Repository) UpdateFulfillment(ctx context.Context, orderID, nextStatus, notes string) (string, fiber.Map, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return "", nil, internalErr("Failed to begin fulfillment update", nil)
	}
	defer tx.Rollback(ctx)

	var id, orderNum, currentStatus string
	err = tx.QueryRow(ctx, `
		SELECT id::text, order_number, status
		FROM commerce.orders
		WHERE id::text = $1 OR order_number = $1
		FOR UPDATE
	`, orderID).Scan(&id, &orderNum, &currentStatus)
	if err != nil {
		return "", nil, notFound("Order not found")
	}

	if currentStatus == "CANCELLED" || currentStatus == "REFUNDED" || currentStatus == "PENDING_PAYMENT" {
		return "", nil, badRequest(fmt.Sprintf("Pesanan dengan status '%s' tidak dapat diproses ke tahap pengiriman.", currentStatus))
	}

	_, err = tx.Exec(ctx, `
		UPDATE commerce.orders
		SET status = $1, updated_at = NOW()
		WHERE id::text = $2
	`, nextStatus, id)
	if err != nil {
		return "", nil, internalErr("Failed to update fulfillment status", nil)
	}

	if err := r.recordEvent(ctx, tx, "order.fulfillment_updated", "order", orderNum, map[string]interface{}{
		"order_id":     id,
		"order_number": orderNum,
		"from_status":  currentStatus,
		"to_status":    nextStatus,
		"notes":        notes,
	}); err != nil {
		return "", nil, internalErr("Failed to record order event", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", nil, internalErr("Failed to commit fulfillment status", nil)
	}

	return fmt.Sprintf("Status pesanan berhasil diperbarui menjadi '%s'.", nextStatus), fiber.Map{
		"order_id":     id,
		"order_number": orderNum,
		"status":       nextStatus,
	}, nil
}
