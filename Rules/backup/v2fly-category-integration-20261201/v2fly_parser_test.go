// 文件说明：v2fly_parser_test.go
// 1. 测试目标
//  验证 V2Fly include 展开、属性筛选、循环检测和正则转换。

package v2fly

import (
  "os"
  "path/filepath"
  "regexp"
  "strings"
  "testing"
)

// 公用基础解析模块测试

// TestV2FlyParserIncludeNegativeFilterKeepsUnlabelledRules 验证 include 的排除属性不会误删未标记规则。
func TestV2FlyParserIncludeNegativeFilterKeepsUnlabelledRules(t *testing.T) {
  include := v2flyInclude{name: "SOURCE", banAttrs: []string{"!cn"}}
  if !v2flyMatchesInclude(v2flyRule{value: "plain.example"}, include) {
    t.Fatal("a negative-only filter should keep unlabelled entries")
  }
  if v2flyMatchesInclude(v2flyRule{value: "foreign.example", attrs: []string{"!cn"}}, include) {
    t.Fatal("a negative-only filter should reject entries with the banned attribute")
  }
  if !v2flyMatchesInclude(v2flyRule{value: "local.example", attrs: []string{"cn"}}, include) {
    t.Fatal("a negative-only filter should keep entries without the banned attribute")
  }
}

// TestV2FlyParserRejectsIncludeCycles 验证 V2Fly include 循环引用会被拒绝。
func TestV2FlyParserRejectsIncludeCycles(t *testing.T) {
  lists := map[string]*v2flyList{
    "A": {name: "A", includes: []v2flyInclude{{name: "B"}}},
    "B": {name: "B", includes: []v2flyInclude{{name: "A"}}},
  }
  if _, err := resolveV2FlyList("A", lists, map[string]uint8{}); err == nil {
    t.Fatal("expected include cycle error")
  }
}

// 共用规则处理模块测试

// TestV2FlyDomainRegexConvertsToLoonURLRegex 验证 V2Fly 域名正则转换为限定 URL 主机部分的 Loon 正则。
func TestV2FlyDomainRegexConvertsToLoonURLRegex(t *testing.T) {
  got := v2flyDomainRegexToURLRegex("^example\\.com$")
  want := "^https?://example\\.com(?::[0-9]+)?(?:[/?#]|$)"
  if got != want {
    t.Fatalf("got %q, want %q", got, want)
  }
  if _, err := regexp.Compile(got); err != nil {
    t.Fatalf("converted URL regex is invalid: %v", err)
  }
}

// 原有 CN → Direct 模块测试

// TestV2FlyParserExpandsIncludesAndFiltersAttributes 验证 V2Fly include 展开及属性筛选。
func TestV2FlyParserExpandsIncludesAndFiltersAttributes(t *testing.T) {
  root := t.TempDir()
  files := map[string]string{
    "base": "Example.COM\nsub.example.com\nfull:login.example.net\nkeyword:SearchTerm\nregexp:^r[0-9]+\\.test$\nkeep.example @cn\nnot-cn.example @!cn\nads.example @ads\n",
    "tagged": "only-cn.example @cn\nnot-cn.example @!cn\ncn-ad.example @cn @ads\nunlabelled.example\n",
    "cn": "include:base\ninclude:tagged @cn @-ads\ninclude:tagged @-!cn\n",
    "affiliate-source": "affiliate.example &cn\n",
  }
  for name, content := range files {
    if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0644); err != nil {
      t.Fatal(err)
    }
  }
  rules, err := parseV2FlyData(root, "cn")
  if err != nil {
    t.Fatal(err)
  }
  got := map[string]bool{}
  for _, rule := range rules {
    got[rule] = true
  }
  for _, expected := range []string{
    "DOMAIN-SUFFIX,example.com",
    "DOMAIN,login.example.net",
    "DOMAIN-KEYWORD,searchterm",
    "URL-REGEX,^https?://r[0-9]+\\.test(?::[0-9]+)?(?:[/?#]|$)",
    "DOMAIN-SUFFIX,keep.example",
    "DOMAIN-SUFFIX,only-cn.example",
    "DOMAIN-SUFFIX,unlabelled.example",
    "DOMAIN-SUFFIX,affiliate.example",
  } {
    if !got[expected] {
      t.Fatalf("missing %s in %#v", expected, rules)
    }
  }
  for _, excluded := range []string{
    "DOMAIN-SUFFIX,sub.example.com",
    "DOMAIN-SUFFIX,not-cn.example",
    "DOMAIN-SUFFIX,ads.example",
    "DOMAIN-SUFFIX,cn-ad.example",
  } {
    if got[excluded] {
      t.Fatalf("unexpected excluded or redundant rule %s in %#v", excluded, rules)
    }
  }
}

// TestV2FlyDirectIgnoresUnrelatedCategoryParseFailure 验证无关分类失败不会阻断 CN 输出。
func TestV2FlyDirectIgnoresUnrelatedCategoryParseFailure(t *testing.T) {
  root := t.TempDir()
  files := map[string]string{
    "cn": "include:base\n",
    "base": "domain:cn.example\n",
    "unrelated": "unknown:invalid.example\n",
  }
  for name, content := range files {
    if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0644); err != nil {
      t.Fatal(err)
    }
  }

  rules, err := parseV2FlyData(root, "CN")
  if err != nil {
    t.Fatal(err)
  }
  if len(rules) != 1 || rules[0] != "DOMAIN-SUFFIX,cn.example" {
    t.Fatalf("unexpected CN rules: %#v", rules)
  }
}

// 新增全量分类模块测试

// TestV2FlyCategoriesAreIndependent 验证分类独立输出且不应用 CN 专属属性过滤。
func TestV2FlyCategoriesAreIndependent(t *testing.T) {
  sourceDir := t.TempDir()
  parsedDir := filepath.Join(t.TempDir(), "parsed")
  files := map[string]string{
    "base": "domain:ads.example @ads\ndomain:normal.example\naffiliate.example &cn\n",
    "cn": "include:base\n",
    "apple": "domain:apple.example\n",
  }
  for name, content := range files {
    if err := os.WriteFile(filepath.Join(sourceDir, name), []byte(content), 0644); err != nil {
      t.Fatal(err)
    }
  }

  previous := v2flyManifest{
    SourceFiles: map[string]string{},
    ParsedFiles: map[string]string{},
  }
  manifest, _ := parseV2FlyCategories(sourceDir, parsedDir, previous)
  if len(manifest.SourceFiles) != 3 || len(manifest.ParsedFiles) != 3 {
    t.Fatalf("unexpected manifest: %#v", manifest)
  }

  cn, err := os.ReadFile(filepath.Join(parsedDir, "cn.txt"))
  if err != nil {
    t.Fatal(err)
  }
  apple, err := os.ReadFile(filepath.Join(parsedDir, "apple.txt"))
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(string(cn), "DOMAIN-SUFFIX,ads.example") {
    t.Fatalf("CN category unexpectedly filtered ads attribute: %s", cn)
  }
  if !strings.Contains(string(cn), "DOMAIN-SUFFIX,affiliate.example") {
    t.Fatalf("CN category is missing affiliated rule: %s", cn)
  }
  if strings.Contains(string(apple), "DOMAIN-SUFFIX,affiliate.example") {
    t.Fatalf("CN affiliation leaked into Apple category: %s", apple)
  }
}

// TestV2FlyCategoryFailureKeepsPreviousOutput 验证单个分类失败时保留旧文件。
func TestV2FlyCategoryFailureKeepsPreviousOutput(t *testing.T) {
  sourceDir := t.TempDir()
  parsedDir := t.TempDir()
  oldContent := "DOMAIN-SUFFIX,previous.example\n"
  if err := os.WriteFile(filepath.Join(parsedDir, "broken.txt"), []byte(oldContent), 0644); err != nil {
    t.Fatal(err)
  }
  if err := os.WriteFile(filepath.Join(sourceDir, "broken"), []byte("unknown:value\n"), 0644); err != nil {
    t.Fatal(err)
  }
  if err := os.WriteFile(filepath.Join(sourceDir, "good"), []byte("domain:good.example\n"), 0644); err != nil {
    t.Fatal(err)
  }

  previous := v2flyManifest{
    SourceFiles: map[string]string{},
    ParsedFiles: map[string]string{"broken.txt": v2flySHA256([]byte(oldContent))},
  }
  manifest, report := parseV2FlyCategories(sourceDir, parsedDir, previous)
  got, err := os.ReadFile(filepath.Join(parsedDir, "broken.txt"))
  if err != nil {
    t.Fatal(err)
  }
  if string(got) != oldContent {
    t.Fatalf("previous output was changed: %s", got)
  }
  if manifest.ParsedFiles["broken.txt"] != previous.ParsedFiles["broken.txt"] {
    t.Fatalf("previous parsed file was not retained in manifest: %#v", manifest)
  }
  if !strings.Contains(strings.Join(report, "\n"), "失败") {
    t.Fatalf("failure was not reported: %#v", report)
  }
  good, err := os.ReadFile(filepath.Join(parsedDir, "good.txt"))
  if err != nil {
    t.Fatalf("successful category was not processed: %v", err)
  }
  if string(good) != "DOMAIN-SUFFIX,good.example\n" {
    t.Fatalf("unexpected successful category output: %s", good)
  }
  if _, ok := manifest.ParsedFiles["good.txt"]; !ok {
    t.Fatalf("successful category missing from manifest: %#v", manifest)
  }
}

// TestV2FlyPolishRemovesCoveredDomainsAcrossAttributes 验证父级域名覆盖判断不受属性标签影响。
func TestV2FlyPolishRemovesCoveredDomainsAcrossAttributes(t *testing.T) {
  entries := []v2flyRule{
    {kind: "domain", value: "example.com", attrs: []string{"cn"}},
    {kind: "domain", value: "sub.example.com", attrs: []string{"ads"}},
  }
  got := polishV2FlyEntries(entries)
  if len(got) != 1 || got[0].value != "example.com" {
    t.Fatalf("covered subdomain was not removed: %#v", got)
  }
}

// TestV2FlyReplaceDirectoryRestoresTargetOnFailure 验证目录替换失败时恢复旧目录且不删除其他备份。
func TestV2FlyReplaceDirectoryRestoresTargetOnFailure(t *testing.T) {
  root := t.TempDir()
  target := filepath.Join(root, "source")
  if err := os.MkdirAll(target, 0755); err != nil {
    t.Fatal(err)
  }
  oldPath := filepath.Join(target, "old")
  if err := os.WriteFile(oldPath, []byte("old"), 0644); err != nil {
    t.Fatal(err)
  }
  staleBackup := target + ".backup"
  if err := os.WriteFile(staleBackup, []byte("recovery"), 0644); err != nil {
    t.Fatal(err)
  }
  next := filepath.Join(root, ".v2fly-sync-test", "source")
  if err := replaceV2FlyDirectory(next, target); err == nil {
    t.Fatal("expected replacement failure")
  }
  restored, err := os.ReadFile(oldPath)
  if err != nil || string(restored) != "old" {
    t.Fatalf("old source was not restored: %q, %v", restored, err)
  }
  backup, err := os.ReadFile(staleBackup)
  if err != nil || string(backup) != "recovery" {
    t.Fatalf("existing recovery backup was changed: %q, %v", backup, err)
  }
}

// TestV2FlyCategoryCleanupOnlyRemovesManagedFiles 验证清理只删除 manifest 管理的过期分类。
func TestV2FlyCategoryCleanupOnlyRemovesManagedFiles(t *testing.T) {
  sourceDir := t.TempDir()
  parsedDir := t.TempDir()
  if err := os.WriteFile(filepath.Join(sourceDir, "apple"), []byte("domain:apple.example\n"), 0644); err != nil {
    t.Fatal(err)
  }
  managedPath := filepath.Join(parsedDir, "removed.txt")
  if err := os.WriteFile(managedPath, []byte("old"), 0644); err != nil {
    t.Fatal(err)
  }
  userPath := filepath.Join(parsedDir, "user.txt")
  if err := os.WriteFile(userPath, []byte("user data"), 0644); err != nil {
    t.Fatal(err)
  }
  outsidePath := filepath.Join(filepath.Dir(parsedDir), "outside.txt")
  if err := os.WriteFile(outsidePath, []byte("outside data"), 0644); err != nil {
    t.Fatal(err)
  }
  previous := v2flyManifest{
    SourceFiles: map[string]string{},
    ParsedFiles: map[string]string{
      "removed.txt": v2flySHA256([]byte("old")),
      "../outside.txt": v2flySHA256([]byte("outside data")),
    },
  }
  manifest, report := parseV2FlyCategories(sourceDir, parsedDir, previous)
  if _, err := os.Stat(managedPath); !os.IsNotExist(err) {
    t.Fatalf("obsolete managed file was not removed: %v", err)
  }
  userContent, err := os.ReadFile(userPath)
  if err != nil || string(userContent) != "user data" {
    t.Fatalf("unmanaged file was changed: %q, %v", userContent, err)
  }
  if _, ok := manifest.ParsedFiles["apple.txt"]; !ok {
    t.Fatalf("new category missing from manifest: %#v", manifest)
  }
  if strings.Contains(strings.Join(report, "\n"), "状态：失败") {
    t.Fatalf("unexpected category processing failure: %#v", report)
  }
  outsideContent, err := os.ReadFile(outsidePath)
  if err != nil || string(outsideContent) != "outside data" {
    t.Fatalf("manifest cleanup escaped parsed directory: %q, %v", outsideContent, err)
  }
}
