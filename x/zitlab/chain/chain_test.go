package chain

import "testing"

func TestNewBlockchain(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatalf("failed to create blockchain: %v", err)
	}

	if len(bc.Blocks) != 1 {
		t.Fatalf("expected 1 genesis block, got %d", len(bc.Blocks))
	}

	genesis := bc.Blocks[0]

	if genesis.Height != 0 {
		t.Errorf("expected genesis height 0, got %d", genesis.Height)
	}

	if genesis.PreviousHash != "GENESIS" {
		t.Errorf("invalid genesis previous hash")
	}

	if genesis.Hash == "" {
		t.Error("genesis hash is empty")
	}
}

func TestLatestBlock(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	latest, err := bc.LatestBlock()
	if err != nil {
		t.Fatal(err)
	}

	if latest.Height != 0 {
		t.Errorf("expected height 0, got %d", latest.Height)
	}
}

func TestLatestBlockEmptyChain(t *testing.T) {
	bc := &Blockchain{}

	_, err := bc.LatestBlock()
	if err != ErrEmptyChain {
		t.Errorf("expected ErrEmptyChain, got %v", err)
	}
}
