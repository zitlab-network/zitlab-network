package chain

import (
	"testing"
	"time"

	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

func TestValidateRejectsZeroGenesisTimestamp(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	bc.Blocks[0].Timestamp = time.Time{}

	if err := bc.Validate(); err != ErrInvalidGenesis {
		t.Fatalf("expected ErrInvalidGenesis, got %v", err)
	}
}

func TestValidateRejectsZeroBlockTimestamp(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	block := types.Block{
		Height:       1,
		PreviousHash: bc.Blocks[0].Hash,
		Timestamp:    time.Time{},
	}

	bc.Blocks = append(bc.Blocks, block)

	if err := bc.Validate(); err != ErrInvalidBlock {
		t.Fatalf("expected ErrInvalidBlock, got %v", err)
	}
}

func TestValidateRejectsNilBlockchain(t *testing.T) {
	var bc *Blockchain

	if err := bc.Validate(); err != ErrEmptyChain {
		t.Fatalf("expected ErrEmptyChain, got %v", err)
	}
}
