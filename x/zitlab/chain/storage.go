package chain

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func SaveBlockchain(path string, bc *Blockchain) error {
	if bc == nil {
		return ErrEmptyChain
	}

	if err := bc.Validate(); err != nil {
		return fmt.Errorf("cannot save invalid blockchain: %w", err)
	}

	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("cannot create storage directory: %w", err)
	}

	data, err := json.MarshalIndent(bc, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot encode blockchain: %w", err)
	}

	tempFile, err := os.CreateTemp(dir, ".zitlab-*.tmp")
	if err != nil {
		return fmt.Errorf("cannot create temporary file: %w", err)
	}

	tempPath := tempFile.Name()
	defer os.Remove(tempPath)

	if err := tempFile.Chmod(0600); err != nil {
		tempFile.Close()
		return fmt.Errorf("cannot set file permissions: %w", err)
	}

	if _, err := tempFile.Write(data); err != nil {
		tempFile.Close()
		return fmt.Errorf("cannot write blockchain: %w", err)
	}

	if err := tempFile.Sync(); err != nil {
		tempFile.Close()
		return fmt.Errorf("cannot sync blockchain file: %w", err)
	}

	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("cannot close temporary file: %w", err)
	}

	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("cannot save blockchain file: %w", err)
	}

	return nil
}

func LoadBlockchain(path string) (*Blockchain, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read blockchain file: %w", err)
	}

	var bc Blockchain

	if err := json.Unmarshal(data, &bc); err != nil {
		return nil, fmt.Errorf("cannot decode blockchain: %w", err)
	}

	if err := bc.Validate(); err != nil {
		return nil, fmt.Errorf("loaded blockchain is invalid: %w", err)
	}

	return &bc, nil
}
