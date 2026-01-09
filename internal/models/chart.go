package models

import (
	"fmt"
	"regexp"
	"strings"
)

// // Schema definition
//schema := Schema{
//  Version: "1.0",
//  Chart: ChartOfAccounts{
//    "assets": ChartSegment{
//      FixedSegments: {
//        "bank": ChartSegment{
//          Account: &ChartAccount{},
//        },
//      },
//      VariableSegment: &ChartVariableSegment{
//        Label: "customer",
//        Pattern: "^[0-9]+$",
//        ChartSegment: ChartSegment{
//          Account: &ChartAccount{},
//        },
//      },
//    },
//  },
//}
//
// Valid accounts:
// - assets:bank
// - assets:12345

// Invalid accounts:
// - assets:abc (doesn't match pattern)
// - assets:bank:extra (bank is leaf)

// ChartAccountMetadata contains metadata configuration for a chart account.
// The Default field can specify a default value for metadata keys.
type ChartAccountMetadata struct {
	Default *string `json:"default,omitempty"`
}

// ChartAccount represents a leaf node in the chart of accounts hierarchy.
// It contains metadata that can be associated with accounts matching this schema.
type ChartAccount struct {
	Metadata map[string]ChartAccountMetadata
}

// ChartSegment represents a segment in the chart of accounts hierarchy.
// It can contain either fixed sub-segments, a variable segment, or be a leaf account.
type ChartSegment struct {
	VariableSegment *ChartVariableSegment
	FixedSegments   map[string]ChartSegment
	Account         *ChartAccount
}

// ChartVariableSegment represents a dynamic segment that accepts values matching a pattern.
// This allows for flexible account addressing (e.g., customer IDs, transaction IDs).
type ChartVariableSegment struct {
	ChartSegment

	Pattern *string
	Label   string
}

// ChartOfAccounts is the root of the chart of accounts structure.
// It defines the valid account hierarchy and validation rules for the ledger.
// Keys are segment names (e.g., "assets", "liabilities").
type ChartOfAccounts map[string]ChartSegment

const PROPERTY_PREFIX = "."
const PATTERN_KEY = PROPERTY_PREFIX + "pattern"
const SELF_KEY = PROPERTY_PREFIX + "self"
const RULES_KEY = PROPERTY_PREFIX + "rules"
const METADATA_KEY = PROPERTY_PREFIX + "metadata"

var ChartSegmentRegexp = regexp.MustCompile(`^(\$|\.)?[a-zA-Z0-9_-]+$`)

func ValidateSegment(addr string) bool {
	return ChartSegmentRegexp.Match([]byte(addr))
}

func (c *ChartOfAccounts) ValidatePosting(posting Posting) error {
	_, err := c.FindAccountSchema(posting.Source)
	if err != nil {
		return err
	}
	_, err = c.FindAccountSchema(posting.Destination)
	if err != nil {
		return err
	}
	return nil
}

func (c *ChartOfAccounts) FindAccountSchema(account string) (*ChartAccount, error) {
	schema, err := findAccountSchema([]string{}, map[string]ChartSegment(*c), nil, strings.Split(account, ":"))
	if err != nil {
		return nil, err
	}
	return schema, nil
}

func findAccountSchema(path []string, fixedSegments map[string]ChartSegment, variableSegment *ChartVariableSegment, account []string) (*ChartAccount, error) {
	nextSegment := account[0]
	if segment, ok := fixedSegments[nextSegment]; ok {
		if len(account) > 1 {
			return findAccountSchema(append(path, nextSegment), segment.FixedSegments, segment.VariableSegment, account[1:])
		} else if segment.Account != nil {
			return segment.Account, nil
		}

		return nil, ErrInvalidAccount{
			Path:            path,
			Segment:         nextSegment,
			PatternMismatch: false,
			HasSubsegments:  len(account) > 1,
		}
	}
	if variableSegment != nil {
		matches := true
		if variableSegment.Pattern != nil {
			var err error
			matches, err = regexp.Match(*variableSegment.Pattern, []byte(nextSegment))
			if err != nil {
				return nil, fmt.Errorf("invalid pattern regex: %v", err)
			}
		}
		if matches {
			if len(account) > 1 {
				return findAccountSchema(append(path, nextSegment), variableSegment.FixedSegments, variableSegment.VariableSegment, account[1:])
			} else if variableSegment.Account != nil {
				return variableSegment.Account, nil
			}

			return nil, ErrInvalidAccount{
				Path:            path,
				Segment:         nextSegment,
				PatternMismatch: false,
				HasSubsegments:  len(account) > 1,
			}
		}
	}
	return nil, ErrInvalidAccount{
		Path:            path,
		Segment:         nextSegment,
		PatternMismatch: variableSegment != nil,
		HasSubsegments:  len(account) > 1,
	}
}
