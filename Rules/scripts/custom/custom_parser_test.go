// 文件说明：custom_parser_test.go
// 1. 测试目标
//  验证通用解析器的格式识别、规则转换和标准化结果。

package custom

import (
  "reflect"
  "testing"
)

// TestGoRuleParserIntegration 验证通用解析器的基础解析结果。
func TestGoRuleParserIntegration(t *testing.T) {
  got, err := ParseRuleList("example.com\n", "loon")
  if err != nil {
    t.Fatal(err)
  }
  want := []string{"DOMAIN,example.com"}
  if !reflect.DeepEqual(got, want) {
    t.Fatalf("got %#v, want %#v", got, want)
  }
}

// TestParseRuleListAutoDetectsDomainAndCIDRLists 验证自动识别纯域名和 CIDR 列表。
func TestParseRuleListAutoDetectsDomainAndCIDRLists(t *testing.T) {
  domains, err := ParseRuleListAuto("example.com\n.sub.example.net\n")
  if err != nil {
    t.Fatal(err)
  }
  wantDomains := []string{"DOMAIN,example.com", "DOMAIN-SUFFIX,sub.example.net"}
  if !reflect.DeepEqual(domains, wantDomains) {
    t.Fatalf("unexpected domain rules: %#v", domains)
  }

  networks, err := ParseRuleListAuto("192.0.2.0/24\n2001:db8::/32\n")
  if err != nil {
    t.Fatal(err)
  }
  wantNetworks := []string{"IP-CIDR,192.0.2.0/24", "IP-CIDR6,2001:db8::/32"}
  if !reflect.DeepEqual(networks, wantNetworks) {
    t.Fatalf("unexpected CIDR rules: %#v", networks)
  }

  suffixes, err := ParseRuleListAuto("+.example.org\n")
  if err != nil {
    t.Fatal(err)
  }
  if !reflect.DeepEqual(suffixes, []string{"DOMAIN-SUFFIX,example.org"}) {
    t.Fatalf("unexpected auto-detected Mihomo domain rules: %#v", suffixes)
  }
}

// TestGoRuleParserCoversConfiguredProductionFormats 验证解析器覆盖生产格式。
func TestGoRuleParserCoversConfiguredProductionFormats(t *testing.T) {
  loon, err := ParseRuleList("example.com\n.sub.example.net\nEXAMPLE.COM.\n", "loon")
  if err != nil {
    t.Fatal(err)
  }
  wantLoon := []string{"DOMAIN,example.com", "DOMAIN-SUFFIX,sub.example.net"}
  if !reflect.DeepEqual(loon, wantLoon) {
    t.Fatalf("unexpected Loon rules: got %#v, want %#v", loon, wantLoon)
  }

  standard, err := ParseRuleList("192.0.2.0/24\n2001:db8::/32\n", "standard")
  if err != nil {
    t.Fatal(err)
  }
  wantStandard := []string{"IP-CIDR,192.0.2.0/24", "IP-CIDR6,2001:db8::/32"}
  if !reflect.DeepEqual(standard, wantStandard) {
    t.Fatalf("unexpected standard CIDR rules: got %#v, want %#v", standard, wantStandard)
  }
}
