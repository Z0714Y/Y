package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadRules(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Direct.txt")
	data := "# comment\nDOMAIN,API.Example.com\nDOMAIN,api.example.com\nDOMAIN-SUFFIX,example.com\nDOMAIN-KEYWORD,example\n"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := readRules(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []rule{
		{kind: "DOMAIN", domain: "api.example.com"},
		{kind: "DOMAIN-SUFFIX", domain: "example.com"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("readRules() = %#v, want %#v", got, want)
	}
}
