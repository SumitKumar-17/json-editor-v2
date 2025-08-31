package main

import (
	"encoding/json"
	"testing"
)

func TestParseValue(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{"null", nil},
		{"true", true},
		{"false", false},
		{"\"hello\"", "hello"},
		{"123", 123.0}, // Now correctly parsed as float64
		{"hello", "hello"},
	}

	for _, test := range tests {
		result := parseValue(test.input)
		if result != test.expected {
			t.Errorf("parseValue(%q) = %v (%T), want %v (%T)", test.input, result, result, test.expected, test.expected)
		}
	}
}

func TestParseIndex(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"[0]", 0},
		{"[10]", 10},
		{"[-1]", -1}, // Invalid but our function returns -1
		{"[abc]", -1},
		{"0", -1},
		{"[]", -1},
	}

	for _, test := range tests {
		result := parseIndex(test.input)
		if result != test.expected {
			t.Errorf("parseIndex(%q) = %d, want %d", test.input, result, test.expected)
		}
	}
}

func TestJSONParsing(t *testing.T) {
	// Test that our sample JSON is valid
	jsonData := `{
  "name": "John Doe",
  "age": 30,
  "address": {
    "street": "123 Main St",
    "city": "Anytown",
    "zipcode": "12345"
  },
  "hobbies": [
    "reading",
    "swimming",
    "coding"
  ],
  "isEmployed": true,
  "salary": null
}`

	var data interface{}
	err := json.Unmarshal([]byte(jsonData), &data)
	if err != nil {
		t.Errorf("Failed to parse valid JSON: %v", err)
	}
}