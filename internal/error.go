package internal

import (
	"errors"
	"fmt"
	"strings"
)

type ErrInvalidAccount struct {
	Path            []string
	Segment         string
	HasSubsegments  bool
	PatternMismatch bool
}

func (e ErrInvalidAccount) Error() string {
	if len(e.Path) == 0 {
		if e.HasSubsegments {
			return fmt.Sprintf("account starting with `%v` is not defined in the chart of accounts", e.Segment)
		} else {
			return fmt.Sprintf("account `%v` is not defined in the chart of accounts", e.Segment)
		}
	} else if e.PatternMismatch {
		return fmt.Sprintf("Segment `%v` defined by the chart of accounts at `%v` does not match the pattern", e.Segment, strings.Join(e.Path, ":"))
	} else {
		return fmt.Sprintf("Segment `%v` is not allowed by the chart of accounts at `%v`", e.Segment, strings.Join(e.Path, ":"))
	}
}
func (e ErrInvalidAccount) Is(err error) bool {
	var errInvalidAccount ErrInvalidAccount
	ok := errors.As(err, &errInvalidAccount)
	return ok
}

type ErrInvalidSchema struct {
	Err error
}

func (e ErrInvalidSchema) Error() string {
	return fmt.Sprintf("invalid schema: %v", e.Err)
}
func (e ErrInvalidSchema) Is(err error) bool {
	var errInvalidSchema ErrInvalidSchema
	ok := errors.As(err, &errInvalidSchema)
	return ok
}

type ErrInvalidBucketName struct {
	Err    error
	Bucket string
}

func (e ErrInvalidBucketName) Error() string {
	return fmt.Sprintf("invalid Bucket Name '%s': %s", e.Bucket, e.Err)
}

func (e ErrInvalidBucketName) Is(err error) bool {
	var errInvalidBucketName ErrInvalidBucketName
	ok := errors.As(err, &errInvalidBucketName)
	return ok
}

func NewErrInvalidBucketName(bucket string, err error) ErrInvalidBucketName {
	return ErrInvalidBucketName{Err: err, Bucket: bucket}
}

type ErrInvalidLedgerName struct {
	Err  error
	Name string
}

func (e ErrInvalidLedgerName) Error() string {
	return fmt.Sprintf("invalid ledger Name '%s': %s", e.Name, e.Err)
}

func (e ErrInvalidLedgerName) Is(err error) bool {
	var errInvalidLedgerName ErrInvalidLedgerName
	ok := errors.As(err, &errInvalidLedgerName)
	return ok
}

func NewErrInvalidLedgerName(name string, err error) ErrInvalidLedgerName {
	return ErrInvalidLedgerName{Err: err, Name: name}
}
