// 文件说明
// 1. 功能目标
//  解码并解析 GFWList，提取域名黑白名单，供主流程过滤和去重。
// 2. 数据来源
//  接收调用方获取的 GFWList 文本；内容为 Base64 时先尝试解码。
// 3. 处理流程
//  识别域名黑白名单，将域名黑名单转换为通用规则，并保留白名单供统一流程过滤。
// 4. 转换示例
//  ||example.com^ -> DOMAIN-SUFFIX,example.com
//  @@||example.com^ -> 白名单域名，不直接输出。
// 5. 输出格式
//  返回域名规则及白名单信息；跨来源去重和最终输出由 rule-proc.go 负责。

package main

import (
  "encoding/base64"
  "fmt"
  "net/url"
  "os"
  "path/filepath"
  "strings"
)


// ------ 公共定义 ------
// 保存 GFWList 转换后的通用规则和白名单信息。
type RuleResult struct {
  Rules            []string
  WhitelistDomains []string
  Warnings         []string
}


// ------ GFWList 解析模块 ------
// 从 GFWList 条目中提取主机名。
func gfwExtractDomainFromURL(value string) string {
  value = strings.TrimSpace(value)
  if index := strings.IndexByte(value, '$'); index >= 0 {
    value = value[:index]
  }
  value = strings.TrimSuffix(value, "^")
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
  return strings.ToLower(host)
}

// ParseGFWList 解码并解析 GFWList，分别返回域名黑名单和白名单。
func ParseGFWList(content string) ([]string, []string) {
  decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(content))
  if err == nil {
    content = string(decoded)
  }
  var domainBlack, domainWhite []string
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
      if domain := gfwExtractDomainFromURL(line[4:]); domain != "" {
        domainWhite = append(domainWhite, domain)
      }
    case strings.HasPrefix(line, "||"):
      if domain := gfwExtractDomainFromURL(line[2:]); domain != "" {
        domainBlack = append(domainBlack, domain)
      }
    case strings.HasPrefix(line, "@@|") && len(line) > 3:
      if domain := gfwExtractDomainFromURL(line[3:]); domain != "" {
        domainWhite = append(domainWhite, domain)
      }
    case strings.HasPrefix(line, "|") && len(line) > 1:
      if domain := gfwExtractDomainFromURL(line[1:]); domain != "" {
        domainBlack = append(domainBlack, domain)
      }
    }
  }
  return domainBlack, domainWhite
}


// ------ GFWList 规则转换模块 ------
// 仅将完整前缀通配符转换为域名后缀，避免截断中间通配符造成范围扩大。
func gfwStripWildcard(domain string) string {
  domain = strings.TrimSpace(domain)
  if !strings.Contains(domain, "*") {
    return domain
  }
  if !strings.HasPrefix(domain, "*.") || strings.Count(domain, "*") != 1 {
    return ""
  }
  suffix := strings.TrimPrefix(domain, "*.")
  if !strings.Contains(suffix, ".") {
    return ""
  }
  return suffix
}

// ParseGFWListRules 将 GFWList 内容转换为通用规则，并保留白名单信息。
func ParseGFWListRules(content string) RuleResult {
  domainBlack, domainWhite := ParseGFWList(content)
  rules := make(map[string]struct{})
  warnings := []string{}
  for _, original := range domainBlack {
    domain := gfwStripWildcard(original)
    if domain == "" {
      if strings.Contains(original, "*") {
        warnings = append(warnings, fmt.Sprintf("通配域名 %q 无法安全转换，已跳过", original))
      }
      continue
    }
    normalized, ok := NormalizeDomain(domain)
    if !ok {
      warnings = append(warnings, fmt.Sprintf("域名 %q 无效，已跳过", original))
      continue
    }
    rules["DOMAIN-SUFFIX,"+normalized] = struct{}{}
  }
  result := RuleResult{
    Rules:            make([]string, 0, len(rules)),
    WhitelistDomains: domainWhite,
    Warnings:         warnings,
  }
  for rule := range rules {
    result.Rules = append(result.Rules, rule)
  }
  sortRules(result.Rules)
  return result
}


// ------ GFWList 来源适配模块 ------
// 将 GFWList 解析结果转换为主流程使用的统一来源数据。
func parseGFWListSource(source sourceData, root string, fetchSource func(string) ([]byte, error)) (parsedSource, error) {
  raw, err := fetchSource(source.Config.Args.URI)
  if err != nil {
    return parsedSource{}, err
  }
  content := strings.TrimPrefix(string(raw), "\ufeff")
  result := ParseGFWListRules(content)
  // ------ 独立原始数据输出模块 ------ 
  // 快照写入失败只记录警告，不影响主规则处理。
  if err := writeGFWListData(root, raw, result.Rules); err != nil {
    reportLog(fmt.Sprintf("GFWList 原始数据独立输出失败：%v；规则处理继续。", err))
  }
  return parsedSource{
    Rules:            result.Rules,
    Warnings:         result.Warnings,
    WhitelistDomains: result.WhitelistDomains,
  }, nil
}


// ------ 独立原始数据输出模块 ------
// 仅保存 GFWList 原始响应和解析结果，不参与主规则处理。
func writeGFWListData(root string, raw []byte, rules []string) error {
  base := filepath.Join(root, "Rules", "data", "gfwlist")
  sourceDir := filepath.Join(base, "source")
  parsedDir := filepath.Join(base, "parsed")
  if err := os.MkdirAll(sourceDir, 0755); err != nil {
    return err
  }
  if err := os.WriteFile(filepath.Join(sourceDir, "gfwlist.txt"), raw, 0644); err != nil {
    return err
  }
  if err := os.MkdirAll(parsedDir, 0755); err != nil {
    return err
  }
  return os.WriteFile(filepath.Join(parsedDir, "gfwlist.txt"), []byte(strings.Join(rules, "\n")+"\n"), 0644)
}
