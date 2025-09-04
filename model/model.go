package model

import "time"

const (
	KeyrequestIDForContext = "requestID"
)

type TransactionRequest struct {
	UserID int     `json:"user_id" binding:"required"`
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
}

type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Balance   string    `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
}
