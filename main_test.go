package main

import (
	"Portofolio/payment-service/model"
	"Portofolio/payment-service/repository"
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"testing"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
)

var testEWalletSystem *repository.EWalletSystem
var testDB *sql.DB

func setupTestDB(t *testing.T) (int, func()) {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Could not find .env file, using environment variables from OS")
	}

	cfg, err := NewConfig()
	if err != nil {
		log.Fatalf("Failed Load COnfig: %v", err)
	}

	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSSLMode)

	testDB, err = sql.Open("postgres", connStr)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	if err := testDB.Ping(); err != nil {
		t.Fatalf("Failed to ping test database: %v", err)
	}

	testDB.SetMaxOpenConns(100)
	testDB.SetMaxIdleConns(100)

	testEWalletSystem = repository.NewEWalletSystem(testDB)

	// clean data
	_, err = testDB.Exec("TRUNCATE users, transactions RESTART IDENTITY")
	if err != nil {
		t.Fatalf("Failed to truncate tables: %v", err)
	}

	// Create a test user with 0 balance.
	var userID int
	err = testDB.QueryRow("INSERT INTO users (username, balance) VALUES ($1, $2) RETURNING id", "testuser_concurrent", 0).Scan(&userID)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	cleanup := func() {
		testDB.Close()
		log.Println("Test database connection closed.")
	}

	return userID, cleanup
}

func TestConcurrentCreditTransactions(t *testing.T) {
	// create user
	userID, cleanup := setupTestDB(t)
	defer cleanup()

	log.Printf("Starting concurrent credit test for user ID: %d", userID)

	// define param
	numThreads := 100
	numTransactionsPerThread := 100
	amountPerTransaction := 1000.0
	expectedBalance := float64(numThreads*numTransactionsPerThread) * amountPerTransaction
	expectedTransactionCount := numThreads * numTransactionsPerThread

	var wg sync.WaitGroup
	wg.Add(numThreads)

	// execute 100 thread
	for i := 0; i < numThreads; i++ {
		go func(threadNum int) {
			defer wg.Done()
			for j := 0; j < numTransactionsPerThread; j++ {
				requestID := fmt.Sprintf("test-thread-%d-tx-%d", threadNum, j)
				parentCtx := context.TODO()
				ctx := context.WithValue(parentCtx, model.KeyrequestIDForContext, requestID)
				_, _, err := testEWalletSystem.Credit(ctx, userID, amountPerTransaction)
				if err != nil {
					t.Errorf("Thread %d, Tx %d: credit failed: %v", threadNum, j, err)
				}
			}
		}(i)
	}

	wg.Wait()
	log.Println("All threads have completed transactions.")

	var finalBalance float64
	err := testDB.QueryRow("SELECT balance FROM users WHERE id = $1", userID).Scan(&finalBalance)
	assert.NoError(t, err, "Should not fail when querying final balance")
	assert.Equal(t, expectedBalance, finalBalance, fmt.Sprintf("Final balance should be %.2f", expectedBalance))

	log.Printf("Final balance verified. Expected: %.2f, Got: %.2f", expectedBalance, finalBalance)

	var transactionCount int
	err = testDB.QueryRow("SELECT COUNT(*) FROM transactions WHERE user_id = $1", userID).Scan(&transactionCount)
	assert.NoError(t, err, "Should not fail when counting transactions")
	assert.Equal(t, expectedTransactionCount, transactionCount, fmt.Sprintf("Total transaction count should be %d", expectedTransactionCount))

	log.Printf("Transaction count verified. Expected: %d, Got: %d", expectedTransactionCount, transactionCount)
}
