package chain

import (
	"errors"
	"testing"
	"time"

	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

func createReceivedBlock(t *testing.T, bc *Blockchain) types.Block {
	t.Helper()

	previous, err := bc.LatestBlock()
	if err != nil {
		t.Fatal(err)
	}

	block := types.Block{
		Height:       previous.Height + 1,
		PreviousHash: previous.Hash,
		Timestamp:    time.Now().UTC(),
		Transactions: []types.Transaction{},
	}

	hash, err := block.CalculateHash()
	if err != nil {
		t.Fatal(err)
	}

	block.Hash = hash
	return block
}

func TestAddReceivedBlock(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	block := createReceivedBlock(t, bc)

	if err := bc.AddReceivedBlock(block); err != nil {
		t.Fatalf("failed to receive valid block: %v", err)
	}

	if len(bc.Blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(bc.Blocks))
	}

	if err := bc.Validate(); err != nil {
		t.Fatalf("blockchain validation failed: %v", err)
	}
}

func TestAddReceivedBlockRejectsInvalidHeight(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	block := createReceivedBlock(t, bc)
	block.Height = 5

	err = bc.AddReceivedBlock(block)

	if !errors.Is(err, ErrInvalidBlock) {
		t.Fatalf("expected ErrInvalidBlock, got %v", err)
	}

	if len(bc.Blocks) != 1 {
		t.Fatal("blockchain changed after rejected block")
	}
}

func TestAddReceivedBlockRejectsInvalidPreviousHash(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	block := createReceivedBlock(t, bc)
	block.PreviousHash = "invalid-previous-hash"

	err = bc.AddReceivedBlock(block)

	if !errors.Is(err, ErrInvalidBlock) {
		t.Fatalf("expected ErrInvalidBlock, got %v", err)
	}

	if len(bc.Blocks) != 1 {
		t.Fatal("blockchain changed after rejected block")
	}
}

func TestAddReceivedBlockRejectsInvalidHash(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	block := createReceivedBlock(t, bc)
	block.Hash = "invalid-hash"

	err = bc.AddReceivedBlock(block)

	if !errors.Is(err, ErrInvalidBlockHash) {
		t.Fatalf("expected ErrInvalidBlockHash, got %v", err)
	}

	if len(bc.Blocks) != 1 {
		t.Fatal("blockchain changed after rejected block")
	}
}

func TestAddReceivedBlockRejectsInvalidTransaction(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	block := createReceivedBlock(t, bc)
	block.Transactions = []types.Transaction{
		{
			ID:        "0123456789abcdef0123456789abcdef",
			From:      "alice",
			To:        "bob",
			Amount:    0,
			Timestamp: time.Now().UTC(),
		},
	}

	block.Hash, err = block.CalculateHash()
	if err != nil {
		t.Fatal(err)
	}

	err = bc.AddReceivedBlock(block)

	if !errors.Is(err, types.ErrInvalidTransactionAmount) {
		t.Fatalf("expected invalid transaction amount, got %v", err)
	}

	if len(bc.Blocks) != 1 {
		t.Fatal("blockchain changed after rejected block")
	}
}
