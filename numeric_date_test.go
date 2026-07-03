package jwt

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNumericDate_MarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		nd   *NumericDate
		want string
	}{
		{
			name: "nil",
			nd:   nil,
			want: "null",
		},
		{
			name: "zero",
			nd:   &NumericDate{},
			want: "-62135596800",
		},
		{
			name: "epoch",
			nd:   &NumericDate{time.Unix(0, 0)},
			want: "0",
		},
		{
			name: "positive",
			nd:   &NumericDate{time.Unix(1600000000, 0)},
			want: "1600000000",
		},
		{
			name: "sub-second",
			nd:   &NumericDate{time.Unix(1718234567, 890000000)},
			want: "1718234567.89",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.nd)
			if err != nil {
				t.Fatalf("MarshalJSON() error = %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("MarshalJSON() got = %v, want %v", string(got), tt.want)
			}
		})
	}
}

func TestNumericDate_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		want    *NumericDate
		wantErr bool
	}{
		{
			name: "null",
			data: "null",
			want: nil,
		},
		{
			name: "epoch",
			data: "0",
			want: &NumericDate{time.Unix(0, 0)},
		},
		{
			name: "positive",
			data: "1600000000",
			want: &NumericDate{time.Unix(1600000000, 0)},
		},
		{
			name: "sub-second",
			data: "1718234567.89",
			want: &NumericDate{time.Unix(1718234567, 890000000)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var nd *NumericDate
			if err := json.Unmarshal([]byte(tt.data), &nd); (err != nil) != tt.wantErr {
				t.Fatalf("UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
			if nd == nil && tt.want == nil {
				return
			}
			if nd == nil || tt.want == nil {
				t.Fatalf("UnmarshalJSON() got = %v, want %v", nd, tt.want)
			}
			if !nd.Time.Equal(tt.want.Time) {
				t.Errorf("UnmarshalJSON() got = %v, want %v", nd.Time, tt.want.Time)
			}
		})
	}
}

func TestNumericDate_SubSecondPrecision(t *testing.T) {
	jsonInput := []byte(`1718234567.89`)
	var nd NumericDate
	err := json.Unmarshal(jsonInput, &nd)
	if err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	expectedTime := time.Unix(1718234567, 890000000) // 890ms
	if !nd.Time.Equal(expectedTime) {
		t.Errorf("Expected time %v, got %v", expectedTime, nd.Time)
	}

	// Verify round-trip marshaling
	marshaled, err := json.Marshal(nd)
	if err != nil {
		t.Fatalf("Failed to marshal: %v", err)
	}
	if string(marshaled) != "1718234567.89" {
		t.Errorf("Expected marshaled JSON to be '1718234567.89', got '%s'", string(marshaled))
	}
}

func TestNumericDate_TokenExpirationValidation(t *testing.T) {
	// Create a token with exp: current_time + 0.5s
	now := time.Now()
	expTime := now.Add(500 * time.Millisecond)

	claims := MapClaims{
		"exp": float64(expTime.UnixNano()) / 1e9,
	}

	marshaled, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("Failed to marshal claims: %v", err)
	}

	var parsedClaims MapClaims
	err = json.Unmarshal(marshaled, &parsedClaims)
	if err != nil {
		t.Fatalf("Failed to unmarshal claims: %v", err)
	}

	// Validate the claims immediately
	validator := NewValidator()
	err = validator.Validate(parsedClaims)
	if err != nil {
		t.Errorf("Expected claims to be valid, got error: %v", err)
	}
}