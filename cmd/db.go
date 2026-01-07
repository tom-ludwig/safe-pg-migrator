package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // Register pgx as database/sql driver
)

// connectToDatabase establishes a connection to the PostgreSQL database.
// Use dbname to override the default database name from config if provided.
func connectToDatabase(dbname *string) (*sql.DB, error) {
	dsn := buildDSN(dbname)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// buildDSN constructs the database connection string
func buildDSN(dbname *string) string {
	db := cfg.PGDB
	if dbname != nil {
		db = *dbname
	}

	if !cfg.PGLocal {
		return fmt.Sprintf(
			"host=%s port=%s dbname=%s user=%s sslmode=%s sslcert=%s sslkey=%s sslrootcert=%s password=%s",
			cfg.PGHost, cfg.PGPort, db, cfg.PGUser, cfg.PGSSLMode,
			cfg.PGTLSCert, cfg.PGTLSKey, cfg.PGSSLRootCert, cfg.PGPassword,
		)
	}

	// Local development
	return fmt.Sprintf(
		"host=%s port=%s dbname=%s user=%s password=%s sslmode=%s",
		cfg.PGHost, cfg.PGPort, db, cfg.PGUser, cfg.PGPassword, cfg.PGSSLMode,
	)
}
