package chain

import (
	"testing"
	"time"

	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

func TestValidateNewBlockchain(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	if err := bc.Validate(); err != nil {
		t.Fatalf("valid blockchain rejected: %v", err)
	}
}

func TestValidateEmptyChain(t *testing.T) {
	bc := &Blockchain{}

	if err := bc.Validate(); err != ErrEmptyChain {
		t.Errorf("expected ErrEmptyChain, got %v", err)
	}
}

func TestValidateInvalidGenesis(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	bc.Blocks[0].PreviousHash = "INVALID"

	if err := bc.Validate(); err != ErrInvalidGenesis {
		t.Errorf("expected ErrInvalidGenesis, got %v", err)
	}
}

func TestValidateInvalidGenesisHash(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	bc.Blocks[0].Hash = "INVALID"

	if err := bc.Validate(); err != ErrInvalidBlockHash {
		t.Errorf("expected ErrInvalidBlockHash, got %v", err)
	}
}

func TestValidateInvalidBlockHeight(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	bc.Blocks = append(bc.Blocks, types.Block{
		Height:       2,
		PreviousHash: bc.Blocks[0].Hash,
		Timestamp:    time.Now().UTC(),
		Transactions: []types.Transaction{},
	})

	if err := bc.Validate(); err != ErrInvalidBlock {
		t.Errorf("expected ErrInvalidBlock, got %v", err)
	}
}

func TestValidateInvalidPreviousHash(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	block := types.Block{
		Height:       1,
		PreviousHash: "INVALID",
		Timestamp:    time.Now().UTC(),
		Transactions: []types.Transaction{},
	}

	hash, err := block.CalculateHash()
	if err != nil {
		t.Fatal(err)
	}
	block.Hash = hash

	bc.Blocks = append(bc.Blocks, block)

	if err := bc.Validate(); err != ErrInvalidBlock {
		t.Errorf("expected ErrInvalidBlock, got %v", err)
	}
}

func TestValidateTamperedBlockData(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	block := types.Block{
		Height:       1,
		PreviousHash: bc.Blocks[0].Hash,
		Timestamp:    time.Now().UTC(),
		Transactions: []types.Transaction{
			{
				ID:        "tx-1",
				From:      "Alice",
				To:        "Bob",
				Amount:    10,
				Timestamp: time.Now().UTC(),
			},
		},
	}

	hash, err := block.CalculateHash()
	if err != nil {
		t.Fatal(err)
	}
	block.Hash = hash

	bc.Blocks = append(bc.Blocks, block)

	bc.Blocks[1].Transactions[0].Amount = 20

	if err := bc.Validate(); err != ErrInvalidBlockHash {
		t.Errorf("expected ErrInvalidBlockHash, got %v", err)
	}
}

func TestValidateRejectsInvalidTransactionInBlock(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	block := types.Block{
		Height:       1,
		PreviousHash: bc.Blocks[0].Hash,
		Timestamp:    time.Now().UTC(),
		Transactions: []types.Transaction{
			{
				ID:        "0123456789abcdef0123456789abcdef",
				From:      "Alice",
				To:        "Bob",
				Amount:    0,
				Timestamp: time.Now().UTC(),
			},
		},
	}

	hash, err := block.CalculateHash()
	if err != nil {
		t.Fatal(err)
	}
	block.Hash = hash

	bc.Blocks = append(bc.Blocks, block)

	if err := bc.Validate(); err != types.ErrInvalidTransactionAmount {
		t.Fatalf("expected ErrInvalidTransactionAmount, got %v", err)
	}
}
