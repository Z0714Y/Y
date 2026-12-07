package main

import (
	"encoding/base64"
	"reflect"
	"strings"
	"testing"
)

func TestParseGFWListRulesWhitelist(t *testing.T) {
	result := ParseGFWListRules("||ads.example.com^\n@@||example.com^")
	if len(result.Rules) != 0 {
		t.Fatalf("expected whitelist to remove the blacklist rule, got %#v", result.Rules)
	}
	if len(result.WhiteRemoved) != 1 || result.WhiteRemoved[0] != (pair{Rule: "DOMAIN-SUFFIX,ads.example.com", Cover: "example.com"}) {
		t.Fatalf("unexpected whitelist removals: %#v", result.WhiteRemoved)
	}
}

func TestParseGFWListRulesBase64AndWildcard(t *testing.T) {
	raw := "||*.example.com^\n||foo.*.example.com^\n||example.net^"
	encoded := base64.StdEncoding.EncodeToString([]byte(raw))
	got := ParseGFWListRules(encoded)

	want := []string{
		"DOMAIN-SUFFIX,example.com",
		"DOMAIN-SUFFIX,example.net",
	}
	if !reflect.DeepEqual(got.Rules, want) {
		t.Fatalf("rules = %#v, want %#v", got.Rules, want)
	}
	if len(got.Warnings) != 1 || !strings.Contains(got.Warnings[0], "无法安全转换") {
		t.Fatalf("unexpected warnings: %#v", got.Warnings)
	}
}

func TestParseGFWListRulesWhitelistConflict(t *testing.T) {
	got := ParseGFWListRules("||example.com^\n@@||sub.example.com^")
	if len(got.Rules) != 1 || got.Rules[0] != "DOMAIN-SUFFIX,example.com" {
		t.Fatalf("unexpected kept rules: %#v", got.Rules)
	}
	if len(got.WhiteConflicts) != 1 || got.WhiteConflicts[0] != (pair{Rule: "sub.example.com", Cover: "DOMAIN-SUFFIX,example.com"}) {
		t.Fatalf("unexpected whitelist conflicts: %#v", got.WhiteConflicts)
	}
}
