package network

import (
	"encoding/hex"
	"fmt"

	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

const (
	ProtocolVersion = 1

	MessageTypePing          = "ping"
	MessageTypePong          = "pong"
	MessageTypeBlock         = "block"
	MessageTypeBlockAccepted = "block_accepted"
)

type Message struct {
	Version    int          `json:"version"`
	Type       string       `json:"type"`
	FromNodeID string       `json:"from_node_id"`
	Block      *types.Block `json:"block,omitempty"`
}

func (message *Message) Validate() error {
	if message == nil {
		return fmt.Errorf("message is nil")
	}

	if message.Version != ProtocolVersion {
		return fmt.Errorf("unsupported protocol version")
	}

	switch message.Type {
	case MessageTypePing, MessageTypePong, MessageTypeBlockAccepted:
		if message.Block != nil {
			return fmt.Errorf("unexpected block data")
		}
	case MessageTypeBlock:
		if message.Block == nil {
			return fmt.Errorf("block message has no block data")
		}
	default:
		return fmt.Errorf("invalid message type")
	}

	nodeID, err := hex.DecodeString(message.FromNodeID)
	if err != nil || len(nodeID) != 16 {
		return fmt.Errorf("invalid sender node ID")
	}

	return nil
}
