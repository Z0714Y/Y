package main

import (
	"reflect"
	"testing"
)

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
