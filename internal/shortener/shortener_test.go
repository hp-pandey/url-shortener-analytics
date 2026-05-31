package shortener_test

import (
	"testing"

	"github.com/hp-pandey/url-shortener-analytics/internal/shortener"
)

func TestGenerateLength(t *testing.T) {
	code, err := shortener.Generate()
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 7 {
		t.Fatalf("expected length 7, got %d", len(code))
	}
}

func TestGenerateUniqueness(t *testing.T) {
	seen := make(map[string]bool, 1000)
	for i := 0; i < 1000; i++ {
		code, err := shortener.Generate()
		if err != nil {
			t.Fatal(err)
		}
		if seen[code] {
			t.Fatalf("collision detected: %s", code)
		}
		seen[code] = true
	}
}
