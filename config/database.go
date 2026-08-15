package config

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	host := AppConfig.DBHost
	port := AppConfig.DBPort
	user := AppConfig.DBUser
	password := AppConfig.DBPassword
	dbname := AppConfig.DBName

	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s "+
		"password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	var err error
	DB, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatalf("Error opening database: %v", err)
	}

	// Strict Database Connection Pooling
	DB.SetMaxOpenConns(AppConfig.DBMaxOpenConns)
	DB.SetMaxIdleConns(AppConfig.DBMaxIdleConns)
	DB.SetConnMaxLifetime(5 * time.Minute) // Maximum amount of time a connection may be reused

	err = DB.Ping()
	if err != nil {
		log.Printf("Warning: Could not connect to the database. %v", err)
		// We log a warning instead of fatal to allow the app to start even if DB is temporarily down,
		// though in a real app you might want to retry or fail fast depending on requirements.
	} else {
		log.Println("Successfully connected to the database!")
		createTables()
	}
}

func createTables() {
	query := `
	CREATE TABLE IF NOT EXISTS requests (
		id UUID PRIMARY KEY,
		payload JSONB NOT NULL,
		status VARCHAR(50) DEFAULT 'processed',
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatalf("Error creating requests table: %v", err)
	}
	log.Println("Requests table ensured.")
}
