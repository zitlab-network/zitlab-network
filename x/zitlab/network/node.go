package network

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"strconv"
	"sync"
)

type Node struct {
	ID            string `json:"node_id"`
	ListenAddress string `json:"listen_address"`
	knownPeers    []string

	peerMu sync.RWMutex
}

func NewNode(listenAddress string) (*Node, error) {
	randomID := make([]byte, 16)

	if _, err := rand.Read(randomID); err != nil {
		return nil, fmt.Errorf("cannot generate node ID: %w", err)
	}

	node := &Node{
		ID:            hex.EncodeToString(randomID),
		ListenAddress: listenAddress,
		knownPeers:    []string{},
	}

	if err := node.Validate(); err != nil {
		return nil, err
	}

	return node, nil
}

func (node *Node) Validate() error {
	if node == nil {
		return fmt.Errorf("node is nil")
	}

	id, err := hex.DecodeString(node.ID)
	if err != nil || len(id) != 16 {
		return fmt.Errorf("invalid node ID")
	}

	_, port, err := net.SplitHostPort(node.ListenAddress)
	if err != nil {
		return fmt.Errorf("invalid listen address: %w", err)
	}

	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return fmt.Errorf("invalid node port")
	}

	return nil
}

// Peers returns a safe copy of the known peer list.
func (node *Node) Peers() []string {
	if node == nil {
		return nil
	}

	node.peerMu.RLock()
	defer node.peerMu.RUnlock()

	return append([]string{}, node.knownPeers...)
}

// PeerCount returns the number of known peers safely.
func (node *Node) PeerCount() int {
	if node == nil {
		return 0
	}

	node.peerMu.RLock()
	defer node.peerMu.RUnlock()

	return len(node.knownPeers)
}
