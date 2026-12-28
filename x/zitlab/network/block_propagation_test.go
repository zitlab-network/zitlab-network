package network

import (
	"net"
	"path/filepath"
	"testing"

	"github.com/zitlab-network/zitlab/x/zitlab/chain"
	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

func startBlockReceiver(
	t *testing.T,
	blockchain *chain.Blockchain,
) (*Node, *Server, string) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start listener: %v", err)
	}

	t.Cleanup(func() {
		_ = listener.Close()
	})

	node, err := NewNode(listener.Addr().String())
	if err != nil {
		t.Fatalf("failed to create receiver node: %v", err)
	}

	storagePath := filepath.Join(t.TempDir(), "zitlab.json")

	if err := chain.SaveBlockchain(storagePath, blockchain); err != nil {
		t.Fatalf("failed to save initial blockchain: %v", err)
	}

	server, err := NewServerWithBlockchain(node, blockchain, storagePath)
	if err != nil {
		t.Fatalf("failed to create receiver server: %v", err)
	}

	go func() {
		_ = server.Serve(listener)
	}()

	return node, server, storagePath
}

func createSenderBlockchain(t *testing.T) *chain.Blockchain {
	t.Helper()

	blockchain, err := chain.NewBlockchain()
	if err != nil {
		t.Fatalf("failed to create blockchain: %v", err)
	}

	if err := blockchain.AddBlock(nil); err != nil {
		t.Fatalf("failed to create block: %v", err)
	}

	return blockchain
}

func TestSendBlock(t *testing.T) {
	senderChain := createSenderBlockchain(t)

	receiverChain := &chain.Blockchain{
		Blocks: append(
			[]types.Block(nil),
			senderChain.Blocks[:1]...,
		),
	}

	_, receiver, storagePath := startBlockReceiver(t, receiverChain)

	sender, err := NewNode("127.0.0.1:9001")
	if err != nil {
		t.Fatal(err)
	}

	block := senderChain.Blocks[1]

	if err := SendBlock(sender, receiver.Node.ListenAddress, block); err != nil {
		t.Fatalf("failed to send block: %v", err)
	}

	if len(receiver.Blockchain.Blocks) != 2 {
		t.Fatalf("expected 2 blocks in receiver memory, got %d",
			len(receiver.Blockchain.Blocks))
	}

	saved, err := chain.LoadBlockchain(storagePath)
	if err != nil {
		t.Fatalf("failed to load saved blockchain: %v", err)
	}

	if len(saved.Blocks) != 2 {
		t.Fatalf("expected 2 saved blocks, got %d", len(saved.Blocks))
	}
}

func TestBroadcastBlock(t *testing.T) {
	senderChain := createSenderBlockchain(t)

	receiver1Chain := &chain.Blockchain{
		Blocks: append([]types.Block(nil), senderChain.Blocks[:1]...),
	}

	receiver2Chain := &chain.Blockchain{
		Blocks: append([]types.Block(nil), senderChain.Blocks[:1]...),
	}

	_, receiver1, storage1 := startBlockReceiver(t, receiver1Chain)
	_, receiver2, storage2 := startBlockReceiver(t, receiver2Chain)

	sender, err := NewNode("127.0.0.1:9002")
	if err != nil {
		t.Fatal(err)
	}

	if err := sender.AddPeer(receiver1.Node.ListenAddress); err != nil {
		t.Fatal(err)
	}

	if err := sender.AddPeer(receiver2.Node.ListenAddress); err != nil {
		t.Fatal(err)
	}

	block := senderChain.Blocks[1]

	if err := BroadcastBlock(sender, block); err != nil {
		t.Fatalf("failed to broadcast block: %v", err)
	}

	receivers := []struct {
		name        string
		server      *Server
		storagePath string
	}{
		{"receiver 1", receiver1, storage1},
		{"receiver 2", receiver2, storage2},
	}

	for _, receiver := range receivers {
		t.Run(receiver.name, func(t *testing.T) {
			if len(receiver.server.Blockchain.Blocks) != 2 {
				t.Fatalf("expected 2 blocks in memory, got %d",
					len(receiver.server.Blockchain.Blocks))
			}

			saved, err := chain.LoadBlockchain(receiver.storagePath)
			if err != nil {
				t.Fatalf("failed to load blockchain: %v", err)
			}

			if len(saved.Blocks) != 2 {
				t.Fatalf("expected 2 saved blocks, got %d", len(saved.Blocks))
			}

			if saved.Blocks[1].Hash != block.Hash {
				t.Fatalf("block hash mismatch: got %s, expected %s",
					saved.Blocks[1].Hash, block.Hash)
			}
		})
	}
}
