// 文件说明
// 1. 功能目标
//  解码 GFWList，提取域名黑白名单并转换为通用规则。
// 2. 数据来源
//  接收调用方获取的 GFWList 文本；内容为 Base64 时先尝试解码。
// 3. 处理流程
//  解析器内部完成白名单校验、去重和对本来源黑名单的过滤。
// 4. 转换示例
//  ||example.com^ -> DOMAIN-SUFFIX,example.com
//  @@||example.com^ -> 在解析器内过滤匹配的黑名单。
// 5. 输出格式
//  返回过滤后的规则及白名单处理报告数据；跨来源去重和最终输出由 rule.go 负责。

package main

import (
	"encoding/base64"
	"fmt"
	"net/netip"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
)

// ------ 公共定义 ------
// 保存 GFWList 转换后的规则及白名单处理结果。
type RuleResult struct {
	Rules          []string
	WhiteRemoved   []pair
	WhiteConflicts []pair
	Warnings       []string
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

// gfwHasUnsupportedScope 检查域名规则无法准确表达的路径或修饰条件。
func gfwHasUnsupportedScope(value string) bool {
	value = strings.TrimSpace(value)
	if strings.ContainsAny(value, "$:") {
		return true
	}
	value = strings.TrimSuffix(strings.Trim(value, "|"), "^")
	return strings.ContainsAny(value, "/?#")
}

// parseGFWList 解码 GFWList，并跳过无法用域名规则准确表达的 URL 级过滤器。
func parseGFWList(content string) ([]string, []string, []string) {
	// GFWList 通常以 Base64 发布；解码失败时继续按原始文本解析。
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(content))
	if err == nil {
		content = string(decoded)
	}
	var domainBlack, domainWhite, warnings []string
	// 仅保留可准确表达为域名规则的条目，URL 级匹配条件不做扩大转换。
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "!") || strings.HasPrefix(line, "[") {
			continue
		}
		if line == "||addons.mozilla.org/*-*/firefox/addon/ublock-origin/*" ||
			line == "||addons.mozilla.org/firefox/downloads/file/*/ublock_origin-*.xpi" {
			continue
		}
		// 根据规则前缀区分黑名单、白名单和完整 URL 锚定规则。
		var value string
		var white, exactURL bool
		switch {
		case strings.HasPrefix(line, "@@||"):
			value, white = line[4:], true
		case strings.HasPrefix(line, "||"):
			value = line[2:]
		case strings.HasPrefix(line, "@@|") && len(line) > 3:
			value, white, exactURL = line[3:], true, true
		case strings.HasPrefix(line, "|") && len(line) > 1:
			value, exactURL = line[1:], true
		default:
			continue
		}
		// 完整 URL 锚定无法等价转换为域名匹配，因此记录警告并跳过。
		if exactURL {
			warnings = append(warnings, fmt.Sprintf("URL 规则 %q 使用精确匹配，域名规则无法准确表达，已跳过", line))
			continue
		}
		domain := gfwExtractDomainFromURL(value)
		if domain == "" {
			continue
		}
		if _, err := netip.ParseAddr(domain); err == nil {
			continue
		}
		// 协议、端口、路径和查询参数会缩小原始匹配范围，不能丢弃这些条件。
		if gfwHasUnsupportedScope(value) {
			warnings = append(warnings, fmt.Sprintf("URL 规则 %q 包含协议、端口、路径、查询、片段或过滤选项，域名规则无法准确表达，已跳过", line))
			continue
		}
		if white {
			domainWhite = append(domainWhite, domain)
		} else {
			domainBlack = append(domainBlack, domain)
		}
	}
	return domainBlack, domainWhite, warnings
}

// ParseGFWList 保留域名黑名单和白名单解析接口。
func ParseGFWList(content string) ([]string, []string) {
	black, white, _ := parseGFWList(content)
	return black, white
}

// ------ GFWList 规则转换模块 ------
// 将通配域名保留为 DOMAIN-WILDCARD，避免扩大到整个域名后缀。
// ParseGFWListRules 将 GFWList 转换为规则，并在解析器内完成白名单过滤。
func ParseGFWListRules(content string) RuleResult {
	domainBlack, domainWhite, warnings := parseGFWList(content)
	rules := make(map[string]struct{})
	for _, original := range domainBlack {
		domain := strings.TrimSpace(original)
		if strings.Contains(domain, "*") {
			parsed, err := ParseRuleListAuto("DOMAIN-WILDCARD," + domain)
			if err != nil || len(parsed) != 1 {
				warnings = append(warnings, fmt.Sprintf("通配域名 %q 无效，已跳过", original))
				continue
			}
			rules[parsed[0]] = struct{}{}
			continue
		}
		if _, err := netip.ParseAddr(domain); err == nil {
			continue
		}
		normalized, ok := NormalizeDomain(domain)
		if !ok {
			warnings = append(warnings, fmt.Sprintf("域名 %q 无效，已跳过", original))
			continue
		}
		rules["DOMAIN-SUFFIX,"+normalized] = struct{}{}
	}
	result := RuleResult{Rules: make([]string, 0, len(rules)), Warnings: warnings}
	for rule := range rules {
		result.Rules = append(result.Rules, rule)
	}
	sortRules(result.Rules)
	result.Rules, result.WhiteRemoved, result.WhiteConflicts, result.Warnings = gfwFilterWhitelist(result.Rules, domainWhite, result.Warnings)
	return result
}

// 在 GFWList 解析器内部标准化白名单并过滤本来源规则。
func gfwFilterWhitelist(rules, whitelist []string, warnings []string) ([]string, []pair, []pair, []string) {
	_, domainOf, _, ancestors := buildRuleHelpers()
	// 白名单只接受完整域名或单个前缀通配符，其他通配形式视为无效。
	domains := map[string]bool{}
	for _, raw := range whitelist {
		raw = strings.TrimSpace(raw)
		if strings.HasPrefix(raw, "*.") && strings.Count(raw, "*") == 1 {
			raw = raw[2:]
		} else if strings.Contains(raw, "*") {
			warnings = append(warnings, fmt.Sprintf("白名单域名 %q 含非标准通配符，已跳过", raw))
			continue
		}
		domain, ok := NormalizeDomain(raw)
		if !ok {
			warnings = append(warnings, fmt.Sprintf("白名单域名 %q 无效，已跳过", raw))
			continue
		}
		domains[domain] = true
	}
	// 先移除被白名单域名及其父域覆盖的规则，再检查白名单是否被上游父规则反向覆盖。
	kept := make([]string, 0, len(rules))
	removed := []pair{}
	for _, rule := range rules {
		domain := domainOf(rule)
		if domain == "" {
			if kind, value, ok := strings.Cut(rule, ","); ok && kind == "DOMAIN-WILDCARD" {
				if wildcard := strings.IndexByte(value, '*'); wildcard >= 0 {
					if dot := strings.IndexByte(value[wildcard:], '.'); dot >= 0 {
						domain = value[wildcard+dot+1:]
						if normalized, ok := NormalizeDomain(domain); ok {
							domain = normalized
						} else {
							domain = ""
						}
					}
				}
			}
		}
		cover := ""
		if domain != "" {
			for _, ancestor := range ancestors(domain) {
				if domains[ancestor] {
					cover = ancestor
					break
				}
			}
		}
		if cover != "" {
			removed = append(removed, pair{Rule: rule, Cover: cover})
			continue
		}
		kept = append(kept, rule)
	}
	// 记录剩余上游后缀规则，用于识别无法被白名单排除的父域冲突。
	suffixRules := map[string]string{}
	for _, rule := range kept {
		if kind, _, ok := strings.Cut(rule, ","); ok && kind == "DOMAIN-SUFFIX" {
			if domain := domainOf(rule); domain != "" {
				suffixRules[domain] = rule
			}
		}
	}
	conflicts := []pair{}
	domainKeys := make([]string, 0, len(domains))
	for domain := range domains {
		domainKeys = append(domainKeys, domain)
	}
	sort.Strings(domainKeys)
	for _, whitelistDomain := range domainKeys {
		for _, parent := range ancestors(whitelistDomain)[1:] {
			if rule := suffixRules[parent]; rule != "" {
				conflicts = append(conflicts, pair{Rule: whitelistDomain, Cover: rule})
				break
			}
		}
	}
	return kept, removed, conflicts, warnings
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
		writeLog(fmt.Sprintf("GFWList 原始数据独立输出失败：%v；规则处理继续。", err))
	}
	return parsedSource{
		Rules:          result.Rules,
		Warnings:       result.Warnings,
		WhiteRemoved:   result.WhiteRemoved,
		WhiteConflicts: result.WhiteConflicts,
	}, nil
}

// ------ 独立原始数据输出模块 ------
// 仅保存 GFWList 原始响应和解析结果，不参与主规则处理。
func writeGFWListData(root string, raw []byte, rules []string) error {
	base := filepath.Join(root, "rules", "data", "gfwlist")
	if err := writeAtomicFile(filepath.Join(base, "source", "gfwlist.txt"), raw); err != nil {
		return err
	}
	return writeAtomicFile(filepath.Join(base, "parsed", "gfwlist.txt"), []byte(strings.Join(rules, "\n")+"\n"))
}
