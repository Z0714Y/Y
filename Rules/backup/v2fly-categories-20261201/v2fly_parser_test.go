// 文件说明：v2fly_parser_test.go
// 1. 测试目标
//  验证 V2Fly include 展开、属性筛选、循环检测和正则转换。

package v2fly

import (
  "os"
  "path/filepath"
  "regexp"
  "testing"
)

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
