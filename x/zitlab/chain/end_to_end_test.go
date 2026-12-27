package chain

import (
	"path/filepath"
	"testing"

	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

func TestBlockchainEndToEnd(t *testing.T) {
	// 1. Create a new blockchain.
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatalf("failed to create blockchain: %v", err)
	}

	// 2. Create a transaction.
	tx, err := types.NewTransaction("alice", "bob", 100)
	if err != nil {
		t.Fatalf("failed to create transaction: %v", err)
	}

	// 3. Validate the transaction.
	if err := tx.Validate(); err != nil {
		t.Fatalf("transaction is invalid: %v", err)
	}

	// 4. Add the transaction to a new block.
	if err := bc.AddBlock([]types.Transaction{tx}); err != nil {
		t.Fatalf("failed to add block: %v", err)
	}

	// 5. Validate the blockchain.
	if err := bc.Validate(); err != nil {
		t.Fatalf("blockchain validation failed: %v", err)
	}

	if len(bc.Blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(bc.Blocks))
	}

	block := bc.Blocks[1]

	if block.Height != 1 {
		t.Fatalf("expected block height 1, got %d", block.Height)
	}

	if len(block.Transactions) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(block.Transactions))
	}

	// 6. Save the blockchain.
	path := filepath.Join(t.TempDir(), "data", "zitlab.json")

	if err := SaveBlockchain(path, bc); err != nil {
		t.Fatalf("failed to save blockchain: %v", err)
	}

	// 7. Load the blockchain.
	loaded, err := LoadBlockchain(path)
	if err != nil {
		t.Fatalf("failed to load blockchain: %v", err)
	}

	// 8. Verify the loaded blockchain.
	if err := loaded.Validate(); err != nil {
		t.Fatalf("loaded blockchain is invalid: %v", err)
	}

	if len(loaded.Blocks) != 2 {
		t.Fatalf("expected 2 loaded blocks, got %d", len(loaded.Blocks))
	}

	loadedBlock := loaded.Blocks[1]

	if loadedBlock.Hash != block.Hash {
		t.Fatal("block hash changed after loading")
	}

	if len(loadedBlock.Transactions) != 1 {
		t.Fatalf("expected 1 loaded transaction, got %d", len(loadedBlock.Transactions))
	}

	loadedTx := loadedBlock.Transactions[0]

	if loadedTx.ID != tx.ID ||
		loadedTx.From != tx.From ||
		loadedTx.To != tx.To ||
		loadedTx.Amount != tx.Amount ||
		!loadedTx.Timestamp.Equal(tx.Timestamp) {
		t.Fatal("transaction data changed after loading")
	}
}
