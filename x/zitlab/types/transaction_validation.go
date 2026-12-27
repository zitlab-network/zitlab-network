package types

import (
	"encoding/hex"
	"errors"
	"strings"
)

var (
	ErrInvalidTransactionID        = errors.New("invalid transaction ID")
	ErrEmptyTransactionSender      = errors.New("transaction sender is empty")
	ErrEmptyTransactionRecipient   = errors.New("transaction recipient is empty")
	ErrInvalidTransactionAmount    = errors.New("transaction amount must be greater than zero")
	ErrInvalidTransactionTimestamp = errors.New("transaction timestamp is empty")
)

func (tx Transaction) Validate() error {
	if len(tx.ID) != 32 {
		return ErrInvalidTransactionID
	}

	idBytes, err := hex.DecodeString(tx.ID)
	if err != nil || len(idBytes) != 16 {
		return ErrInvalidTransactionID
	}

	if strings.TrimSpace(tx.From) == "" {
		return ErrEmptyTransactionSender
	}

	if strings.TrimSpace(tx.To) == "" {
		return ErrEmptyTransactionRecipient
	}

	if tx.Amount == 0 {
		return ErrInvalidTransactionAmount
	}

	if tx.Timestamp.IsZero() {
		return ErrInvalidTransactionTimestamp
	}

	return nil
}
