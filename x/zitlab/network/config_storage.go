package network

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func SaveNodeConfig(path string, config *NodeConfig) error {
	if path == "" {
		return fmt.Errorf("config path is empty")
	}

	if err := config.Validate(); err != nil {
		return err
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot encode node config: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("cannot create config directory: %w", err)
	}

	tempPath := path + ".tmp"

	if err := os.WriteFile(tempPath, data, 0600); err != nil {
		return fmt.Errorf("cannot write node config: %w", err)
	}

	if err := os.Rename(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("cannot save node config: %w", err)
	}

	return nil
}

func LoadNodeConfig(path string) (*NodeConfig, error) {
	if path == "" {
		return nil, fmt.Errorf("config path is empty")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read node config: %w", err)
	}

	var config NodeConfig

	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("cannot decode node config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid node config: %w", err)
	}

	return &config, nil
}
