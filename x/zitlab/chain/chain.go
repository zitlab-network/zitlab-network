package chain

import (
	"errors"
	"time"

	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

var (
	ErrEmptyChain       = errors.New("blockchain is empty")
	ErrInvalidGenesis   = errors.New("invalid genesis block")
	ErrInvalidBlock     = errors.New("invalid block")
	ErrInvalidBlockHash = errors.New("invalid block hash")
)

type Blockchain struct {
	Blocks []types.Block `json:"blocks"`
}

func NewBlockchain() (*Blockchain, error) {
	genesis := types.Block{
		Height:       0,
		PreviousHash: "GENESIS",
		Timestamp:    time.Now().UTC(),
		Transactions: []types.Transaction{},
	}

	hash, err := genesis.CalculateHash()
	if err != nil {
		return nil, err
	}

	genesis.Hash = hash

	return &Blockchain{
		Blocks: []types.Block{genesis},
	}, nil
}

func (bc *Blockchain) LatestBlock() (types.Block, error) {
	if bc == nil || len(bc.Blocks) == 0 {
		return types.Block{}, ErrEmptyChain
	}

	return bc.Blocks[len(bc.Blocks)-1], nil
}
