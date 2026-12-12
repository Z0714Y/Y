package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func silenceRuleProcLog(t *testing.T) {
	t.Helper()
	oldLog := writeLog
	writeLog = func(string) {}
	t.Cleanup(func() { writeLog = oldLog })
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

	if data.Removed[0] || !data.Removed[1] {
		t.Fatalf("expected the first duplicate to remain, got %#v", data.Removed)
	}
	if len(data.Events) != 1 || data.Events[0].Type != "DUPLICATE" {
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



func TestReportTextEscaping(t *testing.T) {
	if got, want := escapeWorkflowCommand("a:b,c%\r\n", true), "a%3Ab%2Cc%25%0D%0A"; got != want {
		t.Fatalf("escapeWorkflowCommand() = %q, want %q", got, want)
	}
	if got, want := markdownCode("value"), "`value`"; got != want {
		t.Fatalf("markdownCode() = %q, want %q", got, want)
	}
	if got, want := markdownCode("a`b"), "``a`b``"; got != want {
		t.Fatalf("markdownCode() = %q, want %q", got, want)
	}
}

func TestWriteReportIncludesCustomCleanupInstruction(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "Rules", "data"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GITHUB_STEP_SUMMARY", "")

	data := &dataSet{
		Output: outputConfig{Name: "proxy"},
		Events: []event{{
			Type: "COVERED",
			Rule: "DOMAIN,sub.example.com",
			Other: "DOMAIN-SUFFIX,example.com",
			Source: "自定义",
			OtherSource: "remote",
		}},
	}
	if err := writeReport(root, []*dataSet{data}); err != nil {
		t.Fatalf("writeReport() error = %v", err)
	}

	content, err := os.ReadFile(filepath.Join(root, "Rules", "data", "report.md"))
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	for _, want := range []string{
		"## 规则冲突",
		"自定义规则被覆盖",
		"DOMAIN,sub.example.com",
		"请到对应的自定义输入文件中手动删除",
	} {
		if !strings.Contains(string(content), want) {
			t.Errorf("report does not contain %q", want)
		}
	}
}


func TestAppendReportList(t *testing.T) {
	for _, tc := range []struct {
		name  string
		items []string
		want  string
		details int
	}{
		{name: "empty"},
		{name: "one", items: []string{"a"}, want: "<p>a</p>"},
		{name: "two", items: []string{"a", "b"}, want: "<p>a</p>\n<p>b</p>"},
		{name: "three", items: []string{"a", "b", "c", "d"}, want: "<ul>\n<li style=\"list-style:none\"><details>\n<summary>展开更多</summary>\n<div>a</div>\n<p>b</p>\n<p>c</p>\n<p>d</p>\n</details></li>\n</ul>", details: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines := []string{}
			appendReportList(&lines, tc.items)
			got := strings.Join(lines, "\n")
			if got != tc.want {
				t.Errorf("appendReportList() = %q, want %q", got, tc.want)
			}
			if count := strings.Count(got, "<details>"); count != tc.details {
				t.Errorf("appendReportList() has %d details, want %d", count, tc.details)
			}
		})
	}
}

func TestReportListsAreCollapsible(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "Rules", "data"), 0755); err != nil {
		t.Fatal(err)
	}
	summary := filepath.Join(root, "step-summary.md")
	t.Setenv("GITHUB_STEP_SUMMARY", summary)

	data := &dataSet{
		Output: outputConfig{Name: "proxy"},
		SourceReports: []sourceReport{{
			Type: "v2fly",
			Kind: "远程",
			Status: "部分成功",
			Count: 10,
			Warnings: []string{
        "CN 跳过 3 条无法安全转换的正则表达式规则",
        "ALPHABET 跳过 2 条无法安全转换的正则表达式规则",
        "TEST 跳过 1 条无法安全转换的正则表达式规则",
      },
		}},
		Events: []event{
			{Type: "DUPLICATE", Rule: "DOMAIN,a.example.com", Other: "DOMAIN,a.example.com", Source: "local A", OtherSource: "remote B", Action: "与远程规则重复，已移除本地规则"},
            {Type: "DUPLICATE", Rule: "DOMAIN,a2.example.com", Other: "DOMAIN,a2.example.com", Source: "custom A", OtherSource: "custom B", Action: "与另一条自定义规则完全重复"},
            {Type: "DUPLICATE", Rule: "DOMAIN,a3.example.com", Other: "DOMAIN,a3.example.com", Source: "custom C", OtherSource: "custom D", Action: "与另一条自定义规则完全重复"},
			{Type: "COVERED", Rule: "DOMAIN,b.example.com", Other: "DOMAIN-SUFFIX,example.com"},
			{Type: "UPSTREAM_DUPLICATE", Rule: "DOMAIN,c.example.com", Other: "DOMAIN,c.example.com"},
			{Type: "UPSTREAM_COVERED", Rule: "DOMAIN,d.example.com", Other: "DOMAIN-SUFFIX,example.com"},
		},
		WhiteRemoved: []pair{{Rule: "DOMAIN,e.example.com", Cover: "DOMAIN-SUFFIX,example.com"}},
		WhiteConflicts: []pair{
          {Rule: "DOMAIN,f.example.com", Cover: "DOMAIN-SUFFIX,example.com"},
          {Rule: "DOMAIN,f2.example.com", Cover: "DOMAIN-SUFFIX,example.com"},
          {Rule: "DOMAIN,f3.example.com", Cover: "DOMAIN-SUFFIX,example.com"},
        },
	}
	if err := writeSourceReports(root, []*dataSet{data}); err != nil {
		t.Fatalf("writeSourceReports() error = %v", err)
	}
	if err := writeReport(root, []*dataSet{data}); err != nil {
		t.Fatalf("writeReport() error = %v", err)
	}

	content, err := os.ReadFile(filepath.Join(root, "Rules", "data", "report.md"))
	if err != nil {
		t.Fatal(err)
	}
	report := string(content)
	for _, want := range []string{
		"**`V2FLY` · 处理详情（3 项）**",
		"<div>异常：CN 跳过 3 条无法安全转换的正则表达式规则</div>",
		"<p>异常：ALPHABET 跳过 2 条无法安全转换的正则表达式规则</p>",
		"<summary>展开更多</summary>",
		"完全重复",
		"自定义规则被覆盖",
		"远程规则重复",
		"远程规则覆盖",
		"白名单过滤",
		"白名单未生效",
		"DOMAIN,c.example.com",
		"DOMAIN,d.example.com",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report does not contain %q", want)
		}
	}
	if got := strings.Count(report, "<details>"); got != 3 {
		t.Errorf("report has %d collapsible sections, want 3", got)
	}
	if strings.Contains(report, "<summary>展开 proxy 明细（10 项）</summary>") {
		t.Error("proxy details must be visible by default, without an outer expand control")
	}
	if !strings.Contains(report, "<li style=\"list-style:none\"><details>") ||
		strings.Contains(report, "<ul style=") {
		t.Error("expand controls and expanded rules must share the same list indentation without nested lists")
	}
	if !strings.Contains(report, "<p>") ||
		!strings.Contains(report, "自定义 ↔ 远程") ||
		!strings.Contains(report, "自定义 ↔ 自定义") {
		t.Error("collapsed rules must be rendered as spaced paragraph blocks and duplicate sources must be classified")
	}
	conflictStart := strings.Index(report, "### proxy")
	if conflictStart < 0 {
		t.Fatal("proxy conflict section not found")
	}
	proxyDetails := report[conflictStart:]
	for _, want := range []string{
		"DOMAIN,a.example.com", "DOMAIN,a2.example.com", "DOMAIN,a3.example.com",
		"DOMAIN,f.example.com", "DOMAIN,f2.example.com", "DOMAIN,f3.example.com",
	} {
		if !strings.Contains(proxyDetails, want) {
			t.Errorf("proxy details do not contain %q", want)
		}
	}
	folds := strings.Split(proxyDetails, "<summary>展开更多</summary>")
	if len(folds) != 3 {
		t.Fatalf("proxy details contain %d expand-more controls, want 2", len(folds)-1)
	}
	for _, rule := range []string{
		"DOMAIN,a2.example.com", "DOMAIN,a3.example.com",
		"DOMAIN,f2.example.com", "DOMAIN,f3.example.com",
	} {
		if !strings.Contains(proxyDetails, "<p>"+rule+" →") {
			t.Errorf("collapsed details do not contain %q as a paragraph", rule)
		}
	}
	for _, rule := range []string{
		"DOMAIN,a.example.com", "DOMAIN,f.example.com",
	} {
		if !strings.Contains(proxyDetails, "<div>"+rule+" →") {
			t.Errorf("collapsed details do not contain %q as the first item", rule)
		}
	}

	stepSummary, err := os.ReadFile(summary)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stepSummary), "<summary>展开更多</summary>") {
		t.Error("GitHub Actions summary does not contain a collapsible detail section")
	}
}


func TestConvertLoonRules(t *testing.T) {
  input := []string{
    "DOMAIN,www.example.com",
    "DOMAIN-SUFFIX,example.com",
    "DOMAIN-KEYWORD,example",
    "DOMAIN-WILDCARD,*.example.com",
    "USER-AGENT,Example",
    "IP-CIDR,192.0.2.0/24",
    "IP-CIDR6,2001:db8::/32",
    "IP-ASN,AS64500",
    "GEOIP,CN",
    "// retained comment",
    "",
  }
  want := []string{
    "www.example.com",
    ".example.com",
    "DOMAIN-KEYWORD,example",
    "DOMAIN-WILDCARD,*.example.com",
    "USER-AGENT,Example",
    "IP-CIDR,192.0.2.0/24",
    "IP-CIDR6,2001:db8::/32",
    "IP-ASN,AS64500",
    "GEOIP,CN",
    "// retained comment",
    "",
  }
  if got := convertLoonRules(input); !reflect.DeepEqual(got, want) {
    t.Fatalf("convertLoonRules() = %#v, want %#v", got, want)
  }
}

func TestWriteLoonOutput(t *testing.T) {
  root := t.TempDir()
  path := filepath.Join(root, "Rules", "Direct.txt")
  data := &dataSet{
    Path: path,
    Body: []string{"// retained comment", "DOMAIN,www.example.com", "DOMAIN-SUFFIX,example.com", "GEOIP,CN"},
    Entries: []entry{
      {Rule: "DOMAIN,www.example.com"},
      {Rule: "DOMAIN-SUFFIX,example.com"},
      {Rule: "GEOIP,CN"},
    },
    Removed: map[int]bool{},
  }
  updated := "2026-12-11 12:34:56"
  if err := writeLoonOutput(root, data, updated); err != nil {
    t.Fatalf("writeLoonOutput() error = %v", err)
  }
  output := filepath.Join(root, "Rules", "Direct-loon.txt")
  content, err := os.ReadFile(output)
  if err != nil {
    t.Fatalf("read Loon output: %v", err)
  }
  value := string(content)
  for _, want := range []string{
    "# NAME: Direct-loon.txt",
    "# UPDATED: " + updated,
    "// retained comment",
    "www.example.com",
    ".example.com",
    "GEOIP,CN",
  } {
    if !strings.Contains(value, want) {
      t.Errorf("Loon output does not contain %q", want)
    }
  }
  if strings.Contains(value, "DOMAIN,www.example.com") || strings.Contains(value, "DOMAIN-SUFFIX,example.com") {
    t.Error("Loon output still contains full DOMAIN rule prefixes")
  }
}

func TestRemoteCoverageAcrossSourceOrder(t *testing.T) {
	silenceRuleProcLog(t)
	data := &dataSet{
		OrderedEntries: []entry{
			{Rule: "DOMAIN-SUFFIX,afa.gov.tw", Source: "narrow"},
			{Rule: "DOMAIN-SUFFIX,gov.tw", Source: "broad"},
			{Rule: "IP-CIDR,192.0.2.0/25", Source: "narrow-ip"},
			{Rule: "IP-CIDR,192.0.2.0/24", Source: "broad-ip"},
		},
	}
	deduplicate(data)

	want := []string{"DOMAIN-SUFFIX,gov.tw", "IP-CIDR,192.0.2.0/24"}
	if !reflect.DeepEqual(data.Upstream, want) {
		t.Fatalf("upstream rules = %#v, want %#v", data.Upstream, want)
	}
	if len(data.Events) != 2 {
		t.Fatalf("expected two cross-source coverage events, got %#v", data.Events)
	}
	if data.Events[0].Source != "narrow" || data.Events[0].Other != "DOMAIN-SUFFIX,gov.tw" {
		t.Fatalf("unexpected domain coverage event: %#v", data.Events[0])
	}
	if data.Events[1].Source != "narrow-ip" || data.Events[1].Other != "IP-CIDR,192.0.2.0/24" {
		t.Fatalf("unexpected network coverage event: %#v", data.Events[1])
	}
}


func TestNormalizeOutputForCompare(t *testing.T) {
	old := "# NAME: Proxy.txt\n# UPDATED: old\n# ADDED: 2\n# REMOVED: 1\n# TOTAL: 10\n\n# UPDATED: body-old\nDOMAIN,example.com"
	current := "# NAME: Proxy.txt\n# UPDATED: new\n# ADDED: 0\n# REMOVED: 0\n# TOTAL: 10\n\n# UPDATED: body-new\nDOMAIN,example.com"
	if normalizeOutputForCompare(old) == normalizeOutputForCompare(current) {
		t.Fatal("正文中的同名前缀注释变化不能被忽略")
	}

	old = "# NAME: Proxy.txt\n# UPDATED: old\n# ADDED: 2\n# REMOVED: 1\n# TOTAL: 10\n\nDOMAIN,example.com"
	current = "# NAME: Proxy.txt\n# UPDATED: new\n# ADDED: 0\n# REMOVED: 0\n# TOTAL: 10\n\nDOMAIN,example.com"
	if normalizeOutputForCompare(old) != normalizeOutputForCompare(current) {
		t.Fatal("文件头部动态字段变化应被忽略")
	}
}
