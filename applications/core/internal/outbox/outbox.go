package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"log"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Event struct {
	ID            string          `json:"id"`
	EventType     string          `json:"event_type"`
	AggregateType string          `json:"aggregate_type"`
	AggregateID   string          `json:"aggregate_id"`
	Payload       json.RawMessage `json:"payload"`
}

type OutboxService struct {
	pool        *pgxpool.Pool
	rabbitmqURL string
	exchange    string
	amqpConn    *amqp.Connection
	amqpChan    *amqp.Channel
	mu          sync.Mutex
}

func NewOutboxService(pool *pgxpool.Pool, rabbitmqURL, exchange string) *OutboxService {
	svc := &OutboxService{
		pool:        pool,
		rabbitmqURL: rabbitmqURL,
		exchange:    exchange,
	}
	svc.tryConnectRabbitMQ()
	return svc
}

func (s *OutboxService) tryConnectRabbitMQ() {
	if s.rabbitmqURL == "" {
		return
	}

	conn, err := amqp.Dial(s.rabbitmqURL)
	if err != nil {
		log.Printf("[Outbox] RabbitMQ connection notice (%v). Events will be queued in PostgreSQL outbox.", err)
		return
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		log.Printf("[Outbox] RabbitMQ channel error: %v", err)
		return
	}

	// Declare durable topic exchange
	err = ch.ExchangeDeclare(
		s.exchange,
		"topic",
		true,  // durable
		false, // auto-deleted
		false, // internal
		false, // no-wait
		nil,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		log.Printf("[Outbox] ExchangeDeclare error: %v", err)
		return
	}

	if err = ch.Confirm(false); err != nil {
		_ = conn.Close()
		log.Printf("[Outbox] Cannot enable publisher confirms: %v", err)
		return
	}
	queue, err := ch.QueueDeclare(s.exchange+".orders", true, false, false, false, nil)
	if err == nil {
		for _, key := range []string{"order.#", "payment.#"} {
			if err = ch.QueueBind(queue.Name, key, s.exchange, false, nil); err != nil {
				break
			}
		}
	}
	if err != nil {
		_ = conn.Close()
		log.Printf("[Outbox] Cannot prepare order queue: %v", err)
		return
	}
	s.amqpConn = conn
	s.amqpChan = ch
	log.Printf("[Outbox] Successfully connected to RabbitMQ Exchange '%s'", s.exchange)
}

type eventWriter interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func (s *OutboxService) RecordEvent(ctx context.Context, eventType, aggregateType, aggregateID string, payload interface{}) error {
	return s.RecordEventIn(ctx, s.pool, eventType, aggregateType, aggregateID, payload)
}

// RecordEventIn uses the caller's transaction so rolled-back orders never emit events.
func (s *OutboxService) RecordEventIn(ctx context.Context, writer eventWriter, eventType, aggregateType, aggregateID string, payload interface{}) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	if s.pool == nil {
		log.Printf("[Outbox-Mock] Recorded event '%s' for aggregate '%s/%s'", eventType, aggregateType, aggregateID)
		return nil
	}

	query := `
		INSERT INTO audit.outbox_events (event_type, aggregate_type, aggregate_id, payload, status)
		VALUES ($1, $2, $3, $4, 'PENDING')
	`
	_, err = writer.Exec(ctx, query, eventType, aggregateType, aggregateID, payloadBytes)
	return err
}

// StartWorker polls pending outbox events and dispatches to RabbitMQ / consumers
func (s *OutboxService) StartWorker(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				log.Println("[Outbox] Worker stopping...")
				s.Close()
				return
			case <-ticker.C:
				s.dispatchPendingEvents(ctx)
			}
		}
	}()
	log.Printf("[Outbox] Worker started with poll interval %v", interval)
}

func (s *OutboxService) dispatchPendingEvents(ctx context.Context) {
	if s.pool == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.amqpChan == nil || s.amqpChan.IsClosed() || s.amqpConn.IsClosed() {
		s.closeLocked()
		s.tryConnectRabbitMQ()
		if s.amqpChan == nil {
			return
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `
		SELECT id, event_type, payload, retry_count, max_retries
		FROM audit.outbox_events
		WHERE status = 'PENDING'
		ORDER BY created_at, id
		LIMIT 20 FOR UPDATE SKIP LOCKED
	`)
	if err != nil {
		return
	}
	type pending struct {
		id, eventType          string
		payload                json.RawMessage
		retryCount, maxRetries int
	}
	var items []pending
	for rows.Next() {
		var it pending
		if err := rows.Scan(&it.id, &it.eventType, &it.payload, &it.retryCount, &it.maxRetries); err != nil {
			rows.Close()
			return
		}
		items = append(items, it)
	}
	rows.Close()
	if rows.Err() != nil {
		return
	}

	for _, item := range items {
		err := s.publish(ctx, item.id, item.eventType, item.payload)
		if err == nil {
			_, err = tx.Exec(ctx, `
				UPDATE audit.outbox_events SET status = 'PUBLISHED', published_at = NOW(), error_message = NULL
				WHERE id = $1`, item.id)
			if err != nil {
				return
			}
			continue
		}
		log.Printf("[Outbox] Publish failed for %s: %v", item.id, err)
		s.closeLocked()
		status := "PENDING"
		if item.retryCount+1 >= item.maxRetries {
			status = "DEAD_LETTER"
		}
		if _, err = tx.Exec(ctx, `
			UPDATE audit.outbox_events SET status = $2, retry_count = retry_count + 1, error_message = $3
			WHERE id = $1`, item.id, status, err.Error()); err != nil {
			return
		}
		break
	}
	if err := tx.Commit(ctx); err != nil {
		log.Printf("[Outbox] Failed to commit dispatch status: %v", err)
	}
}

func (s *OutboxService) publish(ctx context.Context, id, eventType string, payload json.RawMessage) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	confirmation, err := s.amqpChan.PublishWithDeferredConfirmWithContext(ctx, s.exchange, eventType, false, false, amqp.Publishing{
		ContentType: "application/json", DeliveryMode: amqp.Persistent, MessageId: id,
		Timestamp: time.Now(), Type: eventType, Body: payload,
	})
	if err != nil {
		return err
	}
	if confirmation == nil {
		return errors.New("broker confirmation unavailable")
	}
	ack, err := confirmation.WaitContext(ctx)
	if err != nil {
		return err
	}
	if !ack {
		return fmt.Errorf("broker rejected event %s", id)
	}
	return nil
}

// RecordInboxProcess records message in audit.inbox_events for deduplication
func (s *OutboxService) RecordInboxProcess(ctx context.Context, messageID, eventType, consumerName string) (bool, error) {
	if s.pool == nil {
		return true, nil
	}

	var alreadyProcessed bool
	err := s.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM audit.inbox_events WHERE message_id = $1)", messageID).Scan(&alreadyProcessed)
	if err != nil {
		return false, err
	}
	if alreadyProcessed {
		return false, nil // duplicate ignored
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO audit.inbox_events (message_id, event_type, consumer_name, processed_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (message_id) DO NOTHING
	`, messageID, eventType, consumerName)

	return true, err
}

func (s *OutboxService) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closeLocked()
}

func (s *OutboxService) closeLocked() {
	if s.amqpChan != nil {
		_ = s.amqpChan.Close()
		s.amqpChan = nil
	}
	if s.amqpConn != nil {
		_ = s.amqpConn.Close()
		s.amqpConn = nil
	}
}
