package network

import (
	"fmt"
	"net"
	"strconv"
)

func (node *Node) AddPeer(address string) error {
	if node == nil {
		return fmt.Errorf("node is nil")
	}

	if err := node.Validate(); err != nil {
		return err
	}

	_, port, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("invalid peer address: %w", err)
	}

	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return fmt.Errorf("invalid peer port")
	}

	if address == node.ListenAddress {
		return fmt.Errorf("cannot add node as its own peer")
	}

	node.peerMu.Lock()
	defer node.peerMu.Unlock()

	for _, peer := range node.knownPeers {
		if peer == address {
			return fmt.Errorf("peer already exists")
		}
	}

	node.knownPeers = append(node.knownPeers, address)
	return nil
}

func (node *Node) RemovePeer(address string) bool {
	if node == nil {
		return false
	}

	node.peerMu.Lock()
	defer node.peerMu.Unlock()

	for i, peer := range node.knownPeers {
		if peer == address {
			node.knownPeers = append(
				node.knownPeers[:i],
				node.knownPeers[i+1:]...,
			)
			return true
		}
	}

	return false
}
