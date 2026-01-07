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

func newPlanCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "plan",
		Short: "Generate and display the migration plan",
		Long: `Generate a migration plan by comparing your SQL schema files against
the live database. This command only displays the plan and does not
apply any changes.

The plan shows:
  - SQL statements that would be executed
  - Potential hazards (e.g., data loss warnings)`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runPlan(cmd.Context())
		},
	}
}

func runPlan(ctx context.Context) error {
	slog.Info("Generating migration plan", "schema_dir", schemaDir)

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

	// Print the plan
	if len(plan.Statements) == 0 {
		fmt.Println("✓ No changes detected. Database is in sync with schema.")
		return nil
	}

	fmt.Printf("Found %d statement(s) to apply:\n\n", len(plan.Statements))
	for i, stmt := range plan.Statements {
		fmt.Printf("--- Statement %d ---\n", i+1)
		fmt.Println(stmt.ToSQL())

		// Show hazards if any
		if len(stmt.Hazards) > 0 {
			fmt.Println("\n Hazards:")
			for _, h := range stmt.Hazards {
				fmt.Printf("   - %s: %s\n", h.Type, h.Message)
			}
		}
		fmt.Println()
	}

	return nil
}
