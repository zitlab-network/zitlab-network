package network

import (
	"encoding/hex"
	"fmt"
)

const (
	ProtocolVersion = 1

	MessageTypePing = "ping"
	MessageTypePong = "pong"
)

type Message struct {
	Version    int    `json:"version"`
	Type       string `json:"type"`
	FromNodeID string `json:"from_node_id"`
}

func (message *Message) Validate() error {
	if message == nil {
		return fmt.Errorf("message is nil")
	}

	if message.Version != ProtocolVersion {
		return fmt.Errorf("unsupported protocol version")
	}

	if message.Type != MessageTypePing && message.Type != MessageTypePong {
		return fmt.Errorf("invalid message type")
	}

	nodeID, err := hex.DecodeString(message.FromNodeID)
	if err != nil || len(nodeID) != 16 {
		return fmt.Errorf("invalid sender node ID")
	}

	return nil
}
