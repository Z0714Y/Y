package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseRuleListAuto(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr bool
	}{
		{
			name:  "normalize domain and alias",
			input: "example.COM\nHOST-SUFFIX,Example.ORG",
			want:  []string{"DOMAIN,example.com", "DOMAIN-SUFFIX,example.org"},
		},
		{
			name:  "normalize IP network",
			input: "192.0.2.7/24",
			want:  []string{"IP-CIDR,192.0.2.0/24"},
		},
		{
			name:  "quoted user agent",
			input: `USER-AGENT,"Mozilla/5.0"`,
			want:  []string{"USER-AGENT,Mozilla/5.0"},
		},
		{
			name:    "user agent with trailing field",
			input:   `USER-AGENT,"A,B",policy`,
			wantErr: true,
		},
		{
			name:    "user agent with unquoted trailing field",
			input:   "USER-AGENT,A,B",
			wantErr: true,
		},
		{
			name:    "unclosed quoted field",
			input:   `USER-AGENT,"Mozilla/5.0`,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRuleListAuto(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseRuleListAuto() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("ParseRuleListAuto() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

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

func TestGreatFireRules(t *testing.T) {
	domains := map[string]struct{}{
		"b.example": {},
		"a.example": {},
	}
	want := []string{
		"DOMAIN-SUFFIX,a.example",
		"DOMAIN-SUFFIX,b.example",
	}
	if got := greatFireRules(domains); !reflect.DeepEqual(got, want) {
		t.Fatalf("greatFireRules() = %#v, want %#v", got, want)
	}
}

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

func TestDeduplicateCustomRules(t *testing.T) {
	oldLog := reportLog
	reportLog = func(string) {}
	t.Cleanup(func() { reportLog = oldLog })

	tests := []struct {
		name       string
		entries    []entry
		wantKept   []string
		wantEvents int
	}{
		{
			name: "remove every exact custom duplicate",
			entries: []entry{
				{Rule: "DOMAIN,dup.example", Section: 0, Index: 0},
				{Rule: "DOMAIN,dup.example", Section: 1, Index: 0},
			},
			wantKept:   []string{},
			wantEvents: 2,
		},
		{
			name: "remove child covered by custom suffix",
			entries: []entry{
				{Rule: "DOMAIN,sub.example.com", Section: 0, Index: 0},
				{Rule: "DOMAIN-SUFFIX,example.com", Section: 1, Index: 0},
			},
			wantKept:   []string{"DOMAIN-SUFFIX,example.com"},
			wantEvents: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &dataSet{Entries: tt.entries}
			deduplicate(data)

			var kept []string
			for i, item := range data.Entries {
				if !data.Removed[i] {
					kept = append(kept, item.Rule)
				}
			}
			if !reflect.DeepEqual(kept, tt.wantKept) {
				t.Fatalf("kept rules = %#v, want %#v", kept, tt.wantKept)
			}
			if len(data.Events) != tt.wantEvents {
				t.Fatalf("event count = %d, want %d; events: %#v", len(data.Events), tt.wantEvents, data.Events)
			}
		})
	}
}

func TestDeduplicateCustomRuleAgainstRemote(t *testing.T) {
	oldLog := reportLog
	reportLog = func(string) {}
	t.Cleanup(func() { reportLog = oldLog })

	data := &dataSet{
		Entries: []entry{
			{Rule: "DOMAIN,sub.example.com", Source: "自定义", Section: 0, Index: 0},
		},
		OrderedEntries: []entry{
			{Rule: "DOMAIN-SUFFIX,example.com", Source: "remote"},
		},
	}
	deduplicate(data)

	if !data.Removed[0] {
		t.Fatal("custom rule covered by remote suffix was not removed")
	}
	if len(data.Events) != 1 || data.Events[0].Type != "COVERED" {
		t.Fatalf("unexpected conflict events: %#v", data.Events)
	}
}

func TestSortRules(t *testing.T) {
	rules := []string{
		"IP-CIDR,192.0.2.0/24",
		"DOMAIN-SUFFIX,example10.com",
		"DOMAIN,b.example.com",
		"DOMAIN-SUFFIX,example2.com",
	}
	sortRules(rules)
	want := []string{
		"DOMAIN,b.example.com",
		"DOMAIN-SUFFIX,example2.com",
		"DOMAIN-SUFFIX,example10.com",
		"IP-CIDR,192.0.2.0/24",
	}
	if !reflect.DeepEqual(rules, want) {
		t.Fatalf("sortRules() = %#v, want %#v", rules, want)
	}
}

func TestReportTextEscaping(t *testing.T) {
	if got, want := escapeWorkflowCommand("a:b,c", true), "a%3Ab%2Cc"; got != want {
		t.Fatalf("escapeWorkflowCommand() = %q, want %q", got, want)
	}
	if got, want := markdownCode("value"), "`value`"; got != want {
		t.Fatalf("markdownCode() = %q, want %q", got, want)
	}
}
