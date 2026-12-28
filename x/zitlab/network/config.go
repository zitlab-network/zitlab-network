package network

import "fmt"

type NodeConfig struct {
	NodeID        string   `json:"node_id"`
	ListenAddress string   `json:"listen_address"`
	KnownPeers    []string `json:"known_peers"`
}

func NewNodeConfig(node *Node) (*NodeConfig, error) {
	if node == nil {
		return nil, fmt.Errorf("node is nil")
	}

	if err := node.Validate(); err != nil {
		return nil, err
	}

	return &NodeConfig{
		NodeID:        node.ID,
		ListenAddress: node.ListenAddress,
		KnownPeers:    append([]string{}, node.KnownPeers...),
	}, nil
}

func (config *NodeConfig) Validate() error {
	if config == nil {
		return fmt.Errorf("config is nil")
	}

	node := &Node{
		ID:            config.NodeID,
		ListenAddress: config.ListenAddress,
		KnownPeers:    []string{},
	}

	if err := node.Validate(); err != nil {
		return err
	}

	for _, peer := range config.KnownPeers {
		if err := node.AddPeer(peer); err != nil {
			return err
		}
	}

	return nil
}

func NodeFromConfig(config *NodeConfig) (*Node, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &Node{
		ID:            config.NodeID,
		ListenAddress: config.ListenAddress,
		KnownPeers:    append([]string{}, config.KnownPeers...),
	}, nil
}
