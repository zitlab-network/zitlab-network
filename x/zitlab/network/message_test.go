package network

import (
	"testing"

	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

func TestMessageValidate(t *testing.T) {
	node, err := NewNode("127.0.0.1:9001")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		message *Message
		wantErr bool
	}{
		{
			name: "valid ping",
			message: &Message{
				Version:    ProtocolVersion,
				Type:       MessageTypePing,
				FromNodeID: node.ID,
			},
		},
		{
			name: "valid pong",
			message: &Message{
				Version:    ProtocolVersion,
				Type:       MessageTypePong,
				FromNodeID: node.ID,
			},
		},
		{
			name: "valid block accepted",
			message: &Message{
				Version:    ProtocolVersion,
				Type:       MessageTypeBlockAccepted,
				FromNodeID: node.ID,
			},
		},
		{
			name: "valid block rejected",
			message: &Message{
				Version:    ProtocolVersion,
				Type:       MessageTypeBlockRejected,
				FromNodeID: node.ID,
				Error:      "invalid block hash",
			},
		},
		{
			name: "valid block message",
			message: &Message{
				Version:    ProtocolVersion,
				Type:       MessageTypeBlock,
				FromNodeID: node.ID,
				Block:      &types.Block{},
			},
		},
		{
			name: "block rejected without reason",
			message: &Message{
				Version:    ProtocolVersion,
				Type:       MessageTypeBlockRejected,
				FromNodeID: node.ID,
			},
			wantErr: true,
		},
		{
			name: "block rejected with whitespace reason",
			message: &Message{
				Version:    ProtocolVersion,
				Type:       MessageTypeBlockRejected,
				FromNodeID: node.ID,
				Error:      "   ",
			},
			wantErr: true,
		},
		{
			name: "block rejected with unexpected block",
			message: &Message{
				Version:    ProtocolVersion,
				Type:       MessageTypeBlockRejected,
				FromNodeID: node.ID,
				Error:      "invalid block",
				Block:      &types.Block{},
			},
			wantErr: true,
		},
		{
			name: "ping with unexpected error",
			message: &Message{
				Version:    ProtocolVersion,
				Type:       MessageTypePing,
				FromNodeID: node.ID,
				Error:      "unexpected",
			},
			wantErr: true,
		},
		{
			name: "invalid version",
			message: &Message{
				Version:    99,
				Type:       MessageTypePing,
				FromNodeID: node.ID,
			},
			wantErr: true,
		},
		{
			name: "invalid message type",
			message: &Message{
				Version:    ProtocolVersion,
				Type:       "unknown",
				FromNodeID: node.ID,
			},
			wantErr: true,
		},
		{
			name: "invalid sender ID",
			message: &Message{
				Version:    ProtocolVersion,
				Type:       MessageTypePing,
				FromNodeID: "invalid",
			},
			wantErr: true,
		},
		{
			name:    "nil message",
			message: nil,
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.message.Validate()

			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v",
					err, test.wantErr)
			}
		})
	}
}
