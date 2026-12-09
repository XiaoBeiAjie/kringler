package kringler

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestReadKringlersFromFile(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
	}{
		{name: "LF with trailing newline", input: "Alice\nBob\n"},
		{name: "CRLF with padding and blank lines", input: "  Alice \r\n\r\n\t\r\n\tBob  "},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "kringlers.txt")
			if err := os.WriteFile(file, []byte(tt.input), 0600); err != nil {
				t.Fatal(err)
			}
			got := NewFromFile(file).Kringlers
			want := []string{"Alice", "Bob"}
			if !slices.Equal(got, want) {
				t.Errorf("kringlers = %q, want %q", got, want)
			}
		})
	}
}
