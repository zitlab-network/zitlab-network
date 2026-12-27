package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/zitlab-network/zitlab/x/zitlab/chain"
)

const dataPath = "data/zitlab.json"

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

	latest, err := bc.LatestBlock()
	if err != nil {
		log.Fatalf("Gagal membaca blok terbaru: %v", err)
	}

	fmt.Println("--------------------------------")
	fmt.Println("       ZITLAB NODE")
	fmt.Println("--------------------------------")
	fmt.Println("Status: AKTIF")
	fmt.Printf("Jumlah blok: %d\n", len(bc.Blocks))
	fmt.Printf("Tinggi blok terbaru: %d\n", latest.Height)
	fmt.Printf("Hash blok terbaru: %s\n", latest.Hash)
	fmt.Println("Validasi: BERHASIL")
	fmt.Println("--------------------------------")
}
