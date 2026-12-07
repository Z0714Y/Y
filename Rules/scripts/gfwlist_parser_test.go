package main

import "testing"

func TestParseGFWListRules(t *testing.T) {
	result := ParseGFWListRules("||ads.example.com^\n@@||example.com^")
	if len(result.Rules) != 0 {
		t.Fatalf("expected whitelist to remove the blacklist rule, got %#v", result.Rules)
	}
	if len(result.WhiteRemoved) != 1 {
		t.Fatalf("expected one whitelist removal, got %#v", result.WhiteRemoved)
	}
	if result.WhiteRemoved[0].Rule != "DOMAIN-SUFFIX,ads.example.com" {
		t.Fatalf("unexpected removed rule: %#v", result.WhiteRemoved[0])
	}
}
