package models

import (
	"encoding/json"
	"math/big"
)

// Volumes represents the input and output amounts for a specific account/asset pair.
// Input is the total amount received, Output is the total amount sent.
type Volumes struct {
	Input  *big.Int `json:"input"`
	Output *big.Int `json:"output"`
}

// region Volumns method

func NewEmptyVolumes() Volumes {
	return NewVolumesInt64(0, 0)
}

func NewVolumesInt64(input, output int64) Volumes {
	return Volumes{
		Input:  big.NewInt(input),
		Output: big.NewInt(output),
	}
}

func (v Volumes) MarshalJSON() ([]byte, error) {
	return json.Marshal(VolumesWithBalance{
		Input:   v.Input,
		Output:  v.Output,
		Balance: v.Balance(),
	})
}

func (v Volumes) copy() Volumes {
	return Volumes{
		Input:  new(big.Int).Set(v.Input),
		Output: new(big.Int).Set(v.Output),
	}
}

func (v Volumes) Balance() *big.Int {
	return new(big.Int).Sub(v.Input, v.Output)
}

// VolumesWithBalance extends Volumes by including the computed balance (Input - Output).
type VolumesWithBalance struct {
	Input   *big.Int `json:"input" bun:"input"`
	Output  *big.Int `json:"output" bun:"output"`
	Balance *big.Int `json:"balance" bun:"balance"`
}

// endregion

// VolumesWithBalanceByAssetByAccount Embeds VolumesWithBalance + adds Account and Asset fields
// Represents a single row in query results (used by GetVolumes() API)
// Used for Pagination and filtering in API responses
type VolumesWithBalanceByAssetByAccount struct {
	Account string `json:"account" bun:"account"`
	Asset   string `json:"asset" bun:"asset"`
	VolumesWithBalance
}

// BalancesByAssets Example: {"EUR": 700, "USD": 500} for a single account
type BalancesByAssets map[string]*big.Int

// VolumesByAssets Example: {"EUR": {Input: 1000, Output: 300}, "USD": {Input: 500, Output: 100}} for a account
type VolumesByAssets map[string]Volumes

// region VolumesByAssets methods

func (v VolumesByAssets) Balances() BalancesByAssets {
	balances := BalancesByAssets{}
	for asset, vv := range v {
		balances[asset] = new(big.Int).Sub(vv.Input, vv.Output)
	}
	return balances
}

func (v VolumesByAssets) copy() VolumesByAssets {
	ret := VolumesByAssets{}
	for key, volumes := range v {
		ret[key] = volumes.copy()
	}
	return ret
}

// endregion

// PostCommitVolumes Store complete snapshot of all account/asset volumes after a transaction
//
//	{
//	 "user:1": {"EUR": {Input: 1000, Output: 300}, "USD": {...}},
//	 "user:2": {"EUR": {...}, ...},
//	 ...
//	}
type PostCommitVolumes map[string]VolumesByAssets

// region PostCommitVolumes method

func (a PostCommitVolumes) AddInput(account, asset string, input *big.Int) {
	volumes := a[account][asset].copy()
	volumes.Input.Add(volumes.Input, input)
	a[account][asset] = volumes
}

func (a PostCommitVolumes) AddOutput(account, asset string, output *big.Int) {
	volumes := a[account][asset].copy()
	volumes.Output.Add(volumes.Output, output)
	a[account][asset] = volumes
}

func (a PostCommitVolumes) Copy() PostCommitVolumes {
	ret := PostCommitVolumes{}
	for key, volumes := range a {
		ret[key] = volumes.copy()
	}
	return ret
}

func (a PostCommitVolumes) SubtractPostings(postings Postings) PostCommitVolumes {
	if len(a) == 0 {
		return PostCommitVolumes{}
	}
	ret := a.Copy()
	for _, posting := range postings {
		ret.AddOutput(posting.Source, posting.Asset, big.NewInt(0).Neg(posting.Amount))
		ret.AddInput(posting.Destination, posting.Asset, big.NewInt(0).Neg(posting.Amount))
	}

	return ret
}

func (a PostCommitVolumes) Merge(volumes PostCommitVolumes) PostCommitVolumes {
	for account, volumesByAssets := range volumes {
		if _, ok := a[account]; !ok {
			a[account] = map[string]Volumes{}
		}
		for asset, volumes := range volumesByAssets {
			if _, ok := a[account][asset]; !ok {
				a[account][asset] = NewEmptyVolumes()
			}
			a[account][asset].Input.Add(a[account][asset].Input, volumes.Input)
			a[account][asset].Output.Add(a[account][asset].Output, volumes.Output)
		}
	}

	return a
}

// endregion

// AggregatedVolumes Used for storing aggregated data in the database (different from individual transaction snapshots)
type AggregatedVolumes struct {
	Aggregated VolumesByAssets `bun:"aggregated,type:jsonb"`
}

// Balances Type alias for map[string]map[string]*big.Int (account → asset → balance)
type Balances = map[string]map[string]*big.Int
