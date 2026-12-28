package network

import "testing"

func TestNewNode(t *testing.T) {
	node, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatalf("NewNode gagal: %v", err)
	}

	if err := node.Validate(); err != nil {
		t.Fatalf("Node tidak valid: %v", err)
	}

	if len(node.ID) != 32 {
		t.Fatalf("Panjang ID salah: %d", len(node.ID))
	}

	if node.ListenAddress != "127.0.0.1:9000" {
		t.Fatalf("Alamat node salah: %s", node.ListenAddress)
	}
}

func TestNodeIDsAreUnique(t *testing.T) {
	first, err := NewNode("127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}

	second, err := NewNode("127.0.0.1:9001")
	if err != nil {
		t.Fatal(err)
	}

	if first.ID == second.ID {
		t.Fatal("ID kedua node tidak boleh sama")
	}
}

func TestNewNodeRejectsInvalidAddress(t *testing.T) {
	_, err := NewNode("alamat-salah")
	if err == nil {
		t.Fatal("NewNode seharusnya menolak alamat yang tidak valid")
	}
}
