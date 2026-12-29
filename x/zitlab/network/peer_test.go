package network

import (
	"fmt"
	"sync"
	"testing"
)

func TestAddPeer(t *testing.T) {
	node, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}

	if err := node.AddPeer("127.0.0.1:9001"); err != nil {
		t.Fatalf("AddPeer gagal: %v", err)
	}

	if node.PeerCount() != 1 {
		t.Fatalf("Jumlah peer salah: %d", node.PeerCount())
	}
}

func TestAddPeerRejectsDuplicate(t *testing.T) {
	node, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}

	if err := node.AddPeer("127.0.0.1:9001"); err != nil {
		t.Fatal(err)
	}

	if err := node.AddPeer("127.0.0.1:9001"); err == nil {
		t.Fatal("Peer duplikat seharusnya ditolak")
	}
}

func TestAddPeerRejectsSelf(t *testing.T) {
	node, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}

	if err := node.AddPeer("127.0.0.1:9000"); err == nil {
		t.Fatal("Alamat node sendiri seharusnya ditolak")
	}
}

func TestAddPeerRejectsInvalidAddress(t *testing.T) {
	node, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}

	if err := node.AddPeer("alamat-salah"); err == nil {
		t.Fatal("Alamat peer tidak valid seharusnya ditolak")
	}
}

func TestRemovePeer(t *testing.T) {
	node, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}

	if err := node.AddPeer("127.0.0.1:9001"); err != nil {
		t.Fatal(err)
	}

	if !node.RemovePeer("127.0.0.1:9001") {
		t.Fatal("Peer seharusnya berhasil dihapus")
	}

	if node.PeerCount() != 0 {
		t.Fatalf("Peer masih tersisa: %d", node.PeerCount())
	}
}

func TestPeerAccessConcurrent(t *testing.T) {
	node, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}

	const workers = 50

	var wg sync.WaitGroup
	errors := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			address := fmt.Sprintf("127.0.0.1:%d", 10000+i)

			if err := node.AddPeer(address); err != nil {
				errors <- err
				return
			}

			node.Peers()
			node.PeerCount()

			if !node.RemovePeer(address) {
				errors <- fmt.Errorf("gagal menghapus peer %s", address)
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		t.Error(err)
	}

	if node.PeerCount() != 0 {
		t.Fatalf("Seharusnya tidak ada peer tersisa, ditemukan: %d", node.PeerCount())
	}
}

func TestPeersReturnsCopy(t *testing.T) {
	node, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}

	if err := node.AddPeer("127.0.0.1:9001"); err != nil {
		t.Fatal(err)
	}

	peers := node.Peers()
	peers[0] = "127.0.0.1:9999"

	if node.Peers()[0] != "127.0.0.1:9001" {
		t.Fatal("Mengubah salinan peer tidak boleh mengubah daftar asli")
	}
}
