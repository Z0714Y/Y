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
