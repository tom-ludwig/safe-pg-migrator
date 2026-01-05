package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"com.tom-ludwig/safe-pg-migrator/internal/config"
	_ "github.com/jackc/pgx/v5/stdlib" // Register pgx as database/sql driver
	"github.com/joho/godotenv"
	"github.com/stripe/pg-schema-diff/pkg/diff"
	"github.com/stripe/pg-schema-diff/pkg/tempdb"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		// Use a temporary logger before config is loaded
		logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
		slog.SetDefault(logger)
		slog.Warn("Error loading .env file", "error", err)
	}

	// Load configuration
	cfg := config.Load()

	// Setup Logger with configured log level
	opts := &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	slog.SetDefault(logger)

	db, err := connectToDatabase(cfg, nil)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	ctx := context.Background()

	schemaDir := "./schema" // Directory containing your .sql files

	// 3. Create a TempDB Factory (The "Desired Reality")
	// The library needs a way to spin up an empty database, apply your schema files,
	// and then inspect it. We use the same Postgres instance for this.
	tempDbFactory, err := tempdb.NewOnInstanceFactory(ctx, func(ctx context.Context, dbName string) (*sql.DB, error) {
		// Connect to the new temp DB (same credentials, different DB name)
		// Note: In real code, parse the DSN and replace the dbname properly.
		// tempDSN := fmt.Sprintf("postgres://user:password@localhost:5432/%s?sslmode=disable", dbName)
		// return sql.Open("postgres", tempDSN)
		return connectToDatabase(cfg, &dbName)
	})
	if err != nil {
		log.Fatal(err)
	}
	defer tempDbFactory.Close()

	// 4. Define Sources
	// Source A: The actual running database
	currentSource := diff.DBSchemaSource(db)

	// Source B: Your SQL files (requires the temp factory to "render" them)
	desiredSource, err := diff.DirSchemaSource([]string{schemaDir})
	if err != nil {
		log.Fatal(err)
	}

	// 5. Generate the Plan
	// This compares Current (db) vs Desired (files)
	plan, err := diff.Generate(ctx, currentSource, desiredSource,
		diff.WithTempDbFactory(tempDbFactory),
	)
	if err != nil {
		log.Fatalf("Failed to generate plan: %s", err)
	}

	// 6. Print the Plan
	fmt.Printf("Found %d statements to apply:\n", len(plan.Statements))
	for _, stmt := range plan.Statements {
		fmt.Println("---------------------------------------------------")
		// The library provides .ToSQL() to get the raw string
		fmt.Println(stmt.ToSQL())
		// You can also inspect stmt.Hazards here (data loss warnings)
	}
}

// connectToDatabase establishes a connection to the PostgreSQL database using database/sql.
// use dbname to override the default database name from config if provided.
// This is needed for the dbfactory to create temp databases.
func connectToDatabase(cfg *config.Config, dbname *string) (*sql.DB, error) {
	if dbname == nil {
		dbname = &cfg.PGDB
	}

	var dsn string
	if !cfg.PGLocal {
		dsn = fmt.Sprintf(
			"host=%s port=%s dbname=%s user=%s sslmode=%s sslcert=%s sslkey=%s sslrootcert=%s password=%s",
			cfg.PGHost, cfg.PGPort, *dbname, cfg.PGUser, cfg.PGSSLMode,
			cfg.PGTLSCert, cfg.PGTLSKey, cfg.PGSSLRootCert, cfg.PGPassword,
		)
	} else {
		// Local development
		dsn = fmt.Sprintf(
			"host=%s port=%s dbname=%s user=%s password=%s sslmode=%s",
			cfg.PGHost, cfg.PGPort, *dbname, cfg.PGUser, cfg.PGPassword, cfg.PGSSLMode,
		)
	}

	// Open connection using pgx stdlib driver
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Verify connection with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}
