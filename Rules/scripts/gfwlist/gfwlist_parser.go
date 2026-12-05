// 文件说明
// 1. 功能目标
//  解码并解析 GFWList，提取黑白名单条目，供主流程过滤、去重和转换。
// 2. 数据来源
//  从配置提供的远程地址读取 GFWList 文本；内容为 Base64 时先尝试解码。
// 3. 处理流程
//  识别域名和 IP 黑白名单，清理规则分隔符并过滤无法识别的条目；全局去重和规则转换由主流程完成。
// 4. 转换示例
//  主流程转换示例：||example.com^ -> DOMAIN-SUFFIX,example.com
//  IP 黑名单格式化示例：192.0.2.1 -> IP-CIDR,192.0.2.1/32,no-resolve
//  白名单：@@||example.com^ -> 白名单域名，交由 rule-proc.go 过滤匹配规则，不直接输出。
// 5. 输出格式
//  返回黑白名单条目；域名规则转换及全局去重由主流程完成，IP 黑名单由专用函数格式化。

package gfwlist

import (
  "encoding/base64"
  "fmt"
  "net/netip"
  "net/url"
  "sort"
  "strings"

  "rules.local/parsers/custom"
)

// 判断字符串是否为有效 IP 地址。
func gfwIsIP(value string) bool {
  addr, err := netip.ParseAddr(strings.TrimSpace(value))
  return err == nil && addr.IsValid()
}

// 判断字符串是否为有效 IP 网段。
func gfwIsCIDR(value string) bool {
  prefix, err := netip.ParsePrefix(strings.TrimSpace(value))
  return err == nil && prefix.IsValid()
}

// 清理并校验 GFWList 中的 IP 或 CIDR 条目。
func gfwNormalizeIPRule(value string) string {
  value = strings.TrimSpace(strings.TrimSuffix(value, "^"))
  if gfwIsIP(value) || gfwIsCIDR(value) {
    return value
  }
  return ""
}

// 将单个 IP 转换为带主机掩码的 CIDR 表示。
func gfwNormalizeIPForClash(value string) string {
  if gfwIsCIDR(value) {
    return value
  }
  addr, err := netip.ParseAddr(value)
  if err != nil {
    return ""
  }
  if addr.Is4() {
    return value + "/32"
  }
  return value + "/128"
}

// 从 GFWList 条目中提取主机名，同时保留独立的 IP/CIDR 条目。
func gfwExtractDomainFromURL(value string) string {
  value = strings.TrimSpace(value)
  if index := strings.IndexByte(value, '$'); index >= 0 {
    value = value[:index]
  }
  value = strings.TrimSuffix(value, "^")
  if gfwIsIP(value) || gfwIsCIDR(value) {
    return value
  }

  var host string
  if strings.Contains(value, "://") {
    parsed, err := url.Parse(value)
    if err != nil {
      return ""
    }
    host = parsed.Hostname()
  } else {
    parsed, err := url.Parse("//" + strings.TrimLeft(value, "|"))
    if err == nil && parsed.Hostname() != "" {
      host = parsed.Hostname()
    } else {
      host = value
      if index := strings.IndexAny(host, "/^?#"); index >= 0 {
        host = host[:index]
      }
      host = strings.Trim(host, "[]")
    }
  }

  return strings.TrimPrefix(strings.ToLower(host), "www.")
}

// ParseGFWList 解码并解析 GFWList，分别返回域名和 IP 的黑名单、白名单。
func ParseGFWList(content string) ([]string, []string, []string, []string) {
  decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(content))
  if err == nil {
    content = string(decoded)
  }

  var domainBlack, domainWhite, ipBlack, ipWhite []string
  for _, raw := range strings.Split(content, "\n") {
    line := strings.TrimSpace(raw)
    if line == "" || strings.HasPrefix(line, "!") || strings.HasPrefix(line, "[") {
      continue
    }
    if line == "||addons.mozilla.org/*-*/firefox/addon/ublock-origin/*" ||
      line == "||addons.mozilla.org/firefox/downloads/file/*/ublock_origin-*.xpi" {
      continue
    }

    switch {
    case strings.HasPrefix(line, "@@||"):
      rule := gfwExtractDomainFromURL(line[4:])
      if normalized := gfwNormalizeIPRule(rule); normalized != "" {
        ipWhite = append(ipWhite, normalized)
      } else if rule != "" {
        domainWhite = append(domainWhite, rule)
      }
    case strings.HasPrefix(line, "||"):
      rule := gfwExtractDomainFromURL(line[2:])
      if normalized := gfwNormalizeIPRule(rule); normalized != "" {
        ipBlack = append(ipBlack, normalized)
      } else if rule != "" {
        domainBlack = append(domainBlack, rule)
      }
    case strings.HasPrefix(line, "@@|") && len(line) > 3:
      rule := gfwExtractDomainFromURL(line[3:])
      if normalized := gfwNormalizeIPRule(rule); normalized != "" {
        ipWhite = append(ipWhite, normalized)
      } else if rule != "" {
        domainWhite = append(domainWhite, rule)
      }
    case strings.HasPrefix(line, "|") && len(line) > 1:
      rule := gfwExtractDomainFromURL(line[1:])
      if normalized := gfwNormalizeIPRule(rule); normalized != "" {
        ipBlack = append(ipBlack, normalized)
      } else if rule != "" {
        domainBlack = append(domainBlack, rule)
      }
    }
  }

  for i, domain := range domainBlack {
    domainBlack[i] = strings.TrimPrefix(domain, "*.")
  }
  return domainBlack, domainWhite, ipBlack, ipWhite
}

// 保存 GFWList 转换后的通用规则和白名单信息。
type RuleResult struct {
  Rules            []string
  WhitelistDomains []string
  WhitelistIPs     []string
}

// 按 GFWList 的通配符规则提取可转换的域名后缀。
func gfwStripWildcard(domain string) string {
  if !strings.Contains(domain, "*") {
    return domain
  }
  parts := strings.Split(strings.TrimSpace(domain), ".")
  last := -1
  for index, part := range parts {
    if strings.Contains(part, "*") {
      last = index
    }
  }
  suffix := parts[last+1:]
  if len(suffix) < 2 {
    return ""
  }
  for _, part := range suffix {
    if part == "" {
      return ""
    }
  }
  return strings.Join(suffix, ".")
}

// ParseGFWListRules 将 GFWList 内容转换为通用规则，并保留白名单信息。
func ParseGFWListRules(content string) RuleResult {
  domainBlack, domainWhite, ipBlack, ipWhite := ParseGFWList(content)
  rules := make(map[string]struct{})

  for _, original := range domainBlack {
    domain := gfwStripWildcard(original)
    if domain == "" {
      if strings.Contains(original, "*") {
        fmt.Printf("[WILDCARD] GFWList %s -> (dropped)\\n", original)
      }
      continue
    }

    normalized, ok := custom.NormalizeDomain(domain)
    if !ok {
      fmt.Printf("[INVALID] GFWList domain dropped: %s\\n", original)
      continue
    }
    rules["DOMAIN-SUFFIX,"+strings.ToLower(normalized)] = struct{}{}
  }

  for _, rule := range FormatGFWIPCIDRRules(ipBlack) {
    rules[rule] = struct{}{}
  }

  result := RuleResult{
    Rules:            make([]string, 0, len(rules)),
    WhitelistDomains: domainWhite,
    WhitelistIPs:     ipWhite,
  }
  for rule := range rules {
    result.Rules = append(result.Rules, rule)
  }
  return result
}

// FormatGFWIPCIDRRules 将 IP 黑名单转换为 IP-CIDR 规则。
func FormatGFWIPCIDRRules(values []string) []string {
  set := make(map[string]struct{})
  for _, value := range values {
    if normalized := gfwNormalizeIPForClash(value); normalized != "" {
      kind := "IP-CIDR"
      if strings.Contains(normalized, ":") {
        kind = "IP-CIDR6"
      }
      set[kind+","+normalized+",no-resolve"] = struct{}{}
    }
  }
  result := make([]string, 0, len(set))
  for rule := range set {
    result = append(result, rule)
  }
  sort.Strings(result)
  return result
}
