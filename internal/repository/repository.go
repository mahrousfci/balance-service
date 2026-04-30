package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/balance-service/internal/model"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrDuplicateTransaction = errors.New("transaction already processed")
	ErrInsufficientBalance  = errors.New("insufficient balance")
)

// Repository handles all data access.
type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// GetBalance returns the current balance string for a user.
func (r *Repository) GetBalance(ctx context.Context, userID uint64) (string, error) {
	var balance decimal.Decimal
	err := r.pool.QueryRow(ctx,
		`SELECT balance FROM users WHERE id = $1`, userID,
	).Scan(&balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrUserNotFound
	}
	if err != nil {
		return "", fmt.Errorf("query balance: %w", err)
	}
	return balance.StringFixed(2), nil
}

// ApplyTransaction applies a win/lose transaction atomically.
// Returns the new balance string on success.
func (r *Repository) ApplyTransaction(
	ctx context.Context,
	userID uint64,
	req *model.TransactionRequest,
	sourceType model.SourceType,
) (string, error) {
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil || amount.IsNegative() || amount.IsZero() {
		return "", fmt.Errorf("invalid amount: %s", req.Amount)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Lock the user row and read balance.
	var balance decimal.Decimal
	err = tx.QueryRow(ctx,
		`SELECT balance FROM users WHERE id = $1 FOR UPDATE`, userID,
	).Scan(&balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrUserNotFound
	}
	if err != nil {
		return "", fmt.Errorf("lock user: %w", err)
	}

	// Idempotency check — insert transaction row first using UNIQUE constraint.
	_, err = tx.Exec(ctx,
		`INSERT INTO transactions (transaction_id, user_id, state, amount, source_type)
		 VALUES ($1, $2, $3, $4, $5)`,
		req.TransactionID, userID, string(req.State), amount, string(sourceType),
	)
	if err != nil {
		// Duplicate transactionId (unique violation code 23505)
		if isDuplicateError(err) {
			return "", ErrDuplicateTransaction
		}
		return "", fmt.Errorf("insert transaction: %w", err)
	}

	// Compute new balance.
	var newBalance decimal.Decimal
	switch req.State {
	case model.StateWin:
		newBalance = balance.Add(amount)
	case model.StateLose:
		newBalance = balance.Sub(amount)
		if newBalance.IsNegative() {
			return "", ErrInsufficientBalance
		}
	default:
		return "", fmt.Errorf("unknown state: %s", req.State)
	}

	// Update balance.
	_, err = tx.Exec(ctx,
		`UPDATE users SET balance = $1, updated_at = NOW() WHERE id = $2`,
		newBalance, userID,
	)
	if err != nil {
		return "", fmt.Errorf("update balance: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("commit: %w", err)
	}

	return newBalance.StringFixed(2), nil
}

// isDuplicateError checks for Postgres unique violation.
func isDuplicateError(err error) bool {
	return err != nil && (contains(err.Error(), "23505") || contains(err.Error(), "duplicate key"))
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
