package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeTestFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadRulesAndProtectCustomSuffix(t *testing.T) {
	input := writeTestFile(t, "Direct.txt", "# comment\nDOMAIN,API.Example.com\nDOMAIN,api.example.com\nDOMAIN-SUFFIX,example.com\nDOMAIN-SUFFIX,other.com\nDOMAIN-KEYWORD,example\n")
	custom := map[string]bool{"DOMAIN-SUFFIX,example.com": true}

	got, err := readRules(input, custom)
	if err != nil {
		t.Fatal(err)
	}
	want := []rule{
		{kind: "DOMAIN", domain: "api.example.com", custom: true},
		{kind: "DOMAIN-SUFFIX", domain: "example.com", custom: true},
		{kind: "DOMAIN-SUFFIX", domain: "other.com"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("readRules() = %#v, want %#v", got, want)
	}
}

func TestReadHosts(t *testing.T) {
	path := writeTestFile(t, "subdomains.txt", "# known names\nWWW.Example.com\napi.example.com.\nwww.example.com\nshop.other.com\n")
	got, err := readHosts(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"api.example.com", "www.example.com"}
	if !reflect.DeepEqual(got["example.com"], want) {
		t.Fatalf("readHosts() = %#v, want %v", got["example.com"], want)
	}
}
