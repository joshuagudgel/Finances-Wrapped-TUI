package database

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func legacyConnection(t *testing.T) *Connection {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	schema, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	old := strings.Replace(string(schema), "amount INTEGER NOT NULL", "amount DECIMAL(15,2) NOT NULL", 1)
	old = strings.Replace(old, "CHECK (typeof(amount) = 'integer' AND amount != 0)", "CHECK (amount != 0)", 1)
	old = strings.Replace(old, "VALUES (2);", "VALUES (1);", 1)
	if _, err := db.Exec(old); err != nil {
		t.Fatal(err)
	}
	return &Connection{DB: db}
}

func TestMigrateAmounts(t *testing.T) {
	c := legacyConnection(t)
	_, err := c.DB.Exec(`INSERT INTO transactions (id, amount, description, date, category_id)
		VALUES (1, 123.45, 'parent', '2024-01-01', 1),
		       (2, -0.01, 'child', '2024-01-01', 1),
		       (20, 1234567890.12, 'large', '2024-01-01', 1);
		DELETE FROM transactions WHERE id = 20;
		UPDATE transactions SET parent_id = 1 WHERE id = 2;
		INSERT INTO csv_templates (id, name, post_date_column, amount_column, desc_column)
			VALUES (1, 'test', 0, 1, 2);
		INSERT INTO bank_statements (id, filename, template_used)
			VALUES (1, 'test.csv', 1);
		INSERT INTO transaction_audit_events
			(transaction_id, bank_statement_id, action_type, source, description_fingerprint, category_assigned, previous_category)
			VALUES (1, 1, 'import', 'import', 'parent', 1, 1)`)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := c.migrateAmounts(); err != nil {
			t.Fatalf("migration %d: %v", i, err)
		}
	}
	var amount int64
	var storageType string
	if err := c.DB.QueryRow("SELECT amount, typeof(amount) FROM transactions WHERE id = 1").Scan(&amount, &storageType); err != nil {
		t.Fatal(err)
	}
	if amount != 12345 || storageType != "integer" {
		t.Fatalf("migrated amount = %d (%s)", amount, storageType)
	}
	if err := c.DB.QueryRow("SELECT amount FROM transactions WHERE id = 2").Scan(&amount); err != nil || amount != -1 {
		t.Fatalf("child amount = %d, %v", amount, err)
	}
	var sequence int64
	if err := c.DB.QueryRow("SELECT seq FROM sqlite_sequence WHERE name = 'transactions'").Scan(&sequence); err != nil || sequence != 20 {
		t.Fatalf("transaction sequence = %d, error = %v", sequence, err)
	}
	if _, err := c.DB.Exec("UPDATE transactions SET amount = 1.5 WHERE id = 1"); err == nil {
		t.Fatal("fractional cents accepted")
	}
	if _, err := c.DB.Exec("DELETE FROM transactions WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := c.DB.QueryRow("SELECT COUNT(*) FROM transactions").Scan(&count); err != nil || count != 0 {
		t.Fatalf("parent cascade: count = %d, error = %v", count, err)
	}
	if err := c.DB.QueryRow("SELECT COUNT(*) FROM transaction_audit_events").Scan(&count); err != nil || count != 0 {
		t.Fatalf("audit cascade: count = %d, error = %v", count, err)
	}
}

func TestMigrateLargeAmount(t *testing.T) {
	c := legacyConnection(t)
	if _, err := c.DB.Exec(`INSERT INTO transactions (amount, description, date, category_id)
		VALUES (1234567890.12, 'large', '2024-01-01', 1)`); err != nil {
		t.Fatal(err)
	}
	if err := c.migrateAmounts(); err != nil {
		t.Fatal(err)
	}
	var amount int64
	if err := c.DB.QueryRow("SELECT amount FROM transactions").Scan(&amount); err != nil || amount != 123456789012 {
		t.Fatalf("amount = %d, error = %v", amount, err)
	}
}

func TestMigrateAmountsRejectsFractionalCents(t *testing.T) {
	c := legacyConnection(t)
	if _, err := c.DB.Exec(`INSERT INTO transactions (amount, description, date, category_id)
		VALUES (1.001, 'fractional', '2024-01-01', 1)`); err != nil {
		t.Fatal(err)
	}

	if err := c.migrateAmounts(); err == nil {
		t.Fatal("expected an error for fractional cents")
	}
	version, err := c.GetSchemaVersion()
	if err != nil || version != 1 {
		t.Fatalf("version = %d, error = %v; migration should roll back", version, err)
	}
	var amount float64
	if err := c.DB.QueryRow("SELECT amount FROM transactions").Scan(&amount); err != nil || amount != 1.001 {
		t.Fatalf("original amount = %v, error = %v", amount, err)
	}
}

func TestNewConnectionUpgradesLegacyDatabase(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".finance-wrapped")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "finance.db"))
	if err != nil {
		t.Fatal(err)
	}
	schema, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	old := strings.Replace(string(schema), "amount INTEGER NOT NULL", "amount DECIMAL(15,2) NOT NULL", 1)
	old = strings.Replace(old, "CHECK (typeof(amount) = 'integer' AND amount != 0)", "CHECK (amount != 0)", 1)
	old = strings.Replace(old, "VALUES (2);", "VALUES (1);", 1)
	if _, err := db.Exec(old + `INSERT INTO transactions (amount, description, date, category_id)
		VALUES (12.34, 'legacy', '2024-01-01', 1);`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	c, err := NewConnection()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var amount int64
	if err := c.DB.QueryRow("SELECT amount FROM transactions").Scan(&amount); err != nil || amount != 1234 {
		t.Fatalf("amount = %d, error = %v", amount, err)
	}
}
