package kringler

import (
	"log"
	"os"
	"strings"
)

// NewFromFile creates a Kringler from newline-separated names in filePath.
func NewFromFile(filePath string) *Kringler {
	kringler := New()
	kringler.ReadKringlersFromFile(filePath)
	return kringler
}

// ReadKringlersFromFile adds one name per non-blank line, trimming surrounding whitespace.
func (k *Kringler) ReadKringlersFromFile(filePath string) []string {
	data, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalln(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if kringler := strings.TrimSpace(line); kringler != "" {
			k.AddKringler(kringler)
		}
	}
	return k.Kringlers
}
