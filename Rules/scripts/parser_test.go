package main

import (
  "reflect"
  "strings"
  "testing"
)

func TestValidateRulesFiltersDedicatedParserTypes(t *testing.T) {
  source := sourceData{Config: inputConfig{Parser: "gfwlist_parser.go"}}
  rules := []string{
    "DOMAIN-SUFFIX,example.com",
    "IP-CIDR,192.0.2.0/24",
    "GEOIP,CN",
  }
  got, skipped, err := validateRules(source, rules)
  if err != nil {
    t.Fatal(err)
  }
  want := []string{"DOMAIN-SUFFIX,example.com"}
  if !reflect.DeepEqual(got, want) {
    t.Fatalf("got %#v, want %#v", got, want)
  }
  wantSkipped := map[string]int{"IP-CIDR": 1, "GEOIP": 1}
  if !reflect.DeepEqual(skipped, wantSkipped) {
    t.Fatalf("skipped %#v, want %#v", skipped, wantSkipped)
  }
}

func TestValidateRulesAllowsCustomParserTypes(t *testing.T) {
  source := sourceData{Config: inputConfig{Parser: "custom_parser.go"}}
  rules := []string{"DOMAIN,example.com", "IP-CIDR,192.0.2.0/24", "GEOIP,CN"}
  got, skipped, err := validateRules(source, rules)
  if err != nil {
    t.Fatal(err)
  }
  if !reflect.DeepEqual(got, rules) {
    t.Fatalf("got %#v, want %#v", got, rules)
  }
  if len(skipped) != 0 {
    t.Fatalf("unexpected skipped rules: %#v", skipped)
  }
}

func TestValidateRulesAcceptsEmptyInput(t *testing.T) {
  source := sourceData{Config: inputConfig{Parser: "custom_parser.go"}}
  got, skipped, err := validateRules(source, nil)
  if err != nil {
    t.Fatal(err)
  }
  if len(got) != 0 || len(skipped) != 0 {
    t.Fatalf("got rules %#v and skipped counts %#v, want empty results", got, skipped)
  }
}

func TestValidateRulesRejectsInvalidRule(t *testing.T) {
  source := sourceData{Config: inputConfig{Parser: "custom_parser.go"}}
  rules := []string{"DOMAIN,example.com", "UNKNOWN,example.com"}
  got, _, err := validateRules(source, rules)
  if err == nil {
    t.Fatal("expected invalid parser output to fail")
  }
  if got != nil {
    t.Fatalf("invalid source returned partial rules: %#v", got)
  }
  if !strings.Contains(err.Error(), "index 1") {
    t.Fatalf("unexpected error: %v", err)
  }
}


func TestFilterRulesAppliesDomainAndIPWhitelists(t *testing.T) {
  rules := []string{
    "DOMAIN,api.example.com",
    "DOMAIN-SUFFIX,example.net",
    "DOMAIN,keep.example.org",
    "IP-CIDR,192.0.2.128/25",
    "IP-CIDR,198.51.100.0/24",
    "IP-CIDR6,2001:db8::1/128",
  }
  got, removed, conflicts := filterRules(
    rules,
    []string{"*.example.com", "example.net"},
    []string{"192.0.2.0/24", "2001:db8::1"},
  )
  want := []string{"DOMAIN,keep.example.org", "IP-CIDR,198.51.100.0/24"}
  if !reflect.DeepEqual(got, want) {
    t.Fatalf("kept rules %#v, want %#v", got, want)
  }
  wantRemoved := []pair{
    {"DOMAIN,api.example.com", "example.com"},
    {"DOMAIN-SUFFIX,example.net", "example.net"},
    {"IP-CIDR,192.0.2.128/25", "192.0.2.0/24"},
    {"IP-CIDR6,2001:db8::1/128", "2001:db8::1/128"},
  }
  if !reflect.DeepEqual(removed, wantRemoved) {
    t.Fatalf("removed rules %#v, want %#v", removed, wantRemoved)
  }
  if len(conflicts) != 0 {
    t.Fatalf("unexpected conflicts: %#v", conflicts)
  }
}

func TestFilterRulesRecordsWhitelistConflicts(t *testing.T) {
  rules := []string{
    "DOMAIN-SUFFIX,example.com",
    "IP-CIDR,192.0.0.0/16",
  }
  got, removed, conflicts := filterRules(
    rules,
    []string{"sub.example.com"},
    []string{"192.0.2.0/24"},
  )
  if !reflect.DeepEqual(got, rules) {
    t.Fatalf("kept rules %#v, want %#v", got, rules)
  }
  if len(removed) != 0 {
    t.Fatalf("unexpected removed rules: %#v", removed)
  }
  wantConflicts := []pair{
    {"sub.example.com", "DOMAIN-SUFFIX,example.com"},
    {"192.0.2.0/24", "IP-CIDR,192.0.0.0/16"},
  }
  if !reflect.DeepEqual(conflicts, wantConflicts) {
    t.Fatalf("conflicts %#v, want %#v", conflicts, wantConflicts)
  }
}

func TestFilterRulesAcceptsEmptyWhitelists(t *testing.T) {
  rules := []string{"DOMAIN,example.com"}
  got, removed, conflicts := filterRules(rules, nil, nil)
  if !reflect.DeepEqual(got, rules) || len(removed) != 0 || len(conflicts) != 0 {
    t.Fatalf("got rules %#v, removed %#v, conflicts %#v", got, removed, conflicts)
  }
}

func TestFormatOutputSectionsSeparatesGEOIPCN(t *testing.T) {
  body := []string{"IP-CIDR6,2a0b:b583::/48", "GEOIP,CN"}
  got := formatOutputSections(body, nil, outputStatistics{})
  want := []string{"IP-CIDR6,2a0b:b583::/48", "", "GEOIP,CN"}
  if !reflect.DeepEqual(got, want) {
    t.Fatalf("got %#v, want %#v", got, want)
  }
}

func TestParseRuleListAutoNormalization(t *testing.T) {
  input := strings.Join([]string{
    ".Example.COM",
    "www.Example.COM",
    "HOST-SUFFIX,EXAMPLE.com",
    "HOST,Api.Example.COM",
    "IP6-CIDR,2001:db8::1/64,no-resolve",
    "DOMAIN-KEYWORD,Google",
    "DOMAIN,NoResolve.Example,no-resolve",
    "USER-AGENT,Example,Agent",
  }, "\n")
  expected := []string{
    "DOMAIN-SUFFIX,example.com",
    "DOMAIN,www.example.com",
    "DOMAIN,api.example.com",
    "IP-CIDR6,2001:db8::/64",
    "DOMAIN-KEYWORD,google",
    "DOMAIN,noresolve.example",
    "USER-AGENT,\"Example,Agent\"",
  }
  got, err := ParseRuleListAuto(input)
  if err != nil {
    t.Fatal(err)
  }
  if !reflect.DeepEqual(got, expected) {
    t.Fatalf("unexpected rules:\n got: %#v\nwant: %#v", got, expected)
  }
}

func TestParseRuleListAutoPreservesUserAgentCommas(t *testing.T) {
  got, err := ParseRuleListAuto("USER-AGENT,foo,,bar,")
  if err != nil {
    t.Fatal(err)
  }
  expected := []string{"USER-AGENT,\"foo,,bar,\""}
  if !reflect.DeepEqual(got, expected) {
    t.Fatalf("got %#v, want %#v", got, expected)
  }
}

func TestParseRuleListAutoRejectsInvalidInput(t *testing.T) {
  tests := []string{
    "UNKNOWN,example.com",
    "DOMAIN,example..com",
    "IP-CIDR,2001:db8::/32",
    "DOMAIN-KEYWORD,foo\x00bar",
    "USER-AGENT,foo\x00bar",
    string([]byte{0xff}),
  }
  for _, input := range tests {
    if _, err := ParseRuleListAuto(input); err == nil {
      t.Errorf("expected invalid input to fail: %q", input)
    }
  }
}

func TestNormalizeDomainLowercasesASCII(t *testing.T) {
  got, ok := NormalizeDomain("EXAMPLE.COM.")
  if !ok || got != "example.com" {
    t.Fatalf("got %q, valid=%t", got, ok)
  }
}

func TestReduceUpstreamRemovesCoveredRules(t *testing.T) {
  rules := []string{
    "DOMAIN,api.example.com",
    "DOMAIN-SUFFIX,example.com",
    "IP-CIDR,192.0.2.128/25",
    "IP-CIDR,192.0.2.0/24",
  }
  events := []event{}
  got := reduceUpstream(rules, &events)
  expected := []string{
    "DOMAIN-SUFFIX,example.com",
    "IP-CIDR,192.0.2.0/24",
  }
  if !reflect.DeepEqual(got, expected) {
    t.Fatalf("got %#v, want %#v", got, expected)
  }
  if len(events) != 2 {
    t.Fatalf("got %d coverage events, want 2", len(events))
  }
}

func TestResolveV2FlyListResetsFailedTraversalState(t *testing.T) {
  lists := map[string]*v2flyList{
    "A": {name: "A", includes: []v2flyInclude{{name: "B"}}},
    "B": {name: "B", includes: []v2flyInclude{{name: "A"}}},
  }
  states := make(map[string]uint8)
  if _, err := resolveV2FlyList("A", lists, states); err == nil {
    t.Fatal("expected cyclic include to fail")
  }
  if states["A"] != 0 || states["B"] != 0 {
    t.Fatalf("failed traversal left stale states: %#v", states)
  }
}

func TestValidV2FlyURI(t *testing.T) {
  if !validV2FlyURI("https://github.com/v2fly/domain-list-community.git") {
    t.Fatal("official V2Fly GitHub URL should be accepted")
  }
  for _, uri := range []string{
    "http://github.com/v2fly/domain-list-community.git",
    "https://127.0.0.1/owner/repo",
    "https://github.com.evil.example/owner/repo",
    "https://user@github.com/owner/repo",
    "https://github.com/owner/repo?redirect=1",
  } {
    if validV2FlyURI(uri) {
      t.Errorf("unsafe V2Fly URL accepted: %s", uri)
    }
  }
}

func TestValidSourceURL(t *testing.T) {
  tests := []struct {
    url string
    ok  bool
  }{
    {"https://example.com/rules.txt", true},
    {"http://localhost:8080/test", true},
    {"http://127.0.0.1:8080/test", true},
    {"https://127.0.0.1/rules.txt", false},
    {"https://192.168.1.1/rules.txt", false},
    {"https://100.100.100.200/metadata", false},
    {"http://example.com/rules.txt", false},
    {"https://user@example.com/rules.txt", false},
    {"file:///etc/passwd", false},
  }
  for _, test := range tests {
    if got := validSourceURL(test.url); got != test.ok {
      t.Errorf("validSourceURL(%q) = %t, want %t", test.url, got, test.ok)
    }
  }
}

func TestParseRuleListAutoRejectsEmptyInput(t *testing.T) {
  if _, err := ParseRuleListAuto(" \n\t"); err == nil {
    t.Fatal("empty rule source should fail")
  }
}


func TestDeduplicateKeepsRemoteDuplicateAndReportsLocalRule(t *testing.T) {
  data := &dataSet{
    OrderedEntries: []entry{
      {Rule: "DOMAIN,www.abc.com", Source: "自定义"},
      {Rule: "DOMAIN,www.abc.com", Source: "v2fly"},
    },
    Entries: []entry{
      {Rule: "DOMAIN,www.abc.com", Source: "Apple", Section: 0, Index: 0},
    },
  }
  deduplicate(data)
  if !reflect.DeepEqual(data.Upstream, []string{"DOMAIN,www.abc.com"}) {
    t.Fatalf("remote rules %#v, want the remote rule retained", data.Upstream)
  }
  if !data.Removed[0] {
    t.Fatal("duplicate local rule was not removed")
  }
  if len(data.Events) != 1 {
    t.Fatalf("got %d events, want 1", len(data.Events))
  }
  event := data.Events[0]
  if event.Type != "DUPLICATE" || event.Rule != "DOMAIN,www.abc.com" ||
    event.Other != "DOMAIN,www.abc.com" || event.Source != "Apple" ||
    event.OtherSource != "v2fly" {
    t.Fatalf("unexpected duplicate event: %#v", event)
  }
}

func TestDeduplicateUsesConfiguredRemoteSourceOrder(t *testing.T) {
  data := &dataSet{
    OrderedEntries: []entry{
      {Rule: "DOMAIN,api.example.com", Source: "v2fly"},
      {Rule: "DOMAIN,api.example.com", Source: "greatfire"},
    },
  }
  deduplicate(data)
  if !reflect.DeepEqual(data.Upstream, []string{"DOMAIN,api.example.com"}) {
    t.Fatalf("remote rules %#v, want first source rule only", data.Upstream)
  }
  if len(data.Events) != 1 {
    t.Fatalf("got %d events, want 1", len(data.Events))
  }
  event := data.Events[0]
  if event.Type != "UPSTREAM_DUPLICATE" || event.Source != "greatfire" ||
    event.OtherSource != "v2fly" {
    t.Fatalf("unexpected source-priority event: %#v", event)
  }
}

func TestDeduplicateDoesNotLetLaterRemoteSourceReplaceEarlierRule(t *testing.T) {
  data := &dataSet{
    OrderedEntries: []entry{
      {Rule: "DOMAIN,api.example.com", Source: "v2fly"},
      {Rule: "DOMAIN-SUFFIX,example.com", Source: "greatfire"},
    },
  }
  deduplicate(data)
  want := []string{"DOMAIN,api.example.com", "DOMAIN-SUFFIX,example.com"}
  if !reflect.DeepEqual(data.Upstream, want) {
    t.Fatalf("remote rules %#v, want %#v", data.Upstream, want)
  }
}

func TestDeduplicateRemoteSuffixCoversLocalRule(t *testing.T) {
  data := &dataSet{
    OrderedEntries: []entry{
      {Rule: "DOMAIN-SUFFIX,example.com", Source: "v2fly"},
    },
    Entries: []entry{
      {Rule: "DOMAIN,api.example.com", Source: "Others", Section: 0, Index: 0},
    },
  }
  deduplicate(data)
  if !data.Removed[0] {
    t.Fatal("local domain rule covered by remote suffix was not removed")
  }
  if len(data.Events) != 1 || data.Events[0].OtherSource != "v2fly" {
    t.Fatalf("unexpected coverage events: %#v", data.Events)
  }
}


func TestPrepareBodyMergesAndSortsLocalAndRemoteRules(t *testing.T) {
  data := &dataSet{
    Sections: []section{
      {Header: "# Apple", HasHeader: true},
      {Comments: []string{"// retained comment"}},
    },
    Entries: []entry{
      {Rule: "DOMAIN,z.example.com", Source: "Apple"},
      {Rule: "DOMAIN,a.example.com", Source: "Others"},
    },
    Removed: map[int]bool{1: true},
    Upstream: []string{"DOMAIN,m.example.com"},
  }
  if err := prepareBody(data); err != nil {
    t.Fatal(err)
  }
  want := []string{"// retained comment", "DOMAIN,m.example.com", "DOMAIN,z.example.com"}
  if !reflect.DeepEqual(data.Body, want) {
    t.Fatalf("body %#v, want %#v", data.Body, want)
  }
}

func TestFormatOutputSectionsDoesNotAddLegacyGroupCounts(t *testing.T) {
  body := []string{"# Apple", "DOMAIN,a.example.com", "GEOIP,CN"}
  got := formatOutputBody(body)
  want := []string{"# Apple", "DOMAIN,a.example.com", "", "GEOIP,CN"}
  if !reflect.DeepEqual(got, want) {
    t.Fatalf("formatted body %#v, want %#v", got, want)
  }
}


func TestDeduplicateCountsRulesRetainedPerSource(t *testing.T) {
  data := &dataSet{
    OrderedEntries: []entry{
      {Rule: "DOMAIN,shared.example.com", Source: "v2fly"},
      {Rule: "DOMAIN,unique.example.com", Source: "greatfire"},
    },
    Entries: []entry{
      {Rule: "DOMAIN,shared.example.com", Source: "Apple", Section: 0, Index: 0},
      {Rule: "DOMAIN,local.example.com", Source: "Others", Section: 1, Index: 0},
    },
    SourceTypes: map[string]string{
      "v2fly": "v2fly",
      "greatfire": "greatfire",
    },
    SourceSections: map[string][]int{
      "custom_direct": {0},
      "custom_proxy": {1},
    },
    SourceReports: []sourceReport{
      {Type: "v2fly", Kind: "远程", Count: 1, Status: "成功"},
      {Type: "greatfire", Kind: "远程", Count: 1, Status: "成功"},
      {Type: "custom_direct", Kind: "本地", Count: 1, Status: "成功"},
      {Type: "custom_proxy", Kind: "本地", Count: 1, Status: "成功"},
    },
  }
  deduplicate(data)
  want := map[string]int{
    "v2fly": 1,
    "greatfire": 1,
    "custom_direct": 0,
    "custom_proxy": 1,
  }
  for _, report := range data.SourceReports {
    if report.Count != want[report.Type] {
      t.Errorf("%s count = %d, want %d", report.Type, report.Count, want[report.Type])
    }
  }
}


func TestCalculateOutputStatisticsSummarizesRetainedSourceCounts(t *testing.T) {
  data := &dataSet{
    SourceReports: []sourceReport{
      {Type: "custom_direct", Kind: "本地", Count: 18, Status: "成功"},
      {Type: "v2fly", Kind: "远程", Count: 1200, Status: "成功"},
      {Type: "custom_proxy", Kind: "本地", Count: 7, Status: "成功"},
      {Type: "acl4ssr", Kind: "远程", Count: 320, Status: "成功"},
    },
  }
  stats := calculateOutputStatistics(data)
  want := "自定义(25条) + v2fly(1200条) + acl4ssr(320条)"
  if stats.SourceSummary != want {
    t.Fatalf("source summary %q, want %q", stats.SourceSummary, want)
  }
  header := buildOutputHeader("Direct.txt", stats)
  found := false
  for _, line := range header {
    if line == "# "+want {
      found = true
      break
    }
  }
  if !found {
    t.Fatalf("source summary missing from output header: %#v", header)
  }
}
