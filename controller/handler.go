package controller

import (
	"Portofolio/payment-service/model"
	"Portofolio/payment-service/repository"
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RequestIDMiddleware generate request id automaticaly when request comming and save into context
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := uuid.New().String()
		ctx := context.WithValue(c.Request.Context(), model.KeyrequestIDForContext, requestID)
		c.Request = c.Request.WithContext(ctx)
		c.Set("requestID", requestID)
		c.Next()
	}
}

func SetupRouter(ewallet *repository.EWalletSystem) *gin.Engine {
	r := gin.New()

	// implement request id middlearwa
	r.Use(RequestIDMiddleware())

	// costum log
	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		requestID, _ := param.Keys["requestID"].(string)
		return fmt.Sprintf("%s | %s | %d | %s | %s | %s\n",
			param.TimeStamp.Format("2006/01/02 - 15:04:05"),
			requestID,
			param.StatusCode,
			param.Method,
			param.Path,
			param.Latency,
		)
	}))

	r.Use(gin.Recovery())

	r.POST("/api/transactions/credit", func(c *gin.Context) {
		var req model.TransactionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
			return
		}

		txID, newBalance, err := ewallet.Credit(c.Request.Context(), req.UserID, req.Amount)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":         "success",
			"transaction_id": txID,
			"new_balance":    newBalance,
		})
	})

	r.POST("/api/transactions/debit", func(c *gin.Context) {
		var req model.TransactionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
			return
		}
		txID, newBalance, err := ewallet.Debit(c.Request.Context(), req.UserID, req.Amount)
		if err != nil {
			if err.Error() == "insufficient funds" {
				c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":         "success",
			"transaction_id": txID,
			"new_balance":    newBalance,
		})
	})

	r.POST("/api/users", func(c *gin.Context) {
		var req model.CreateUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
			return
		}
		user, err := ewallet.CreateUser(c.Request.Context(), req.Username)
		if err != nil {
			if err.Error() == "user already exists" {
				c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"user":   user,
		})
	})

	return r
}
