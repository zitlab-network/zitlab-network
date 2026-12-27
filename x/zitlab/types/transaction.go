package types

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

func NewTransaction(from, to string, amount uint64) (Transaction, error) {
	idBytes := make([]byte, 16)

	if _, err := rand.Read(idBytes); err != nil {
		return Transaction{}, err
	}

	return Transaction{
		ID:        hex.EncodeToString(idBytes),
		From:      from,
		To:        to,
		Amount:    amount,
		Timestamp: time.Now().UTC(),
	}, nil
}
