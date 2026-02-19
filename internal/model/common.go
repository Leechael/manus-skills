package model

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// Timestamp handles API fields that may be returned as either an integer
// (Unix seconds) or a string (ISO 8601). It stores the raw value as a string.
type Timestamp string

func (t *Timestamp) UnmarshalJSON(data []byte) error {
	// Try string first.
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*t = Timestamp(s)
		return nil
	}
	// Try number.
	var n int64
	if err := json.Unmarshal(data, &n); err == nil {
		*t = Timestamp(strconv.FormatInt(n, 10))
		return nil
	}
	return fmt.Errorf("timestamp: cannot unmarshal %s", string(data))
}

func (t Timestamp) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(t))
}

func (t Timestamp) String() string {
	return string(t)
}

// DeleteResponse represents a deletion confirmation.
type DeleteResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Deleted bool   `json:"deleted"`
}
