package models

import (
	"GoLedger/pkg/accounts"
	"GoLedger/pkg/assets"
	"GoLedger/pkg/numbers"
	"errors"
	"math/big"
)

// Posting represents a single transfer of assets from a source to a destination account.
// It is the atomic unit of a double-entry transaction.
type Posting struct {
	Source      string   `json:"source"`
	Destination string   `json:"destination"`
	Amount      *big.Int `json:"amount"`
	Asset       string   `json:"asset"`
}

func NewPosting(source string, destination string, asset string, amount *big.Int) Posting {
	return Posting{
		Source:      source,
		Destination: destination,
		Amount:      amount,
		Asset:       asset,
	}
}

// Postings is a slice of Posting that represents a complete transaction
// (all postings must balance to zero for a valid transaction).
type Postings []Posting

func (p Postings) Validate() (int, error) {
	for i, p := range p {
		if p.Amount == nil {
			return i, errors.New("no amount defined")
		}
		if p.Amount.Cmp(numbers.Zero) < 0 {
			return i, errors.New("negative amount")
		}
		if !accounts.ValidateAddress(p.Source) {
			return i, errors.New("invalid source address")
		}
		if !accounts.ValidateAddress(p.Destination) {
			return i, errors.New("invalid destination address")
		}
		if !assets.IsValid(p.Asset) {
			return i, errors.New("invalid asset")
		}
	}

	return 0, nil
}
