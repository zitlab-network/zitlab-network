package network

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zitlab-network/zitlab/x/zitlab/chain"
	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

func TestServerRejectsInvalidBlock(t *testing.T) {
	blockchain, err := chain.NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	node, server, storagePath := startBlockReceiver(t, blockchain)

	invalidBlock := types.Block{
		Height:       99,
		PreviousHash: "invalid",
	}

	sender, err := NewNode("127.0.0.1:9010")
	if err != nil {
		t.Fatal(err)
	}

	conn, err := net.DialTimeout("tcp", node.ListenAddress, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))

	request := Message{
		Version:    ProtocolVersion,
		Type:       MessageTypeBlock,
		FromNodeID: sender.ID,
		Block:      &invalidBlock,
	}

	if err := json.NewEncoder(conn).Encode(request); err != nil {
		t.Fatal(err)
	}

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		t.Fatalf("server did not respond: %v", scanner.Err())
	}

	var response Message
	if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
		t.Fatal(err)
	}

	if err := response.Validate(); err != nil {
		t.Fatalf("invalid rejection response: %v", err)
	}

	if response.Type != MessageTypeBlockRejected {
		t.Fatalf("response type = %q, want %q",
			response.Type, MessageTypeBlockRejected)
	}

	if strings.TrimSpace(response.Error) == "" {
		t.Fatal("rejection response has no reason")
	}

	if len(server.Blockchain.Blocks) != 1 {
		t.Fatalf("rejected block changed memory: got %d blocks",
			len(server.Blockchain.Blocks))
	}

	saved, err := chain.LoadBlockchain(storagePath)
	if err != nil {
		t.Fatal(err)
	}

	if len(saved.Blocks) != 1 {
		t.Fatalf("rejected block changed storage: got %d blocks",
			len(saved.Blocks))
	}
}

func TestSendBlockReturnsRejectionReason(t *testing.T) {
	blockchain, err := chain.NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	node, _, _ := startBlockReceiver(t, blockchain)

	sender, err := NewNode("127.0.0.1:9011")
	if err != nil {
		t.Fatal(err)
	}

	invalidBlock := types.Block{
		Height:       99,
		PreviousHash: "invalid",
	}

	err = SendBlock(sender, node.ListenAddress, invalidBlock)
	if err == nil {
		t.Fatal("expected SendBlock to return a rejection error")
	}

	if !strings.Contains(err.Error(), "peer rejected block") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestServerDoesNotUpdateMemoryWhenStorageFails(t *testing.T) {
	receiverChain, err := chain.NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	senderChain, err := chain.NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	if err := senderChain.AddBlock(nil); err != nil {
		t.Fatal(err)
	}

	validBlock := senderChain.Blocks[1]

	node, err := NewNode("127.0.0.1:9012")
	if err != nil {
		t.Fatal(err)
	}

	storagePath := filepath.Join(t.TempDir(), "blocked-storage")

	if err := os.Mkdir(storagePath, 0700); err != nil {
		t.Fatal(err)
	}

	server, err := NewServerWithBlockchain(node, receiverChain, storagePath)
	if err != nil {
		t.Fatal(err)
	}

	err = server.acceptBlock(validBlock)
	if err == nil {
		t.Fatal("expected storage failure")
	}

	if len(server.Blockchain.Blocks) != 1 {
		t.Fatalf("blockchain memory changed: got %d blocks",
			len(server.Blockchain.Blocks))
	}
}
