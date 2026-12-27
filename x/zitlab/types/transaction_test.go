package types

import (
	"testing"
	"time"
)

func TestNewTransaction(t *testing.T) {
	tx, err := NewTransaction("alice", "bob", 100)
	if err != nil {
		t.Fatalf("failed to create transaction: %v", err)
	}

	if tx.ID == "" {
		t.Error("transaction ID must not be empty")
	}

	if len(tx.ID) != 32 {
		t.Errorf("expected ID length 32, got %d", len(tx.ID))
	}

	if tx.From != "alice" {
		t.Errorf("expected sender alice, got %s", tx.From)
	}

	if tx.To != "bob" {
		t.Errorf("expected recipient bob, got %s", tx.To)
	}

	if tx.Amount != 100 {
		t.Errorf("expected amount 100, got %d", tx.Amount)
	}

	if tx.Timestamp.IsZero() {
		t.Error("transaction timestamp must not be zero")
	}

	if tx.Timestamp.Location() != time.UTC {
		t.Error("transaction timestamp must use UTC")
	}
}

func TestNewTransactionUniqueIDs(t *testing.T) {
	tx1, err := NewTransaction("alice", "bob", 100)
	if err != nil {
		t.Fatal(err)
	}

	tx2, err := NewTransaction("alice", "bob", 100)
	if err != nil {
		t.Fatal(err)
	}

	if tx1.ID == tx2.ID {
		t.Error("transaction IDs must be unique")
	}
}
