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

func (bc *Blockchain) AddBlock(transactions []types.Transaction) error {
	if err := bc.Validate(); err != nil {
		return err
	}

	for _, tx := range transactions {
		if err := tx.Validate(); err != nil {
			return err
		}
	}

	previous, err := bc.LatestBlock()
	if err != nil {
		return err
	}

	if transactions == nil {
		transactions = []types.Transaction{}
	}

	block := types.Block{
		Height:       previous.Height + 1,
		PreviousHash: previous.Hash,
		Timestamp:    time.Now().UTC(),
		Transactions: transactions,
	}

	hash, err := block.CalculateHash()
	if err != nil {
		return err
	}

	block.Hash = hash
	bc.Blocks = append(bc.Blocks, block)

	if err := bc.Validate(); err != nil {
		bc.Blocks = bc.Blocks[:len(bc.Blocks)-1]
		return err
	}

	return nil
}
