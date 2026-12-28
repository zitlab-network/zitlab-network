package main

import (
	"fmt"
	"os"

	"github.com/zitlab-network/zitlab/x/zitlab/chain"
	"github.com/zitlab-network/zitlab/x/zitlab/network"
)

func main() {
	// Membaca blockchain asli penerima.
	blockchain, err := chain.LoadBlockchain("data/zitlab.json")
	if err != nil {
		fmt.Println("Gagal membaca blockchain:", err)
		os.Exit(1)
	}

	// Membuat blok baru berdasarkan Genesis Block asli.
	if err := blockchain.AddBlock(nil); err != nil {
		fmt.Println("Gagal membuat blok:", err)
		os.Exit(1)
	}

	block := blockchain.Blocks[len(blockchain.Blocks)-1]

	// Membuat identitas node pengirim.
	sender, err := network.NewNode("127.0.0.1:9001")
	if err != nil {
		fmt.Println("Gagal membuat node pengirim:", err)
		os.Exit(1)
	}

	fmt.Println("ZITLAB BLOCK PROPAGATION TEST")
	fmt.Println("Sender Node ID:", sender.ID)
	fmt.Println("Block Height:", block.Height)
	fmt.Println("Block Hash:", block.Hash)

	// Mengirim blok ke node penerima.
	if err := network.SendBlock(sender, "127.0.0.1:9000", block); err != nil {
		fmt.Println("PENGIRIMAN GAGAL:", err)
		os.Exit(1)
	}

	fmt.Println("BLOCK PROPAGATION BERHASIL!")
	fmt.Println("Penerima mengonfirmasi block_accepted.")
}
