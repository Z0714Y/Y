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
