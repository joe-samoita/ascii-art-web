package main

import (
	"reflect"
	"strings"
	"testing"
)

// TestLoadBanner tests if the banner loads correctly
func TestLoadBanner(t *testing.T) {
	banner, err := LoadBanner("banners/standard.txt")
	if err != nil {
		t.Fatalf("Failed to load banner: %v", err)
	}

	// Check a few known characters exist
	for _, ch := range []rune{'A', 'B', 'C', ' '} {
		if _, ok := banner[ch]; !ok {
			t.Errorf("Character %q not found in banner", ch)
		}
	}

	// Check each character has 8 lines
	for ch, lines := range banner {
		if len(lines) != 8 {
			t.Errorf("Character %q has %d lines, expected 8", ch, len(lines))
		}
	}
}




// TestLiteralNewlineHandling tests that "\n" gets converted correctly
func TestLiteralNewlineHandling(t *testing.T) {
	input := "Hello\\nWorld"
	input = strings.ReplaceAll(input, "\\n", "\n")
	lines := strings.Split(input, "\n")

	expected := []string{"Hello", "World"}
	if !reflect.DeepEqual(lines, expected) {
		t.Errorf("Literal newline conversion failed. Got %v, expected %v", lines, expected)
	}
}
