package database

import (
	"database/sql"
	"log"
)

func dbConnect() {
	connStr := "user=tracer dbname=timescaledb sslmode=disable"
	db, err := sql.Open("postgres", connStr)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
}
