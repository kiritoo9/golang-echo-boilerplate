package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
)

// JSONB type for handling JSONB fields
type JSONB map[string]interface{}

// Scan implements sql.Scanner for JSONB
func (j *JSONB) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}

	return json.Unmarshal(bytes, &j)
}

// Value implements driver.Valuer for JSONB
func (j JSONB) Value() (driver.Value, error) {
	return json.Marshal(j)
}

// UUID wraps github.com/google/uuid.UUID for custom JSON marshaling
type UUID uuid.UUID

// NewUUID creates a new UUID
func NewUUID() UUID {
	return UUID(uuid.New())
}

// ParseUUID parses a UUID from string
func ParseUUID(s string) (UUID, error) {
	parsed, err := uuid.Parse(s)
	if err != nil {
		return UUID{}, err
	}
	return UUID(parsed), nil
}

// MarshalJSON implements json.Marshaler
func (u UUID) MarshalJSON() ([]byte, error) {
	if u == UUID(uuid.Nil) {
		return json.Marshal(nil)
	}
	return json.Marshal(uuid.UUID(u).String())
}

// UnmarshalJSON implements json.Unmarshaler
func (u *UUID) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := uuid.Parse(s)
	if err != nil {
		return err
	}
	*u = UUID(parsed)
	return nil
}

// String returns the string representation of UUID
func (u UUID) String() string {
	return uuid.UUID(u).String()
}

// Scan implements sql.Scanner
func (u *UUID) Scan(value interface{}) error {
	if value == nil {
		*u = UUID(uuid.Nil)
		return nil
	}

	// Handle both []byte and string types from database
	switch v := value.(type) {
	case []byte:
		parsed, err := uuid.ParseBytes(v)
		if err != nil {
			return err
		}
		*u = UUID(parsed)
	case string:
		parsed, err := uuid.Parse(v)
		if err != nil {
			return err
		}
		*u = UUID(parsed)
	default:
		return errors.New("failed to unmarshal UUID value: unsupported type")
	}

	return nil
}

// Value implements driver.Valuer
func (u UUID) Value() (driver.Value, error) {
	if u == UUID(uuid.Nil) {
		return nil, nil
	}
	return uuid.UUID(u).MarshalBinary()
}

// IsNil checks if UUID is nil
func (u UUID) IsNil() bool {
	return u == UUID(uuid.Nil)
}

// MustParse parses a UUID from string, panics on error
func MustParse(s string) UUID {
	parsed, err := uuid.Parse(s)
	if err != nil {
		panic(err)
	}
	return UUID(parsed)
}
