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

	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("cannot create config directory: %w", err)
	}

	tempFile, err := os.CreateTemp(dir, ".node-config-*.tmp")
	if err != nil {
		return fmt.Errorf("cannot create temporary config file: %w", err)
	}

	tempPath := tempFile.Name()

	defer os.Remove(tempPath)

	if err := tempFile.Chmod(0600); err != nil {
		tempFile.Close()
		return fmt.Errorf("cannot set config permissions: %w", err)
	}

	if _, err := tempFile.Write(data); err != nil {
		tempFile.Close()
		return fmt.Errorf("cannot write node config: %w", err)
	}

	if err := tempFile.Sync(); err != nil {
		tempFile.Close()
		return fmt.Errorf("cannot sync node config: %w", err)
	}

	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("cannot close node config: %w", err)
	}

	if err := os.Rename(tempPath, path); err != nil {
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
