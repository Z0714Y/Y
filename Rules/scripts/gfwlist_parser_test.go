package main

import (
	"encoding/base64"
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
	raw := "||*.example.com^\n||foo.*.example.com^\n||cdn*.i-scmp.com^\n||example.net^"
	encoded := base64.StdEncoding.EncodeToString([]byte(raw))
	got := ParseGFWListRules(encoded)

	want := map[string]bool{
		"DOMAIN-WILDCARD,*.example.com":     true,
		"DOMAIN-SUFFIX,example.net":         true,
		"DOMAIN-WILDCARD,foo.*.example.com": true,
		"DOMAIN-WILDCARD,cdn*.i-scmp.com":   true,
	}
	if len(got.Rules) != len(want) {
		t.Fatalf("rules = %#v, want %d rules", got.Rules, len(want))
	}
	for _, rule := range got.Rules {
		if !want[rule] {
			t.Errorf("unexpected rule: %s", rule)
		}
	}
	if len(got.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %#v", got.Warnings)
	}
}

func TestParseGFWListRulesInvalidWildcard(t *testing.T) {
	got := ParseGFWListRules("||foo..*.example.com^")
	if len(got.Rules) != 0 {
		t.Fatalf("expected invalid wildcard to be skipped, got %#v", got.Rules)
	}
	if len(got.Warnings) != 1 {
		t.Fatalf("expected one warning, got %#v", got.Warnings)
	}
}

func TestParseGFWListRulesWildcardWhitelist(t *testing.T) {
	got := ParseGFWListRules("||foo.*.example.com^\n@@||example.com^")
	if len(got.Rules) != 0 {
		t.Fatalf("expected whitelist to remove wildcard rule, got %#v", got.Rules)
	}
	if len(got.WhiteRemoved) != 1 || got.WhiteRemoved[0] != (pair{Rule: "DOMAIN-WILDCARD,foo.*.example.com", Cover: "example.com"}) {
		t.Fatalf("unexpected wildcard whitelist removals: %#v", got.WhiteRemoved)
	}
}

func TestParseGFWListRulesIPIsIgnored(t *testing.T) {
	got := ParseGFWListRules("||http://85.17.73.31/")
	if len(got.Rules) != 0 {
		t.Fatalf("expected IP URL to be ignored, got %#v", got.Rules)
	}
	if len(got.Warnings) != 0 {
		t.Fatalf("unexpected warnings for IP URL: %#v", got.Warnings)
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

func TestParseGFWListRulesSkipsURLScopedFilters(t *testing.T) {
	got := ParseGFWListRules("||ads.example.com/path^\n@@||example.com/allowed")
	if len(got.Rules) != 0 {
		t.Fatalf("URL-scoped blacklist must not become a domain rule: %#v", got.Rules)
	}
	if len(got.Warnings) != 2 {
		t.Fatalf("expected two URL-scope warnings, got %#v", got.Warnings)
	}
}

func TestParseGFWListRulesPathWhitelistDoesNotBroaden(t *testing.T) {
	got := ParseGFWListRules("||ads.example.com^\n@@||example.com/allowed")
	if len(got.Rules) != 1 || got.Rules[0] != "DOMAIN-SUFFIX,ads.example.com" {
		t.Fatalf("path whitelist must not remove a whole-domain rule: %#v", got.Rules)
	}
	if len(got.Warnings) != 1 {
		t.Fatalf("expected one path-whitelist warning, got %#v", got.Warnings)
	}
}

func TestGFWHasPath(t *testing.T) {
	for _, tt := range []struct {
		value string
		want  bool
	}{
		{"example.com^", false},
		{"example.com^$script", true},
		{"example.com/path^", true},
		{"https://example.com/path", true},
		{"example.com?query=1", true},
		{"example.com^$document", true},
		{"https://example.com", true},
		{"example.com:8080^", true},
		{"example.com#fragment", true},
	} {
		if got := gfwHasUnsupportedScope(tt.value); got != tt.want {
			t.Errorf("gfwHasUnsupportedScope(%q) = %v, want %v", tt.value, got, tt.want)
		}
	}
}

func TestParseGFWListRulesSkipsExactURLAnchors(t *testing.T) {
	got := ParseGFWListRules("|https://ads.example.com|\n@@|https://example.com|")
	if len(got.Rules) != 0 {
		t.Fatalf("exact URL filters must not become domain rules: %#v", got.Rules)
	}
	if len(got.Warnings) != 2 {
		t.Fatalf("expected two exact-URL warnings, got %#v", got.Warnings)
	}
}

func TestParseGFWListRulesLeadingWildcardPreservesScope(t *testing.T) {
	got := ParseGFWListRules("||*.example.com^")
	if len(got.Rules) != 1 || got.Rules[0] != "DOMAIN-WILDCARD,*.example.com" {
		t.Fatalf("leading wildcard scope was broadened: %#v", got.Rules)
	}
}
