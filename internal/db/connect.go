package db

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// Schema changes: add a new version with its SQL below.
var migrations = []struct {
	Version int
	Query   string
}{
	{
		Version: 1,
		Query: `
		CREATE TABLE IF NOT EXISTS products (
			id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			shop VARCHAR(255),
			productId VARCHAR(255),
			name VARCHAR(255),
			category VARCHAR(255),
			subcategory VARCHAR(255),
			active BOOLEAN DEFAULT TRUE,
			state ENUM('new', 'known') DEFAULT 'new'
		)`,
	},
	{
		Version: 4,
		Query: `
		ALTER TABLE products ADD COLUMN alert_quantity INT DEFAULT 1 NULL;`,
	},
}

func ConnectToDb() (*sql.DB, error) {
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbHost := os.Getenv("DB_HOST")

	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s", dbUser, dbPass, dbHost, dbName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

// InitializeDatabase ensures the necessary tables exist and are up-to-date.
func InitializeDatabase() error {
	db, err := ConnectToDb()
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	err = createMigrationsTable(db)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	err = applyMigrations(db)
	if err != nil {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}

	return nil
}

// checkTableExists checks if a table with the given name exists in the database.
func checkTableExists(db *sql.DB, tableName string) (bool, error) {
	const query = "SELECT 1 FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ? LIMIT 1"
	var exists int
	err := db.QueryRow(query, tableName).Scan(&exists)
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}
	return exists == 1, nil
}

func createMigrationsTable(db *sql.DB) error {
	exists, err := checkTableExists(db, "migrations")
	if err != nil {
		slog.Error("migrations table check failed", "error", err)
		return err
	}

	if exists {
		return nil
	}

	createTableQuery := `
	CREATE TABLE migrations (
		id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
		version INT NOT NULL,
		applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = db.ExecContext(ctx, createTableQuery)
	if err != nil {
		slog.Error("migrations table not created", "error", err)
		return err
	}

	slog.Info("migrations table created")
	return nil
}

// applyMigrations applies the necessary migrations to bring the database schema up-to-date.
func applyMigrations(db *sql.DB) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	currentVersion, err := getCurrentSchemaVersion(db)
	if err != nil {
		return err
	}

	for _, migration := range migrations {
		if migration.Version > currentVersion {
			_, err := db.ExecContext(ctx, migration.Query)
			if err != nil {
				slog.Error("migration failed", "version", migration.Version, "error", err)
				return err
			}

			err = recordMigration(db, migration.Version)
			if err != nil {
				return err
			}

			slog.Info("migration applied", "version", migration.Version)
		}
	}

	return nil
}

// getCurrentSchemaVersion returns the current schema version from the migrations table.
func getCurrentSchemaVersion(db *sql.DB) (int, error) {
	var version sql.NullInt64
	row := db.QueryRow("SELECT MAX(version) FROM migrations")
	err := row.Scan(&version)
	if err != nil && err != sql.ErrNoRows {
		slog.Error("schema version not read", "error", err)
		return 0, err
	}
	if !version.Valid {
		return 0, nil // No migrations applied yet
	}
	return int(version.Int64), nil
}

// recordMigration records a new migration in the migrations table.
func recordMigration(db *sql.DB, version int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := db.ExecContext(ctx, "INSERT INTO migrations (version) VALUES (?)", version)
	if err != nil {
		slog.Error("migration version not recorded", "version", version, "error", err)
		return err
	}
	return nil
}
