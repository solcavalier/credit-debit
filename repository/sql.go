package repository

import (
	"database/sql"
	"log"
	"net/url"
	"strings"
)

type Migration struct {
	Version uint
	Query   string
}

// define sql schema
var migrations = []Migration{
	{
		Version: 1,
		Query: `CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			username VARCHAR(50) UNIQUE NOT NULL,
			balance DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);`,
	},
	{
		Version: 2,
		Query: `DO $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'transaction_type') THEN
				CREATE TYPE transaction_type AS ENUM ('credit', 'debit');
			END IF;
		END $$;`,
	},
	{
		Version: 3,
		Query: `CREATE TABLE IF NOT EXISTS transactions (
            id SERIAL PRIMARY KEY,
            user_id INT NOT NULL,
            amount BIGINT NOT NULL,
            transaction_type transaction_type NOT NULL,
            created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
            CONSTRAINT fk_user_transactions
                FOREIGN KEY(user_id) 
                REFERENCES users(id)
        );`,
	},
	{
		Version: 4,
		Query:   `CREATE INDEX IF NOT EXISTS idx_transactions_user_id ON transactions(user_id);`,
	},
}

func RunMigrationsByQuery(connStr string) {
	parsedURL, err := url.Parse(connStr)
	if err != nil {
		log.Fatalf("Failed to parse database URL: %v", err)
	}
	dbName := strings.TrimPrefix(parsedURL.Path, "/")
	if dbName == "" {
		log.Println("Database name is empty. Skipping migration check.")
		return
	}

	parsedURL.Path = "postgres"
	checkConnStr := parsedURL.String()
	dbCheck, err := sql.Open("postgres", checkConnStr)
	if err != nil {
		log.Fatalf("Failed to connect to 'postgres' db for check: %v", err)
	}
	defer dbCheck.Close()

	// validate if database is exists
	var exists bool
	err = dbCheck.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)", dbName).Scan(&exists)
	if err != nil {
		log.Fatalf("Failed to check if database exists: %v", err)
	}

	if !exists {
		log.Printf("Database '%s' does not exist. Skipping migrations.", dbName)
		return
	}

	log.Printf("Database '%s' exists. Checking for new migrations to run...", dbName)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Could not connect to target database for migration: %v", err)
	}
	defer db.Close()

	// run query
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (version INT NOT NULL PRIMARY KEY);`)
	if err != nil {
		log.Fatalf("Failed to create schema_migrations table: %v", err)
	}

	var currentVersion uint
	err = db.QueryRow("SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1").Scan(&currentVersion)
	if err != nil {
		if err == sql.ErrNoRows {
			currentVersion = 0
		} else {
			log.Fatalf("Failed to get current migration version: %v", err)
		}
	}

	log.Printf("Current database version: %d", currentVersion)

	// run schema using transaction
	for _, m := range migrations {
		if m.Version > currentVersion {
			log.Printf("Applying migration version %d: %s...", m.Version, strings.Join(strings.Fields(m.Query), " ")[0:30])

			tx, err := db.Begin()
			if err != nil {
				log.Fatalf("Failed to begin transaction: %v", err)
			}

			if _, err := tx.Exec(m.Query); err != nil {
				tx.Rollback()
				log.Fatalf("Migration version %d failed: %v", m.Version, err)
			}

			if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", m.Version); err != nil {
				tx.Rollback()
				log.Fatalf("Failed to record migration version %d: %v", m.Version, err)
			}

			if err := tx.Commit(); err != nil {
				log.Fatalf("Failed to commit transaction for version %d: %v", m.Version, err)
			}
			log.Printf("Successfully applied migration version %d", m.Version)
		}
	}
	log.Println("All new migrations have been applied.")
}
