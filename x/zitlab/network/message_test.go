package network

import "testing"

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
				t.Fatalf("Validate() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
