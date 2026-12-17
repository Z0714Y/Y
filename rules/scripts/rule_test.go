package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// silenceRuleProcLog 在测试期间屏蔽规则处理日志，并在结束时恢复输出目标。
func silenceRuleProcLog(t *testing.T) {
	t.Helper()
	oldLog := writeLog
	writeLog = func(string) {}
	t.Cleanup(func() { writeLog = oldLog })
}

// 验证自定义规则去重。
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

// 验证重复事件处理结果具有确定性。
func TestDeduplicateDuplicateEventsAreDeterministic(t *testing.T) {
	silenceRuleProcLog(t)
	data := &dataSet{
		Entries: []entry{
			{Rule: "DOMAIN,z.example", Source: "自定义", Section: 0, Index: 0},
			{Rule: "DOMAIN,z.example", Source: "自定义", Section: 1, Index: 0},
			{Rule: "DOMAIN,a.example", Source: "自定义", Section: 2, Index: 0},
			{Rule: "DOMAIN,a.example", Source: "自定义", Section: 3, Index: 0},
		},
	}
	deduplicate(data)
	if len(data.Events) != 2 {
		t.Fatalf("events = %#v, want two duplicate events", data.Events)
	}
	if data.Events[0].Rule != "DOMAIN,a.example" || data.Events[1].Rule != "DOMAIN,z.example" {
		t.Fatalf("duplicate events are not sorted: %#v", data.Events)
	}
}

// 验证域名规则去重时保留必要覆盖范围。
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

// 验证 IP 规则去重时保留必要覆盖范围。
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

// 验证自定义规则与远程规则之间的去重。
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

// 验证远程来源优先级。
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

// 验证规则正文合并与排序。
func TestPrepareBodyMergesAndSortsRules(t *testing.T) {
	data := &dataSet{
		Sections: []section{{Comments: []string{"// retained comment"}}},
		Entries: []entry{
			{Rule: "IP-CIDR,192.0.2.0/24"},
			{Rule: "DOMAIN-SUFFIX,example.com"},
			{Rule: "DOMAIN,example.com"},
			{Rule: "DOMAIN,removed.example"},
		},
		Removed:  map[int]bool{3: true},
		Upstream: []string{"GEOIP,CN", "GEOIP,PRIVATE"},
	}
	prepareBody(data)
	want := []string{
		"// retained comment",
		"DOMAIN,example.com",
		"DOMAIN-SUFFIX,example.com",
		"IP-CIDR,192.0.2.0/24",
		"GEOIP,CN",
		"GEOIP,PRIVATE",
	}
	if !reflect.DeepEqual(data.Body, want) {
		t.Fatalf("body = %#v, want %#v", data.Body, want)
	}
}

// 验证规则必须符合标准化格式。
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

// 验证规则构造辅助函数。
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

// 验证来源 URL 校验。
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

// 验证规则排序。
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

// 验证报告文本转义。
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

// 验证报告包含自定义规则清理说明。
func TestWriteReportIncludesCustomCleanupInstruction(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "rules", "data"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GITHUB_STEP_SUMMARY", "")

	data := &dataSet{
		Output: outputConfig{Target: "proxy"},
		Events: []event{{
			Type:        "COVERED",
			Rule:        "DOMAIN,sub.example.com",
			Other:       "DOMAIN-SUFFIX,example.com",
			Source:      "自定义",
			OtherSource: "remote",
		}},
	}
	if err := writeReport(root, []*dataSet{data}); err != nil {
		t.Fatalf("writeReport() error = %v", err)
	}

	content, err := os.ReadFile(filepath.Join(root, "rules", "data", "report.md"))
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

// 验证报告列表追加。
func TestAppendReportList(t *testing.T) {
	for _, tc := range []struct {
		name    string
		items   []string
		want    string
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

// 验证报告列表正确转义 HTML。
func TestAppendReportListEscapesHTML(t *testing.T) {
	lines := []string{}
	appendReportList(&lines, []string{`<img src=x onerror=alert(1)> & "quote" 'single'`})
	got := strings.Join(lines, "\n")
	for _, want := range []string{"&lt;img", "&gt;", "&amp;", "&#34;quote&#34;", "&#39;single&#39;"} {
		if !strings.Contains(got, want) {
			t.Errorf("appendReportList() did not escape %q: %s", want, got)
		}
	}
	if strings.Contains(got, "<img") {
		t.Fatalf("unescaped HTML reached report: %s", got)
	}
}

// 验证报告列表使用可折叠结构。
func TestReportListsAreCollapsible(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "rules", "data"), 0755); err != nil {
		t.Fatal(err)
	}
	summary := filepath.Join(root, "step-summary.md")
	t.Setenv("GITHUB_STEP_SUMMARY", summary)

	data := &dataSet{
		Output: outputConfig{Target: "proxy"},
		SourceReports: []sourceReport{{
			Type:   "v2fly",
			Kind:   "远程",
			Status: "部分成功",
			Count:  10,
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

	content, err := os.ReadFile(filepath.Join(root, "rules", "data", "report.md"))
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

// 验证规则转换为 Loon 格式。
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

// 验证 Loon 规则文件写入。
func TestWriteLoonOutput(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "rules", "direct.txt")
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
	output := filepath.Join(root, "rules", "direct-loon.txt")
	content, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("read Loon output: %v", err)
	}
	value := string(content)
	for _, want := range []string{
		"# NAME: direct-loon.txt",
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

// 验证不同来源顺序下的远程规则覆盖关系。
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

// 验证比较前输出内容标准化。
func TestNormalizeOutputForCompare(t *testing.T) {
	old := "# NAME: proxy.txt\n# UPDATED: old\n# ADDED: 2\n# REMOVED: 1\n# TOTAL: 10\n\n# UPDATED: body-old\nDOMAIN,example.com"
	current := "# NAME: proxy.txt\n# UPDATED: new\n# ADDED: 0\n# REMOVED: 0\n# TOTAL: 10\n\n# UPDATED: body-new\nDOMAIN,example.com"
	if normalizeOutputForCompare(old) == normalizeOutputForCompare(current) {
		t.Fatal("正文中的同名前缀注释变化不能被忽略")
	}

	old = "# NAME: proxy.txt\n# UPDATED: old\n# ADDED: 2\n# REMOVED: 1\n# TOTAL: 10\n\nDOMAIN,example.com"
	current = "# NAME: proxy.txt\n# UPDATED: new\n# ADDED: 0\n# REMOVED: 0\n# TOTAL: 10\n\nDOMAIN,example.com"
	if normalizeOutputForCompare(old) != normalizeOutputForCompare(current) {
		t.Fatal("文件头部动态字段变化应被忽略")
	}
}

// testBool 返回布尔值指针，用于构造可选配置字段。
func testBool(value bool) *bool { return &value }

// writeTestConfig 将测试配置写入临时仓库目录。
func writeTestConfig(t *testing.T, root string, content string) {
	t.Helper()
	path := filepath.Join(root, "rules", "scripts", "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

// 验证配置结构与字段校验。
func TestParseConfigValidation(t *testing.T) {
	valid := `{"input":[{"name":"local","type":"custom_parser.go","target":"direct","enabled":true,"args":{"path":"rules/data/direct-custom.txt"}}],"output":[{"target":"direct","args":{"path":"rules/direct.txt"}}]}`
	tests := []struct {
		name    string
		data    []byte
		wantErr bool
	}{
		{name: "valid", data: []byte(valid)},
		{name: "unknown field", data: []byte(strings.Replace(valid, "\"name\":\"local\"", "\"name\":\"local\",\"unknown\":true", 1)), wantErr: true},
		{name: "multiple values", data: []byte(valid + ` {}`), wantErr: true},
		{name: "invalid JSON", data: []byte(`{"input":[}`), wantErr: true},
		{name: "missing arrays", data: []byte(`{}`), wantErr: true},
		{name: "empty input", data: []byte(`{"input":[],"output":[]}`), wantErr: true},
		{name: "invalid UTF-8", data: []byte{0xff}, wantErr: true},
		{name: "oversized", data: append([]byte(valid), bytes.Repeat([]byte(" "), (1<<20)+1)...), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseConfig(tt.data)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// 验证配置拒绝目录穿越及冲突路径。
func TestValidateConfigRejectsUnsafeAndConflictingPaths(t *testing.T) {
	root := t.TempDir()
	base := func() configFile {
		return configFile{
			Input: []inputConfig{{
				Name: "local", Type: "custom_parser.go", Target: "direct",
				Enabled: testBool(true), Args: inputConfigArgs{Path: "rules/data/direct-custom.txt"},
			}},
			Output: []outputConfig{{Target: "direct", Args: outputConfigArgs{Path: "rules/direct.txt"}}},
		}
	}
	tests := []struct {
		name string
		edit func(*configFile)
	}{
		{name: "invalid output target", edit: func(c *configFile) { c.Output[0].Target = "Direct" }},
		{name: "duplicate output", edit: func(c *configFile) { c.Output = append(c.Output, c.Output[0]) }},
		{name: "missing output path", edit: func(c *configFile) { c.Output[0].Args.Path = "" }},
		{name: "output traversal", edit: func(c *configFile) { c.Output[0].Args.Path = "../direct.txt" }},
		{name: "output overlaps input", edit: func(c *configFile) { c.Output[0].Args.Path = "rules/data" }},
		{name: "output in protected scripts", edit: func(c *configFile) { c.Output[0].Args.Path = "rules/scripts/output.txt" }},
		{name: "duplicate input", edit: func(c *configFile) { c.Input = append(c.Input, c.Input[0]) }},
		{name: "missing enabled", edit: func(c *configFile) { c.Input[0].Enabled = nil }},
		{name: "unknown target", edit: func(c *configFile) { c.Input[0].Target = "proxy" }},
		{name: "both input paths", edit: func(c *configFile) { c.Input[0].Args.URI = "https://example.com/rules" }},
		{name: "missing input path", edit: func(c *configFile) { c.Input[0].Args.Path = "" }},
		{name: "invalid input name", edit: func(c *configFile) { c.Input[0].Name = "Local-Input" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := base()
			tt.edit(&cfg)
			if _, err := validateConfig(root, cfg); err == nil {
				t.Fatal("validateConfig() unexpectedly succeeded")
			}
		})
	}
}

// 验证 HTTP 来源遵循 enabled 设置并报告非法 URI。
func TestLoadConfigWithHTTPRespectsEnabledAndReportsInvalidURI(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "rules", "data"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "rules", "data", "direct-custom.txt"), []byte("DOMAIN,example.com\n"), 0644); err != nil {
		t.Fatal(err)
	}
	config := `{
		"input": [
			{"name":"geoip","type":"geoip","target":"direct","enabled":true},
			{"name":"local","type":"custom_parser.go","target":"direct","enabled":true,"args":{"path":"rules/data/direct-custom.txt"}},
			{"name":"disabled","type":"custom_parser.go","target":"direct","enabled":false,"args":{"path":"rules/data/direct-custom.txt"}},
			{"name":"remote","type":"custom_parser.go","target":"direct","enabled":true,"args":{"uri":"ftp://example.com/rules"}}
		],
		"output": [{"target":"direct","args":{"path":"rules/direct.txt"}}]
	}`
	writeTestConfig(t, root, config)

	cfg, loaded, outputs, err := loadConfigWithHTTP(root, buildHTTPHelpers())
	if err != nil {
		t.Fatalf("loadConfigWithHTTP() error = %v", err)
	}
	if len(cfg.Input) != 4 || len(outputs) != 1 {
		t.Fatalf("loaded config sizes = input %d, output %d", len(cfg.Input), len(outputs))
	}
	if len(loaded) != 3 {
		t.Fatalf("loaded sources = %d, want 3 enabled sources", len(loaded))
	}
	if _, ok := loaded["disabled"]; ok {
		t.Fatal("disabled source was loaded")
	}
	if got := loaded["local"].Lines; !reflect.DeepEqual(got, []string{"DOMAIN,example.com"}) {
		t.Fatalf("local source lines = %#v", got)
	}
	if loaded["remote"].Error == "" {
		t.Fatal("invalid remote URI was not recorded as a source error")
	}
	if loaded["geoip"].Error != "" {
		t.Fatalf("built-in GeoIP source has error: %s", loaded["geoip"].Error)
	}
}

// 验证安全路径拒绝目录穿越和符号链接。
func TestSafePathRejectsTraversalAndSymlinks(t *testing.T) {
	root := t.TempDir()
	if _, err := safePath(root, "../outside"); err == nil {
		t.Fatal("safePath() accepted a path escaping the repository")
	}
	if _, err := safePath(root, filepath.Join(string(filepath.Separator), "outside")); err == nil {
		t.Fatal("safePath() accepted an absolute path")
	}
	if _, err := safePath(root, "."); err == nil {
		t.Fatal("safePath() accepted the repository root")
	}

	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := safePath(root, filepath.Join("linked", "file.txt")); err == nil {
		t.Fatal("safePath() accepted a path through a symbolic link")
	}
}

// 验证原子写入替换文件内容。
func TestWriteAtomicFileReplacesContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "rules.txt")
	if err := writeAtomicFile(path, []byte("first\n")); err != nil {
		t.Fatalf("first writeAtomicFile() error = %v", err)
	}
	if err := writeAtomicFile(path, []byte("second\n")); err != nil {
		t.Fatalf("second writeAtomicFile() error = %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "second\n" {
		t.Fatalf("file content = %q, want second line", content)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "rules.txt" {
		t.Fatalf("temporary files were not cleaned up: %#v", entries)
	}
}

// 验证输出统计及文件头生成。
func TestCalculateOutputStatisticsAndHeader(t *testing.T) {
	data := &dataSet{
		Entries: []entry{
			{Rule: "DOMAIN,keep.example"},
			{Rule: "DOMAIN,removed.example"},
		},
		Removed: map[int]bool{1: true},
		Upstream: []string{"GEOIP,CN"},
		Old: []string{"DOMAIN,keep.example", "DOMAIN,old.example"},
		SourceReports: []sourceReport{
			{Type: "custom_a", Kind: "本地", Count: 2, Status: "成功"},
			{Type: "custom_b", Kind: "本地", Count: 3, Status: "成功"},
			{Type: "remote", Kind: "远程", Count: 1, Status: "成功"},
			{Type: "failed", Kind: "远程", Count: 99, Status: "失败"},
		},
	}
	stats := calculateOutputStatistics(data)
	if stats.Added != 1 || stats.Removed != 1 {
		t.Fatalf("added/removed = %d/%d, want 1/1", stats.Added, stats.Removed)
	}
	if len(stats.NewRules) != 2 || stats.TypeCounts["DOMAIN"] != 1 || stats.TypeCounts["GEOIP"] != 1 {
		t.Fatalf("unexpected statistics: %#v", stats)
	}
	if stats.SourceSummary != "自定义:5条 + remote:1条" {
		t.Fatalf("source summary = %q", stats.SourceSummary)
	}
	header := buildOutputHeader("direct.txt", stats, "2026-12-16 12:00:00")
	joined := strings.Join(header, "\n")
	for _, want := range []string{
		"# NAME: direct.txt", "# UPDATED: 2026-12-16 12:00:00",
		"# DOMAIN: 1", "# GEOIP: 1", "# ADDED: 1", "# REMOVED: 1",
		"# TOTAL: 2 (自定义:5条 + remote:1条)",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("header does not contain %q", want)
		}
	}
}

// 验证规则输出文件包含文件头和规则正文。
func TestWriteOutputFileWritesHeaderAndRules(t *testing.T) {
	silenceRuleProcLog(t)
	path := filepath.Join(t.TempDir(), "direct.txt")
	stats := outputStatistics{
		NewRules: map[string]bool{"DOMAIN,example.com": true, "GEOIP,CN": true},
		TypeCounts: map[string]int{"DOMAIN": 1, "GEOIP": 1},
	}
	body := []string{"DOMAIN,example.com", "GEOIP,CN"}
	if err := writeOutputFile(path, body, nil, stats, "2026-12-16 12:00:00"); err != nil {
		t.Fatalf("writeOutputFile() error = %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	value := string(content)
	for _, want := range []string{
		"# NAME: direct.txt", "# DOMAIN: 1", "# GEOIP: 1",
		"DOMAIN,example.com", "\n\nGEOIP,CN\n",
	} {
		if !strings.Contains(value, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
}

// 验证 HTTP 来源请求及响应处理。
func TestHTTPSourceFetch(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodGet || r.Header.Get("User-Agent") != "Mozilla/5.0" {
			t.Errorf("unexpected request: method=%s user-agent=%q", r.Method, r.Header.Get("User-Agent"))
		}
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("\ufeffDOMAIN,example.com\n"))
	}))
	defer server.Close()

	helpers := buildHTTPHelpers()
	raw, err := helpers.fetchSourceRaw(server.URL + "/rules")
	if err != nil {
		t.Fatalf("fetchSourceRaw() error = %v", err)
	}
	if string(raw) != "\ufeffDOMAIN,example.com\n" {
		t.Fatalf("raw response = %q", raw)
	}
	text, err := helpers.fetchSource(server.URL + "/rules")
	if err != nil {
		t.Fatalf("fetchSource() error = %v", err)
	}
	if text != "DOMAIN,example.com\n" {
		t.Fatalf("fetchSource() = %q, BOM should be removed", text)
	}
	if _, err := helpers.fetchSource(server.URL + "/missing"); err == nil || !strings.Contains(err.Error(), "HTTP 404") {
		t.Fatalf("404 response error = %v", err)
	}
	if requests != 3 {
		t.Fatalf("request count = %d, want 3 without retrying HTTP 404", requests)
	}
}

// 验证本地数据与 GeoIP 数据合并。
func TestBuildDataWithHTTPCombinesLocalAndGeoIP(t *testing.T) {
	root := t.TempDir()
	loaded := map[string]sourceData{
		"custom_direct": {
			Config: inputConfig{
				Name: "custom_direct", Type: "custom_parser.go", Target: "direct",
				Enabled: testBool(true), Args: inputConfigArgs{Path: "rules/data/direct-custom.txt"},
			},
			Order: 0,
			Lines: []string{"// custom rules", "DOMAIN,example.com"},
		},
		"geoip": {
			Config: inputConfig{
				Name: "geoip", Type: "geoip", Target: "direct", Enabled: testBool(true),
			},
			Order: 1,
		},
	}
	output := outputConfig{Target: "direct", Args: outputConfigArgs{Path: "rules/direct.txt"}}
	data, err := buildDataWithHTTP(root, output, loaded, buildHTTPHelpers())
	if err != nil {
		t.Fatalf("buildDataWithHTTP() error = %v", err)
	}
	want := []string{
		"DOMAIN,example.com",
		"GEOIP,CN",
		"GEOIP,PRIVATE",
	}
	if len(data.Sections) != 1 || !reflect.DeepEqual(data.Sections[0].Rules, []string{"DOMAIN,example.com"}) {
		t.Fatalf("local sections = %#v", data.Sections)
	}
	got := make([]string, 0, len(data.OrderedEntries))
	for _, item := range data.OrderedEntries {
		got = append(got, item.Rule)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ordered rules = %#v, want %#v", got, want)
	}
	if !reflect.DeepEqual(data.Active, []string{"custom_direct", "geoip"}) {
		t.Fatalf("active sources = %#v", data.Active)
	}
	if data.Incomplete || len(data.SourceReports) != 2 {
		t.Fatalf("unexpected build status: incomplete=%v reports=%#v", data.Incomplete, data.SourceReports)
	}
}

// 验证本地输入缺失时 HTTP 配置加载行为。
func TestLoadConfigWithHTTPMissingLocalInput(t *testing.T) {
	root := t.TempDir()
	config := `{
		"input": [{
			"name": "local",
			"type": "custom_parser.go",
			"target": "direct",
			"enabled": true,
			"args": {"path": "rules/data/missing.txt"}
		}],
		"output": [{"target": "direct", "args": {"path": "rules/direct.txt"}}]
	}`
	writeTestConfig(t, root, config)

	_, loaded, _, err := loadConfigWithHTTP(root, buildHTTPHelpers())
	if err != nil {
		t.Fatalf("loadConfigWithHTTP() should retain source-level errors, got %v", err)
	}
	source, ok := loaded["local"]
	if !ok {
		t.Fatal("local source is missing from loaded sources")
	}
	if source.Error == "" {
		t.Fatal("missing local input file was not recorded as a source error")
	}
}

// 验证单个来源失败不会中断其他来源处理。
func TestBuildDataWithHTTPContinuesAfterSourceFailure(t *testing.T) {
	root := t.TempDir()
	loaded := map[string]sourceData{
		"broken": {
			Config: inputConfig{
				Name: "broken", Type: "custom_parser.go", Target: "direct",
				Enabled: testBool(true), Args: inputConfigArgs{URI: "https://example.com/rules"},
			},
			Order: 0,
			Error: "simulated source failure",
		},
		"local": {
			Config: inputConfig{
				Name: "local", Type: "custom_parser.go", Target: "direct",
				Enabled: testBool(true), Args: inputConfigArgs{Path: "rules/data/direct-custom.txt"},
			},
			Order: 1,
			Lines: []string{"DOMAIN,example.com"},
		},
	}
	output := outputConfig{Target: "direct", Args: outputConfigArgs{Path: "rules/direct.txt"}}
	data, err := buildDataWithHTTP(root, output, loaded, buildHTTPHelpers())
	if err != nil {
		t.Fatalf("buildDataWithHTTP() error = %v", err)
	}
	if !data.Incomplete {
		t.Fatal("failed source did not mark the output as incomplete")
	}
	if !reflect.DeepEqual(data.Active, []string{"local"}) {
		t.Fatalf("active sources = %#v, want only local", data.Active)
	}
	if len(data.Sections) != 1 || !reflect.DeepEqual(data.Sections[0].Rules, []string{"DOMAIN,example.com"}) {
		t.Fatalf("successful source rules were not retained: %#v", data.Sections)
	}
	if len(data.SourceReports) != 2 ||
		data.SourceReports[0].Status != "失败" ||
		data.SourceReports[1].Status != "成功" {
		t.Fatalf("source report statuses = %#v", data.SourceReports)
	}
}

// 验证无变化时跳过写入并遵循强制写入参数。
func TestWriteOutputFileSkipsUnchangedAndHonorsForce(t *testing.T) {
	silenceRuleProcLog(t)
	path := filepath.Join(t.TempDir(), "direct.txt")
	stats := outputStatistics{
		NewRules: map[string]bool{"DOMAIN,example.com": true},
		TypeCounts: map[string]int{"DOMAIN": 1},
	}
	body := []string{"DOMAIN,example.com"}
	initial := append(buildOutputHeader("direct.txt", stats, "2026-12-15 12:00:00"), body...)
	initialContent := strings.Join(initial, "\n") + "\n"
	if err := os.WriteFile(path, []byte(initialContent), 0644); err != nil {
		t.Fatal(err)
	}
	old, err := linesFromFile(path)
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("RULE_FORCE_UPDATE", "false")
	if err := writeOutputFile(path, body, old, stats, "2026-12-16 12:00:00"); err != nil {
		t.Fatalf("writeOutputFile() error = %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != initialContent {
		t.Fatal("unchanged rules unexpectedly rewrote the output file")
	}

	t.Setenv("RULE_FORCE_UPDATE", "true")
	if err := writeOutputFile(path, body, old, stats, "2026-12-16 12:00:00"); err != nil {
		t.Fatalf("forced writeOutputFile() error = %v", err)
	}
	content, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "# UPDATED: 2026-12-16 12:00:00") {
		t.Fatal("forced update did not refresh the output header")
	}
}

// 验证拒绝不安全重定向及超限 HTTP 响应。
func TestHTTPSourceRejectsUnsafeRedirectAndOversizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "http://example.com/rules", http.StatusFound)
		case "/large":
			w.Header().Set("Content-Length", "134217729")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	helpers := buildHTTPHelpers()
	if _, err := helpers.fetchSource(server.URL + "/redirect"); err == nil ||
		!strings.Contains(err.Error(), "refusing unsafe source redirect") {
		t.Fatalf("unsafe redirect error = %v", err)
	}
	if _, err := helpers.fetchSourceRaw(server.URL + "/large"); err == nil ||
		!strings.Contains(err.Error(), "exceeds 128 MiB limit") {
		t.Fatalf("oversized response error = %v", err)
	}
}

// 验证来源报告更新时保留冲突区段。
func TestWriteSourceReportsPreservesConflictSection(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "rules", "data", "report.md")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	previous := "# Existing report\n\n## 规则冲突\n\nExisting conflict details.\n"
	if err := os.WriteFile(path, []byte(previous), 0644); err != nil {
		t.Fatal(err)
	}

	data := &dataSet{
		SourceReports: []sourceReport{{
			Type: "custom_direct", Kind: "本地", Status: "成功", Count: 2,
		}},
	}
	if err := writeSourceReports(root, []*dataSet{data}); err != nil {
		t.Fatalf("writeSourceReports() error = %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	value := string(content)
	for _, want := range []string{
		"# 规则处理报告",
		"CUSTOM<br>DIRECT",
		"## 规则冲突",
		"Existing conflict details.",
	} {
		if !strings.Contains(value, want) {
			t.Errorf("updated report does not contain %q", want)
		}
	}
}

// 验证来源按目标类型和配置顺序筛选。
func TestBuildDataWithHTTPFiltersSourcesByTargetAndOrder(t *testing.T) {
	root := t.TempDir()
	loaded := map[string]sourceData{
		"proxy": {
			Config: inputConfig{
				Name: "proxy", Type: "geoip", Target: "proxy", Enabled: testBool(true),
			},
			Order: 0,
		},
		"later": {
			Config: inputConfig{
				Name: "later", Type: "geoip", Target: "direct", Enabled: testBool(true),
			},
			Order: 2,
		},
		"local": {
			Config: inputConfig{
				Name: "local", Type: "custom_parser.go", Target: "direct",
				Enabled: testBool(true), Args: inputConfigArgs{Path: "rules/data/direct-custom.txt"},
			},
			Order: 1,
			Lines: []string{"DOMAIN,example.com"},
		},
	}
	output := outputConfig{Target: "direct", Args: outputConfigArgs{Path: "rules/direct.txt"}}
	data, err := buildDataWithHTTP(root, output, loaded, buildHTTPHelpers())
	if err != nil {
		t.Fatalf("buildDataWithHTTP() error = %v", err)
	}

	if len(data.Sections) != 1 || !reflect.DeepEqual(data.Sections[0].Rules, []string{"DOMAIN,example.com"}) {
		t.Fatalf("local sections = %#v", data.Sections)
	}
	got := make([]string, 0, len(data.OrderedEntries))
	for _, item := range data.OrderedEntries {
		got = append(got, item.Rule)
	}
	want := []string{"DOMAIN,example.com", "GEOIP,CN", "GEOIP,PRIVATE"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ordered rules = %#v, want %#v", got, want)
	}
	if !reflect.DeepEqual(data.Active, []string{"local", "later"}) {
		t.Fatalf("active sources = %#v, want [local later]", data.Active)
	}
	if len(data.SourceReports) != 2 {
		t.Fatalf("source reports = %d, want 2; proxy source must be excluded", len(data.SourceReports))
	}
}

// 验证本地来源部分成功时正确记录状态。
func TestBuildDataWithHTTPMarksLocalSourcePartiallySuccessful(t *testing.T) {
	root := t.TempDir()
	loaded := map[string]sourceData{
		"local": {
			Config: inputConfig{
				Name: "local", Type: "custom_parser.go", Target: "direct",
				Enabled: testBool(true), Args: inputConfigArgs{Path: "rules/data/direct-custom.txt"},
			},
			Order: 0,
			Lines: []string{
				"DOMAIN,valid.example",
				"DOMAIN,invalid..example",
			},
		},
	}
	output := outputConfig{Target: "direct", Args: outputConfigArgs{Path: "rules/direct.txt"}}
	data, err := buildDataWithHTTP(root, output, loaded, buildHTTPHelpers())
	if err != nil {
		t.Fatalf("buildDataWithHTTP() error = %v", err)
	}
	if len(data.Sections) != 1 || !reflect.DeepEqual(data.Sections[0].Rules, []string{"DOMAIN,valid.example"}) {
		t.Fatalf("valid local rule was not retained: %#v", data.Sections)
	}
	if data.Incomplete {
		t.Fatal("a partially valid local source should not mark the entire output incomplete")
	}
	if len(data.SourceReports) != 1 {
		t.Fatalf("source reports = %d, want 1", len(data.SourceReports))
	}
	report := data.SourceReports[0]
	if report.Status != "部分成功" || report.Count != 1 || len(report.Warnings) != 1 {
		t.Fatalf("unexpected partial-success report: %#v", report)
	}
}

