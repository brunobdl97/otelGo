package internal

import "testing"

func TestNewCep(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid", "12345678", false},
		{"short", "1", true},
		{"long", "123456789", true},
		{"non digit", "12A45678", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cep, err := NewCep(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := cep.Get(); got != tc.input {
				t.Fatalf("expected %s, got %s", tc.input, got)
			}
		})
	}
}
