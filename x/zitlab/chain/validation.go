package chain

func (bc *Blockchain) Validate() error {
	if bc == nil || len(bc.Blocks) == 0 {
		return ErrEmptyChain
	}

	genesis := bc.Blocks[0]

	if genesis.Height != 0 || genesis.PreviousHash != "GENESIS" {
		return ErrInvalidGenesis
	}

	if genesis.Timestamp.IsZero() {
		return ErrInvalidGenesis
	}

	genesisHash, err := genesis.CalculateHash()
	if err != nil {
		return err
	}

	if genesis.Hash != genesisHash {
		return ErrInvalidBlockHash
	}

	for i := 1; i < len(bc.Blocks); i++ {
		current := bc.Blocks[i]
		previous := bc.Blocks[i-1]

		if current.Height != uint64(i) {
			return ErrInvalidBlock
		}

		if current.PreviousHash != previous.Hash {
			return ErrInvalidBlock
		}

		if current.Timestamp.IsZero() {
			return ErrInvalidBlock
		}

		calculatedHash, err := current.CalculateHash()
		if err != nil {
			return err
		}

		if current.Hash != calculatedHash {
			return ErrInvalidBlockHash
		}
	}

	// Validate transactions after checking block integrity.
	for _, block := range bc.Blocks {
		for _, tx := range block.Transactions {
			if err := tx.Validate(); err != nil {
				return err
			}
		}
	}

	return nil
}
