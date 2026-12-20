package main

import "testing"

func TestCapitalize(t *testing.T) {
	// Define a table of test cases
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "lowercase word", input: "dragon", expected: "Dragon"},
		{name: "uppercase word", input: "FIRE", expected: "Fire"},
		{name: "mixed case", input: "hEaLiNg", expected: "Healing"},
		{name: "empty string", input: "", expected: ""},
		{name: "unicode character", input: "äkäinen", expected: "Äkäinen"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := capitalize(tc.input)
			if got != tc.expected {
				t.Errorf("capitalize(%q) = %q; want %q", tc.input, got, tc.expected)
			}
		})
	}
}

func TestFormatPotion(t *testing.T) {
	tests := []struct {
		comb     string
		expected string
	}{
		{"Word", "Dragon"},
		{"AdjWord", "Glowing Dragon"},
		{"VerAdjWord", "Bubbling Glowing Dragon"},
		{"VerbWord", "Bubbling Dragon"},
		{"AdjVerbWord", "Glowing Bubbling Dragon"},
		{"AdjVerb", "Glowing Bubbling"},
		{"Verb", "Bubbling"},
		{"Adj", "Glowing"},
		{"WordWord", "Dragon Fire"},
		{"VerbWordWord", "Bubbling Dragon Fire"},
		{"UnknownRule", "Dragon"}, // Tests the default fallback
	}

	for _, tc := range tests {
		t.Run(tc.comb, func(t *testing.T) {
			got := formatPotion(tc.comb, "Dragon", "Fire", "Glowing", "Bubbling")
			if got != tc.expected {
				t.Errorf("formatPotion(%q) = %q; want %q", tc.comb, got, tc.expected)
			}
		})
	}
}
