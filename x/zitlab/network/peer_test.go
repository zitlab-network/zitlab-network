package network

import "testing"

func TestAddPeer(t *testing.T) {
	node, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}

	if err := node.AddPeer("127.0.0.1:9001"); err != nil {
		t.Fatalf("AddPeer gagal: %v", err)
	}

	if len(node.KnownPeers) != 1 {
		t.Fatalf("Jumlah peer salah: %d", len(node.KnownPeers))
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

	if len(node.KnownPeers) != 0 {
		t.Fatalf("Peer masih tersisa: %d", len(node.KnownPeers))
	}
}
