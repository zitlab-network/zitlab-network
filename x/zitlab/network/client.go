package network

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"time"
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
