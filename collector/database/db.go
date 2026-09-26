package database

import (
	"context"
	"log"
	"os"

	"github.com/RaucousDave/tracing/collector/types"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var DB *pgxpool.Pool

func DbConnect() *pgxpool.Pool {
	err := godotenv.Load()

	if err != nil {
		log.Print("ENV variable failed to load")
	}	
	dbUrl := os.Getenv("DATABASE_URL")
	log.Print("Database url: ", dbUrl)
	db, err := pgxpool.New(context.Background(), dbUrl)

	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(context.Background()); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	DB = db

	return db
}

func InsertSpan(span types.CreateSpanDto) error {
	_, err := DB.Exec(context.Background(), "INSERT INTO spans (span_id, trace_id, parent_span_id, service_name, operation_name, start_time, end_time, duration_ms, status, error_message, http_method, http_status) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)",
		span.SpanId, span.TraceId, span.ParentSpanId, span.ServiceName, span.OperationName, span.StartTime, span.EndTime, span.DurationMs, span.Status, span.ErrorMessage, span.HttpMethod, span.HttpStatus)

	if err != nil {
		return err
	}

	return nil
}
