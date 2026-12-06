package ui

import (
	"budget-tracker-tui/internal/database"
	"budget-tracker-tui/internal/storage"
	"budget-tracker-tui/internal/types"
	"budget-tracker-tui/internal/validation"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestAmountEditingAndOddCentSplit(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	conn := &database.Connection{DB: db}
	if err := conn.InitializeSchema(); err != nil {
		t.Fatal(err)
	}
	store := &storage.Store{Categories: storage.NewCategoryStore(conn)}
	m := model{
		store:           store,
		currTransaction: types.Transaction{Amount: 101, CategoryId: 1, Description: "Test"},
		validator:       validation.NewTransactionValidator(),
		fieldErrors:     make(map[string]string),
	}
	state := NewTransactionEditState(&m.currTransaction)
	if state.AmountInput != "1.01" {
		t.Fatalf("edit amount = %q", state.AmountInput)
	}
	state.AmountInput = "-0.01"
	tx, err := state.ToTransaction()
	if err != nil || tx.Amount != -1 {
		t.Fatalf("edited amount = %v, error = %v", tx, err)
	}
	next, _ := m.enterSplitMode()
	split := next.(model)
	if split.splitAmount1 != "0.50" || split.splitAmount2 != "0.51" {
		t.Fatalf("split amounts = %q, %q", split.splitAmount1, split.splitAmount2)
	}
	rows := m.transactionRows([]types.Transaction{m.currTransaction})
	if rows[0].Cells[2].Text != "1.01" {
		t.Fatalf("table amount = %q", rows[0].Cells[2].Text)
	}
}
