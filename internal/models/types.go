package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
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
