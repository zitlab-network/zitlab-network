package network

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestSaveAndLoadNodeConfig(t *testing.T) {
	node, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}

	if err := node.AddPeer("127.0.0.1:9001"); err != nil {
		t.Fatal(err)
	}

	config, err := NewNodeConfig(node)
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "node.json")

	if err := SaveNodeConfig(path, config); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadNodeConfig(path)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.NodeID != config.NodeID {
		t.Fatal("Node ID berubah setelah disimpan")
	}

	if loaded.ListenAddress != config.ListenAddress {
		t.Fatal("Listen address berubah setelah disimpan")
	}

	if len(loaded.KnownPeers) != 1 ||
		loaded.KnownPeers[0] != "127.0.0.1:9001" {
		t.Fatal("Daftar peer berubah setelah disimpan")
	}
}

func TestSaveNodeConfigRejectsInvalidConfig(t *testing.T) {
	config := &NodeConfig{
		NodeID:        "id-salah",
		ListenAddress: "127.0.0.1:9000",
		KnownPeers:    []string{},
	}

	path := filepath.Join(t.TempDir(), "node.json")

	if err := SaveNodeConfig(path, config); err == nil {
		t.Fatal("Konfigurasi tidak valid seharusnya ditolak")
	}
}

func TestLoadNodeConfigRejectsInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "node.json")

	if err := os.WriteFile(path, []byte("{json-salah"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadNodeConfig(path); err == nil {
		t.Fatal("JSON tidak valid seharusnya ditolak")
	}
}

func TestNodeFromConfig(t *testing.T) {
	original, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}

	if err := original.AddPeer("127.0.0.1:9001"); err != nil {
		t.Fatal(err)
	}

	config, err := NewNodeConfig(original)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := NodeFromConfig(config)
	if err != nil {
		t.Fatal(err)
	}

	if restored.ID != original.ID {
		t.Fatal("node ID was not preserved")
	}

	if restored.ListenAddress != original.ListenAddress {
		t.Fatal("listen address was not preserved")
	}

	if len(restored.Peers()) != 1 ||
		restored.Peers()[0] != original.Peers()[0] {
		t.Fatal("known peers were not preserved")
	}
}

func TestNodeFromConfigRejectsInvalidConfig(t *testing.T) {
	_, err := NodeFromConfig(&NodeConfig{})
	if err == nil {
		t.Fatal("expected invalid config to be rejected")
	}
}

func TestSaveNodeConfigConcurrent(t *testing.T) {
	node, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}

	config, err := NewNodeConfig(node)
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "node.json")

	const workers = 20

	var wg sync.WaitGroup
	errors := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			if err := SaveNodeConfig(path, config); err != nil {
				errors <- err
			}
		}()
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		t.Error(err)
	}

	loaded, err := LoadNodeConfig(path)
	if err != nil {
		t.Fatalf("Konfigurasi hasil penyimpanan tidak valid: %v", err)
	}

	if loaded.NodeID != config.NodeID {
		t.Fatal("Node ID berubah setelah penyimpanan bersamaan")
	}
}
