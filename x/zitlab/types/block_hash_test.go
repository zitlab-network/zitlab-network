package types

import (
	"testing"
	"time"
)

func TestCalculateHash(t *testing.T) {
	block := Block{
		Height:       1,
		PreviousHash: "GENESIS",
		Timestamp:    time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC),
		Transactions: []Transaction{},
	}

	hash1, err := block.CalculateHash()
	if err != nil {
		t.Fatalf("failed to calculate hash: %v", err)
	}

	hash2, err := block.CalculateHash()
	if err != nil {
		t.Fatalf("failed to calculate hash: %v", err)
	}

	if hash1 == "" {
		t.Fatal("hash must not be empty")
	}

	if hash1 != hash2 {
		t.Fatal("same block must produce the same hash")
	}

	if len(hash1) != 64 {
		t.Fatalf("expected 64-character SHA-256 hash, got %d", len(hash1))
	}
}

func TestCalculateHashChangesWhenBlockChanges(t *testing.T) {
	block1 := Block{
		Height:       1,
		PreviousHash: "GENESIS",
		Timestamp:    time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC),
		Transactions: []Transaction{},
	}

	block2 := block1
	block2.Height = 2

	hash1, err := block1.CalculateHash()
	if err != nil {
		t.Fatalf("failed to calculate first hash: %v", err)
	}

	hash2, err := block2.CalculateHash()
	if err != nil {
		t.Fatalf("failed to calculate second hash: %v", err)
	}

	if hash1 == hash2 {
		t.Fatal("different blocks must produce different hashes")
	}
}
