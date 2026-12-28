package chain

import (
	"math"

	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

func (bc *Blockchain) AddReceivedBlock(block types.Block) error {
	if err := bc.Validate(); err != nil {
		return err
	}

	previous, err := bc.LatestBlock()
	if err != nil {
		return err
	}

	if previous.Height == math.MaxUint64 {
		return ErrInvalidBlock
	}

	if block.Height != previous.Height+1 {
		return ErrInvalidBlock
	}

	if block.PreviousHash != previous.Hash {
		return ErrInvalidBlock
	}

	if block.Timestamp.IsZero() {
		return ErrInvalidBlock
	}

	block.Timestamp = block.Timestamp.UTC()

	for _, tx := range block.Transactions {
		if err := tx.Validate(); err != nil {
			return err
		}
	}

	calculatedHash, err := block.CalculateHash()
	if err != nil {
		return err
	}

	if block.Hash != calculatedHash {
		return ErrInvalidBlockHash
	}

	transactions := make([]types.Transaction, len(block.Transactions))
	copy(transactions, block.Transactions)
	block.Transactions = transactions

	bc.Blocks = append(bc.Blocks, block)

	if err := bc.Validate(); err != nil {
		bc.Blocks = bc.Blocks[:len(bc.Blocks)-1]
		return err
	}

	return nil
}
