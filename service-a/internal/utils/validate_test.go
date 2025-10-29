package utils

import "testing"

func TestIsValidCEP(t *testing.T) {
	tests := []struct {
		name string
		cep  string
		want bool
	}{
		{"Valid CEP", "01153000", true},
		{"Valid CEP 2", "29902555", true},
		{"Invalid - too short", "123", false},
		{"Invalid - too long", "012345678", false},
		{"Invalid - with dash", "01153-000", false},
		{"Invalid - letters", "0115300A", false},
		{"Empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidCEP(tt.cep); got != tt.want {
				t.Errorf("IsValidCEP(%q) = %v, want %v", tt.cep, got, tt.want)
			}
		})
	}
}
