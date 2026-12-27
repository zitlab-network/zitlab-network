package chain

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoadBlockchain(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "data", "zitlab.json")

	if err := SaveBlockchain(path, bc); err != nil {
		t.Fatalf("failed to save blockchain: %v", err)
	}

	loaded, err := LoadBlockchain(path)
	if err != nil {
		t.Fatalf("failed to load blockchain: %v", err)
	}

	if len(loaded.Blocks) != len(bc.Blocks) {
		t.Fatalf("expected %d blocks, got %d", len(bc.Blocks), len(loaded.Blocks))
	}

	if loaded.Blocks[0].Hash != bc.Blocks[0].Hash {
		t.Fatal("loaded genesis hash does not match")
	}
}

func TestSaveNilBlockchain(t *testing.T) {
	err := SaveBlockchain(filepath.Join(t.TempDir(), "zitlab.json"), nil)

	if err != ErrEmptyChain {
		t.Fatalf("expected ErrEmptyChain, got %v", err)
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.json")

	if err := os.WriteFile(path, []byte("invalid json"), 0600); err != nil {
		t.Fatal(err)
	}

	_, err := LoadBlockchain(path)
	if err == nil {
		t.Fatal("expected error when loading invalid JSON")
	}
}

func TestLoadInvalidBlockchain(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	bc.Blocks[0].Hash = "INVALID"

	data, err := json.Marshal(bc)
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "invalid-chain.json")

	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	_, err = LoadBlockchain(path)
	if err == nil {
		t.Fatal("expected error when loading invalid blockchain")
	}
}
