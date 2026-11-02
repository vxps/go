package ledger

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var DB *sql.DB

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func InitDB() error {
	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		u := &url.URL{
			Scheme: "postgres",
			User: url.UserPassword(
				envOr("DB_USER", "postgres"),
				envOr("DB_PASS", "postgres"),
			),
			Host: net.JoinHostPort(
				envOr("DB_HOST", "127.0.0.1"),
				envOr("DB_PORT", "5432"),
			),
			Path: "/" + envOr("DB_NAME", "golab"),
		}

		q := u.Query()
		q.Set("sslmode", "disable")
		u.RawQuery = q.Encode()
		dsn = u.String()
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("database ping: %w", err)
	}

	DB = db
	log.Println("PostgreSQL connected")

	return nil
}

func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
