package repository

import (
	"Portofolio/payment-service/model"
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/lib/pq"
)

type EWalletSystem struct {
	db *sql.DB
}

// NewEWalletSystem used to connect with database
func NewEWalletSystem(db *sql.DB) *EWalletSystem {
	return &EWalletSystem{db: db}
}

func (e *EWalletSystem) Credit(ctx context.Context, userID int, amount float64) (int64, float64, error) {
	requestID := ctx.Value(model.KeyrequestIDForContext)

	// start trabsaction
	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("[RequestID: %s] Error starting transaction: %v", requestID, err)
		return 0, 0, fmt.Errorf("could not start transaction")
	}
	defer tx.Rollback()

	// use select for update to lock row
	var currentBalance float64
	err = tx.QueryRowContext(ctx, "SELECT balance FROM users WHERE id = $1 FOR UPDATE", userID).Scan(&currentBalance)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, 0, fmt.Errorf("user with id %d not found", userID)
		}
		log.Printf("[RequestID: %s] Error getting user balance for update: %v", requestID, err)
		return 0, 0, fmt.Errorf("database error")
	}
	_, err = tx.ExecContext(ctx, "UPDATE users SET balance = balance + $1 WHERE id = $2 RETURNING balance;", amount, userID)
	if err != nil {
		log.Printf("[RequestID: %s] Error updating user balance: %v", requestID, err)
		return 0, 0, fmt.Errorf("could not update balance")
	}

	var transactionID int64
	err = tx.QueryRowContext(ctx, "INSERT INTO transactions (user_id, amount, transaction_type) VALUES ($1, $2, 'credit') RETURNING id", userID, amount).Scan(&transactionID)
	if err != nil {
		log.Printf("[RequestID: %s] Error inserting transaction record: %v", requestID, err)
		return 0, 0, fmt.Errorf("could not record transaction")
	}

	// commit transaction
	if err := tx.Commit(); err != nil {
		log.Printf("[RequestID: %s] Error committing transaction: %v", requestID, err)
		return 0, 0, fmt.Errorf("could not commit transaction")
	}
	newBalance := currentBalance + amount
	log.Printf("[RequestID: %s] Credit successful for user %d. Amount: %.2f. New Balance: %.2f", requestID, userID, amount, newBalance)
	return transactionID, newBalance, nil
}

func (e *EWalletSystem) Debit(ctx context.Context, userID int, amount float64) (int64, float64, error) {
	requestID := ctx.Value(model.KeyrequestIDForContext)

	// start transaction
	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("[RequestID: %s] Error starting transaction: %v", requestID, err)
		return 0, 0, fmt.Errorf("could not start transaction")
	}
	defer tx.Rollback()

	// select for update (lock user row)
	var currentBalance float64
	err = tx.QueryRowContext(ctx, "SELECT balance FROM users WHERE id = $1 FOR UPDATE", userID).Scan(&currentBalance)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, 0, fmt.Errorf("user with id %d not found", userID)
		}
		log.Printf("[RequestID: %s] Error getting user balance for update: %v", requestID, err)
		return 0, 0, fmt.Errorf("database error")
	}

	if currentBalance < amount {
		err = fmt.Errorf("insufficient funds")
		log.Printf("[RequestID: %s] Error debit request, available balance %v trying debit %v: %v", requestID, currentBalance, amount, err)
		return 0, 0, err
	}

	newBalance := currentBalance - amount

	_, err = tx.ExecContext(ctx, "UPDATE users SET balance = $1 WHERE id = $2", newBalance, userID)
	if err != nil {
		log.Printf("[RequestID: %s] Error updating user balance: %v", requestID, err)
		return 0, 0, fmt.Errorf("could not update balance")
	}

	var transactionID int64
	err = tx.QueryRowContext(ctx, "INSERT INTO transactions (user_id, amount, transaction_type) VALUES ($1, $2, 'debit') RETURNING id", userID, amount).Scan(&transactionID)
	if err != nil {
		log.Printf("[RequestID: %s] Error inserting transaction record: %v", requestID, err)
		return 0, 0, fmt.Errorf("could not record transaction")
	}

	// commit trasaction
	if err := tx.Commit(); err != nil {
		log.Printf("[RequestID: %s] Error committing transaction: %v", requestID, err)
		return 0, 0, fmt.Errorf("could not commit transaction")
	}

	log.Printf("[RequestID: %s] Debit successful for user %d. Amount: %.2f. New Balance: %.2f", requestID, userID, amount, newBalance)
	return transactionID, newBalance, nil
}

func (e *EWalletSystem) CreateUser(ctx context.Context, username string) (model.User, error) {
	requestID := ctx.Value(model.KeyrequestIDForContext)

	query := `INSERT INTO users (username) VALUES ($1) RETURNING id, username, balance, created_at;`

	var newUser model.User

	err := e.db.QueryRowContext(ctx, query, username).Scan(
		&newUser.ID,
		&newUser.Username,
		&newUser.Balance,
		&newUser.CreatedAt,
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code.Name() == "unique_violation" {
			err := fmt.Errorf("user already exists")
			log.Printf("[RequestID: %s] Error duplicate user: %v", requestID, err)
			return newUser, err
		}
		log.Printf("[RequestID: %s] Error add new user: %v", requestID, err)
		return newUser, err
	}

	log.Printf("[RequestID: %s] User %s successful Added", requestID, username)
	return newUser, nil
}
