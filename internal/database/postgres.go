package database

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/shubham071122/db-sharding-backend/internal/config"
)

func ConnectPostgres(cfg *config.DatabaseConfig) *sql.DB {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.Name,
	)

	connConfig, err := pgx.ParseConfig(connStr)
	if err != nil {
		log.Fatalf(err)
	}

	db := stdlib.OpenDB(*connConfig)

	if err := db.Ping(); err != nil {
		log.Fatalf(err)
	}

	log.Printf("Connected to database: %s", cfg.Name)

	return db
}