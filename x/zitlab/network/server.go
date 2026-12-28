package network

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/zitlab-network/zitlab/x/zitlab/chain"
	"github.com/zitlab-network/zitlab/x/zitlab/types"
)

const (
	MaxMessageSize           = 64 * 1024
	MaxConcurrentConnections = 100
	ConnectionTimeout        = 5 * time.Second
)

type Server struct {
	Node        *Node
	Blockchain  *chain.Blockchain
	StoragePath string

	connections chan struct{}
	chainMu     sync.Mutex
}

func NewServer(node *Node) (*Server, error) {
	return newServer(node, nil, "")
}

func NewServerWithBlockchain(
	node *Node,
	blockchain *chain.Blockchain,
	storagePath string,
) (*Server, error) {
	if blockchain == nil {
		return nil, fmt.Errorf("blockchain is nil")
	}

	if strings.TrimSpace(storagePath) == "" {
		return nil, fmt.Errorf("storage path is empty")
	}

	if err := blockchain.Validate(); err != nil {
		return nil, fmt.Errorf("invalid blockchain: %w", err)
	}

	return newServer(node, blockchain, storagePath)
}

func newServer(
	node *Node,
	blockchain *chain.Blockchain,
	storagePath string,
) (*Server, error) {
	if node == nil {
		return nil, fmt.Errorf("node is nil")
	}

	if err := node.Validate(); err != nil {
		return nil, err
	}

	return &Server{
		Node:        node,
		Blockchain:  blockchain,
		StoragePath: storagePath,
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

	switch message.Type {
	case MessageTypePing:
		server.sendResponse(conn, Message{
			Version:    ProtocolVersion,
			Type:       MessageTypePong,
			FromNodeID: server.Node.ID,
		})

	case MessageTypeBlock:
		if err := server.acceptBlock(*message.Block); err != nil {
			server.sendResponse(conn, Message{
				Version:    ProtocolVersion,
				Type:       MessageTypeBlockRejected,
				FromNodeID: server.Node.ID,
				Error:      err.Error(),
			})
			return
		}

		server.sendResponse(conn, Message{
			Version:    ProtocolVersion,
			Type:       MessageTypeBlockAccepted,
			FromNodeID: server.Node.ID,
		})
	}
}

func (server *Server) acceptBlock(block types.Block) error {
	if server == nil || server.Blockchain == nil {
		return fmt.Errorf("server blockchain is not configured")
	}

	server.chainMu.Lock()
	defer server.chainMu.Unlock()

	candidate := &chain.Blockchain{
		Blocks: append([]types.Block(nil), server.Blockchain.Blocks...),
	}

	if err := candidate.AddReceivedBlock(block); err != nil {
		return fmt.Errorf("cannot accept received block: %w", err)
	}

	if err := chain.SaveBlockchain(server.StoragePath, candidate); err != nil {
		return fmt.Errorf("cannot persist received block: %w", err)
	}

	server.Blockchain.Blocks = candidate.Blocks

	return nil
}

func (server *Server) sendResponse(conn net.Conn, response Message) {
	data, err := json.Marshal(response)
	if err != nil {
		return
	}

	_, _ = conn.Write(append(data, '\n'))
}
