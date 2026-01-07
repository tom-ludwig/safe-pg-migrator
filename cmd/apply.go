package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"
	"github.com/stripe/pg-schema-diff/pkg/diff"
	"github.com/stripe/pg-schema-diff/pkg/tempdb"
)

var (
	dryRun bool
)

func newApplyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apply",
		Short: "Apply the migration plan to the database",
		Long: `Apply the generated migration plan to the live database.

Use --dry-run to preview changes without actually applying them.

WARNING: This command modifies your database. Always run 'plan' first
to review the changes, and consider using --dry-run in production.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runApply(cmd.Context())
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview changes without applying them")

	return cmd
}

func runApply(ctx context.Context) error {
	if dryRun {
		slog.Info("Dry-run mode enabled - no changes will be applied")
	}

	slog.Info("Applying migrations", "schema_dir", schemaDir, "dry_run", dryRun)

	db, err := connectToDatabase(nil)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	// Create a TempDB Factory for the desired schema
	tempDbFactory, err := tempdb.NewOnInstanceFactory(ctx, func(ctx context.Context, dbName string) (*sql.DB, error) {
		return connectToDatabase(&dbName)
	})
	if err != nil {
		return fmt.Errorf("failed to create temp db factory: %w", err)
	}
	defer tempDbFactory.Close()

	// Define sources
	currentSource := diff.DBSchemaSource(db)
	desiredSource, err := diff.DirSchemaSource([]string{schemaDir})
	if err != nil {
		return fmt.Errorf("failed to read schema directory: %w", err)
	}

	// Generate the plan
	plan, err := diff.Generate(ctx, currentSource, desiredSource,
		diff.WithTempDbFactory(tempDbFactory),
	)
	if err != nil {
		return fmt.Errorf("failed to generate plan: %w", err)
	}

	if len(plan.Statements) == 0 {
		fmt.Println("✓ No changes detected. Database is already in sync.")
		return nil
	}

	fmt.Printf("Found %d statement(s) to apply:\n\n", len(plan.Statements))
	for i, stmt := range plan.Statements {
		fmt.Printf("--- Statement %d ---\n", i+1)
		fmt.Println(stmt.ToSQL())

		if len(stmt.Hazards) > 0 {
			fmt.Println("\n Hazards:")
			for _, h := range stmt.Hazards {
				fmt.Printf("   - %s: %s\n", h.Type, h.Message)
			}
		}
		fmt.Println()
	}

	if dryRun {
		fmt.Println("Dry-run complete. No changes were applied.")
		return nil
	}

	// Apply the migration
	fmt.Println("Applying migration...")

	for i, stmt := range plan.Statements {
		slog.Debug("Executing statement", "index", i+1, "sql", stmt.ToSQL())

		if _, err := db.ExecContext(ctx, stmt.ToSQL()); err != nil {
			return fmt.Errorf("failed to execute statement %d: %w", i+1, err)
		}

		fmt.Printf("✓ Statement %d applied successfully\n", i+1)
	}

	fmt.Printf("\n✓ Migration complete. Applied %d statement(s).\n", len(plan.Statements))
	return nil
}
