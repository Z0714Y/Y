package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestV2FlyRuleFormatting(t *testing.T) {
	entries := []v2flyRule{
		{kind: "domain", value: "example.com"},
		{kind: "full", value: "www.other.com"},
		{kind: "regexp", value: `^ads\\.`},
		{kind: "domain", value: "excluded.example", attrs: []string{"cn"}},
	}
	got, skipped, err := formatV2FlyRulesWithExcludedAttrs("TEST", entries, map[string]bool{"cn": true})
	if err != nil {
		t.Fatalf("formatV2FlyRulesWithExcludedAttrs() error = %v", err)
	}
	want := []string{
		"DOMAIN,www.other.com",
		"DOMAIN-SUFFIX,example.com",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("formatted rules = %#v, want %#v", got, want)
	}
	if skipped != 1 {
		t.Fatalf("skipped regexp count = %d, want 1", skipped)
	}
}

func TestParseV2FlyList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "TEST")
	content := "domain:example.com @cn\nfull:www.other.com\ninclude:COMMON @cn\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	got, err := parseV2FlyList(path)
	if err != nil {
		t.Fatalf("parseV2FlyList() error = %v", err)
	}
	if got.name != "TEST" || len(got.entries) != 2 || len(got.includes) != 1 {
		t.Fatalf("unexpected parsed list: %#v", got)
	}
	if got.includes[0].name != "COMMON" || !reflect.DeepEqual(got.includes[0].mustAttrs, []string{"cn"}) {
		t.Fatalf("unexpected include: %#v", got.includes[0])
	}
}
