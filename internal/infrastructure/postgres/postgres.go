package postgres

import (
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq" 
	"github.com/jmoiron/sqlx"
)

type Config struct {
	Host string
	Port string
	User string
	Password string
	DBName string
	SSLMode string
}

func NewPostgresDB(cfg Config) (*sqlx.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}
	// Max koneksi yang boleh dibuka ke DB sekaligus
	db.SetMaxOpenConns(25)
	// Max idle connections yang boleh dibuka ke DB
	db.SetMaxIdleConns(25)
	// Max lifetime koneksi ke DB, setelah itu koneksi akan ditutup dan diganti dengan yang baru
	db.SetConnMaxLifetime(5 * time.Minute)
	// Max idle time koneksi ke DB, setelah itu koneksi akan ditutup dan diganti dengan yang baru
	db.SetConnMaxIdleTime(10 * time.Minute)
	
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Postgresql connected successfully")
	return db, nil
}