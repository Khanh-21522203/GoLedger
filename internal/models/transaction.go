package models

import (
	"slices"
	"sort"

	"github.com/formancehq/go-libs/v3/metadata"
	"github.com/formancehq/go-libs/v3/time"
	"github.com/uptrace/bun"
)

// Transactions is a wrapper for a list of TransactionData used in API responses.
type Transactions struct {
	Transactions []TransactionData `json:"transactions"`
}

// TransactionData represents the user-facing transaction data without computed fields.
// This is the structure used in requests and responses to/from clients.
type TransactionData struct {
	Postings  Postings          `json:"postings" bun:"postings,type:jsonb"`
	Metadata  metadata.Metadata `json:"metadata" bun:"metadata,type:jsonb,default:'{}'"`
	Timestamp time.Time         `json:"timestamp" bun:"timestamp,type:timestamp without time zone,nullzero"`
	Reference string            `json:"reference,omitempty" bun:"reference,type:varchar,unique,nullzero"`
}

func (data TransactionData) WithPostings(postings ...Posting) TransactionData {
	data.Postings = append(data.Postings, postings...)
	return data
}

func NewTransactionData() TransactionData {
	return TransactionData{
		Metadata: metadata.Metadata{},
	}
}

// Transaction Why split TransactionData and Transaction?
// TransactionData is what clients send (request/response) while Transaction is what's stored in DB (with computed fields)
type Transaction struct {
	bun.BaseModel `bun:"table:transactions"`

	TransactionData
	ID         *uint64    `json:"id" bun:"id,type:numeric"`
	InsertedAt time.Time  `json:"insertedAt,omitempty" bun:"inserted_at,type:timestamp without time zone,nullzero"`
	UpdatedAt  time.Time  `json:"updatedAt,omitempty" bun:"updated_at,type:timestamp without time zone,nullzero"`
	RevertedAt *time.Time `json:"revertedAt,omitempty" bun:"reverted_at,type:timestamp without time zone"`
	// PostCommitVolumes are the volumes of each account/asset after a transaction has been committed.
	// Those volumes will never change as those are computed in flight.
	PostCommitVolumes PostCommitVolumes `json:"postCommitVolumes,omitempty" bun:"post_commit_volumes,type:jsonb"`
	// PostCommitEffectiveVolumes are the volumes of each account/asset after the transaction TransactionData.Timestamp.
	// Those volumes are also computed in flight, but can be updated if a transaction is inserted in the past.
	PostCommitEffectiveVolumes PostCommitVolumes `json:"postCommitEffectiveVolumes,omitempty" bun:"post_commit_effective_volumes,type:jsonb,scanonly"`
}

func NewTransaction() Transaction {
	return Transaction{
		TransactionData: NewTransactionData(),
	}
}

// region Transaction builder pattern

func (tx Transaction) WithID(id uint64) Transaction {
	tx.ID = &id
	return tx
}

func (tx Transaction) WithPostings(postings ...Posting) Transaction {
	tx.TransactionData = tx.TransactionData.WithPostings(postings...)
	return tx
}

func (tx Transaction) WithReference(ref string) Transaction {
	tx.Reference = ref
	return tx
}

func (tx Transaction) WithTimestamp(ts time.Time) Transaction {
	tx.Timestamp = ts
	return tx
}

func (tx Transaction) WithMetadata(m metadata.Metadata) Transaction {
	tx.Metadata = m
	return tx
}

func (tx Transaction) WithInsertedAt(date time.Time) Transaction {
	tx.InsertedAt = date

	return tx
}
func (tx Transaction) WithRevertedAt(timestamp time.Time) Transaction {
	tx.RevertedAt = &timestamp
	return tx
}

func (tx Transaction) WithPostCommitVolumes(volumes PostCommitVolumes) Transaction {
	tx.PostCommitVolumes = volumes

	return tx
}

func (tx Transaction) WithPostCommitEffectiveVolumes(volumes PostCommitVolumes) Transaction {
	tx.PostCommitEffectiveVolumes = volumes

	return tx
}

func (tx Transaction) WithUpdatedAt(at time.Time) Transaction {
	tx.UpdatedAt = at

	return tx
}

// endregion

// InvolvedAccounts Returns all unique accounts affected by this transaction
func (tx Transaction) InvolvedAccounts() []string {
	ret := make([]string, 0)
	for _, posting := range tx.Postings {
		ret = append(ret, posting.Source, posting.Destination)
	}

	sort.Strings(ret)

	return slices.Compact(ret)
}

// InvolvedDestinations Returns a map of destination accounts → assets they receive
// Transaction with postings:
//
//   - user:1 → user:2 (100 EUR)
//
//   - user:1 → user:2 (50 USD)
//
//   - user:1 → user:3 (200 EUR)
//
//     Result: {
//     "user:2": ["EUR", "USD"],
//     "user:3": ["EUR"]
//     }
func (tx Transaction) InvolvedDestinations() map[string][]string {
	ret := make(map[string][]string)
	for _, posting := range tx.Postings {
		ret[posting.Destination] = append(ret[posting.Destination], posting.Asset)
	}

	for account, assets := range ret {
		sort.Strings(assets)
		ret[account] = slices.Compact(assets)
	}

	return ret
}

// VolumeUpdates Calculates volume changes for each account/asset pair
// Transaction with postings:
//   - user:1 → user:2 (100 EUR)
//   - user:3 → user:2 (50 EUR)
//
// Result: [
//
//	{Account: "user:1", Asset: "EUR", Input: 0, Output: 100},
//	{Account: "user:2", Asset: "EUR", Input: 150, Output: 0},
//	{Account: "user:3", Asset: "EUR", Input: 0, Output: 50}
//
// ]
func (tx Transaction) VolumeUpdates() []AccountsVolumes {
	aggregatedVolumes := make(map[string]map[string][]Posting)
	for _, posting := range tx.Postings {
		if _, ok := aggregatedVolumes[posting.Source]; !ok {
			aggregatedVolumes[posting.Source] = make(map[string][]Posting)
		}
		aggregatedVolumes[posting.Source][posting.Asset] = append(aggregatedVolumes[posting.Source][posting.Asset], posting)

		if posting.Source == posting.Destination {
			continue
		}

		if _, ok := aggregatedVolumes[posting.Destination]; !ok {
			aggregatedVolumes[posting.Destination] = make(map[string][]Posting)
		}
		aggregatedVolumes[posting.Destination][posting.Asset] = append(aggregatedVolumes[posting.Destination][posting.Asset], posting)
	}

	ret := make([]AccountsVolumes, 0)
	for account, movesByAsset := range aggregatedVolumes {
		for asset, postings := range movesByAsset {
			volumes := NewEmptyVolumes()
			for _, posting := range postings {
				if account == posting.Source {
					volumes.Output.Add(volumes.Output, posting.Amount)
				}
				if account == posting.Destination {
					volumes.Input.Add(volumes.Input, posting.Amount)
				}
			}

			ret = append(ret, AccountsVolumes{
				Account: account,
				Asset:   asset,
				Input:   volumes.Input,
				Output:  volumes.Output,
			})
		}
	}

	slices.SortStableFunc(ret, func(a, b AccountsVolumes) int {
		switch {
		case a.Account < b.Account:
			return -1
		case a.Account > b.Account:
			return 1
		default:
			switch {
			case a.Asset < b.Asset:
				return -1
			case a.Asset > b.Asset:
				return 1
			default:
				return 0
			}
		}
	})

	return ret
}

func (tx Transaction) IsReverted() bool {
	return tx.RevertedAt != nil && !tx.RevertedAt.IsZero()
}

func (p Postings) Reverse() Postings {
	postings := make(Postings, len(p))
	copy(postings, p)

	for i := range p {
		postings[i].Source, postings[i].Destination = postings[i].Destination, postings[i].Source
	}

	for i := 0; i < len(p)/2; i++ {
		postings[i], postings[len(postings)-i-1] = postings[len(postings)-i-1], postings[i]
	}

	return postings
}
