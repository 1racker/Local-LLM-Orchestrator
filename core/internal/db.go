package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var db *sql.DB

func initDB() {
	dsn := os.Getenv("DATABASE_URL")
	var err error
	db, err = sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatalf("database not responding: %v", err)
	}
	log.Println("Connected to database")
}