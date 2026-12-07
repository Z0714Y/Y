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
			Warnings: []string{"CN 跳过 3 条无法安全转换的正则表达式规则"},
		}},
		Events: []event{
			{Type: "DUPLICATE", Rule: "DOMAIN,a.example.com", Other: "DOMAIN,a.example.com"},
			{Type: "COVERED", Rule: "DOMAIN,b.example.com", Other: "DOMAIN-SUFFIX,example.com"},
			{Type: "UPSTREAM_DUPLICATE", Rule: "DOMAIN,c.example.com", Other: "DOMAIN,c.example.com"},
			{Type: "UPSTREAM_COVERED", Rule: "DOMAIN,d.example.com", Other: "DOMAIN-SUFFIX,example.com"},
		},
		WhiteRemoved: []pair{{Rule: "DOMAIN,e.example.com", Cover: "DOMAIN-SUFFIX,example.com"}},
		WhiteConflicts: []pair{{Rule: "DOMAIN,f.example.com", Cover: "DOMAIN-SUFFIX,example.com"}},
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
		"<summary>展开 / 折叠异常明细（1 条）</summary>",
		"<summary>展开 / 折叠明细（1 项）</summary>",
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
	if got := strings.Count(report, "<details>"); got != 7 {
		t.Errorf("report has %d collapsible sections, want 7", got)
	}

	stepSummary, err := os.ReadFile(summary)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stepSummary), "<summary>展开 / 折叠明细（1 项）</summary>") {
		t.Error("GitHub Actions summary does not contain a collapsible detail section")
	}
}
