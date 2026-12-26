package domain

import "testing"

func TestNormalizeDocument(t *testing.T) {
	tests := map[string]string{
		"123.456.789-09":     "12345678909",
		"11.222.333/0001-81": "11222333000181",
		"12.abc.345/01de-35": "12ABC34501DE35",
		" 123 456 789 09 ":   "12345678909",
	}

	for input, expected := range tests {
		if got := NormalizeDocument(input); got != expected {
			t.Errorf("NormalizeDocument(%q) = %q, expected %q", input, got, expected)
		}
	}
}

func TestIsValidDocument(t *testing.T) {
	tests := []struct {
		document string
		valid    bool
	}{
		{"12345678909", true},
		{"98765432100", true},
		{"12345678900", false},
		{"12345678919", false},
		{"11111111111", false},
		{"00000000000", false},
		{"1234567890A", false},
		{"1234567890", false},

		{"11222333000181", true},
		{"12ABC34501DE35", true},
		{"11222333000180", false},
		{"12ABC34501DE36", false},
		{"00000000000000", false},
		{"12ABC34501DEAB", false},
		{"12ABC34501D#35", false},
		{"12abc34501de35", false},

		{"", false},
		{"123456789012", false},
	}

	for _, tt := range tests {
		if got := IsValidDocument(tt.document); got != tt.valid {
			t.Errorf("IsValidDocument(%q) = %v, expected %v", tt.document, got, tt.valid)
		}
	}
}
