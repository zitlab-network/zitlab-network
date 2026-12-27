package types

import (
	"errors"
	"testing"
	"time"
)

func validTestTransaction() Transaction {
	return Transaction{
		ID:        "0123456789abcdef0123456789abcdef",
		From:      "alice",
		To:        "bob",
		Amount:    100,
		Timestamp: time.Now().UTC(),
	}
}

func TestTransactionValidate(t *testing.T) {
	tx := validTestTransaction()

	if err := tx.Validate(); err != nil {
		t.Fatalf("valid transaction rejected: %v", err)
	}
}

func TestTransactionValidateInvalidCases(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Transaction)
		want error
	}{
		{
			name: "empty ID",
			edit: func(tx *Transaction) { tx.ID = "" },
			want: ErrInvalidTransactionID,
		},
		{
			name: "invalid ID",
			edit: func(tx *Transaction) { tx.ID = "not-a-valid-id" },
			want: ErrInvalidTransactionID,
		},
		{
			name: "empty sender",
			edit: func(tx *Transaction) { tx.From = " " },
			want: ErrEmptyTransactionSender,
		},
		{
			name: "empty recipient",
			edit: func(tx *Transaction) { tx.To = "" },
			want: ErrEmptyTransactionRecipient,
		},
		{
			name: "zero amount",
			edit: func(tx *Transaction) { tx.Amount = 0 },
			want: ErrInvalidTransactionAmount,
		},
		{
			name: "empty timestamp",
			edit: func(tx *Transaction) { tx.Timestamp = time.Time{} },
			want: ErrInvalidTransactionTimestamp,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tx := validTestTransaction()
			test.edit(&tx)

			err := tx.Validate()

			if !errors.Is(err, test.want) {
				t.Errorf("expected %v, got %v", test.want, err)
			}
		})
	}
}
