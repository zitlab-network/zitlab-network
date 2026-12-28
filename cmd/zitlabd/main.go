package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/zitlab-network/zitlab/x/zitlab/chain"
	"github.com/zitlab-network/zitlab/x/zitlab/network"
)

const (
	dataPath   = "data/zitlab.json"
	configPath = "data/node.json"
	listenAddr = "127.0.0.1:9000"
)

func loadOrCreateNode() (*network.Node, error) {
	config, err := network.LoadNodeConfig(configPath)

	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("gagal memuat konfigurasi node: %w", err)
		}

		node, err := network.NewNode(listenAddr)
		if err != nil {
			return nil, err
		}

		config, err = network.NewNodeConfig(node)
		if err != nil {
			return nil, err
		}

		if err := network.SaveNodeConfig(configPath, config); err != nil {
			return nil, err
		}

		fmt.Println("Konfigurasi node baru berhasil dibuat.")
	} else {
		fmt.Println("Konfigurasi node berhasil dimuat.")
	}

	return network.NodeFromConfig(config)
}

func main() {
	bc, err := chain.LoadBlockchain(dataPath)

	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Fatalf("Gagal memuat blockchain: %v", err)
		}

		bc, err = chain.NewBlockchain()
		if err != nil {
			log.Fatalf("Gagal membuat blockchain: %v", err)
		}

		if err := chain.SaveBlockchain(dataPath, bc); err != nil {
			log.Fatalf("Gagal menyimpan blockchain: %v", err)
		}

		fmt.Println("Blockchain ZITLAB baru berhasil dibuat.")
	} else {
		fmt.Println("Blockchain ZITLAB berhasil dimuat.")
	}

	if err := bc.Validate(); err != nil {
		log.Fatalf("Validasi blockchain gagal: %v", err)
	}

	node, err := loadOrCreateNode()
	if err != nil {
		log.Fatalf("Gagal menyiapkan node: %v", err)
	}

	server, err := network.NewServerWithBlockchain(node, bc, dataPath)
	if err != nil {
		log.Fatalf("Gagal menyiapkan server P2P: %v", err)
	}

	listener, err := net.Listen("tcp", node.ListenAddress)
	if err != nil {
		log.Fatalf("Gagal membuka listener P2P: %v", err)
	}
	defer listener.Close()

	latest, err := bc.LatestBlock()
	if err != nil {
		log.Fatalf("Gagal membaca blok terbaru: %v", err)
	}

	fmt.Println("--------------------------------")
	fmt.Println("          ZITLAB NODE")
	fmt.Println("--------------------------------")
	fmt.Println("Status: AKTIF")
	fmt.Printf("Node ID: %s\n", node.ID)
	fmt.Printf("Alamat: %s\n", node.ListenAddress)
	fmt.Printf("Jumlah peer: %d\n", len(node.KnownPeers))
	fmt.Printf("Jumlah blok: %d\n", len(bc.Blocks))
	fmt.Printf("Tinggi blok terbaru: %d\n", latest.Height)
	fmt.Printf("Hash blok terbaru: %s\n", latest.Hash)
	fmt.Println("Validasi: BERHASIL")
	fmt.Println("Server P2P: BERJALAN")
	fmt.Println("--------------------------------")

	go func() {
		if err := server.Serve(listener); err != nil {
			log.Printf("Server P2P berhenti: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	fmt.Println("Mematikan node ZITLAB...")
}
