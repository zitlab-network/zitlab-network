package chain

import (
	"errors"
	"testing"
	"time"

	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

func TestAddBlock(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatalf("failed to create blockchain: %v", err)
	}

	genesis := bc.Blocks[0]

	transaction := types.Transaction{
		ID:        "0123456789abcdef0123456789abcdef",
		From:      "alice",
		To:        "bob",
		Amount:    10,
		Timestamp: time.Now().UTC(),
	}

	err = bc.AddBlock([]types.Transaction{transaction})
	if err != nil {
		t.Fatalf("failed to add block: %v", err)
	}

	if len(bc.Blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(bc.Blocks))
	}

	block := bc.Blocks[1]

	if block.Height != 1 {
		t.Errorf("expected height 1, got %d", block.Height)
	}

	if block.PreviousHash != genesis.Hash {
		t.Error("previous hash does not match genesis hash")
	}

	if len(block.Transactions) != 1 {
		t.Errorf("expected 1 transaction, got %d", len(block.Transactions))
	}

	hash, err := block.CalculateHash()
	if err != nil {
		t.Fatalf("failed to calculate hash: %v", err)
	}

	if block.Hash != hash {
		t.Error("block hash is incorrect")
	}

	if err := bc.Validate(); err != nil {
		t.Errorf("blockchain validation failed: %v", err)
	}
}

func TestAddMultipleBlocks(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	if err := bc.AddBlock(nil); err != nil {
		t.Fatal(err)
	}

	if err := bc.AddBlock(nil); err != nil {
		t.Fatal(err)
	}

	if len(bc.Blocks) != 3 {
		t.Fatalf("expected 3 blocks, got %d", len(bc.Blocks))
	}

	if bc.Blocks[2].Height != 2 {
		t.Errorf("expected height 2, got %d", bc.Blocks[2].Height)
	}

	if bc.Blocks[2].PreviousHash != bc.Blocks[1].Hash {
		t.Error("second block link is incorrect")
	}

	if err := bc.Validate(); err != nil {
		t.Errorf("blockchain validation failed: %v", err)
	}
}

func TestAddBlockToEmptyBlockchain(t *testing.T) {
	bc := &Blockchain{}

	err := bc.AddBlock(nil)

	if !errors.Is(err, ErrEmptyChain) {
		t.Errorf("expected ErrEmptyChain, got %v", err)
	}
}

func TestAddBlockRejectsInvalidTransaction(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatalf("failed to create blockchain: %v", err)
	}

	tx := types.Transaction{
		ID:        "0123456789abcdef0123456789abcdef",
		From:      "alice",
		To:        "bob",
		Amount:    0,
		Timestamp: time.Now().UTC(),
	}

	err = bc.AddBlock([]types.Transaction{tx})
	if !errors.Is(err, types.ErrInvalidTransactionAmount) {
		t.Fatalf("expected invalid transaction amount error, got: %v", err)
	}

	if len(bc.Blocks) != 1 {
		t.Fatalf("expected blockchain to remain at 1 block, got: %d", len(bc.Blocks))
	}
}
