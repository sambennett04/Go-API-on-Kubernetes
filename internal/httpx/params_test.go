package httpx

import (
	"net/http/httptest"
	"testing"
)

// verifies query values and defaults are parsed as 32-bit integers.
func TestParseQueryInt32(t *testing.T) {
	tests := []struct {
		name         string
		target       string
		defaultValue int32
		want         int32
		wantErr      bool
	}{
		{name: "value", target: "/?limit=25", defaultValue: 20, want: 25},
		{name: "default", target: "/", defaultValue: 20, want: 20},
		{name: "negative value", target: "/?limit=-1", defaultValue: 20, want: -1},
		{name: "invalid value", target: "/?limit=invalid", defaultValue: 20, wantErr: true},
		{name: "overflow", target: "/?limit=2147483648", defaultValue: 20, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", test.target, nil)
			got, err := ParseQueryInt32(request, "limit", test.defaultValue)
			if (err != nil) != test.wantErr {
				t.Fatalf("expected error %t; got %v", test.wantErr, err)
			}
			if err == nil && got != test.want {
				t.Errorf("expected value %d; got %d", test.want, got)
			}
		})
	}
}

// verifies only positive 32-bit IDs are accepted.
func TestParseID(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    int32
		wantErr bool
	}{
		{name: "positive ID", value: "42", want: 42},
		{name: "zero", value: "0", wantErr: true},
		{name: "negative ID", value: "-1", wantErr: true},
		{name: "invalid ID", value: "student-42", wantErr: true},
		{name: "overflow", value: "2147483648", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseID(test.value)
			if (err != nil) != test.wantErr {
				t.Fatalf("expected error %t; got %v", test.wantErr, err)
			}
			if err == nil && got != test.want {
				t.Errorf("expected ID %d; got %d", test.want, got)
			}
		})
	}
}
