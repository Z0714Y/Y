// 文件说明：rule-proc_test.go
// 1. 测试目标
//  验证主流程中的规则标准化、排序、去重、覆盖判断和配置调度。
// 2. 测试范围
//  解析器的单元测试分别位于 custom、gfwlist、greatfire 和 v2fly 子包。
// 3. 测试原则
//  使用固定输入和本地 HTTP 测试服务验证边界条件；另有独立测试会读取当前 V2Fly CN 上游数据。
// 4. 结果要求
//  检查解析结果、错误处理和排序结果符合预期，不在测试中修改生产规则文件。

package main

import (
  "fmt"
  "net/http"
  "net/http/httptest"
  "net/netip"
  "os"
  "path/filepath"
  "reflect"
  "strings"
  "testing"

  "rules.local/parsers/v2fly"
)

// TestDomainCoverageUsesLabelBoundary 验证域名后缀覆盖必须符合标签边界。
func TestDomainCoverageUsesLabelBoundary(t *testing.T) {
  if !domainCovered("DOMAIN", "api.example.com", "example.com") {
    t.Fatal("child domain should be covered by parent suffix")
  }
  if domainCovered("DOMAIN-SUFFIX", "example.com", "example.com") {
    t.Fatal("a suffix rule must not cover itself")
  }
  if domainCovered("DOMAIN", "notexample.com", "example.com") {
    t.Fatal("suffix matching must respect DNS label boundaries")
  }
}

// TestIPCoverageRequiresSameOptions 验证 IP 网段覆盖判断同时要求规则选项一致。
func TestIPCoverageRequiresSameOptions(t *testing.T) {
  child := ipInfo{Prefix: netip.MustParsePrefix("10.1.0.0/16"), Options: "no-resolve"}
  parent := ipInfo{Prefix: netip.MustParsePrefix("10.0.0.0/8"), Options: "no-resolve"}
  if !ipCovered(child, parent) {
    t.Fatal("parent network should cover child network")
  }
  parent.Options = ""
  if ipCovered(child, parent) {
    t.Fatal("different rule options must not be considered equivalent")
  }
}

// TestCanonicalRuleKey 验证规范化规则键能够识别等价规则。
func TestCanonicalRuleKey(t *testing.T) {
  if canonical("DOMAIN-SUFFIX,Example.COM.") != canonical("DOMAIN-SUFFIX,example.com") {
    t.Fatal("domain keys should be normalized")
  }
  if canonical("IP-CIDR,10.1.2.3/24,no-resolve") != canonical("IP-CIDR,10.1.2.0/24,no-resolve") {
    t.Fatal("IP network keys should use normalized network addresses")
  }
}

// TestRuleSortOrder 验证规则类型及规则值的排序顺序。
func TestRuleSortOrder(t *testing.T) {
  rules := []string{
    "DOMAIN-SUFFIX,item10.example",
    "DOMAIN-SUFFIX,item2.example",
    "DOMAIN,1.example",
    "DOMAIN,a.example",
  }
  sortRuleList(rules)
  want := []string{
    "DOMAIN,1.example",
    "DOMAIN,a.example",
    "DOMAIN-SUFFIX,item2.example",
    "DOMAIN-SUFFIX,item10.example",
  }
  if !reflect.DeepEqual(rules, want) {
    t.Fatalf("unexpected order: %#v", rules)
  }
}

// TestParseSectionsPreservesInvalidLines 验证分组解析不会丢失无效规则行。
func TestParseSectionsPreservesInvalidLines(t *testing.T) {
  sections := parseSections([]string{"# group", "DOMAIN-SUFFIX,example.com", "not a rule", "# DOMAIN,commented.example"}, "custom_proxy")
  if len(sections) != 1 || len(sections[0].Rules) != 2 || len(sections[0].Comments) != 1 {
    t.Fatalf("unexpected section parsing: %#v", sections)
  }
  if validRule(sections[0].Rules[1]) {
    t.Fatal("invalid custom line should remain invalid and be preserved")
  }
}

// TestUpstreamCountUsesReducedRules 验证上游规则统计使用去重和覆盖处理后的数量。
func TestUpstreamCountUsesReducedRules(t *testing.T) {
  d := &dataSet{
    Upstream: []string{
      "DOMAIN-SUFFIX,example.com",
      "DOMAIN,api.example.com",
      "DOMAIN,other.example.net",
    },
    Events: []event{},
  }
  deduplicate(d)
  if d.UpstreamCount != 2 {
    t.Fatalf("expected reduced upstream count 2, got %d", d.UpstreamCount)
  }
}

// TestAlphabeticDomainGroupSortsByInitialLetterFirst 验证字母域名分组先按首字母排序。
func TestAlphabeticDomainGroupSortsByInitialLetterFirst(t *testing.T) {
  rules := []string{
    "DOMAIN-SUFFIX,z.example",
    "DOMAIN-SUFFIX,a.verylong.example",
  }
  sortRuleList(rules)
  want := []string{
    "DOMAIN-SUFFIX,a.verylong.example",
    "DOMAIN-SUFFIX,z.example",
  }
  if !reflect.DeepEqual(rules, want) {
    t.Fatalf("unexpected alphabetic domain order: %#v", rules)
  }
}

// TestIPRuleSortUsesOriginalValueAsTieBreaker 验证 IP 规则在主要排序条件相同时使用原始值确定顺序。
func TestIPRuleSortUsesOriginalValueAsTieBreaker(t *testing.T) {
  rules := []string{
    "IP-CIDR,10.0.0.2/24",
    "IP-CIDR,10.0.0.1/24",
  }
  sortRuleList(rules)
  want := []string{
    "IP-CIDR,10.0.0.1/24",
    "IP-CIDR,10.0.0.2/24",
  }
  if !reflect.DeepEqual(rules, want) {
    t.Fatalf("unexpected IP rule order: %#v", rules)
  }
}

// TestLoadConfigDefersRemoteParsingToParser 验证配置加载阶段只登记远程来源，不提前解析内容。
func TestLoadConfigDefersRemoteParsingToParser(t *testing.T) {
  requests := make(chan struct{}, 1)
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
    requests <- struct{}{}
    _, _ = w.Write([]byte("||example.com^"))
  }))
  defer server.Close()

  root := t.TempDir()
  configDir := filepath.Join(root, "Rules", "scripts")
  if err := os.MkdirAll(configDir, 0755); err != nil {
    t.Fatal(err)
  }
  config := fmt.Sprintf(`{"input":[{"type":"gfwlist","enabled":true,"args":{"uri":%q}}],"output":[{"type":"proxy","enabled":true,"args":{"path":"Rules/Proxy.txt","sources":["gfwlist"]}}]}`, server.URL)
  if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(config), 0644); err != nil {
    t.Fatal(err)
  }

  _, loaded, outputs, err := loadConfig(root)
  if err != nil {
    t.Fatal(err)
  }
  if len(outputs) != 1 || loaded["gfwlist"].Config.Type != "gfwlist" {
    t.Fatalf("unexpected loaded config: %#v %#v", outputs, loaded)
  }
  select {
  case <-requests:
    t.Fatal("loadConfig fetched remote content before parser execution")
  default:
  }

  parsed, err := parseGFWListSource(loaded["gfwlist"])
  if err != nil {
    t.Fatal(err)
  }
  if len(parsed.Rules) != 1 || parsed.Rules[0] != "DOMAIN-SUFFIX,example.com" {
    t.Fatalf("unexpected GFWList rules: %#v", parsed.Rules)
  }
  select {
  case <-requests:
  default:
    t.Fatal("parser did not fetch the configured remote source")
  }
}

// TestParseV2FlyCurrentCN 验证当前 V2Fly CN 列表能够正常解析。
func TestParseV2FlyCurrentCN(t *testing.T) {
  if os.Getenv("RUN_V2FLY_INTEGRATION") != "1" {
    t.Skip("set RUN_V2FLY_INTEGRATION=1 to test the live V2Fly repository")
  }
  rules, err := v2fly.ParseV2Fly("https://github.com/v2fly/domain-list-community.git")
  if err != nil {
    t.Fatal(err)
  }
  if len(rules) < 1000 {
    t.Fatalf("V2Fly CN output is unexpectedly small: %d rules", len(rules))
  }
  foundCN := false
  for _, rule := range rules {
    if !validRule(rule) {
      t.Fatalf("V2Fly emitted an unsupported Loon rule: %q", rule)
    }
    if rule == "DOMAIN-SUFFIX,cn" {
      foundCN = true
    }
  }
  if !foundCN {
    t.Fatal("V2Fly CN output is missing the cn TLD rule")
  }
  t.Logf("V2Fly live CN parser produced %d valid rules", len(rules))
}

// TestParseCurrentGFWListAndGreatFire 验证当前两个远程数据源的解析数量。
func TestParseCurrentGFWListAndGreatFire(t *testing.T) {
  if os.Getenv("RUN_SOURCE_COUNTS") != "1" {
    t.Skip("set RUN_SOURCE_COUNTS=1 to count current GFWList and GreatFire rules")
  }
  gfw, err := parseGFWListSource(sourceData{Config: inputConfig{
    Type: "gfwlist",
    Args: configArgs{URI: "https://raw.githubusercontent.com/gfwlist/gfwlist/master/gfwlist.txt"},
  }})
  if err != nil {
    t.Fatal(err)
  }
  greatFire, err := parseGreatFireSource(sourceData{Config: inputConfig{
    Type: "greatfire",
    Args: configArgs{URI: "https://en.greatfire.org/api/tags"},
  }})
  if err != nil {
    t.Fatal(err)
  }
  t.Logf("GFWList parser produced %d unique rules", len(gfw.Rules))
  t.Logf("GreatFire parser produced %d unique rules", len(greatFire.Rules))
  if len(gfw.Rules) == 0 || len(greatFire.Rules) == 0 {
    t.Fatal("a live source unexpectedly produced no rules")
  }
}

// Tests guard Python-compatible ordering and GFWList loading.

// TestUpstreamSortBreaksEqualKeysDeterministically 验证上游规则在排序键相同时仍有确定的输出顺序。
func TestUpstreamSortBreaksEqualKeysDeterministically(t *testing.T) {
  rules := []string{
    "DOMAIN-SUFFIX,1ys.cc",
    "DOMAIN-SUFFIX,1td.eu",
  }
  sortUpstreamRuleList(rules)
  want := []string{
    "DOMAIN-SUFFIX,1td.eu",
    "DOMAIN-SUFFIX,1ys.cc",
  }
  if !reflect.DeepEqual(rules, want) {
    t.Fatalf("unexpected deterministic upstream order: %#v", rules)
  }
}

// TestIPASNSortUsesPythonSuffixOrdering 验证 IP-ASN 排序与原 Python 实现的顺序一致。
func TestIPASNSortUsesPythonSuffixOrdering(t *testing.T) {
  rules := []string{"IP-ASN,AS1 z", "IP-ASN,AS1 aa"}
  sortRuleList(rules)
  want := []string{"IP-ASN,AS1 aa", "IP-ASN,AS1 z"}
  if !reflect.DeepEqual(rules, want) {
    t.Fatalf("unexpected ASN order: %#v", rules)
  }
}

// TestIPSortPlacesValidNetworksBeforeInvalidValues 验证有效 IP 网段排在无效 IP 值之前。
func TestIPSortPlacesValidNetworksBeforeInvalidValues(t *testing.T) {
  rules := []string{"IP-CIDR,1", "IP-CIDR,10.0.0.0/8"}
  sortRuleList(rules)
  want := []string{"IP-CIDR,10.0.0.0/8", "IP-CIDR,1"}
  if !reflect.DeepEqual(rules, want) {
    t.Fatalf("unexpected IP order: %#v", rules)
  }
}

// TestOtherRuleSortUsesDigitPrefixGroup 验证其他规则按数字前缀分组排序。
func TestOtherRuleSortUsesDigitPrefixGroup(t *testing.T) {
  rules := []string{"CUSTOM,-a", "CUSTOM,1a"}
  sortRuleList(rules)
  want := []string{"CUSTOM,1a", "CUSTOM,-a"}
  if !reflect.DeepEqual(rules, want) {
    t.Fatalf("unexpected generic rule order: %#v", rules)
  }
}



// TestBuildDataReportsSuccessfulLocalSource 验证本地来源成功时也记录读取规则数量。
func TestBuildDataReportsSuccessfulLocalSource(t *testing.T) {
  loaded := map[string]sourceData{
    "custom_local": {
      Config: inputConfig{Type: "custom_local", Args: configArgs{Path: "Rules/data/custom.txt"}},
      Lines: []string{"# Custom rules", "DOMAIN,example.com", "DOMAIN-SUFFIX,example.org"},
    },
  }
  output := outputConfig{Type: "proxy", Args: configArgs{
    Path: "Rules/Proxy.txt",
    Sources: []string{"custom_local"},
  }}
  data, err := buildData(t.TempDir(), output, loaded)
  if err != nil {
    t.Fatal(err)
  }
  if len(data.Active) != 1 || len(data.SourceReports) != 1 {
    t.Fatalf("local source was not activated and reported: %#v", data)
  }
  report := data.SourceReports[0]
  if report.Kind != "本地" || report.Status != "成功" || report.Count != 2 {
    t.Fatalf("unexpected local source report: %#v", report)
  }
}

// TestBuildDataRejectsInvalidRemoteResults 验证空解析结果和无效规则不会进入最终合并。
func TestBuildDataRejectsInvalidRemoteResults(t *testing.T) {
  dedicatedParserRegistry["test_empty"] = func(source sourceData) (parsedSource, error) {
    return parsedSource{}, nil
  }
  dedicatedParserRegistry["test_invalid"] = func(source sourceData) (parsedSource, error) {
    return parsedSource{Rules: []string{"NOT-A-RULE"}}, nil
  }
  dedicatedParserRegistry["test_valid"] = func(source sourceData) (parsedSource, error) {
    return parsedSource{Rules: []string{"DOMAIN,valid.example"}}, nil
  }
  defer delete(dedicatedParserRegistry, "test_empty")
  defer delete(dedicatedParserRegistry, "test_invalid")
  defer delete(dedicatedParserRegistry, "test_valid")

  loaded := map[string]sourceData{
    "test_empty": {Config: inputConfig{Type: "test_empty", Args: configArgs{URI: "https://example.com/empty"}}},
    "test_invalid": {Config: inputConfig{Type: "test_invalid", Args: configArgs{URI: "https://example.com/invalid"}}},
    "test_valid": {Config: inputConfig{Type: "test_valid", Args: configArgs{URI: "https://example.com/valid"}}},
  }
  output := outputConfig{Type: "proxy", Args: configArgs{
    Path: "Rules/Proxy.txt",
    Sources: []string{"test_empty", "test_invalid", "test_valid"},
  }}
  data, err := buildData(t.TempDir(), output, loaded)
  if err != nil {
    t.Fatal(err)
  }
  if len(data.Active) != 1 || data.Active[0] != "test_valid" {
    t.Fatalf("invalid sources entered the active source list: %#v", data.Active)
  }
  if len(data.Upstream) != 1 || data.Upstream[0] != "DOMAIN,valid.example" {
    t.Fatalf("unexpected merged rules: %#v", data.Upstream)
  }
  if len(data.SourceReports) != 3 {
    t.Fatalf("expected reports for all sources: %#v", data.SourceReports)
  }
  for _, report := range data.SourceReports {
    if report.Type == "test_valid" && (report.Status != "成功" || report.Count != 1) {
      t.Errorf("valid source report is incorrect: %#v", report)
    }
    if report.Type != "test_valid" && (report.Status != "失败" || report.Error == "") {
      t.Errorf("invalid source was not reported as failed: %#v", report)
    }
  }
}

// TestSourceCountWarningOnlyReportsLargeChanges 验证数量异常只生成警告，不改变成功状态。
func TestSourceCountWarningOnlyReportsLargeChanges(t *testing.T) {
  previous := "状态：成功\n解析规则：1000 条（白名单过滤前）\n"
  warning := sourceCountWarning(previous, 400)
  if warning == "" || !strings.Contains(warning, "减少 600 条") {
    t.Fatalf("large count decrease was not reported: %q", warning)
  }
  if warning := sourceCountWarning(previous, 900); warning != "" {
    t.Fatalf("ordinary count change should not be warned: %q", warning)
  }
  if warning := sourceCountWarning("读取规则：40 条", 0); warning != "" {
    t.Fatalf("small baselines should not trigger count warnings: %q", warning)
  }
}

// TestWriteSourceReportsIncludesLocalSourceAndCountWarning 验证本地来源报告及数量变化警告。
func TestWriteSourceReportsIncludesLocalSourceAndCountWarning(t *testing.T) {
  root := t.TempDir()
  path := filepath.Join(root, "Rules", "reports", "custom_local.md")
  if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
    t.Fatal(err)
  }
  previous := "## CUSTOM_LOCAL 数据源处理报告\n更新时间：2000-01-01 00:00:00（北京时间）\n来源类型：本地\n状态：成功\n读取规则：1000 条\n"
  if err := os.WriteFile(path, []byte(previous), 0644); err != nil {
    t.Fatal(err)
  }
  data := &dataSet{SourceReports: []sourceReport{
    {Type: "custom_local", Kind: "本地", Count: 400, Status: "成功"},
  }}
  if err := writeSourceReports(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  content, err := os.ReadFile(path)
  if err != nil {
    t.Fatal(err)
  }
  for _, expected := range []string{"来源类型：本地", "读取规则：400 条", "数量变化警告：", "仅提示，不阻止更新"} {
    if !strings.Contains(string(content), expected) {
      t.Errorf("local source report is missing %q: %s", expected, content)
    }
  }
}

// TestSourceURLAllowsOnlyHTTPSAndLoopbackHTTP 验证明文 HTTP 仅允许本机模拟服务使用。
func TestSourceURLAllowsOnlyHTTPSAndLoopbackHTTP(t *testing.T) {
  if !validSourceURL("https://example.com/rules.txt") {
    t.Fatal("valid HTTPS source was rejected")
  }
  if !validSourceURL("http://127.0.0.1:8080/rules.txt") {
    t.Fatal("loopback HTTP fixture was rejected")
  }
  if validSourceURL("http://example.com/rules.txt") {
    t.Fatal("non-loopback HTTP source was accepted")
  }
}

// TestMakeWhitelistSupportsStandardWildcardSuffix 验证标准 *.example.com 白名单按域名后缀生效。
func TestMakeWhitelistSupportsStandardWildcardSuffix(t *testing.T) {
  domains, networks := makeWhitelist([]string{"*.example.com", "api*.invalid.example"}, nil)
  if !domains["example.com"] {
    t.Fatalf("standard wildcard suffix was not normalized: %#v", domains)
  }
  if domains["invalid.example"] {
    t.Fatalf("non-standard wildcard was accepted: %#v", domains)
  }
  if len(networks) != 0 {
    t.Fatalf("unexpected whitelist networks: %#v", networks)
  }

  rules := []string{
    "DOMAIN-SUFFIX,example.com",
    "DOMAIN-SUFFIX,sub.example.com",
    "DOMAIN-SUFFIX,example.net",
  }
  kept, removed, _ := filterWhitelist(rules, domains, nil)
  if !reflect.DeepEqual(kept, []string{"DOMAIN-SUFFIX,example.net"}) {
    t.Fatalf("unexpected rules kept after wildcard whitelist: %#v", kept)
  }
  if len(removed) != 2 {
    t.Fatalf("expected two rules to be removed, got %#v", removed)
  }
}
