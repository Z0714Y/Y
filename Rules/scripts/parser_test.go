package main

import (
  "net/http"
  "os"
  "path/filepath"
  "net/http/httptest"
  "reflect"
  "strings"
  "testing"
)


// ------ 数据构建测试 ------
func TestBuildDataParsesAndFiltersGFWList(t *testing.T) {
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    _, _ = w.Write([]byte("||api.example.com^\n@@||example.com^\n"))
  }))
  defer server.Close()
  root := t.TempDir()
  source := sourceData{
    Config: inputConfig{
      Name: "gfwlist",
      Parser: "gfwlist_parser.go",
      Output: "proxy",
      Args: configArgs{URI: server.URL},
    },
    Order: 0,
  }
  data, err := buildData(root, outputConfig{Name: "proxy", Path: "output/proxy.txt"}, map[string]sourceData{
    "gfwlist": source,
  })
  if err != nil {
    t.Fatal(err)
  }
  if len(data.WhiteRemoved) != 1 || data.WhiteRemoved[0].Rule != "DOMAIN-SUFFIX,api.example.com" {
    t.Fatalf("unexpected whitelist removals: %#v", data.WhiteRemoved)
  }
  if len(data.OrderedEntries) != 0 {
    t.Fatalf("whitelisted rules remained in ordered entries: %#v", data.OrderedEntries)
  }
  if len(data.Active) != 1 || data.Active[0] != "gfwlist" {
    t.Fatalf("unexpected active sources: %#v", data.Active)
  }
}

func TestWriteSourceReportsIncludesSkippedRuleDetails(t *testing.T) {
  root := t.TempDir()
  data := &dataSet{
    Output: outputConfig{Name: "proxy"},
    SourceReports: []sourceReport{
      {
        Type: "custom_proxy",
        Kind: "本地",
        Count: 2,
        Status: "部分成功",
        Skipped: 1,
        Warnings: []string{`"DOMAIN,invalid..example.com"：invalid domain`},
      },
      {
        Type: "v2fly",
        Kind: "远程",
        Count: 4,
        Status: "成功",
      },
    },
  }
  if err := writeSourceReports(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  if err := writeReport(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  if err := writeSourceReports(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  content, err := os.ReadFile(filepath.Join(root, "Rules", "reports", "report.md"))
  if err != nil {
    t.Fatal(err)
  }
  for _, want := range []string{"## 数据源处理情况", "### 来源：CUSTOM_PROXY", "### 来源：V2FLY", "状态：部分成功", "最终保留规则：2 条", "异常项：1 条已跳过", "invalid..example.com", "## 规则冲突与白名单问题"} {
    if !strings.Contains(string(content), want) {
      t.Errorf("report does not contain %q: %s", want, content)
    }
  }
}


func TestWriteSourceReportsIncludesV2FlyCategoryResults(t *testing.T) {
  root := t.TempDir()
  data := &dataSet{
    Output: outputConfig{Name: "direct"},
    SourceReports: []sourceReport{
      {
        Type: "v2fly",
        Kind: "远程",
        Count: 1200,
        Status: "部分成功",
        Summary: "状态：完成；成功 1559 个，失败 2 个；官方分类：1561 个",
        Warnings: []string{"失败：category-a；invalid rule", "失败：category-b；include target not found"},
        Skipped: 2,
      },
    },
  }
  if err := writeSourceReports(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  content, err := os.ReadFile(filepath.Join(root, "Rules", "reports", "report.md"))
  if err != nil {
    t.Fatal(err)
  }
  value := string(content)
  for _, want := range []string{
    "### 来源：V2FLY",
    "状态：部分成功",
    "全量分类处理：状态：完成；成功 1559 个，失败 2 个；官方分类：1561 个",
    "异常项：2 条已跳过",
    "- 失败：category-a",
    "- 失败：category-b",
  } {
    if !strings.Contains(value, want) {
      t.Errorf("report does not contain %q: %s", want, value)
    }
  }
}

func TestWriteSourceReportsPreservesConfiguredSourceOrder(t *testing.T) {
  root := t.TempDir()
  reportPath := filepath.Join(root, "Rules", "reports", "report.md")
  if err := os.MkdirAll(filepath.Dir(reportPath), 0755); err != nil {
    t.Fatal(err)
  }
  previous := "# 规则处理报告\n\n### 来源：REMOVED_SOURCE\n状态：成功\n\n## 规则冲突与白名单问题\n旧冲突报告\n"
  if err := os.WriteFile(reportPath, []byte(previous), 0644); err != nil {
    t.Fatal(err)
  }
  data := &dataSet{
    Output: outputConfig{Name: "proxy"},
    SourceReports: []sourceReport{
      {Type: "z_source", Kind: "远程", Status: "成功"},
      {Type: "a_source", Kind: "远程", Status: "成功"},
      {Type: "new_source", Kind: "远程", Status: "成功"},
    },
  }
  if err := writeSourceReports(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  content, err := os.ReadFile(filepath.Join(root, "Rules", "reports", "report.md"))
  if err != nil {
    t.Fatal(err)
  }
  value := string(content)
  if !(strings.Index(value, "### 来源：Z_SOURCE") < strings.Index(value, "### 来源：A_SOURCE") &&
    strings.Index(value, "### 来源：A_SOURCE") < strings.Index(value, "### 来源：NEW_SOURCE")) {
    t.Fatalf("source report does not preserve configured order: %s", value)
  }
  if strings.Contains(value, "REMOVED_SOURCE") {
    t.Fatalf("removed source remains in the report: %s", value)
  }
  if !strings.Contains(value, "旧冲突报告") {
    t.Fatalf("previous conflict report was not preserved: %s", value)
  }
}

func TestWriteReportSummarizesRemoteEventsAndKeepsCustomDetails(t *testing.T) {
  root := t.TempDir()
  data := &dataSet{
    Output: outputConfig{Name: "proxy"},
    Events: []event{
      {Type: "UPSTREAM_COVERED", Rule: "DOMAIN,remote-child.example.com", Other: "DOMAIN-SUFFIX,example.com", Source: "v2fly", OtherSource: "v2fly"},
      {Type: "UPSTREAM_DUPLICATE", Rule: "DOMAIN,remote-duplicate.example.com", Other: "DOMAIN,remote-duplicate.example.com", Source: "acl4ssr", OtherSource: "v2fly"},
      {Type: "COVERED", Rule: "DOMAIN,custom-child.example.com", Other: "DOMAIN-SUFFIX,example.com", Source: "自定义", OtherSource: "v2fly"},
    },
  }
  if err := writeReport(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  content, err := os.ReadFile(filepath.Join(root, "Rules", "reports", "report.md"))
  if err != nil {
    t.Fatal(err)
  }
  value := string(content)
  for _, want := range []string{"远程规则覆盖 · 1", "远程规则重复 · 1", "共移除 1 条远程规则，不展开明细。", "custom-child.example.com", "v2fly"} {
    if !strings.Contains(value, want) {
      t.Errorf("report does not contain %q: %s", want, value)
    }
  }
  for _, unwanted := range []string{"remote-child.example.com", "remote-duplicate.example.com"} {
    if strings.Contains(value, unwanted) {
      t.Errorf("remote event detail %q should not be printed: %s", unwanted, value)
    }
  }
}

func TestBuildDataSkipsInvalidLocalRulesAndKeepsValidRules(t *testing.T) {
  root := t.TempDir()
  inputPath := filepath.Join(root, "local.txt")
  content := "DOMAIN,valid.example.com\nDOMAIN,invalid..example.com\nDOMAIN,other.example.com\n"
  if err := os.WriteFile(inputPath, []byte(content), 0644); err != nil {
    t.Fatal(err)
  }
  source := sourceData{
    Config: inputConfig{
      Name: "custom_proxy",
      Parser: "custom_parser.go",
      Output: "proxy",
      Args: configArgs{Path: "local.txt"},
    },
    Lines: strings.Split(strings.TrimSuffix(content, "\n"), "\n"),
  }
  data, err := buildData(root, outputConfig{Name: "proxy", Path: "output/proxy.txt"}, map[string]sourceData{
    "custom_proxy": source,
  })
  if err != nil {
    t.Fatal(err)
  }
  if !reflect.DeepEqual(data.Active, []string{"custom_proxy"}) {
    t.Fatalf("active sources %#v, want custom_proxy", data.Active)
  }
  if len(data.OrderedEntries) != 2 {
    t.Fatalf("got %d valid rules, want 2", len(data.OrderedEntries))
  }
  if len(data.SourceReports) != 1 || data.SourceReports[0].Status != "部分成功" ||
    data.SourceReports[0].Skipped != 1 || len(data.SourceReports[0].Warnings) != 1 {
    t.Fatalf("unexpected local source report: %#v", data.SourceReports)
  }
}

func TestBuildDataSkipsInvalidCustomRemoteRulesAndKeepsValidRules(t *testing.T) {
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    _, _ = w.Write([]byte("DOMAIN,valid.example.com\nDOMAIN,invalid..example.com\nDOMAIN,other.example.com\n"))
  }))
  defer server.Close()
  root := t.TempDir()
  source := sourceData{
    Config: inputConfig{
      Name: "custom_remote",
      Parser: "custom_parser.go",
      Output: "proxy",
      Args: configArgs{URI: server.URL},
    },
  }
  data, err := buildData(root, outputConfig{Name: "proxy", Path: "output/proxy.txt"}, map[string]sourceData{
    "custom_remote": source,
  })
  if err != nil {
    t.Fatal(err)
  }
  if len(data.OrderedEntries) != 2 {
    t.Fatalf("got %d valid rules, want 2", len(data.OrderedEntries))
  }
  if len(data.SourceReports) != 1 || data.SourceReports[0].Status != "部分成功" ||
    data.SourceReports[0].Skipped != 1 || len(data.SourceReports[0].Warnings) != 1 {
    t.Fatalf("unexpected remote source report: %#v", data.SourceReports)
  }
}

func TestBuildDataAllowsCustomParserRuleTypes(t *testing.T) {
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    _, _ = w.Write([]byte("DOMAIN,example.com\nIP-CIDR,192.0.2.0/24\nGEOIP,CN\n"))
  }))
  defer server.Close()
  root := t.TempDir()
  source := sourceData{
    Config: inputConfig{
      Name: "custom_remote",
      Parser: "custom_parser.go",
      Output: "proxy",
      Args: configArgs{URI: server.URL},
    },
    Order: 0,
  }
  data, err := buildData(root, outputConfig{Name: "proxy", Path: "output/proxy.txt"}, map[string]sourceData{
    "custom_remote": source,
  })
  if err != nil {
    t.Fatal(err)
  }
  want := []string{
    "DOMAIN,example.com",
    "IP-CIDR,192.0.2.0/24",
    "GEOIP,CN",
  }
  if len(data.OrderedEntries) != len(want) {
    t.Fatalf("got %d ordered entries, want %d: %#v", len(data.OrderedEntries), len(want), data.OrderedEntries)
  }
  for index, rule := range want {
    if data.OrderedEntries[index].Rule != rule {
      t.Errorf("rule %d = %q, want %q", index, data.OrderedEntries[index].Rule, rule)
    }
  }
}

func TestWriteOutputSeparatesGEOIPCN(t *testing.T) {
  path := filepath.Join(t.TempDir(), "output.txt")
  data := &dataSet{
    Path: path,
    Body: []string{"# Apple", "DOMAIN,a.example.com", "GEOIP,CN"},
  }
  if err := writeOutput(data); err != nil {
    t.Fatal(err)
  }
  content, err := os.ReadFile(path)
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(string(content), "DOMAIN,a.example.com\n\nGEOIP,CN\n") {
    t.Fatalf("GEOIP,CN was not separated from the preceding rule: %s", content)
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

func TestDeduplicateRemovesCoveredRemoteRules(t *testing.T) {
  data := &dataSet{
    OrderedEntries: []entry{
      {Rule: "DOMAIN,api.example.com", Source: "v2fly"},
      {Rule: "DOMAIN-SUFFIX,example.com", Source: "v2fly"},
      {Rule: "IP-CIDR,192.0.2.128/25", Source: "v2fly"},
      {Rule: "IP-CIDR,192.0.2.0/24", Source: "v2fly"},
    },
  }
  deduplicate(data)
  expected := []string{
    "DOMAIN-SUFFIX,example.com",
    "IP-CIDR,192.0.2.0/24",
  }
  if !reflect.DeepEqual(data.Upstream, expected) {
    t.Fatalf("got %#v, want %#v", data.Upstream, expected)
  }
  if len(data.Events) != 2 {
    t.Fatalf("got %d coverage events, want 2", len(data.Events))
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
  validSourceURL, _ := buildHTTPHelpers()
  tests := []struct {
    url string
    ok  bool
  }{
    {"https://example.com/rules.txt", true},
    {"http://localhost:8080/test", true},
    {"http://127.0.0.1:8080/test", true},
    {"https://127.0.0.1/rules.txt", false},
    {"https://192.168.1.1/rules.txt", true},
    {"https://100.100.100.200/metadata", true},
    {"http://example.com/rules.txt", false},
    {"https://user@example.com/rules.txt", false},
    {"file:///etc/passwd", false},
    {"https://:443/rules.txt", false},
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
  prepareBody(data)
  want := []string{"// retained comment", "DOMAIN,m.example.com", "DOMAIN,z.example.com"}
  if !reflect.DeepEqual(data.Body, want) {
    t.Fatalf("body %#v, want %#v", data.Body, want)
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


func TestWriteOutputSummarizesRetainedSourceCounts(t *testing.T) {
  path := filepath.Join(t.TempDir(), "Direct.txt")
  data := &dataSet{
    Path: path,
    SourceReports: []sourceReport{
      {Type: "custom_direct", Kind: "本地", Count: 18, Status: "成功"},
      {Type: "v2fly", Kind: "远程", Count: 1200, Status: "成功"},
      {Type: "custom_proxy", Kind: "本地", Count: 7, Status: "成功"},
      {Type: "acl4ssr", Kind: "远程", Count: 320, Status: "成功"},
    },
  }
  if err := writeOutput(data); err != nil {
    t.Fatal(err)
  }
  content, err := os.ReadFile(path)
  if err != nil {
    t.Fatal(err)
  }
  want := "# TOTAL: 0 (自定义:25条 + v2fly:1200条 + acl4ssr:320条)"
  if !strings.Contains(string(content), want) {
    t.Fatalf("source summary %q missing from output: %s", want, content)
  }
}

func TestSortRulesOrdersInvalidRulesConsistently(t *testing.T) {
  rules := []string{
    "DOMAIN,example.com",
    "invalid",
    "IP-CIDR,192.0.2.0/24",
    "bad",
  }
  sortRules(rules)
  expected := []string{
    "bad",
    "invalid",
    "DOMAIN,example.com",
    "IP-CIDR,192.0.2.0/24",
  }
  if !reflect.DeepEqual(rules, expected) {
    t.Fatalf("got %#v, want %#v", rules, expected)
  }
}
