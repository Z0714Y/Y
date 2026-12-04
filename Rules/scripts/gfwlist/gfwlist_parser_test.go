// 文件说明：gfwlist_parser_test.go
// 1. 测试目标
//  验证 GFWList 黑白名单解析结果保持分离。

package gfwlist

import (
  "reflect"
  "testing"
)

// TestGFWListParserKeepsBlacklistAndWhitelistSeparate 验证 GFWList 黑白名单保持分离。
func TestGFWListParserKeepsBlacklistAndWhitelistSeparate(t *testing.T) {
  blackDomains, whiteDomains, blackIPs, whiteIPs := ParseGFWList("||example.com^\n@@||allowed.example^\n||192.0.2.1^\n@@||198.51.100.1^\n")
  if !reflect.DeepEqual(blackDomains, []string{"example.com"}) {
    t.Fatalf("unexpected domain blacklist: %#v", blackDomains)
  }
  if !reflect.DeepEqual(whiteDomains, []string{"allowed.example"}) {
    t.Fatalf("unexpected domain whitelist: %#v", whiteDomains)
  }
  if !reflect.DeepEqual(blackIPs, []string{"192.0.2.1"}) {
    t.Fatalf("unexpected IP blacklist: %#v", blackIPs)
  }
  if !reflect.DeepEqual(whiteIPs, []string{"198.51.100.1"}) {
    t.Fatalf("unexpected IP whitelist: %#v", whiteIPs)
  }
}

// TestGFWListParserExtractsHostFromPathsAndOptions 验证域名路径、过滤选项及 IP 网段只提取主机部分。
func TestGFWListParserExtractsHostFromPathsAndOptions(t *testing.T) {
  blackDomains, whiteDomains, blackIPs, whiteIPs := ParseGFWList(
    "||example.com/path^$script,third-party\n" +
      "@@||allowed.example/path^$third-party\n" +
      "||192.0.2.0/24^\n" +
      "|https://www.single.example/path\n" +
      "@@|https://www.allowed-single.example/path\n",
  )
  if !reflect.DeepEqual(blackDomains, []string{"example.com", "single.example"}) {
    t.Fatalf("unexpected domain blacklist: %#v", blackDomains)
  }
  if !reflect.DeepEqual(whiteDomains, []string{"allowed.example", "allowed-single.example"}) {
    t.Fatalf("unexpected domain whitelist: %#v", whiteDomains)
  }
  if !reflect.DeepEqual(blackIPs, []string{"192.0.2.0/24"}) {
    t.Fatalf("unexpected IP blacklist: %#v", blackIPs)
  }
  if len(whiteIPs) != 0 {
    t.Fatalf("unexpected IP whitelist: %#v", whiteIPs)
  }
}
