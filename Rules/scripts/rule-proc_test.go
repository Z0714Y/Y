package main

import (
	"reflect"
	"testing"
)

func silenceRuleProcLog(t *testing.T) {
	t.Helper()
	oldLog := reportLog
	reportLog = func(string) {}
	t.Cleanup(func() { reportLog = oldLog })
}

func TestDeduplicateCustomRules(t *testing.T) {
	silenceRuleProcLog(t)
	data := &dataSet{
		Entries: []entry{
			{Rule: "DOMAIN,dup.example", Source: "自定义", Section: 0, Index: 0},
			{Rule: "DOMAIN,dup.example", Source: "自定义", Section: 1, Index: 0},
		},
	}
	deduplicate(data)

	if len(data.Removed) != 2 || !data.Removed[0] || !data.Removed[1] {
		t.Fatalf("all duplicate custom rules must be removed, got %#v", data.Removed)
	}
	if len(data.Events) != 2 || data.Events[0].Type != "DUPLICATE" || data.Events[1].Type != "DUPLICATE" {
		t.Fatalf("unexpected duplicate events: %#v", data.Events)
	}
}

func TestDeduplicateCustomDomainCoverage(t *testing.T) {
	silenceRuleProcLog(t)
	data := &dataSet{
		Entries: []entry{
			{Rule: "DOMAIN,sub.example.com", Source: "自定义", Section: 0, Index: 0},
			{Rule: "DOMAIN-SUFFIX,example.com", Source: "自定义", Section: 1, Index: 0},
		},
	}
	deduplicate(data)

	if !data.Removed[0] || data.Removed[1] {
		t.Fatalf("expected child domain only to be removed, got %#v", data.Removed)
	}
	if len(data.Events) != 1 || data.Events[0].Type != "COVERED" {
		t.Fatalf("unexpected coverage events: %#v", data.Events)
	}
}

func TestDeduplicateCustomIPCoverage(t *testing.T) {
	silenceRuleProcLog(t)
	data := &dataSet{
		Entries: []entry{
			{Rule: "IP-CIDR,192.0.2.0/24", Source: "自定义", Section: 0, Index: 0},
			{Rule: "IP-CIDR,192.0.2.0/25", Source: "自定义", Section: 1, Index: 0},
		},
	}
	deduplicate(data)

	if data.Removed[0] || !data.Removed[1] {
		t.Fatalf("expected child network only to be removed, got %#v", data.Removed)
	}
	if len(data.Events) != 1 || data.Events[0].Type != "COVERED" {
		t.Fatalf("unexpected IP coverage events: %#v", data.Events)
	}
}

func TestDeduplicateCustomRuleAgainstRemote(t *testing.T) {
	silenceRuleProcLog(t)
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
	if len(data.Events) != 1 || data.Events[0].Type != "COVERED" ||
		data.Events[0].Other != "DOMAIN-SUFFIX,example.com" {
		t.Fatalf("unexpected conflict events: %#v", data.Events)
	}
}

func TestRemoteSourcePriority(t *testing.T) {
	silenceRuleProcLog(t)
	data := &dataSet{
		OrderedEntries: []entry{
			{Rule: "DOMAIN-SUFFIX,example.com", Source: "first"},
			{Rule: "DOMAIN-SUFFIX,example.com", Source: "second"},
			{Rule: "DOMAIN,sub.example.com", Source: "third"},
		},
	}
	deduplicate(data)

	if !reflect.DeepEqual(data.Upstream, []string{"DOMAIN-SUFFIX,example.com"}) {
		t.Fatalf("upstream rules = %#v, want only the first source rule", data.Upstream)
	}
	if len(data.Events) != 2 {
		t.Fatalf("expected duplicate and coverage events, got %#v", data.Events)
	}
	if data.Events[0].Type != "UPSTREAM_DUPLICATE" || data.Events[0].Source != "second" {
		t.Fatalf("source priority was not preserved: %#v", data.Events)
	}
	if data.Events[1].Type != "UPSTREAM_COVERED" || data.Events[1].Source != "third" {
		t.Fatalf("remote suffix coverage was not applied: %#v", data.Events)
	}
}

func TestPrepareBodyMergesAndSortsRules(t *testing.T) {
	data := &dataSet{
		Sections: []section{{Comments: []string{"// retained comment"}}},
		Entries: []entry{
			{Rule: "IP-CIDR,192.0.2.0/24"},
			{Rule: "DOMAIN-SUFFIX,example.com"},
			{Rule: "DOMAIN,example.com"},
			{Rule: "DOMAIN,removed.example"},
		},
		Removed: map[int]bool{3: true},
		Upstream: []string{"GEOIP,CN"},
	}
	prepareBody(data)
	want := []string{
		"// retained comment",
		"DOMAIN,example.com",
		"DOMAIN-SUFFIX,example.com",
		"IP-CIDR,192.0.2.0/24",
		"GEOIP,CN",
	}
	if !reflect.DeepEqual(data.Body, want) {
		t.Fatalf("body = %#v, want %#v", data.Body, want)
	}
}

func TestValidRuleRequiresNormalizedFormat(t *testing.T) {
	tests := []struct {
		rule string
		want bool
	}{
		{"DOMAIN,example.com", true},
		{"DOMAIN,Example.COM", false},
		{"HOST,example.com", false},
		{"DOMAIN,example..com", false},
		{"GEOIP,CN", true},
	}
	for _, tt := range tests {
		if got := validRule(tt.rule); got != tt.want {
			t.Errorf("validRule(%q) = %v, want %v", tt.rule, got, tt.want)
		}
	}
}

func TestBuildRuleHelpers(t *testing.T) {
	_, domainOf, ipOf, ancestors := buildRuleHelpers()
	if got := domainOf("DOMAIN-SUFFIX,Sub.Example.com"); got != "sub.example.com" {
		t.Fatalf("domainOf() = %q", got)
	}
	network, ok := ipOf("IP-CIDR,192.0.2.7/24")
	if !ok || network.Prefix.String() != "192.0.2.0/24" {
		t.Fatalf("ipOf() = %#v, %v", network, ok)
	}
	want := []string{"a.b.example.com", "b.example.com", "example.com", "com"}
	if got := ancestors("a.b.example.com"); !reflect.DeepEqual(got, want) {
		t.Fatalf("ancestors() = %#v, want %#v", got, want)
	}
}

func TestSourceURLValidation(t *testing.T) {
	valid := buildHTTPHelpers().validSourceURL
	tests := []struct {
		url  string
		want bool
	}{
		{"https://example.com/rules", true},
		{"http://127.0.0.1:8080/rules", true},
		{"http://example.com/rules", false},
		{"https://localhost/rules", false},
		{"https://127.0.0.1/rules", false},
	}
	for _, tt := range tests {
		if got := valid(tt.url); got != tt.want {
			t.Errorf("validSourceURL(%q) = %v, want %v", tt.url, got, tt.want)
		}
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
