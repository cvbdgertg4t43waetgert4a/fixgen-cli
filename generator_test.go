package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestSchemaValidate(t *testing.T) {
	lo, hi := 1, 5
	cases := []struct {
		name    string
		schema  Schema
		wantErr bool
	}{
		{"valid", Schema{Name: "rpc", Fields: []Field{{Name: "id", Type: "int", Min: &lo, Max: &hi}, {Name: "method", Type: "choice", Values: []string{"eth_call"}}, {Name: "params", Type: "array", ItemType: "hex"}}}, false},
		{"missing name", Schema{Fields: []Field{{Name: "id", Type: "int"}}}, true},
		{"duplicate field", Schema{Name: "rpc", Fields: []Field{{Name: "id", Type: "int"}, {Name: "id", Type: "bool"}}}, true},
		{"choice without values", Schema{Name: "rpc", Fields: []Field{{Name: "method", Type: "choice"}}}, true},
		{"array without item type", Schema{Name: "rpc", Fields: []Field{{Name: "params", Type: "array"}}}, true},
		{"bad range", Schema{Name: "rpc", Fields: []Field{{Name: "id", Type: "int", Min: &hi, Max: &lo}}}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.schema.Validate(); (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestGeneratorDeterministic(t *testing.T) {
	lo, hi := 1, 4
	schema := Schema{Name: "rpc", Fields: []Field{
		{Name: "id", Type: "int", Min: &lo, Max: &hi},
		{Name: "method", Type: "choice", Values: []string{"eth_call", "net_version"}},
		{Name: "params", Type: "array", ItemType: "hex", Min: &lo, Max: &hi},
	}}
	a, err := NewGenerator(9).Records(schema, 3)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewGenerator(9).Records(schema, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same seed produced different records")
	}
}

func TestFieldValues(t *testing.T) {
	lo, hi := 10, 12
	cases := []struct {
		name  string
		field Field
		check func(any) bool
	}{
		{"int range", Field{Name: "id", Type: "int", Min: &lo, Max: &hi}, func(v any) bool { n := v.(int); return n >= lo && n <= hi }},
		{"choice", Field{Name: "method", Type: "choice", Values: []string{"eth_call"}}, func(v any) bool { return v == "eth_call" }},
		{"hex", Field{Name: "data", Type: "hex"}, func(v any) bool { s := v.(string); return strings.HasPrefix(s, "0x") && len(s) == 10 }},
		{"array", Field{Name: "params", Type: "array", ItemType: "bool", Min: &lo, Max: &hi}, func(v any) bool { n := len(v.([]any)); return n >= lo && n <= hi }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewGenerator(1).value(tc.field)
			if err != nil {
				t.Fatal(err)
			}
			if !tc.check(got) {
				t.Fatalf("value %v failed check", got)
			}
		})
	}
}

func TestReorderArgs(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want []string
	}{
		{"path first", []string{"schema.json", "--count", "20", "--seed", "9"}, []string{"--count", "20", "--seed", "9", "schema.json"}},
		{"equals", []string{"--count=2", "schema.json"}, []string{"--count=2", "schema.json"}},
		{"defaults", []string{"schema.json"}, []string{"schema.json"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := reorder(tc.args)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("reorder() = %v, want %v", got, tc.want)
			}
		})
	}
}
