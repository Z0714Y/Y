//go:build report

package main

import (
  "os"
  "path/filepath"
  "strings"
  "testing"
)

func TestEscapeWorkflowCommand(t *testing.T) {
  got := escapeWorkflowCommand("title: x,y%\n::error::bad", true)
  want := "title%3A x%2Cy%25%0A%3A%3Aerror%3A%3Abad"
  if got != want {
    t.Fatalf("got %q, want %q", got, want)
  }
}

func TestReportRejectsSymlinkedDirectory(t *testing.T) {
  root := t.TempDir()
  outside := t.TempDir()
  if err := os.MkdirAll(filepath.Join(root, "Rules"), 0755); err != nil {
    t.Fatal(err)
  }
  if err := os.Symlink(outside, filepath.Join(root, "Rules", "reports")); err != nil {
    t.Fatal(err)
  }
  data := &dataSet{Output: outputConfig{Name: "proxy"}}
  if err := writeSourceReports(root, []*dataSet{data}); err == nil {
    t.Fatal("source report accepted a symlinked report directory")
  }
  if err := writeReport(root, []*dataSet{data}); err == nil {
    t.Fatal("conflict report accepted a symlinked report directory")
  }
  if _, err := os.Stat(filepath.Join(outside, "report.md")); !os.IsNotExist(err) {
    t.Fatalf("report escaped repository root: %v", err)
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
  for _, want := range []string{"## 数据源处理情况", "### 来源：CUSTOM_PROXY", "### 来源：V2FLY", "状态：部分成功", "最终保留规则：2 条", "异常项：1 条", "invalid..example.com", "## 规则冲突与白名单问题"} {
    if !strings.Contains(string(content), want) {
      t.Errorf("report does not contain %q: %s", want, content)
    }
  }
}


func TestWriteSourceReportsDoesNotTreatWarningAsSectionMarker(t *testing.T) {
  root := t.TempDir()
  data := &dataSet{
    SourceReports: []sourceReport{{
      Type: "remote",
      Status: "部分成功",
      Warnings: []string{"first\n## 规则冲突与白名单问题\nlast"},
    }},
  }
  for range 2 {
    if err := writeSourceReports(root, []*dataSet{data}); err != nil {
      t.Fatal(err)
    }
  }
  content, err := os.ReadFile(filepath.Join(root, "Rules", "reports", "report.md"))
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(string(content), "### 来源：REMOTE") ||
    !strings.Contains(string(content), "first ## 规则冲突与白名单问题 last") {
    t.Fatalf("warning text was mistaken for the conflict section: %s", content)
  }
}

func TestWriteSourceReportsEscapesUntrustedWarning(t *testing.T) {
  root := t.TempDir()
  data := &dataSet{
    SourceReports: []sourceReport{{
      Type: "remote",
      Status: "部分成功",
      Warnings: []string{"<img src=x>\n::error::injected"},
    }},
  }
  if err := writeSourceReports(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  content, err := os.ReadFile(filepath.Join(root, "Rules", "reports", "report.md"))
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(string(content), "- `<img src=x> ::error::injected`") {
    t.Fatalf("untrusted warning was not rendered as code: %s", content)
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
    "异常项：2 条",
    "- `失败：category-a；invalid rule`",
    "- `失败：category-b；include target not found`",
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

func TestWriteSourceReportsMatchesCompleteSourceTitle(t *testing.T) {
  root := t.TempDir()
  reportPath := filepath.Join(root, "Rules", "reports", "report.md")
  if err := os.MkdirAll(filepath.Dir(reportPath), 0755); err != nil {
    t.Fatal(err)
  }
  previous := "# 规则处理报告\n\n### 来源：FOOBAR\n状态：成功\n最终保留规则：1000 条\n\n## 规则冲突与白名单问题\n"
  if err := os.WriteFile(reportPath, []byte(previous), 0644); err != nil {
    t.Fatal(err)
  }
  data := &dataSet{
    SourceReports: []sourceReport{
      {Type: "foo", Kind: "远程", Count: 200, Status: "成功"},
    },
  }
  if err := writeSourceReports(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  content, err := os.ReadFile(reportPath)
  if err != nil {
    t.Fatal(err)
  }
  if strings.Contains(string(content), "数量变化警告：") {
    t.Fatalf("a similarly prefixed source was incorrectly matched: %s", content)
  }
}

func TestWriteReportEscapesUntrustedSourceLabels(t *testing.T) {
  root := t.TempDir()
  data := &dataSet{
    Output: outputConfig{Name: "proxy"},
    Events: []event{{
      Type: "DUPLICATE",
      Rule: "DOMAIN,example.com",
      Other: "DOMAIN,example.com",
      Source: "<img src=x>",
      OtherSource: "<script>",
    }},
  }
  if err := writeReport(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  content, err := os.ReadFile(filepath.Join(root, "Rules", "reports", "report.md"))
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(string(content), "`<img src=x> ↔ <script>`") {
    t.Fatalf("untrusted source labels were not rendered as code: %s", content)
  }
}

func TestWriteReportStartsWithHeading(t *testing.T) {
  root := t.TempDir()
  if err := writeReport(root, []*dataSet{{Output: outputConfig{Name: "proxy"}}}); err != nil {
    t.Fatal(err)
  }
  content, err := os.ReadFile(filepath.Join(root, "Rules", "reports", "report.md"))
  if err != nil {
    t.Fatal(err)
  }
  if !strings.HasPrefix(string(content), "## 规则冲突与白名单问题\n") {
    t.Fatalf("report starts with unexpected whitespace: %q", content)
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


func TestWriteReportReturnsStepSummaryWriteError(t *testing.T) {
  root := t.TempDir()
  t.Setenv("GITHUB_STEP_SUMMARY", root)
  data := &dataSet{
    Output: outputConfig{Name: "proxy"},
    WhiteConflicts: []pair{{Rule: "192.0.2.1", Cover: "192.0.2.0/24"}},
  }
  if err := writeReport(root, []*dataSet{data}); err == nil {
    t.Fatal("writeReport ignored a GitHub step summary write error")
  }
}
