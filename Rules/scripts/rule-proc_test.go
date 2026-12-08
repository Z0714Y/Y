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
		{name: "one", items: []string{"a"}, want: "<ul>\n<li>a</li>\n</ul>"},
		{name: "two", items: []string{"a", "b"}, want: "<ul>\n<li>a</li>\n<li>b</li>\n</ul>"},
		{name: "three", items: []string{"a", "b", "c"}, want: "<ul>\n<li>a</li>\n<li>b</li>\n</ul>\n\n<details>\n<summary>展开更多</summary>\n\n<ul>\n<li>c</li>\n</ul>\n\n</details>", details: 1},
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
			{Type: "DUPLICATE", Rule: "DOMAIN,a.example.com", Other: "DOMAIN,a.example.com"},
            {Type: "DUPLICATE", Rule: "DOMAIN,a2.example.com", Other: "DOMAIN,a2.example.com"},
            {Type: "DUPLICATE", Rule: "DOMAIN,a3.example.com", Other: "DOMAIN,a3.example.com"},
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
		"<li>异常：CN 跳过 3 条无法安全转换的正则表达式规则</li>",
		"<li>异常：ALPHABET 跳过 2 条无法安全转换的正则表达式规则</li>",
		"<summary>展开更多</summary>",
		"<summary>展开 proxy 明细（10 项）</summary>",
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
	if got := strings.Count(report, "<details>"); got != 4 {
		t.Errorf("report has %d collapsible sections, want 4", got)
	}
	if strings.Contains(report, "<ul><li><details>") {
		t.Error("outer conflict details must not be wrapped in list elements")
	}
	outerStart := strings.Index(report, "<summary>展开 proxy 明细（10 项）</summary>")
	if outerStart < 0 {
		t.Fatal("proxy detail section not found")
	}
	outerEnd := strings.LastIndex(report[outerStart:], "</details>")
	if outerEnd < 0 {
		t.Fatal("proxy detail section is not closed")
	}
	proxyDetails := report[outerStart : outerStart+outerEnd]
	for _, want := range []string{
		"DOMAIN,a.example.com", "DOMAIN,a2.example.com", "DOMAIN,a3.example.com",
		"DOMAIN,f.example.com", "DOMAIN,f2.example.com", "DOMAIN,f3.example.com",
	} {
		if !strings.Contains(proxyDetails, want) {
			t.Errorf("proxy details do not contain %q", want)
		}
	}
	if !strings.Contains(proxyDetails, "<summary>展开更多</summary>") {
		t.Error("nested proxy lists must use the shared expand-more control")
	}
	assertFolded := func(section, first, second, third string) {
		t.Helper()
		firstAt := strings.Index(section, first)
		secondAt := strings.Index(section, second)
		foldAt := strings.Index(section, "<summary>展开更多</summary>")
		thirdAt := strings.Index(section, third)
		if firstAt < 0 || secondAt < 0 || foldAt < 0 || thirdAt < 0 ||
			!(firstAt < foldAt && secondAt < foldAt && foldAt < thirdAt) {
			t.Errorf("list must show its first two items before the fold and the third after it: %q", section)
		}
	}
	assertFolded := func(first, second, third string, foldAt int) {
		t.Helper()
		firstAt := strings.Index(proxyDetails, first)
		secondAt := strings.Index(proxyDetails, second)
		thirdAt := strings.Index(proxyDetails, third)
		if firstAt < 0 || secondAt < 0 || thirdAt < 0 ||
			!(firstAt < foldAt && secondAt < foldAt && foldAt < thirdAt) {
			t.Errorf("list must show its first two items before the fold and the third after it: %q", proxyDetails)
		}
	}
	folds := strings.Split(proxyDetails, "<summary>展开更多</summary>")
	if len(folds) != 3 {
		t.Fatalf("proxy details contain %d expand-more controls, want 2", len(folds)-1)
	}
	assertFolded("DOMAIN,a.example.com", "DOMAIN,a2.example.com", "DOMAIN,a3.example.com",
		strings.Index(proxyDetails, "<summary>展开更多</summary>"))
	assertFolded("DOMAIN,f.example.com", "DOMAIN,f2.example.com", "DOMAIN,f3.example.com",
		strings.LastIndex(proxyDetails, "<summary>展开更多</summary>"))

	stepSummary, err := os.ReadFile(summary)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stepSummary), "<summary>展开更多</summary>") {
		t.Error("GitHub Actions summary does not contain a collapsible detail section")
	}
}
