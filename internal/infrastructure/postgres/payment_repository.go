package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"

	applicationpayment "payment-processing-platform/internal/application/payment"
	domainpayment "payment-processing-platform/internal/domain/payment"
)

type PaymentRepository struct {
	pool *pgxpool.Pool
}

type PayloadData struct {
	PaymentID string `json:"payment_id"`
	UserID    string `json:"user_id"`
	Status    string `json:"status"`
}

var _ applicationpayment.PaymentRepository = (*PaymentRepository)(nil)
var _ applicationpayment.OutboxRepository = (*PaymentRepository)(nil)

func NewPaymentRepository(pool *pgxpool.Pool) *PaymentRepository {
	return &PaymentRepository{
		pool: pool,
	}
}

func (p *PaymentRepository) Get(ctx context.Context, id string) (*domainpayment.Payment, error) {
	tracer := otel.Tracer("postgres")
	ctx, span := tracer.Start(ctx, "PostgreSQL.Get")
	defer span.End()

	row := p.pool.QueryRow(ctx, `
		SELECT id, user_id, amount, currency, status
		FROM payments
		WHERE id = $1
	`, id)

	var paymentID string
	var userID string
	var amount int64
	var currencyCode string
	var status string

	err := row.Scan(
		&paymentID,
		&userID,
		&amount,
		&currencyCode,
		&status,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, applicationpayment.ErrPaymentNotFound
		}

		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())

		return nil, err
	}

	currency, err := domainpayment.NewCurrency(currencyCode)
	if err != nil {
		return nil, err
	}

	money, err := domainpayment.NewMoney(amount, *currency)
	if err != nil {
		return nil, err
	}

	payment, err := domainpayment.ReconstitutePayment(
		paymentID,
		userID,
		*money,
		domainpayment.PaymentStatus(status),
	)
	if err != nil {
		return nil, err
	}

	return payment, nil
}

func (p *PaymentRepository) UpdateWithOutbox(
	ctx context.Context,
	payment *domainpayment.Payment,
) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE payments
		SET user_id = $1,
		    amount = $2,
		    currency = $3,
		    status = $4,
		    updated_at = NOW()
		WHERE id = $5
	`,
		payment.UserID(),
		payment.Amount(),
		payment.Currency().Code(),
		payment.Status(),
		payment.ID(),
	)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return applicationpayment.ErrPaymentNotFound
	}

	payloadData := PayloadData{
		PaymentID: payment.ID(),
		UserID:    payment.UserID(),
		Status:    string(payment.Status()),
	}

	jsonData, err := json.Marshal(payloadData)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO outbox_events (
			id,
			payment_id,
			event_type,
			payload
		)
		VALUES ($1, $2, $3, $4)
	`,
		uuid.NewString(),
		payment.ID(),
		applicationpayment.EventTypePaymentStatusChanged,
		jsonData,
	)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func (p *PaymentRepository) CreateIdempotent(
	ctx context.Context,
	key string,
	payment *domainpayment.Payment,
	payloadHash string,
) (*domainpayment.Payment, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		key,
	)
	if err != nil {
		return nil, err
	}

	var existingPaymentID string
	var existingPayloadHash string

	err = tx.QueryRow(ctx, `
		SELECT payment_id, payload_hash
		FROM idempotency_keys
		WHERE key = $1
	`, key).Scan(&existingPaymentID, &existingPayloadHash)

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	if err == nil {
		if existingPayloadHash != payloadHash {
			return nil, applicationpayment.ErrIdempotencyKeyReuse
		}

		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}

		return p.Get(ctx, existingPaymentID)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO payments(id, user_id, amount, currency, status)
		VALUES($1, $2, $3, $4, $5)
	`,
		payment.ID(),
		payment.UserID(),
		payment.Amount(),
		payment.Currency().Code(),
		payment.Status(),
	)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO idempotency_keys(key, payment_id, payload_hash)
		VALUES($1, $2, $3)
	`,
		key,
		payment.ID(),
		payloadHash,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return payment, nil
}

func (p *PaymentRepository) GetPendingEvents(ctx context.Context, limit int) ([]applicationpayment.OutboxEvent, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, payment_id, event_type, payload
		FROM outbox_events
		WHERE processed_at IS NULL
		ORDER BY created_at ASC
		LIMIT $1
	`, limit)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	events := []applicationpayment.OutboxEvent{}

	for rows.Next() {
		var event applicationpayment.OutboxEvent

		err := rows.Scan(&event.ID, &event.PaymentID, &event.EventType, &event.Payload)

		if err != nil {
			return nil, err
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func (p *PaymentRepository) MarkEventProcessed(ctx context.Context, eventID string) error {
	tag, err := p.pool.Exec(ctx, `
		UPDATE outbox_events
		SET processed_at = NOW()
		WHERE id = $1
	`, eventID)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return applicationpayment.ErrEventNotFound
	}

	return nil
}
