package bencode

import (
	"bytes"
	"reflect"
	"testing"
)

func TestDecode(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected interface{}
	}{
		{"Integer", "i42e", int64(42)},
		{"String", "4:spam", "spam"},
		{"List", "li42e4:spame", []interface{}{int64(42), "spam"}},
		{"Dictionary", "d3:bar4:spame", map[string]interface{}{"bar": "spam"}},
		{"Nested", "d4:listli1ei2ee6:string5:helloe", map[string]interface{}{
			"list":   []interface{}{int64(1), int64(2)},
			"string": "hello",
		}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			reader := bytes.NewBufferString(tc.input)
			decoder := NewDecoder(reader)

			got, err := decoder.Decode()
			if err != nil {
				t.Fatalf("Decode failed: %v", err)
			}

			if !reflect.DeepEqual(got, tc.expected) {
				t.Errorf("got %v, want %v", got, tc.expected)
			}
		})
	}
}

func TestDecodeString(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"4:spam", "spam"},
		{"0:", ""}, // Empty string
		{"11:hello world", "hello world"},
		{"11:!@#$%建设", "!@#$%建设"},
	}

	for _, tc := range cases {
		d := NewDecoder(bytes.NewBufferString(tc.input))
		got, err := d.Decode()
		if err != nil || got != tc.expected {
			t.Errorf("input %s: got %v, want %v (err: %v)", tc.input, got, tc.expected, err)
		}
	}
}

func TestDecodeInt(t *testing.T) {
	cases := []struct {
		input    string
		expected int64
	}{
		{"i42e", 42},
		{"i-42e", -42},
		{"i0e", 0},
		{"i2147483647e", 2147483647},
	}

	for _, tc := range cases {
		d := NewDecoder(bytes.NewBufferString(tc.input))
		got, err := d.Decode()
		if err != nil || got != tc.expected {
			t.Errorf("input %s: got %v, want %v", tc.input, got, tc.expected)
		}
	}
}

func TestComplexStructures(t *testing.T) {
	t.Run("Empty List", func(t *testing.T) {
		d := NewDecoder(bytes.NewBufferString("le"))
		got, _ := d.Decode()
		if len(got.([]any)) != 0 {
			t.Error("Expected empty slice")
		}
	})

	t.Run("Nested Dictionary", func(t *testing.T) {
		input := "d1:ai1e1:bd1:ci2eee" // {"a": 1, "b": {"c": 2}}
		d := NewDecoder(bytes.NewBufferString(input))
		got, err := d.Decode()
		if err != nil {
			t.Fatal(err)
		}

		val := got.(map[string]any)["b"].(map[string]any)["c"]
		if val != int64(2) {
			t.Errorf("Expected 2, got %v", val)
		}
	})
}
