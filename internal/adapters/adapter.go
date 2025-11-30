package adapters

import (
	"context"
	"database/sql"
)

// DBAdapter defines the interface for database operations
type DBAdapter interface {
	Connect(ctx context.Context, config DBConfig) error
	Close() error
	Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row
	Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	Begin(ctx context.Context) (*sql.Tx, error)
	Ping(ctx context.Context) error
}

// DBConfig holds database configuration
type DBConfig struct {
	Host     string
	Port     int
	Database string
	User     string
	Password string
	SSLMode  string
}
