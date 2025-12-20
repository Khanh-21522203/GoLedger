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

type LogPayload interface {
	Type() LogType
	NeedsSchema() bool
	ValidateWithSchema(schema Schema) error
}

type Memento interface {
	GetMemento() any
}

type AccountMetadata map[string]metadata.Metadata

type CreatedTransaction struct {
	Transaction     Transaction     `json:"transaction"`
	AccountMetadata AccountMetadata `json:"accountMetadata"`
}

type SavedMetadata struct {
	TargetType string            `json:"targetType"`
	TargetID   any               `json:"targetId"`
	Metadata   metadata.Metadata `json:"metadata"`
}

type DeletedMetadata struct {
	TargetType string `json:"targetType"`
	TargetID   any    `json:"targetId"`
	Key        string `json:"key"`
}

type RevertedTransaction struct {
	RevertedTransaction Transaction `json:"revertedTransaction"`
	RevertTransaction   Transaction `json:"transaction"`
}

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
