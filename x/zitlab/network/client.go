package network

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

func Ping(node *Node, address string) (*Message, error) {
	if node == nil {
		return nil, fmt.Errorf("node is nil")
	}

	if err := node.Validate(); err != nil {
		return nil, err
	}

	conn, err := net.DialTimeout("tcp", address, ConnectionTimeout)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to peer: %w", err)
	}
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(ConnectionTimeout)); err != nil {
		return nil, fmt.Errorf("failed to set connection deadline: %w", err)
	}

	request := Message{
		Version:    ProtocolVersion,
		Type:       MessageTypePing,
		FromNodeID: node.ID,
	}

	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return nil, fmt.Errorf("failed to send ping: %w", err)
	}

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 1024), MaxMessageSize)

	if !scanner.Scan() {
		return nil, fmt.Errorf("failed to receive pong: %w", scanner.Err())
	}

	var response Message
	if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
		return nil, fmt.Errorf("invalid peer response: %w", err)
	}

	if err := response.Validate(); err != nil {
		return nil, fmt.Errorf("invalid peer message: %w", err)
	}

	if response.Type != MessageTypePong {
		return nil, fmt.Errorf("unexpected response type: %s", response.Type)
	}

	return &response, nil
}

func SendBlock(node *Node, address string, block types.Block) error {
	if node == nil {
		return fmt.Errorf("node is nil")
	}

	if err := node.Validate(); err != nil {
		return err
	}

	if address == "" {
		return fmt.Errorf("peer address is empty")
	}

	request := Message{
		Version:    ProtocolVersion,
		Type:       MessageTypeBlock,
		FromNodeID: node.ID,
		Block:      &block,
	}

	if err := request.Validate(); err != nil {
		return fmt.Errorf("invalid block message: %w", err)
	}

	conn, err := net.DialTimeout("tcp", address, ConnectionTimeout)
	if err != nil {
		return fmt.Errorf("failed to connect to peer: %w", err)
	}
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(ConnectionTimeout)); err != nil {
		return fmt.Errorf("failed to set connection deadline: %w", err)
	}

	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return fmt.Errorf("failed to send block: %w", err)
	}

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 1024), MaxMessageSize)

	if !scanner.Scan() {
		return fmt.Errorf("failed to receive block confirmation: %w", scanner.Err())
	}

	var response Message
	if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
		return fmt.Errorf("invalid peer response: %w", err)
	}

	if err := response.Validate(); err != nil {
		return fmt.Errorf("invalid peer message: %w", err)
	}

	switch response.Type {
	case MessageTypeBlockAccepted:
		return nil

	case MessageTypeBlockRejected:
		return fmt.Errorf("peer rejected block: %s", response.Error)

	default:
		return fmt.Errorf("unexpected response type: %s", response.Type)
	}
}

func BroadcastBlock(node *Node, block types.Block) error {
	if node == nil {
		return fmt.Errorf("node is nil")
	}

	if err := node.Validate(); err != nil {
		return err
	}

	if len(node.KnownPeers) == 0 {
		return fmt.Errorf("no known peers available")
	}

	var failures []error

	for _, peer := range node.KnownPeers {
		if err := SendBlock(node, peer, block); err != nil {
			failures = append(
				failures,
				fmt.Errorf("peer %s: %w", peer, err),
			)
		}
	}

	return errors.Join(failures...)
}
