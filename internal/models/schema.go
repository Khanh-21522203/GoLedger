package models

import (
	"errors"
	"time"

	"github.com/uptrace/bun"
)

// SchemaData contains the chart of accounts configuration for a ledger.
type SchemaData struct {
	Chart ChartOfAccounts `json:"chart" bun:"chart"`
}

// Schema represents a versioned chart of accounts configuration stored in the database.
type Schema struct {
	bun.BaseModel `bun:"table:schemas,alias:schemas"`
	SchemaData

	Version   string    `json:"version" bun:"version"`
	CreatedAt time.Time `json:"createdAt" bun:"created_at,nullzero"`
}

func NewSchema(version string, data SchemaData) (Schema, error) {
	if data.Chart == nil {
		return Schema{}, ErrInvalidSchema{
			Err: errors.New("missing chart of accounts"),
		}
	}
	return Schema{
		Version:    version,
		SchemaData: data,
	}, nil
}
