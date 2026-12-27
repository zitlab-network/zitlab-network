package types

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

func (b Block) CalculateHash() (string, error) {
	data := struct {
		Height       uint64        `json:"height"`
		PreviousHash string        `json:"previous_hash"`
		Timestamp    string        `json:"timestamp"`
		Transactions []Transaction `json:"transactions"`
	}{
		Height:       b.Height,
		PreviousHash: b.PreviousHash,
		Timestamp:    b.Timestamp.UTC().Format("2006-01-02T15:04:05.999999999Z"),
		Transactions: b.Transactions,
	}

	encoded, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}
