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

	if _, port, err := net.SplitHostPort(address); err != nil {
		return fmt.Errorf("invalid peer address: %w", err)
	} else {
		portNumber, err := strconv.Atoi(port)
		if err != nil || portNumber < 1 || portNumber > 65535 {
			return fmt.Errorf("invalid peer port")
		}
	}

	if address == node.ListenAddress {
		return fmt.Errorf("cannot add node as its own peer")
	}

	for _, peer := range node.KnownPeers {
		if peer == address {
			return fmt.Errorf("peer already exists")
		}
	}

	node.KnownPeers = append(node.KnownPeers, address)
	return nil
}

func (node *Node) RemovePeer(address string) bool {
	if node == nil {
		return false
	}

	for i, peer := range node.KnownPeers {
		if peer == address {
			node.KnownPeers = append(
				node.KnownPeers[:i],
				node.KnownPeers[i+1:]...,
			)
			return true
		}
	}

	return false
}
