package jwt

import (
	"encoding/json"
	"math"
	"time"
)

// NumericDate represents a JSON numeric date value (Unix epoch).
type NumericDate struct {
	time.Time
}

// NewNumericDate creates a new NumericDate from a time.Time.
func NewNumericDate(t time.Time) *NumericDate {
	return &NumericDate{t}
}

// MarshalJSON implements the json.Marshaler interface.
func (nd *NumericDate) MarshalJSON() ([]byte, error) {
	if nd == nil {
		return []byte("null"), nil
	}
	return json.Marshal(float64(nd.Unix()) + float64(nd.Nanosecond())/1e9)
}

// UnmarshalJSON implements the json.Unmarshaler interface.
func (nd *NumericDate) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var f float64
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	sec, dec := math.Modf(f)
	roundDec := math.Round(dec * 1e9)
	*nd = NumericDate{time.Unix(int64(sec), int64(roundDec))}
	return nil
}