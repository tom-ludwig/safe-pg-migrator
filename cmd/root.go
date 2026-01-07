package cmd

import (
	"log/slog"
	"os"

	"com.tom-ludwig/safe-pg-migrator/internal/config"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

var (
	// Global flags
	schemaDir string
	verbose   bool

	// Shared config loaded once
	cfg *config.Config
)

// rootCmd is the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "safe-pg-migrator",
	Short: "A safe PostgreSQL schema migration tool",
	Long: `safe-pg-migrator compares your SQL schema files against a live PostgreSQL
database and generates a safe migration plan using Stripe's pg-schema-diff.

It helps you:
  - Generate migration plans without applying them
  - Review hazardous changes before they're applied
  - Apply migrations safely with dry-run support`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return initConfig()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	// Global flags available to all subcommands
	rootCmd.PersistentFlags().StringVar(&schemaDir, "schema-dir", "./schema", "Directory containing SQL schema files")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")

	// Register all subcommands
	registerCommands()
}

// registerCommands adds all subcommands to the root command
func registerCommands() {
	rootCmd.AddCommand(
		newPlanCmd(),
		newApplyCmd(),
	)
}

// initConfig loads environment variables and initializes the shared configuration
func initConfig() error {
	// Load .env file (ignore error if not found)
	if err := godotenv.Load(); err != nil {
		slog.Debug("No .env file found", "error", err)
	}

	// Load configuration from environment
	cfg = config.Load()

	// Setup logger with configured log level
	level := cfg.LogLevel
	if verbose {
		level = slog.LevelDebug
	}

	opts := &slog.HandlerOptions{
		Level: level,
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	slog.SetDefault(logger)

	return nil
}
