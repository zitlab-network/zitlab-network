package network

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"time"
)

const (
	MaxMessageSize           = 64 * 1024
	MaxConcurrentConnections = 100
	ConnectionTimeout        = 5 * time.Second
)

type Server struct {
	Node        *Node
	connections chan struct{}
}

func NewServer(node *Node) (*Server, error) {
	if node == nil {
		return nil, fmt.Errorf("node is nil")
	}

	if err := node.Validate(); err != nil {
		return nil, err
	}

	return &Server{
		Node:        node,
		connections: make(chan struct{}, MaxConcurrentConnections),
	}, nil
}

func (server *Server) Serve(listener net.Listener) error {
	if server == nil || server.Node == nil {
		return fmt.Errorf("server is not initialized")
	}

	if listener == nil {
		return fmt.Errorf("listener is nil")
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("failed to accept connection: %w", err)
		}

		select {
		case server.connections <- struct{}{}:
			go func() {
				defer func() { <-server.connections }()
				server.handleConnection(conn)
			}()
		default:
			_ = conn.Close()
		}
	}
}

func (server *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(ConnectionTimeout))

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 1024), MaxMessageSize)

	if !scanner.Scan() {
		return
	}

	var message Message
	if err := json.Unmarshal(scanner.Bytes(), &message); err != nil {
		return
	}

	if err := message.Validate(); err != nil {
		return
	}

	if message.Type != MessageTypePing {
		return
	}

	response := Message{
		Version:    ProtocolVersion,
		Type:       MessageTypePong,
		FromNodeID: server.Node.ID,
	}

	data, err := json.Marshal(response)
	if err != nil {
		return
	}

	_, _ = conn.Write(append(data, '\n'))
}
