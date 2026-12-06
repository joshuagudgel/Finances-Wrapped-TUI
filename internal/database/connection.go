package database

import (
	"budget-tracker-tui/internal/types"
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaFS embed.FS

// Connection represents a database connection with management utilities
type Connection struct {
	DB   *sql.DB
	path string
}

// NewConnection creates and initializes a new SQLite database connection
// The database file will be created in ~/.finance-wrapped/finance.db
func NewConnection() (*Connection, error) {
	// Get user home directory for cross-platform compatibility
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user home directory: %w", err)
	}

	// Create data directory
	dataDir := filepath.Join(homeDir, ".finance-wrapped")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	// Database file path
	dbPath := filepath.Join(dataDir, "finance.db")

	// Check if database exists to determine if we need to initialize schema
	_, err = os.Stat(dbPath)
	isNewDatabase := os.IsNotExist(err)

	// Open SQLite connection
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure SQLite connection
	if err := configureConnection(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to configure database: %w", err)
	}

	conn := &Connection{
		DB:   db,
		path: dbPath,
	}

	// Initialize schema for new databases
	if isNewDatabase {
		if err := conn.InitializeSchema(); err != nil {
			db.Close()
			return nil, fmt.Errorf("failed to initialize database schema: %w", err)
		}
	} else if err := conn.migrateAmounts(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return conn, nil
}

// configureConnection sets up SQLite connection parameters
func configureConnection(db *sql.DB) error {
	// Enable foreign key constraints
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	// Set journal mode for better performance and ACID compliance
	if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
		return fmt.Errorf("failed to set journal mode: %w", err)
	}

	// Set busy timeout for concurrent access
	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		return fmt.Errorf("failed to set busy timeout: %w", err)
	}

	// Optimize SQLite settings for performance
	if _, err := db.Exec("PRAGMA synchronous = NORMAL"); err != nil {
		return fmt.Errorf("failed to set synchronous mode: %w", err)
	}

	if _, err := db.Exec("PRAGMA cache_size = 10000"); err != nil {
		return fmt.Errorf("failed to set cache size: %w", err)
	}

	return nil
}

// InitializeSchema creates all tables, indexes, and triggers from schema.sql
func (c *Connection) InitializeSchema() error {
	// Read embedded schema file
	schemaSQL, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("failed to read schema file: %w", err)
	}

	// Execute schema creation within a transaction
	tx, err := c.DB.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Execute the complete schema
	if _, err := tx.Exec(string(schemaSQL)); err != nil {
		return fmt.Errorf("failed to execute schema: %w", err)
	}

	// Commit schema creation
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit schema: %w", err)
	}

	return nil
}

// GetSchemaVersion returns the current schema version
func (c *Connection) GetSchemaVersion() (int, error) {
	var version int
	err := c.DB.QueryRow("SELECT MAX(version) FROM schema_version").Scan(&version)
	if err != nil {
		return 0, fmt.Errorf("failed to get schema version: %w", err)
	}
	return version, nil
}

// migrateAmounts converts version 1 dollar amounts to integer cents atomically.
func (c *Connection) migrateAmounts() (resultErr error) {
	ctx := context.Background()
	conn, err := c.DB.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return err
	}
	defer func() {
		if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("restore foreign keys: %w", err))
		}
	}()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var version int
	if err := tx.QueryRow("SELECT MAX(version) FROM schema_version").Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if version == 2 {
		return tx.Commit()
	}
	if version != 1 {
		return fmt.Errorf("unsupported schema version %d", version)
	}
	var sequence int64
	if err := tx.QueryRow("SELECT COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'transactions'), 0)").Scan(&sequence); err != nil {
		return fmt.Errorf("read transaction sequence: %w", err)
	}
	rows, err := tx.Query("SELECT id, amount FROM transactions")
	if err != nil {
		return fmt.Errorf("read existing amounts: %w", err)
	}
	type convertedAmount struct{ id, cents int64 }
	var amounts []convertedAmount
	for rows.Next() {
		var id int64
		var raw interface{}
		if err := rows.Scan(&id, &raw); err != nil {
			rows.Close()
			return fmt.Errorf("read transaction amount: %w", err)
		}
		var text string
		switch value := raw.(type) {
		case int64:
			text = strconv.FormatInt(value, 10)
		case float64:
			text = strconv.FormatFloat(value, 'f', -1, 64)
		default:
			rows.Close()
			return fmt.Errorf("transaction %d has a non-numeric amount", id)
		}
		cents, err := types.ParseAmount(text)
		if err != nil || cents == 0 {
			rows.Close()
			return fmt.Errorf("transaction %d has an amount that cannot be converted exactly to cents", id)
		}
		amounts = append(amounts, convertedAmount{id, cents})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	const create = `
	CREATE TABLE transactions_new (
	    id INTEGER PRIMARY KEY AUTOINCREMENT,
	    parent_id INTEGER,
	    amount INTEGER NOT NULL,
	    description TEXT NOT NULL,
	    raw_description TEXT,
	    date DATE NOT NULL,
	    category_id INTEGER NOT NULL,
	    transaction_type TEXT DEFAULT 'expense',
	    is_split BOOLEAN NOT NULL DEFAULT 0,
	    statement_id INTEGER,
	    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	    FOREIGN KEY (parent_id) REFERENCES transactions(id) ON DELETE CASCADE,
	    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE RESTRICT,
	    FOREIGN KEY (statement_id) REFERENCES bank_statements(id) ON DELETE SET NULL,
	    CHECK (typeof(amount) = 'integer' AND amount != 0),
	    CHECK (length(description) > 0),
	    CHECK (transaction_type IN ('expense', 'income', 'transfer')),
	    CHECK (is_split IN (0, 1))
	);
	INSERT INTO transactions_new SELECT id, parent_id, 1,
	    description, raw_description, date, category_id, transaction_type, is_split,
	    statement_id, created_at, updated_at FROM transactions;`
	if _, err := tx.Exec(create); err != nil {
		return fmt.Errorf("copy transactions: %w", err)
	}
	for _, amount := range amounts {
		if _, err := tx.Exec("UPDATE transactions_new SET amount = ? WHERE id = ?", amount.cents, amount.id); err != nil {
			return fmt.Errorf("convert transaction %d: %w", amount.id, err)
		}
	}
	const finish = `
	DROP TABLE transactions;
	ALTER TABLE transactions_new RENAME TO transactions;
	CREATE INDEX idx_transactions_date ON transactions(date);
	CREATE INDEX idx_transactions_category ON transactions(category_id);
	CREATE INDEX idx_transactions_statement ON transactions(statement_id);
	CREATE INDEX idx_transactions_parent ON transactions(parent_id);
	CREATE TRIGGER update_transactions_updated_at AFTER UPDATE ON transactions
	FOR EACH ROW WHEN NEW.updated_at = OLD.updated_at
	BEGIN
	    UPDATE transactions SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
	END;
	INSERT INTO schema_version (version) VALUES (2);`
	if _, err := tx.Exec(finish); err != nil {
		return fmt.Errorf("convert transactions to cents: %w", err)
	}
	if _, err := tx.Exec(`INSERT INTO sqlite_sequence (name, seq)
			SELECT 'transactions', ? WHERE NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'transactions');
			UPDATE sqlite_sequence SET seq = MAX(seq, ?) WHERE name = 'transactions'`, sequence, sequence); err != nil {
		return fmt.Errorf("restore transaction sequence: %w", err)
	}
	rows, err = tx.Query("PRAGMA foreign_key_check")
	if err != nil {
		return err
	}
	hasViolation := rows.Next()
	if err := rows.Close(); err != nil {
		return err
	}
	if hasViolation {
		return fmt.Errorf("foreign key check failed after amount conversion")
	}
	return tx.Commit()
}

// Close closes the database connection
func (c *Connection) Close() error {
	if c.DB == nil {
		return nil
	}
	return c.DB.Close()
}

// GetPath returns the database file path
func (c *Connection) GetPath() string {
	return c.path
}

// BeginTransaction starts a new database transaction
func (c *Connection) BeginTransaction() (*sql.Tx, error) {
	return c.DB.Begin()
}

// ExecuteInTransaction executes a function within a database transaction
// If the function returns an error, the transaction is rolled back
func (c *Connection) ExecuteInTransaction(fn func(*sql.Tx) error) error {
	tx, err := c.DB.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// CheckHealth verifies database connection and basic functionality
func (c *Connection) CheckHealth() error {
	// Ping database
	if err := c.DB.Ping(); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	// Verify foreign keys are enabled
	var fkEnabled int
	err := c.DB.QueryRow("PRAGMA foreign_keys").Scan(&fkEnabled)
	if err != nil {
		return fmt.Errorf("failed to check foreign key status: %w", err)
	}
	if fkEnabled != 1 {
		return fmt.Errorf("foreign keys are not enabled")
	}

	// Verify schema version exists
	_, err = c.GetSchemaVersion()
	if err != nil {
		return fmt.Errorf("schema version check failed: %w", err)
	}

	return nil
}

// GetStats returns basic database statistics
func (c *Connection) GetStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Get file size
	if fileInfo, err := os.Stat(c.path); err == nil {
		stats["file_size_bytes"] = fileInfo.Size()
	}

	// Count tables and records
	tables := []struct {
		name  string
		table string
	}{
		{"transactions", "transactions"},
		{"categories", "categories"},
		{"bank_statements", "bank_statements"},
		{"csv_templates", "csv_templates"},
	}

	for _, t := range tables {
		var count int
		err := c.DB.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s", t.table)).Scan(&count)
		if err != nil {
			return nil, fmt.Errorf("failed to count %s: %w", t.table, err)
		}
		stats[t.name+"_count"] = count
	}

	// Get schema version
	if version, err := c.GetSchemaVersion(); err == nil {
		stats["schema_version"] = version
	}

	return stats, nil
}
