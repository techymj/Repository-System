package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var db *sql.DB

func InitDB() {
	conn := "user=postgres password=admin123 dbname=reporting sslmode=disable"

	var err error
	db, err = sql.Open("postgres", conn)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("DB unreachable:", err)
	}
	log.Println("Postgres connected")
}
