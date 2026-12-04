// 文件说明：rule-proc_integration_test.go
// 1. 测试目标
//  验证规则处理主流程的配置边界、禁用项、输出幂等性和报告生成。
// 2. 测试原则
//  使用临时目录和固定数据，不访问生产数据源或修改正式规则文件。

package main

import (
  "encoding/json"
  "fmt"
  "os"
  "path/filepath"
  "strings"
  "testing"
)

// 在临时仓库中写入规则处理配置。
func writeConfigFixture(t *testing.T, root string, cfg configFile) {
  t.Helper()
  dir := filepath.Join(root, "Rules", "scripts")
  if err := os.MkdirAll(dir, 0755); err != nil {
    t.Fatal(err)
  }
  content, err := json.Marshal(cfg)
  if err != nil {
    t.Fatal(err)
  }
  if err := os.WriteFile(filepath.Join(dir, "config.json"), content, 0644); err != nil {
    t.Fatal(err)
  }
}

// 创建引用单个输入源的最小有效配置。
func validConfigFixture(input inputConfig, output outputConfig) configFile {
  return configFile{
    Input: []inputConfig{input},
    Output: []outputConfig{output},
  }
}

// TestSafePathRejectsSymlinkEscape 验证仓库内符号链接不能访问仓库外部或绕行到其他目录。
func TestSafePathRejectsSymlinkEscape(t *testing.T) {
  root := t.TempDir()
  outside := t.TempDir()
  if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0644); err != nil {
    t.Fatal(err)
  }
  if err := os.Symlink(outside, filepath.Join(root, "external")); err != nil {
    t.Fatal(err)
  }
  if _, err := safePath(root, "external/secret.txt"); err == nil {
    t.Fatal("path through an external symlink must be rejected")
  }

  inside := filepath.Join(root, "real")
  if err := os.MkdirAll(inside, 0755); err != nil {
    t.Fatal(err)
  }
  if err := os.Symlink(inside, filepath.Join(root, "alias")); err != nil {
    t.Fatal(err)
  }
  if _, err := safePath(root, "alias/file.txt"); err == nil {
    t.Fatal("path through an internal symlink must be rejected")
  }
}

// TestSafePathRejectsAbsoluteAndTraversalPaths 验证绝对路径及目录穿越均被拒绝。
func TestSafePathRejectsAbsoluteAndTraversalPaths(t *testing.T) {
  root := t.TempDir()
  for _, path := range []string{"", "/etc/passwd", "../outside", "Rules/../../outside"} {
    if _, err := safePath(root, path); err == nil {
      t.Errorf("unsafe path was accepted: %q", path)
    }
  }
}

// TestWriteAtomicFileReplacesExistingContent 验证原子写入替换文件且不遗留临时文件。
func TestWriteAtomicFileReplacesExistingContent(t *testing.T) {
  path := filepath.Join(t.TempDir(), "nested", "report.md")
  if err := writeAtomicFile(path, []byte("first\n")); err != nil {
    t.Fatal(err)
  }
  if err := writeAtomicFile(path, []byte("second\n")); err != nil {
    t.Fatal(err)
  }
  content, err := os.ReadFile(path)
  if err != nil {
    t.Fatal(err)
  }
  if string(content) != "second\n" {
    t.Fatalf("unexpected atomic file content: %q", content)
  }
  entries, err := os.ReadDir(filepath.Dir(path))
  if err != nil {
    t.Fatal(err)
  }
  if len(entries) != 1 || entries[0].Name() != "report.md" {
    t.Fatalf("temporary files were not cleaned up: %#v", entries)
  }
}

// TestLoadConfigRejectsInvalidConfigurations 验证配置校验拒绝无效输入和输出关系。
func TestLoadConfigRejectsInvalidConfigurations(t *testing.T) {
  validInput := inputConfig{
    Type: "source",
    Enabled: true,
    Args: configArgs{URI: "https://example.com/source"},
  }
  validOutput := outputConfig{
    Type: "proxy",
    Enabled: true,
    Args: configArgs{Path: "Rules/Proxy.txt", Sources: []string{"source"}},
  }
  tests := []struct {
    name string
    cfg configFile
    raw string
  }{
    {
      name: "missing output array",
      raw: `{"input":[]}`,
    },
    {
      name: "empty input type",
      cfg: validConfigFixture(inputConfig{Enabled: true}, validOutput),
    },
    {
      name: "input type path traversal",
      cfg: configFile{
        Input: []inputConfig{{Type: "../outside", Enabled: true, Args: validInput.Args}},
        Output: []outputConfig{{Type: "proxy", Enabled: true, Args: configArgs{Path: "Rules/Proxy.txt", Sources: []string{"../outside"}}}},
      },
    },
    {
      name: "duplicate input type",
      cfg: configFile{
        Input: []inputConfig{validInput, validInput},
        Output: []outputConfig{validOutput},
      },
    },
    {
      name: "invalid input group",
      cfg: validConfigFixture(
        inputConfig{Type: "source", Group: "Other", Enabled: true, Args: validInput.Args},
        validOutput,
      ),
    },
    {
      name: "input defines both path and uri",
      cfg: validConfigFixture(
        inputConfig{
          Type: "source",
          Enabled: true,
          Args: configArgs{Path: "Rules/data/source.txt", URI: validInput.Args.URI},
        },
        validOutput,
      ),
    },
    {
      name: "unsupported output type",
      cfg: validConfigFixture(validInput, outputConfig{
        Type: "other",
        Enabled: true,
        Args: validOutput.Args,
      }),
    },
    {
      name: "duplicate output type",
      cfg: configFile{
        Input: []inputConfig{validInput},
        Output: []outputConfig{
          validOutput,
          {Type: "PROXY", Enabled: true, Args: configArgs{Path: "Rules/Proxy2.txt", Sources: []string{"source"}}},
        },
      },
    },
    {
      name: "output path escapes repository",
      cfg: validConfigFixture(validInput, outputConfig{
        Type: "proxy",
        Enabled: true,
        Args: configArgs{Path: "../Proxy.txt", Sources: []string{"source"}},
      }),
    },
    {
      name: "duplicate output path",
      cfg: configFile{
        Input: []inputConfig{
          validInput,
          {Type: "second", Enabled: true, Args: configArgs{URI: "https://example.com/second"}},
        },
        Output: []outputConfig{
          validOutput,
          {Type: "direct", Enabled: true, Args: configArgs{Path: "Rules/Proxy.txt", Sources: []string{"second"}}},
        },
      },
    },
    {
      name: "duplicate source reference",
      cfg: validConfigFixture(validInput, outputConfig{
        Type: "proxy",
        Enabled: true,
        Args: configArgs{Path: "Rules/Proxy.txt", Sources: []string{"source", "source"}},
      }),
    },
    {
      name: "unknown source reference",
      cfg: validConfigFixture(validInput, outputConfig{
        Type: "proxy",
        Enabled: true,
        Args: configArgs{Path: "Rules/Proxy.txt", Sources: []string{"missing"}},
      }),
    },
    {
      name: "source assigned to multiple outputs",
      cfg: configFile{
        Input: []inputConfig{validInput},
        Output: []outputConfig{
          validOutput,
          {Type: "direct", Enabled: true, Args: configArgs{Path: "Rules/Direct.txt", Sources: []string{"source"}}},
        },
      },
    },
    {
      name: "input group differs from output",
      cfg: validConfigFixture(
        inputConfig{Type: "source", Group: "Direct", Enabled: true, Args: validInput.Args},
        validOutput,
      ),
    },
    {
      name: "input not assigned to output",
      cfg: configFile{
        Input: []inputConfig{validInput, {Type: "unused", Enabled: false}},
        Output: []outputConfig{validOutput},
      },
    },
  }

  for _, test := range tests {
    t.Run(test.name, func(t *testing.T) {
      root := t.TempDir()
      cfg := test.cfg
      if test.raw != "" {
        dir := filepath.Join(root, "Rules", "scripts")
        if err := os.MkdirAll(dir, 0755); err != nil {
          t.Fatal(err)
        }
        if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(test.raw), 0644); err != nil {
          t.Fatal(err)
        }
      } else {
        writeConfigFixture(t, root, cfg)
      }
      if _, _, _, err := loadConfig(root); err == nil {
        t.Fatal("expected invalid configuration to be rejected")
      }
    })
  }
}

// TestLoadConfigSkipsDisabledInputsAndOutputs 验证禁用输入和输出不会触发数据加载。
func TestLoadConfigSkipsDisabledInputsAndOutputs(t *testing.T) {
  tests := []struct {
    name string
    inputEnabled bool
    outputEnabled bool
  }{
    {name: "disabled input", inputEnabled: false, outputEnabled: true},
    {name: "disabled output", inputEnabled: true, outputEnabled: false},
  }
  for _, test := range tests {
    t.Run(test.name, func(t *testing.T) {
      root := t.TempDir()
      cfg := validConfigFixture(
        inputConfig{
          Type: "source",
          Enabled: test.inputEnabled,
          Args: configArgs{URI: "not-a-valid-uri"},
        },
        outputConfig{
          Type: "proxy",
          Enabled: test.outputEnabled,
          Args: configArgs{Path: "Rules/Proxy.txt", Sources: []string{"source"}},
        },
      )
      writeConfigFixture(t, root, cfg)
      _, loaded, outputs, err := loadConfig(root)
      if err != nil {
        t.Fatal(err)
      }
      if len(loaded) != 0 {
        t.Fatalf("disabled source should not be loaded: %#v", loaded)
      }
      wantOutputs := 0
      if test.outputEnabled {
        wantOutputs = 1
      }
      if len(outputs) != wantOutputs {
        t.Fatalf("got %d enabled outputs, want %d", len(outputs), wantOutputs)
      }
    })
  }
}

// TestWriteOutputAddsDirectFallbackAndSkipsUnchangedContent 验证 Direct 回退规则和无变化跳写。
func TestWriteOutputAddsDirectFallbackAndSkipsUnchangedContent(t *testing.T) {
  root := t.TempDir()
  path := filepath.Join(root, "Rules", "Direct.txt")
  t.Setenv("GITHUB_OUTPUT", "")
  data := &dataSet{
    Output: outputConfig{Type: "direct"},
    Path: path,
    Body: []string{"# Upstream", "DOMAIN,example.cn"},
    UpstreamCount: 1,
    Removed: map[int]bool{},
  }
  if err := writeOutput(data); err != nil {
    t.Fatal(err)
  }
  first, err := os.ReadFile(path)
  if err != nil {
    t.Fatal(err)
  }
  if !strings.HasSuffix(string(first), "GEOIP,CN\n") {
    t.Fatalf("Direct output must end with GEOIP,CN: %s", first)
  }
  data.Old, err = linesFromFile(path)
  if err != nil {
    t.Fatal(err)
  }
  for i, line := range data.Old {
    if strings.HasPrefix(line, "# UPDATED:") {
      data.Old[i] = "# UPDATED: 2000-01-01 00:00:00"
    }
  }
  stale := strings.Join(data.Old, "\n") + "\n"
  if err := os.WriteFile(path, []byte(stale), 0644); err != nil {
    t.Fatal(err)
  }
  if err := writeOutput(data); err != nil {
    t.Fatal(err)
  }
  preserved, err := os.ReadFile(path)
  if err != nil {
    t.Fatal(err)
  }
  if string(preserved) != stale {
    t.Fatal("unchanged output was rewritten")
  }
  data.Old, err = linesFromFile(path)
  if err != nil {
    t.Fatal(err)
  }
  if err := writeOutput(data); err != nil {
    t.Fatal(err)
  }
  unchanged, err := os.ReadFile(path)
  if err != nil {
    t.Fatal(err)
  }
  if string(unchanged) != stale {
    t.Fatal("repeated unchanged output was rewritten")
  }
}

// TestWriteReportIncludesConflictWhitelistAndInvalidEntries 验证报告汇总冲突、白名单和无效规则。
func TestWriteReportIncludesConflictWhitelistAndInvalidEntries(t *testing.T) {
  root := t.TempDir()
  path := filepath.Join(root, "Rules", "Proxy.txt")
  summary := filepath.Join(root, "summary.md")
  t.Setenv("GITHUB_STEP_SUMMARY", summary)
  data := &dataSet{
    Path: path,
    Events: []event{
      {"DUPLICATE", "DOMAIN,duplicate.example", "DOMAIN,duplicate.example", "custom_proxy", "Upstream", "duplicate"},
    },
    WhiteRemoved: []pair{
      {"DOMAIN-SUFFIX,blocked.example", "blocked.example"},
    },
    WhiteConflicts: []pair{
      {"DOMAIN-SUFFIX,child.example", "example"},
    },
    Sections: []section{
      {
        Source: "custom_proxy",
        HasHeader: true,
        Header: "# Custom proxy group",
        Rules: []string{"invalid rule"},
      },
    },
  }
  if err := writeReport(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  report, err := os.ReadFile(filepath.Join(root, "Rules", "reports", "rule_conflicts.md"))
  if err != nil {
    t.Fatal(err)
  }
  for _, expected := range []string{
    "完全重复",
    "白名单过滤",
    "白名单未生效",
    "格式无效",
    "请从 Rules/data/proxy.txt 删除此规则",
  } {
    if !strings.Contains(string(report), expected) {
      t.Errorf("report is missing %q", expected)
    }
  }
  content, err := os.ReadFile(summary)
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(string(content), "白名单未生效") {
    t.Fatal("GitHub step summary is missing whitelist review items")
  }
}


// TestBuildDataContinuesAfterSourceFailure 验证单个来源失败后仍处理其他来源。
func TestBuildDataContinuesAfterSourceFailure(t *testing.T) {
  dedicatedParserRegistry["test_failure"] = func(source sourceData) (parsedSource, error) {
    return parsedSource{}, fmt.Errorf("simulated source failure")
  }
  dedicatedParserRegistry["test_success"] = func(source sourceData) (parsedSource, error) {
    return parsedSource{Rules: []string{"DOMAIN,success.example"}}, nil
  }
  defer delete(dedicatedParserRegistry, "test_failure")
  defer delete(dedicatedParserRegistry, "test_success")

  loaded := map[string]sourceData{
    "test_failure": {Config: inputConfig{Type: "test_failure", Args: configArgs{URI: "https://example.com/fail"}}},
    "test_success": {Config: inputConfig{Type: "test_success", Args: configArgs{URI: "https://example.com/success"}}},
  }
  output := outputConfig{Type: "proxy", Args: configArgs{
    Path: "Rules/Proxy.txt",
    Sources: []string{"test_failure", "test_success"},
  }}
  data, err := buildData(t.TempDir(), output, loaded)
  if err != nil {
    t.Fatal(err)
  }
  if len(data.Active) != 1 || data.Active[0] != "test_success" {
    t.Fatalf("unexpected active sources: %#v", data.Active)
  }
  if len(data.Upstream) != 1 || data.Upstream[0] != "DOMAIN,success.example" {
    t.Fatalf("successful source rules were not retained: %#v", data.Upstream)
  }
  if len(data.SourceReports) != 2 || data.SourceReports[0].Status != "失败" || data.SourceReports[1].Count != 1 {
    t.Fatalf("unexpected source reports: %#v", data.SourceReports)
  }
}

// TestBuildDataKeepsOutputWhenAllSourcesFail 验证所有来源失败时不覆盖已有规则文件。
func TestBuildDataKeepsOutputWhenAllSourcesFail(t *testing.T) {
  dedicatedParserRegistry["test_failure"] = func(source sourceData) (parsedSource, error) {
    return parsedSource{}, fmt.Errorf("simulated source failure")
  }
  defer delete(dedicatedParserRegistry, "test_failure")

  root := t.TempDir()
  outputPath := filepath.Join(root, "Rules", "Proxy.txt")
  if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
    t.Fatal(err)
  }
  original := "# existing rules\nDOMAIN,old.example\n"
  if err := os.WriteFile(outputPath, []byte(original), 0644); err != nil {
    t.Fatal(err)
  }
  loaded := map[string]sourceData{
    "test_failure": {Config: inputConfig{Type: "test_failure", Args: configArgs{URI: "https://example.com/fail"}}},
  }
  output := outputConfig{Type: "proxy", Args: configArgs{
    Path: "Rules/Proxy.txt",
    Sources: []string{"test_failure"},
  }}
  data, err := buildData(root, output, loaded)
  if err != nil {
    t.Fatal(err)
  }
  if len(data.Active) != 0 || len(data.SourceReports) != 1 || data.SourceReports[0].Status != "失败" {
    t.Fatalf("unexpected failed-source state: %#v", data)
  }
  current, err := os.ReadFile(outputPath)
  if err != nil {
    t.Fatal(err)
  }
  if string(current) != original {
    t.Fatal("existing output changed after all sources failed")
  }
}

// TestWriteSourceReportsCreatesIndividualReports 验证三个专用解析器分别生成报告。
func TestWriteSourceReportsCreatesIndividualReports(t *testing.T) {
  root := t.TempDir()
  data := &dataSet{SourceReports: []sourceReport{
    {Type: "gfwlist", Count: 12, Status: "成功"},
    {Type: "greatfire", Count: 34, Status: "成功"},
    {Type: "v2fly", Count: 56, Status: "成功"},
  }}
  if err := writeSourceReports(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  for _, name := range []string{"gfwlist", "greatfire", "v2fly"} {
    content, err := os.ReadFile(filepath.Join(root, "Rules", "reports", name+".md"))
    if err != nil {
      t.Fatalf("%s report was not created: %v", name, err)
    }
    if !strings.Contains(string(content), "状态：成功") || !strings.Contains(string(content), "解析规则：") || !strings.Contains(string(content), fmt.Sprintf("解析规则：%d 条", map[string]int{"gfwlist": 12, "greatfire": 34, "v2fly": 56}[name])) {
      t.Errorf("%s report is incomplete: %s", name, content)
    }
  }
}


// TestBuildDataReportsFailuresForAnyRemoteSource 验证非专用解析器的远程来源失败也会写入报告。
func TestBuildDataReportsFailuresForAnyRemoteSource(t *testing.T) {
  loaded := map[string]sourceData{
    "test_remote": {Config: inputConfig{Type: "test_remote", Args: configArgs{URI: "http://127.0.0.1:1/unavailable"}}},
  }
  output := outputConfig{Type: "proxy", Args: configArgs{
    Path: "Rules/Proxy.txt",
    Sources: []string{"test_remote"},
  }}
  data, err := buildData(t.TempDir(), output, loaded)
  if err != nil {
    t.Fatal(err)
  }
  if len(data.SourceReports) != 1 {
    t.Fatalf("expected one remote source report, got %#v", data.SourceReports)
  }
  report := data.SourceReports[0]
  if report.Type != "test_remote" || report.Status != "失败" || report.Error == "" {
    t.Fatalf("unexpected remote source failure report: %#v", report)
  }
}

// TestWriteSourceReportsPreservesTimestampWhenUnchanged 验证内容无变化时保留来源报告原时间。
func TestWriteSourceReportsPreservesTimestampWhenUnchanged(t *testing.T) {
  root := t.TempDir()
  data := &dataSet{SourceReports: []sourceReport{
    {Type: "gfwlist", Count: 12, Status: "成功"},
  }}
  path := filepath.Join(root, "Rules", "reports", "gfwlist.md")
  if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
    t.Fatal(err)
  }
  if err := writeSourceReports(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  original, err := os.ReadFile(path)
  if err != nil {
    t.Fatal(err)
  }
  reportLines := strings.Split(string(original), "\n")
  foundTimestamp := false
  for i, line := range reportLines {
    if strings.HasPrefix(line, "更新时间：") {
      reportLines[i] = "更新时间：2000-01-01 00:00:00（北京时间）"
      foundTimestamp = true
      break
    }
  }
  if !foundTimestamp {
    t.Fatal("source report timestamp was not found")
  }
  stale := strings.Join(reportLines, "\n")
  if err := os.WriteFile(path, []byte(stale), 0644); err != nil {
    t.Fatal(err)
  }
  if err := writeSourceReports(root, []*dataSet{data}); err != nil {
    t.Fatal(err)
  }
  updated, err := os.ReadFile(path)
  if err != nil {
    t.Fatal(err)
  }
  if string(updated) != stale {
    t.Fatal("unchanged source report timestamp was refreshed")
  }
  if !strings.Contains(string(updated), "解析规则：12 条") {
    t.Fatal("source report lost the parsed rule count")
  }
}


// TestLoadConfigReportsMissingLocalSource 验证本地来源缺失会被记录并交由主流程报告。
func TestLoadConfigReportsMissingLocalSource(t *testing.T) {
  root := t.TempDir()
  cfg := validConfigFixture(
    inputConfig{Type: "custom_proxy", Enabled: true, Args: configArgs{Path: "Rules/data/missing.txt"}},
    outputConfig{Type: "proxy", Enabled: true, Args: configArgs{
      Path: "Rules/Proxy.txt",
      Sources: []string{"custom_proxy"},
    }},
  )
  writeConfigFixture(t, root, cfg)
  _, loaded, outputs, err := loadConfig(root)
  if err != nil {
    t.Fatal(err)
  }
  data, err := buildData(root, outputs[0], loaded)
  if err != nil {
    t.Fatal(err)
  }
  if len(data.Active) != 0 || len(data.SourceReports) != 1 {
    t.Fatalf("missing local source was not reported: %#v", data)
  }
  if data.SourceReports[0].Status != "失败" || !strings.Contains(data.SourceReports[0].Error, "missing.txt") {
    t.Fatalf("unexpected local source failure: %#v", data.SourceReports[0])
  }
}


// TestLoadConfigReportsInvalidRemoteSource 验证无效远程地址作为来源失败进入报告流程。
func TestLoadConfigReportsInvalidRemoteSource(t *testing.T) {
  root := t.TempDir()
  cfg := validConfigFixture(
    inputConfig{Type: "test_remote", Enabled: true, Args: configArgs{URI: "file:///invalid"}},
    outputConfig{Type: "proxy", Enabled: true, Args: configArgs{
      Path: "Rules/Proxy.txt",
      Sources: []string{"test_remote"},
    }},
  )
  writeConfigFixture(t, root, cfg)
  _, loaded, outputs, err := loadConfig(root)
  if err != nil {
    t.Fatal(err)
  }
  data, err := buildData(root, outputs[0], loaded)
  if err != nil {
    t.Fatal(err)
  }
  if len(data.SourceReports) != 1 || data.SourceReports[0].Status != "失败" {
    t.Fatalf("invalid remote source was not reported: %#v", data.SourceReports)
  }
  if !strings.Contains(data.SourceReports[0].Error, "file:///invalid") {
    t.Fatalf("invalid URI detail is missing: %#v", data.SourceReports[0])
  }
}

// TestSelectCompleteDataSetsPreservesOutputsWithFailedSources 验证任一输入源失败时不发布不完整输出。
func TestSelectCompleteDataSetsPreservesOutputsWithFailedSources(t *testing.T) {
  complete := &dataSet{
    Active: []string{"source_ok"},
    SourceReports: []sourceReport{{Type: "source_ok", Status: "成功"}},
  }
  incomplete := &dataSet{
    Active: []string{"source_ok"},
    SourceReports: []sourceReport{
      {Type: "source_ok", Status: "成功"},
      {Type: "source_failed", Status: "失败"},
    },
  }
  failed := &dataSet{
    SourceReports: []sourceReport{{Type: "source_failed", Status: "失败"}},
  }

  selected, hasFailures := selectCompleteDataSets([]*dataSet{complete, incomplete, failed})
  if !hasFailures {
    t.Fatal("source failures should mark the current result set as incomplete")
  }
  if len(selected) != 1 || selected[0] != complete {
    t.Fatalf("incomplete outputs must not be selected for writing: %#v", selected)
  }
}
