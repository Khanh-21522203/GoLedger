package models

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"github.com/formancehq/go-libs/v3/metadata"
	"github.com/uptrace/bun"
)

const (
	SetMetadataLogType         LogType = iota // "SET_METADATA"
	NewTransactionLogType                     // "NEW_TRANSACTION"
	RevertedTransactionLogType                // "REVERTED_TRANSACTION"
	DeleteMetadataLogType                     // "DELETE_METADATA"
	InsertedSchemaLogType                     // "INSERTED_SCHEMA"
)

// LogType represents the type of log entry (SET_METADATA, NEW_TRANSACTION, etc.)
type LogType int16

// Log represents atomic actions made on the ledger.
type Log struct {
	bun.BaseModel `bun:"table:logs,alias:logs"`

	Type           LogType    `json:"type" bun:"type,type:log_type"`
	Data           LogPayload `json:"data" bun:"data,type:jsonb"`
	Date           time.Time  `json:"date" bun:"date,type:timestamptz,nullzero"`
	IdempotencyKey string     `json:"idempotencyKey" bun:"idempotency_key,type:varchar(256),unique,nullzero"`
	// IdempotencyHash is a signature used when using IdempotencyKey.
	// It allows checking if the usage of IdempotencyKey matches inputs given on the first idempotency key usage.
	IdempotencyHash string  `json:"idempotencyHash" bun:"idempotency_hash,unique,nullzero"`
	ID              *uint64 `json:"id" bun:"id,unique,type:numeric"`
	Hash            []byte  `json:"hash" bun:"hash,type:bytea"`
	SchemaVersion   string  `json:"schemaVersion,omitempty" bun:"schema_version,nullzero"`
}

func NewLog(payload LogPayload) Log {
	return Log{
		Type: payload.Type(),
		Data: payload,
	}
}

func (l Log) ValidateWithSchema(schema Schema) error {
	return l.Data.ValidateWithSchema(schema)
}

// LogPayload is an interface for all types of log data payloads.
// Each log entry contains one of these payloads describing the action performed.
type LogPayload interface {
	Type() LogType
	NeedsSchema() bool
	ValidateWithSchema(schema Schema) error
}

// Memento is an interface for types that can provide a memento/snapshot
// of their state for persistence or restoration purposes.
type Memento interface {
	GetMemento() any
}

// AccountMetadata maps account addresses to their associated metadata.
type AccountMetadata map[string]metadata.Metadata

// CreatedTransaction contains the transaction and account metadata
// resulting from a new transaction being created.
type CreatedTransaction struct {
	Transaction     Transaction     `json:"transaction"`
	AccountMetadata AccountMetadata `json:"accountMetadata"`
}

// SavedMetadata represents a metadata save operation on a target entity.
type SavedMetadata struct {
	TargetType string            `json:"targetType"`
	TargetID   any               `json:"targetId"`
	Metadata   metadata.Metadata `json:"metadata"`
}

// DeletedMetadata represents a metadata deletion operation on a target entity.
type DeletedMetadata struct {
	TargetType string `json:"targetType"`
	TargetID   any    `json:"targetId"`
	Key        string `json:"key"`
}

// RevertedTransaction contains both the original transaction that was reverted
// and the reversal transaction that was created.
type RevertedTransaction struct {
	RevertedTransaction Transaction `json:"revertedTransaction"`
	RevertTransaction   Transaction `json:"transaction"`
}

// InsertedSchema represents a schema insertion operation.
type InsertedSchema struct {
	Schema Schema `json:"schema"`
}

func HydrateLog(_type LogType, data []byte) (LogPayload, error) {
	var payload any
	switch _type {
	case NewTransactionLogType:
		payload = &CreatedTransaction{}
	case SetMetadataLogType:
		payload = &SavedMetadata{}
	case DeleteMetadataLogType:
		payload = &DeletedMetadata{}
	case RevertedTransactionLogType:
		payload = &RevertedTransaction{}
	case InsertedSchemaLogType:
		payload = &InsertedSchema{}
	default:
		return nil, fmt.Errorf("unknown type '%s'", _type)
	}
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return nil, err
	}

	return reflect.ValueOf(payload).Elem().Interface().(LogPayload), nil
}

func ComputeIdempotencyHash(inputs any) string {
	digest := sha256.New()
	enc := json.NewEncoder(digest)

	if err := enc.Encode(inputs); err != nil {
		panic(err)
	}

	return base64.URLEncoding.EncodeToString(digest.Sum(nil))
}
