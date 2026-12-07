package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	if err := os.MkdirAll(filepath.Join(root, "Rules", "reports"), 0755); err != nil {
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

	content, err := os.ReadFile(filepath.Join(root, "Rules", "reports", "report.md"))
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	for _, want := range []string{
		"## 规则冲突与白名单问题",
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
    items []string
    want  string
    count int
  }{
    {[]string{"a"}, "a", 0},
    {[]string{"a", "b"}, "a\nb", 0},
    {[]string{"a", "b", "c"}, "a\nb\n\n<details>\n<summary><small>展开更多</small></summary>\n\nc", 1},
  } {
    lines := []string{}
    appendReportList(&lines, tc.items)
    got := strings.Join(lines, "\n")
    if !strings.HasPrefix(got, tc.want) {
      t.Errorf("appendReportList(%v) = %q, want prefix %q", tc.items, got, tc.want)
    }
    if count := strings.Count(got, "<details>"); count != tc.count {
      t.Errorf("appendReportList(%v) has %d details, want %d", tc.items, count, tc.count)
    }
  }
}

func TestReportListsAreCollapsible(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "Rules", "reports"), 0755); err != nil {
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

	content, err := os.ReadFile(filepath.Join(root, "Rules", "reports", "report.md"))
	if err != nil {
		t.Fatal(err)
	}
	report := string(content)
	for _, want := range []string{
		"<summary><small>展开更多</small></summary>",
		"<summary><small>展开更多</small></summary>",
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

	stepSummary, err := os.ReadFile(summary)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stepSummary), "<summary><small>展开更多</small></summary>") {
		t.Error("GitHub Actions summary does not contain a collapsible detail section")
	}
}
