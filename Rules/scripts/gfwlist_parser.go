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
  "strings"
  "os"
  "path/filepath"
)


// ------ 公共定义 ------
// 保存 GFWList 转换后的通用规则和白名单信息。
type RuleResult struct {
  Rules            []string
  WhitelistDomains []string
  Warnings         []string
}
// ParseGFWList 解码并解析 GFWList，分别返回域名黑名单和白名单。


// ------ GFWList 解析模块 ------
func ParseGFWList(content string) ([]string, []string) {
  // 从 GFWList 条目中提取主机名。
  gfwExtractDomainFromURL := func(value string) string {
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
      rule := gfwExtractDomainFromURL(line[4:])
      if rule != "" {
        domainWhite = append(domainWhite, rule)
      }
    case strings.HasPrefix(line, "||"):
      rule := gfwExtractDomainFromURL(line[2:])
      if rule != "" {
        domainBlack = append(domainBlack, rule)
      }
    case strings.HasPrefix(line, "@@|") && len(line) > 3:
      rule := gfwExtractDomainFromURL(line[3:])
      if rule != "" {
        domainWhite = append(domainWhite, rule)
      }
    case strings.HasPrefix(line, "|") && len(line) > 1:
      rule := gfwExtractDomainFromURL(line[1:])
      if rule != "" {
        domainBlack = append(domainBlack, rule)
      }
    }
  }
  return domainBlack, domainWhite
}
// ParseGFWListRules 将 GFWList 内容转换为通用规则，并保留白名单信息。


// ------ GFWList 规则转换模块 ------
func ParseGFWListRules(content string) RuleResult {
  // 按 GFWList 的通配符规则提取可转换的域名后缀。
  gfwStripWildcard := func(domain string) string {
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
  domainBlack, domainWhite := ParseGFWList(content)
  rules := make(map[string]struct{})
  warnings := []string{}
  for _, original := range domainBlack {
    domain := gfwStripWildcard(original)
    if domain == "" {
      if strings.Contains(original, "*") {
        warning := fmt.Sprintf("通配域名 %q 无法安全转换，已跳过", original)
        warnings = append(warnings, warning)
      }
      continue
    }
    normalized, ok := NormalizeDomain(domain)
    if !ok {
      warning := fmt.Sprintf("域名 %q 无效，已跳过", original)
      warnings = append(warnings, warning)
      continue
    }
    rules["DOMAIN-SUFFIX,"+strings.ToLower(normalized)] = struct{}{}
  }
  result := RuleResult{
    Rules:            make([]string, 0, len(rules)),
    WhitelistDomains: domainWhite,
    Warnings:         warnings,
  }
  for rule := range rules {
    result.Rules = append(result.Rules, rule)
  }
  return result
}

// ------ 独立原始数据输出模块 ------
// 仅将 gfwlist 原始响应和解析结果写入 Rules/data/gfwlist，不参与主规则处理。
func writeGFWListData(root string, rawFiles map[string][]byte, parsedName string, parsed []byte) error {
  parent := filepath.Join(root, "Rules", "data")
  if err := os.MkdirAll(parent, 0755); err != nil {
    return err
  }
  target := filepath.Join(parent, "gfwlist")
  if info, err := os.Lstat(target); err == nil {
    if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
      return fmt.Errorf("gfwlist snapshot target is not a regular directory")
    }
  } else if !os.IsNotExist(err) {
    return err
  }
  staging, err := os.MkdirTemp(parent, ".gfwlist.tmp-*")
  if err != nil {
    return err
  }
  defer os.RemoveAll(staging)
  sourceDir := filepath.Join(staging, "source")
  parsedDir := filepath.Join(staging, "parsed")
  if err := os.MkdirAll(sourceDir, 0755); err != nil {
    return err
  }
  if err := os.MkdirAll(parsedDir, 0755); err != nil {
    return err
  }
  for filename, content := range rawFiles {
    if filename == "" || filepath.Base(filename) != filename || strings.ContainsAny(filename, "/\\") {
      return fmt.Errorf("invalid gfwlist snapshot filename: %q", filename)
    }
    if err := os.WriteFile(filepath.Join(sourceDir, filename), content, 0644); err != nil {
      return err
    }
  }
  if err := os.WriteFile(filepath.Join(parsedDir, parsedName), parsed, 0644); err != nil {
    return err
  }
  backup := target + ".backup"
  if info, err := os.Lstat(backup); err == nil {
    if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
      return fmt.Errorf("gfwlist snapshot backup is not a regular directory")
    }
    if _, targetErr := os.Lstat(target); os.IsNotExist(targetErr) {
      if err := os.Rename(backup, target); err != nil {
        return err
      }
    } else if targetErr == nil {
      if err := os.RemoveAll(backup); err != nil {
        return err
      }
    } else {
      return targetErr
    }
  } else if !os.IsNotExist(err) {
    return err
  }
  hadOld := false
  if _, err := os.Lstat(target); err == nil {
    if err := os.Rename(target, backup); err != nil {
      return err
    }
    hadOld = true
  } else if !os.IsNotExist(err) {
    return err
  }
  if err := os.Rename(staging, target); err != nil {
    if hadOld {
      if restoreErr := os.Rename(backup, target); restoreErr != nil {
        return fmt.Errorf("replace gfwlist snapshot: %v; restore previous snapshot: %w", err, restoreErr)
      }
    }
    return err
  }
  if hadOld {
    if err := os.RemoveAll(backup); err != nil {
      return fmt.Errorf("gfwlist snapshot updated but backup cleanup failed: %w", err)
    }
  }
  return nil
}

// 将 GFWList 解析结果转换为主流程使用的统一来源数据。


// ------ GFWList 来源适配模块 ------
func parseGFWListSource(source sourceData, root string, fetchSource func(string) ([]byte, error)) (parsedSource, error) {
  raw, err := fetchSource(source.Config.Args.URI)
  if err != nil {
    return parsedSource{}, err
  }
  content := strings.TrimPrefix(string(raw), "\ufeff")
  result := ParseGFWListRules(content)
  sortRules(result.Rules)
  // ------ 独立原始数据输出模块 ------
  // 仅将上游原始响应和解析结果写入 Rules/data/gfwlist，不参与主规则处理。
  if err := writeGFWListData(root, map[string][]byte{"gfwlist.txt": raw}, "gfwlist.txt", []byte(strings.Join(result.Rules, "\n")+"\n")); err != nil {
    reportLog(fmt.Sprintf("GFWList 原始数据独立输出失败：%v；规则处理继续。", err))
  }
  return parsedSource{
    Rules: result.Rules,
    Warnings: result.Warnings,
    WhitelistDomains: result.WhitelistDomains,
  }, nil
}
