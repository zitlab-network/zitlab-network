package network

import (
	"bufio"
	"encoding/json"
	"net"
	"testing"
	"time"
)

func TestServerRespondsToPing(t *testing.T) {
	node, err := NewNode("127.0.0.1:9001")
	if err != nil {
		t.Fatal(err)
	}

	server, err := NewServer(node)
	if err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	defer listener.Close()

	go func() {
		_ = server.Serve(listener)
	}()

	conn, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))

	clientNode, err := NewNode("127.0.0.1:9002")
	if err != nil {
		t.Fatal(err)
	}

	request := Message{
		Version:    ProtocolVersion,
		Type:       MessageTypePing,
		FromNodeID: clientNode.ID,
	}

	data, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := conn.Write(append(data, '\n')); err != nil {
		t.Fatal(err)
	}

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		t.Fatalf("server did not respond: %v", scanner.Err())
	}

	var response Message
	if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
		t.Fatal(err)
	}

	if err := response.Validate(); err != nil {
		t.Fatalf("invalid server response: %v", err)
	}

	if response.Type != MessageTypePong {
		t.Fatalf("response type = %q, want %q", response.Type, MessageTypePong)
	}

	if response.FromNodeID != node.ID {
		t.Fatalf("response sender = %q, want %q", response.FromNodeID, node.ID)
	}
}

func TestPingFunction(t *testing.T) {
	serverNode, err := NewNode("127.0.0.1:9003")
	if err != nil {
		t.Fatal(err)
	}

	server, err := NewServer(serverNode)
	if err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	go func() {
		_ = server.Serve(listener)
	}()

	clientNode, err := NewNode("127.0.0.1:9004")
	if err != nil {
		t.Fatal(err)
	}

	response, err := Ping(clientNode, listener.Addr().String())
	if err != nil {
		t.Fatalf("Ping() failed: %v", err)
	}

	if response.Type != MessageTypePong {
		t.Fatalf("response type = %q, want %q", response.Type, MessageTypePong)
	}

	if response.FromNodeID != serverNode.ID {
		t.Fatalf("response sender = %q, want %q", response.FromNodeID, serverNode.ID)
	}
}

func TestServerRejectsInvalidJSON(t *testing.T) {
	node, err := NewNode("127.0.0.1:9005")
	if err != nil {
		t.Fatal(err)
	}

	server, err := NewServer(node)
	if err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	go func() {
		_ = server.Serve(listener)
	}()

	conn, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))

	if _, err := conn.Write([]byte("{invalid-json}\n")); err != nil {
		t.Fatal(err)
	}

	if _, err := bufio.NewReader(conn).ReadString('\n'); err == nil {
		t.Fatal("server should not respond to invalid JSON")
	}
}

func TestServerRejectsOversizedMessage(t *testing.T) {
	node, err := NewNode("127.0.0.1:9006")
	if err != nil {
		t.Fatal(err)
	}

	server, err := NewServer(node)
	if err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	go func() {
		_ = server.Serve(listener)
	}()

	conn, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))

	oversizedMessage := make([]byte, MaxMessageSize+1)
	for i := range oversizedMessage {
		oversizedMessage[i] = 'A'
	}
	oversizedMessage[len(oversizedMessage)-1] = '\n'

	if _, err := conn.Write(oversizedMessage); err != nil {
		t.Fatal(err)
	}

	if _, err := bufio.NewReader(conn).ReadString('\n'); err == nil {
		t.Fatal("server should not respond to oversized message")
	}
}

func TestServerStopsWhenListenerCloses(t *testing.T) {
	node, err := NewNode("127.0.0.1:9007")
	if err != nil {
		t.Fatal(err)
	}

	server, err := NewServer(node)
	if err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	result := make(chan error, 1)

	go func() {
		result <- server.Serve(listener)
	}()

	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-result:
		if err == nil {
			t.Fatal("expected an error when listener closes")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not stop after listener closed")
	}
}
