// 文件说明：rule.go
// 规则处理、配置加载、输出生成及报告写入。

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// 保存单个来源的处理状态、统计结果及异常信息。
type sourceReport struct {
	Type     string
	Kind     string
	Count    int
	Status   string
	Error    string
	Summary  string
	Warnings []string
	Cleanups []domainCleanup
}

// 汇总被跳过的规则类型及数量。
func formatSkippedRuleCounts(skipped map[string]int) (int, string) {
	kinds := make([]string, 0, len(skipped))
	total := 0
	for kind, count := range skipped {
		kinds = append(kinds, kind)
		total += count
	}
	sort.Strings(kinds)
	details := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		details = append(details, fmt.Sprintf("%s: %d", kind, skipped[kind]))
	}
	return total, strings.Join(details, ", ")
}

// 创建来源报告并设置来源标识。
func newSourceReport(sourceType, kind string) sourceReport {
	return sourceReport{Type: sourceType, Kind: kind}
}

// 将来源报告加入当前输出数据集。
func appendSourceReport(data *dataSet, report sourceReport) {
	data.SourceReports = append(data.SourceReports, report)
}

// 根据来源处理结果统一设置状态、数量和异常信息。
func setSourceReportResult(report *sourceReport, count int, err error) {
	if err != nil {
		report.Status = "失败"
		report.Error = err.Error()
		return
	}
	report.Count = count
	report.Status = "成功"
	if len(report.Warnings) > 0 {
		report.Status = "部分成功"
	}
}

// 统计去重后各来源最终保留的规则数量。
func updateSourceReportCounts(data *dataSet, remoteEntries []entry, removed map[int]bool) {
	sourceCounts := map[string]int{}
	for _, item := range remoteEntries {
		if sourceType := data.SourceTypes[item.Source]; sourceType != "" {
			sourceCounts[sourceType]++
		}
	}
	sectionSources := map[int]string{}
	for sourceType, sections := range data.SourceSections {
		for _, sectionIndex := range sections {
			sectionSources[sectionIndex] = sourceType
		}
	}
	for index, item := range data.Entries {
		if removed[index] {
			continue
		}
		if sourceType := sectionSources[item.Section]; sourceType != "" {
			sourceCounts[sourceType]++
		}
	}
	for index := range data.SourceReports {
		if data.SourceReports[index].Status != "失败" {
			data.SourceReports[index].Count = sourceCounts[data.SourceReports[index].Type]
		}
	}
}

// ------ 公共定义 ------
// 一、公共规则常量与匹配器
// 支持写入最终规则文件的规则类型集合。
var knownTypes = ruleTypeSet("DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "USER-AGENT", "IP-CIDR", "IP-CIDR6", "IP-ASN", "GEOIP")

// 提取 IP-ASN 规则中的 ASN 编号。
var asnPattern = regexp.MustCompile(`(?i)^AS\s*([0-9]+)\s*(.*)$`)

// 运营商级 NAT 地址段，禁止作为 HTTPS 目标。
var carrierGradeNAT = netip.MustParsePrefix("100.64.0.0/10")

// 将规则类型列表转换为便于查询的集合。
func ruleTypeSet(values ...string) map[string]bool {
	result := make(map[string]bool, len(values))
	for _, value := range values {
		result[value] = true
	}
	return result
}

// 校验规则是否为受支持且已标准化的格式。
func validRule(rule string) bool {
	rule = strings.TrimSpace(rule)
	kind, _, ok := strings.Cut(rule, ",")
	if !ok || !knownTypes[strings.TrimSpace(kind)] {
		return false
	}
	normalized, err := ParseRuleListAuto(rule)
	return err == nil && len(normalized) == 1 && normalized[0] == rule
}

// 保存解析后的规则及解析器生成的报告信息。
type parsedSource struct {
	Rules          []string
	Summary        string
	Warnings       []string
	Cleanups       []domainCleanup
	WhiteRemoved   []pair
	WhiteConflicts []pair
}

// 规则处理数据结构
// 保存规则文件中的一个分组，包括标题、注释和规则。
type section struct {
	Header    string
	HasHeader bool
	Rules     []string
	Comments  []string
}

// 记录单条规则及其来源、所在分组和位置。
type entry struct {
	Rule, Source   string
	Section, Index int
}

// 记录规则重复、覆盖和白名单过滤事件。
type event struct {
	Type, Rule, Other, Source, OtherSource, Action string
}

// 记录一条规则及与之重复或覆盖的关联规则。
type pair struct {
	Rule, Cover string
}

// 保存单个输出文件从读取到生成所需的完整处理状态。
type dataSet struct {
	Output         outputConfig
	Path           string
	Old            []string
	Sections       []section
	Entries        []entry
	OrderedEntries []entry
	Upstream       []string
	Removed        map[int]bool
	Body           []string
	Events         []event
	WhiteRemoved   []pair
	WhiteConflicts []pair
	Active         []string
	Incomplete     bool
	SourceReports  []sourceReport
	SourceSections map[string][]int
	SourceTypes    map[string]string
}

// IP 处理数据结构
// 保存标准化后的 IP 网段。
type ipInfo struct {
	Prefix netip.Prefix
}

// ------ 规则解析模块 ------
// buildRuleHelpers 构建各功能模块共同使用的规则解析能力。
func buildRuleHelpers() (
	splitRule func(string) (string, string, bool),
	domainOf func(string) string,
	ipOf func(string) (ipInfo, bool),
	ancestors func(string) []string,
) {
	// 模块一：拆分规则类型和值。
	splitRule = func(rule string) (string, string, bool) {
		index := strings.IndexByte(rule, ',')
		if index < 0 {
			return "", "", false
		}
		return strings.TrimSpace(rule[:index]), strings.TrimSpace(rule[index+1:]), true
	}
	// 模块二：提取并标准化域名规则。
	domainOf = func(rule string) string {
		kind, value, ok := splitRule(rule)
		if !ok || kind != "DOMAIN" && kind != "DOMAIN-SUFFIX" {
			return ""
		}
		value = strings.ToLower(strings.TrimSuffix(value, "."))
		if value == "" || strings.ContainsAny(value, "*_") {
			return ""
		}
		domain, ok := NormalizeDomain(value)
		if !ok {
			return ""
		}
		return strings.ToLower(domain)
	}
	// 模块三：解析并标准化 IP 网段规则。
	ipOf = func(rule string) (ipInfo, bool) {
		kind, value, ok := splitRule(rule)
		if !ok || kind != "IP-CIDR" && kind != "IP-CIDR6" {
			return ipInfo{}, false
		}
		prefix, err := netip.ParsePrefix(value)
		if err != nil {
			address, addressErr := netip.ParseAddr(value)
			if addressErr != nil {
				return ipInfo{}, false
			}
			prefix = netip.PrefixFrom(address, address.BitLen())
		}
		prefix = prefix.Masked()
		if kind == "IP-CIDR" && !prefix.Addr().Is4() ||
			kind == "IP-CIDR6" && !prefix.Addr().Is6() {
			return ipInfo{}, false
		}
		return ipInfo{Prefix: prefix}, true
	}
	// 模块四：生成域名自身及其父级域名。
	ancestors = func(domain string) []string {
		parts := strings.Split(domain, ".")
		result := make([]string, 0, len(parts))
		for index := range parts {
			result = append(result, strings.Join(parts[index:], "."))
		}
		return result
	}
	return splitRule, domainOf, ipOf, ancestors
}

// ------ 数据构建模块 ------
// buildData 保留独立调用入口；主流程通过 buildDataWithHTTP 复用 HTTP 能力。
func buildData(root string, output outputConfig, loaded map[string]sourceData) (*dataSet, error) {
	return buildDataWithHTTP(root, output, loaded, buildHTTPHelpers())
}

// buildDataWithHTTP 加载指定输出的来源并构建规则数据集。
func buildDataWithHTTP(root string, output outputConfig, loaded map[string]sourceData, http httpHelpers) (*dataSet, error) {
	splitRule, _, _, _ := buildRuleHelpers()
	dedicatedRuleTypes := ruleTypeSet("DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "USER-AGENT")
	commentedRule := regexp.MustCompile(`^#\s*([A-Z-]+)\s*,`)
	path, err := safePath(root, output.Args.Path)
	if err != nil {
		return nil, err
	}
	data := &dataSet{
		Output:         output,
		Path:           path,
		Removed:        map[int]bool{},
		SourceSections: map[string][]int{},
		SourceTypes:    map[string]string{},
	}
	// 模块一：处理本地规则分组
	// 将注释、分组标题和规则行还原为本地规则区段，保留原有分组顺序。
	parseSections := func(lines []string) []section {
		out := []section{}
		idx := -1
		for _, line := range lines {
			t := strings.TrimSpace(line)
			m := commentedRule.FindStringSubmatch(t)
			if len(m) > 1 && knownTypes[m[1]] {
				continue
			}
			if strings.HasPrefix(t, "//") || strings.HasPrefix(t, ";") {
				if idx < 0 {
					out = append(out, section{})
					idx = len(out) - 1
				}
				out[idx].Comments = append(out[idx].Comments, strings.TrimRight(line, " \t\r\n"))
			} else if strings.HasPrefix(t, "#") {
				out = append(out, section{Header: strings.TrimRight(line, " \t\r\n"), HasHeader: true})
				idx = len(out) - 1
			} else if t != "" {
				if idx < 0 {
					out = append(out, section{})
					idx = len(out) - 1
				}
				out[idx].Rules = append(out[idx].Rules, t)
			}
		}
		return out
	}
	// 专用解析器的统一调用签名。
	type sourceParser func(sourceData, string) (parsedSource, error)
	// 模块二：注册并调度来源解析器
	// 按配置中的解析器类型分派；内置 GeoIP 来源直接生成固定规则。
	parserRegistry := map[string]sourceParser{
		"custom_parser.go": func(source sourceData, root string) (parsedSource, error) {
			return parseCustomSource(source, http.fetchSource)
		},
		"greatfire_parser.go": func(source sourceData, root string) (parsedSource, error) {
			return parseGreatFireSource(source, root, http.validSourceURL)
		},
		"gfwlist_parser.go": func(source sourceData, root string) (parsedSource, error) {
			return parseGFWListSource(source, root, http.fetchSourceRaw)
		},
		"v2fly_parser.go": parseV2FlySource,
		"geoip": func(source sourceData, root string) (parsedSource, error) {
			return parsedSource{Rules: []string{"GEOIP,CN", "GEOIP,PRIVATE"}}, nil
		},
	}
	parseSource := func(source sourceData) (parsedSource, error) {
		parser, ok := parserRegistry[source.Config.Type]
		if !ok {
			return parsedSource{}, fmt.Errorf("unsupported parser: %s", source.Config.Type)
		}
		return parser(source, root)
	}
	// 模块三：校验解析器输出
	// 对解析器输出进行二次校验，并统计当前解析器不支持的规则类型。
	validateRules := func(source sourceData, rules []string) ([]string, map[string]int, []string) {
		filtered := make([]string, 0, len(rules))
		skipped := map[string]int{}
		warnings := []string{}
		for index, rule := range rules {
			if !validRule(rule) {
				warnings = append(warnings, fmt.Sprintf("第 %d 条规则 %q：解析器返回了无效规则", index+1, rule))
				continue
			}
			kind, _, _ := splitRule(rule)
			if source.Config.Type != "custom_parser.go" && source.Config.Type != "geoip" && !dedicatedRuleTypes[kind] {
				skipped[kind]++
				warnings = append(warnings, fmt.Sprintf("第 %d 条规则 %q：解析器不支持规则类型 %s", index+1, rule, kind))
				continue
			}
			filtered = append(filtered, rule)
		}
		return filtered, skipped, warnings
	}
	if old, err := linesFromFile(path); err == nil {
		data.Old = old
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	nextSection := 0
	sourceNames := make([]string, 0, len(loaded))
	for name, source := range loaded {
		if source.Config.Target == output.Target {
			sourceNames = append(sourceNames, name)
		}
	}
	// 按配置顺序处理来源，确保规则优先级和报告顺序稳定。
	sort.Slice(sourceNames, func(i, j int) bool {
		return loaded[sourceNames[i]].Order < loaded[sourceNames[j]].Order
	})
	// 来源逐个处理；任何单一来源失败都记录报告并继续处理其他来源。
	for _, sourceType := range sourceNames {
		source := loaded[sourceType]
		data.SourceTypes[source.Config.Name] = sourceType
		if source.Error != "" {
			kind := "远程"
			// 本地来源保留分组和注释结构，并逐条标准化规则；无有效规则时跳过该来源。
		if source.Config.Args.Path != "" {
				kind = "本地"
			}
			sourceReport := newSourceReport(sourceType, kind)
			setSourceReportResult(&sourceReport, 0, errors.New(source.Error))
			data.Incomplete = true
			appendSourceReport(data, sourceReport)
			writeGitHubWarning("数据源读取失败", fmt.Sprintf("%s 读取失败，已跳过该来源并继续处理其他来源：%s", sourceType, source.Error))
			continue
		}
		if source.Config.Args.Path != "" {
			sections := parseSections(source.Lines)
			warnings := []string{}
			cleanups := []domainCleanup{}
			for sectionIndex := range sections {
				validRules := make([]string, 0, len(sections[sectionIndex].Rules))
				for _, rule := range sections[sectionIndex].Rules {
					normalized, parseErr := parseRuleListAuto(rule)
					for _, cleanup := range normalized.Cleanups {
						cleanup.Line = 0
						cleanups = append(cleanups, cleanup)
					}
					if parseErr != nil || len(normalized.Rules) != 1 {
						if parseErr == nil {
							parseErr = fmt.Errorf("expected exactly one normalized rule, got %d", len(normalized.Rules))
						}
						warnings = append(warnings, fmt.Sprintf("%q：%v", rule, parseErr))
						continue
					}
					validRules = append(validRules, normalized.Rules[0])
				}
				sections[sectionIndex].Rules = validRules
			}
			count := 0
			for _, section := range sections {
				count += len(section.Rules)
			}
			if count == 0 {
				message := "local source contains no valid rules"
				sourceReport := newSourceReport(sourceType, "本地")
				sourceReport.Warnings = warnings
				sourceReport.Cleanups = cleanups
				setSourceReportResult(&sourceReport, 0, errors.New(message))
				data.Incomplete = true
				appendSourceReport(data, sourceReport)
				writeSourceWarnings("本地规则异常", sourceType, warnings)
				writeGitHubWarning("本地数据源无有效规则", fmt.Sprintf("%s 没有可用规则，已跳过该来源并继续处理其他来源。", sourceType))
				continue
			}
			data.Active = append(data.Active, sourceType)
			for _, section := range sections {
				for ruleIndex, rule := range section.Rules {
					data.OrderedEntries = append(data.OrderedEntries, entry{
						Rule:    rule,
						Source:  "自定义",
						Section: nextSection,
						Index:   ruleIndex,
					})
				}
				nextSection++
			}
			sectionStart := len(data.Sections)
			data.Sections = append(data.Sections, sections...)
			for sectionIndex := range sections {
				data.SourceSections[sourceType] = append(data.SourceSections[sourceType], sectionStart+sectionIndex)
			}
			writeSourceWarnings("本地规则异常", sourceType, warnings)
			sourceReport := newSourceReport(sourceType, "本地")
			sourceReport.Warnings = warnings
			sourceReport.Cleanups = cleanups
			setSourceReportResult(&sourceReport, count, nil)
			appendSourceReport(data, sourceReport)
			continue
		}
		kind := "远程"
		if source.Config.Type == "geoip" {
			kind = "内置"
		}
		sourceReport := newSourceReport(sourceType, kind)
		// 远程来源使用对应专用解析器，随后统一校验规则及白名单处理结果。
		result, err := parseSource(source)
		sourceReport.Summary = result.Summary
		sourceReport.Warnings = append(sourceReport.Warnings, result.Warnings...)
		sourceReport.Cleanups = append(sourceReport.Cleanups, result.Cleanups...)
		warnings := sourceReport.Warnings
		// 解析成功后过滤无效或不支持的规则类型，避免异常数据进入去重阶段。
		if err == nil {
			rules, skipped, ruleWarnings := validateRules(source, result.Rules)
			result.Rules = rules
			warnings = append(warnings, ruleWarnings...)
			if len(skipped) > 0 {
				total, details := formatSkippedRuleCounts(skipped)
				writeGitHubWarning("跳过不支持的规则类型", fmt.Sprintf("%s 跳过 %d 条不支持的规则：%s", sourceType, total, details))
			}
		}
		sourceReport.Warnings = warnings
		if err == nil && len(result.Rules) == 0 &&
			len(result.WhiteRemoved) == 0 && len(result.WhiteConflicts) == 0 {
			err = fmt.Errorf("parser returned no supported rules")
		}
		setSourceReportResult(&sourceReport, len(result.Rules), err)
		// 失败来源标记为不完整，主流程据此保留受影响的旧输出文件。
		if err != nil {
			data.Incomplete = true
			appendSourceReport(data, sourceReport)
			writeGitHubWarning("数据源解析失败", fmt.Sprintf("%s 解析失败或数据无效，已跳过该来源并继续处理其他来源：%s", sourceType, err))
			writeSourceWarnings("远程规则异常", sourceType, warnings)
			continue
		}
		data.Active = append(data.Active, sourceType)
		writeSourceWarnings("远程规则异常", sourceType, warnings)
		appendSourceReport(data, sourceReport)
		if len(result.WhiteRemoved) > 0 || len(result.WhiteConflicts) > 0 {
			data.WhiteRemoved = append(data.WhiteRemoved, result.WhiteRemoved...)
			data.WhiteConflicts = append(data.WhiteConflicts, result.WhiteConflicts...)
			for _, item := range result.WhiteRemoved {
				writeLog(fmt.Sprintf("[WHITELIST] upstream %s -> whitelist: %s; upstream rule excluded.", item.Rule, item.Cover))
			}
		}
		for ruleIndex, rule := range result.Rules {
			data.OrderedEntries = append(data.OrderedEntries, entry{
				Rule:    rule,
				Source:  source.Config.Name,
				Section: nextSection,
				Index:   ruleIndex,
			})
		}
		nextSection++
	}
	// 汇总本地分组规则，生成后续去重所需的统一条目索引。
	for sectionIndex, section := range data.Sections {
		name := "(未分组)"
		if section.HasHeader {
			name = section.Header
		}
		for ruleIndex, rule := range section.Rules {
			data.Entries = append(data.Entries, entry{rule, name, sectionIndex, ruleIndex})
		}
	}
	return data, nil
}

// ------ 规则去重模块 ------
// deduplicate 处理重复规则、覆盖规则并记录冲突。
func deduplicate(d *dataSet) {
	splitRule, domainOf, ipOf, ancestors := buildRuleHelpers()
	canonical := func(r string) string {
		k, v, ok := splitRule(r)
		if !ok {
			return "raw|" + r
		}
		switch k {
		case "DOMAIN", "DOMAIN-SUFFIX":
			if d := domainOf(r); d != "" {
				return k + "|" + d
			}
		case "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "GEOIP":
			return k + "|" + strings.ToLower(v)
		case "IP-CIDR", "IP-CIDR6":
			if n, ok := ipOf(r); ok {
				return k + "|" + n.Prefix.String()
			}
		case "IP-ASN":
			if m := asnPattern.FindStringSubmatch(v); len(m) > 1 {
				n := strings.TrimLeft(m[1], "0")
				if n == "" {
					n = "0"
				}
				return k + "|" + n
			}
		}
		return k + "|" + v
	}
	domainCovered := func(kind, d, s string) bool {
		if d == s {
			return kind == "DOMAIN"
		}
		return strings.HasSuffix(d, "."+s)
	}
	// 查找能够覆盖指定域名规则的最宽后缀规则。
	suffixCoverRule := func(rule string, suffixes map[string]string) string {
		kind, _, _ := splitRule(rule)
		domain := domainOf(rule)
		if domain == "" || kind != "DOMAIN" && kind != "DOMAIN-SUFFIX" {
			return ""
		}
		parents := ancestors(domain)
		for i := len(parents) - 1; i >= 0; i-- {
			suffix := parents[i]
			if domainCovered(kind, domain, suffix) {
				if cover := suffixes[suffix]; cover != "" {
					return cover
				}
			}
		}
		return ""
	}
	// 记录一条规则被移除的原因及其覆盖来源。
	logRemoved := func(rule, source, reason, cover, coverSource string) {
		writeLog(fmt.Sprintf("[%s] custom %s: %s -> %s: %s; custom rule removed.", reason, source, rule, coverSource, cover))
	}
	// 移除上游规则中的重复项和被覆盖项，并记录处理事件。
	// 先稳定排序并移除同源重复，再分别处理域名后缀和 IP 网段覆盖。
	reduceUpstream := func(rules []string, events *[]event) []string {
		sortRules(rules)
		seen := map[string]string{}
		uniq := []string{}
		for _, r := range rules {
			k := canonical(r)
			if old, ok := seen[k]; ok {
				*events = append(*events, event{"UPSTREAM_DUPLICATE", r, old, "上游", "上游", "重复规则已移除，保留首次出现的规则"})
			} else {
				seen[k] = r
				uniq = append(uniq, r)
			}
		}
		suffixes := make(map[string]string)
		for _, rule := range uniq {
			if kind, _, _ := splitRule(rule); kind == "DOMAIN-SUFFIX" {
				if domain := domainOf(rule); domain != "" {
					suffixes[domain] = rule
				}
			}
		}
		kept := make([]string, 0, len(uniq))
		for _, rule := range uniq {
			if cover := suffixCoverRule(rule, suffixes); cover != "" {
				*events = append(*events, event{"UPSTREAM_COVERED", rule, cover, "上游", "上游", "被上游域名后缀规则覆盖，已移除"})
			} else {
				kept = append(kept, rule)
			}
		}
		type pairNet struct {
			rule string
			info ipInfo
		}
		networks := make([]pairNet, 0)
		networkRules := make(map[string]string)
		for _, rule := range kept {
			if info, ok := ipOf(rule); ok {
				networks = append(networks, pairNet{rule, info})
				networkRules[info.Prefix.String()] = rule
			}
		}
		rm := make(map[string]bool)
		for _, child := range networks {
			for bits := child.info.Prefix.Bits() - 1; bits >= 0; bits-- {
				parent := netip.PrefixFrom(child.info.Prefix.Addr(), bits).Masked()
				if cover := networkRules[parent.String()]; cover != "" {
					rm[child.rule] = true
					*events = append(*events, event{"UPSTREAM_COVERED", child.rule, cover, "上游", "上游", "被上游 IP 网段覆盖，已移除"})
					break
				}
			}
		}
		out := []string{}
		for _, r := range kept {
			if !rm[r] {
				out = append(out, r)
			}
		}
		return out
	}
	// 模块一：按配置顺序处理远程来源
	type sourceRules struct {
		name  string
		rules []string
	}
	groups := []sourceRules{}
	groupIndex := map[string]int{}
	for _, item := range d.OrderedEntries {
		if item.Source == "自定义" || item.Source == "系统" {
			continue
		}
		index, exists := groupIndex[item.Source]
		if !exists {
			index = len(groups)
			groupIndex[item.Source] = index
			groups = append(groups, sourceRules{name: item.Source})
		}
		groups[index].rules = append(groups[index].rules, item.Rule)
	}
	remoteEntries := make([]entry, 0, len(d.OrderedEntries))
	remoteKeys := make(map[string]entry, len(d.OrderedEntries))
	remoteSources := make(map[string]string, len(d.OrderedEntries))
	remoteSuffixes := make(map[string]string)
	remoteNetworks := make(map[string]string)
	// 先按来源顺序消除同源重复，再让较早来源优先于后续来源。
	for _, group := range groups {
		groupEvents := []event{}
		rules := reduceUpstream(group.rules, &groupEvents)
		for _, item := range groupEvents {
			item.Source = group.name
			item.OtherSource = group.name
			d.Events = append(d.Events, item)
		}
		for _, rule := range rules {
			if cover, exists := remoteKeys[canonical(rule)]; exists {
				d.Events = append(d.Events, event{"UPSTREAM_DUPLICATE", rule, cover.Rule, group.name, cover.Source, "与较早远程来源重复，已移除"})
				continue
			}
			if cover := suffixCoverRule(rule, remoteSuffixes); cover != "" {
				d.Events = append(d.Events, event{"UPSTREAM_COVERED", rule, cover, group.name, remoteSources[cover], "被较早远程来源的域名后缀规则覆盖，已移除"})
				continue
			}
			if network, ok := ipOf(rule); ok {
				cover := ""
				for bits := network.Prefix.Bits() - 1; bits >= 0; bits-- {
					parent := netip.PrefixFrom(network.Prefix.Addr(), bits).Masked()
					if remoteNetworks[parent.String()] != "" {
						cover = remoteNetworks[parent.String()]
						break
					}
				}
				if cover != "" {
					d.Events = append(d.Events, event{"UPSTREAM_COVERED", rule, cover, group.name, remoteSources[cover], "被较早远程来源的 IP 网段覆盖，已移除"})
					continue
				}
			}
			item := entry{Rule: rule, Source: group.name}
			remoteEntries = append(remoteEntries, item)
			remoteKeys[canonical(rule)] = item
			remoteSources[rule] = group.name
			if kind, _, _ := splitRule(rule); kind == "DOMAIN-SUFFIX" {
				if domain := domainOf(rule); domain != "" {
					remoteSuffixes[domain] = rule
				}
			}
			if network, ok := ipOf(rule); ok {
				remoteNetworks[network.Prefix.String()] = rule
			}
		}
	}

	// 跨来源再次检查覆盖关系，避免后出现的宽规则留下前面的窄规则。
	allSuffixes := make(map[string]string)
	allNetworks := make(map[string]string)
	for _, item := range remoteEntries {
		if kind, _, _ := splitRule(item.Rule); kind == "DOMAIN-SUFFIX" {
			if domain := domainOf(item.Rule); domain != "" {
				allSuffixes[domain] = item.Rule
			}
		}
		if network, ok := ipOf(item.Rule); ok {
			allNetworks[network.Prefix.String()] = item.Rule
		}
	}
	keptRemote := remoteEntries[:0]
	for _, item := range remoteEntries {
		if cover := suffixCoverRule(item.Rule, allSuffixes); cover != "" {
			d.Events = append(d.Events, event{"UPSTREAM_COVERED", item.Rule, cover, item.Source, remoteSources[cover], "被其他远程来源的域名后缀规则覆盖，已移除"})
			continue
		}
		if network, ok := ipOf(item.Rule); ok {
			cover := ""
			for bits := network.Prefix.Bits() - 1; bits >= 0; bits-- {
				parent := netip.PrefixFrom(network.Prefix.Addr(), bits).Masked()
				if cover = allNetworks[parent.String()]; cover != "" {
					break
				}
			}
			if cover != "" {
				d.Events = append(d.Events, event{"UPSTREAM_COVERED", item.Rule, cover, item.Source, remoteSources[cover], "被其他远程来源的 IP 网段覆盖，已移除"})
				continue
			}
		}
		keptRemote = append(keptRemote, item)
	}
	remoteEntries = keptRemote

	// 远程规则覆盖关系确定后重建索引，供本地规则过滤时查询。
	remoteKeys = make(map[string]entry, len(remoteEntries))
	remoteSources = make(map[string]string, len(remoteEntries))
	remoteSuffixes = make(map[string]string)
	remoteNetworks = make(map[string]string)
	for _, item := range remoteEntries {
		remoteKeys[canonical(item.Rule)] = item
		remoteSources[item.Rule] = item.Source
		if kind, _, _ := splitRule(item.Rule); kind == "DOMAIN-SUFFIX" {
			if domain := domainOf(item.Rule); domain != "" {
				remoteSuffixes[domain] = item.Rule
			}
		}
		if network, ok := ipOf(item.Rule); ok {
			remoteNetworks[network.Prefix.String()] = item.Rule
		}
	}

	// 模块二：整理远程规则并保留系统规则
	d.Upstream = make([]string, 0, len(remoteEntries)+1)
	for _, item := range remoteEntries {
		d.Upstream = append(d.Upstream, item.Rule)
	}
	for _, item := range d.OrderedEntries {
		if item.Source == "系统" {
			d.Upstream = append(d.Upstream, item.Rule)
		}
	}
	// 先用最终远程规则过滤本地重复项和被覆盖项，远程规则优先保留。
	// 模块三：远程规则优先过滤本地规则
	rm := map[int]bool{}
	for i, item := range d.Entries {
		if cover, exists := remoteKeys[canonical(item.Rule)]; exists {
			logRemoved(item.Rule, item.Source, "DUPLICATE", cover.Rule, cover.Source)
			d.Events = append(d.Events, event{"DUPLICATE", item.Rule, cover.Rule, item.Source, cover.Source, "与远程规则重复，已移除本地规则；请检查并清理本地输入"})
			rm[i] = true
			continue
		}
		if cover := suffixCoverRule(item.Rule, remoteSuffixes); cover != "" {
			source := remoteSources[cover]
			logRemoved(item.Rule, item.Source, "COVERED", cover, source)
			d.Events = append(d.Events, event{"COVERED", item.Rule, cover, item.Source, source, "被远程域名后缀规则覆盖，已移除本地规则；请检查并清理本地输入"})
			rm[i] = true
			continue
		}
		if network, ok := ipOf(item.Rule); ok {
			for bits := network.Prefix.Bits() - 1; bits >= 0; bits-- {
				parent := netip.PrefixFrom(network.Prefix.Addr(), bits).Masked()
				if cover := remoteNetworks[parent.String()]; cover != "" {
					source := remoteSources[cover]
					logRemoved(item.Rule, item.Source, "COVERED", cover, source)
					d.Events = append(d.Events, event{"COVERED", item.Rule, cover, item.Source, source, "被远程 IP 网段覆盖，已移除本地规则；请检查并清理本地输入"})
					rm[i] = true
					break
				}
			}
		}
	}
	// 对剩余本地规则检查域名父后缀和 IP 父网段覆盖关系。
	// 模块四：处理本地规则之间的域名和 IP 覆盖
	suffixEntries := make(map[string]entry)
	netEntries := make(map[string]entry)
	for i, item := range d.Entries {
		if rm[i] {
			continue
		}
		if kind, _, _ := splitRule(item.Rule); kind == "DOMAIN-SUFFIX" {
			if domain := domainOf(item.Rule); domain != "" {
				if _, exists := suffixEntries[domain]; !exists {
					suffixEntries[domain] = item
				}
			}
		}
		if network, ok := ipOf(item.Rule); ok {
			key := network.Prefix.String()
			if _, exists := netEntries[key]; !exists {
				netEntries[key] = item
			}
		}
	}
	for i, item := range d.Entries {
		if rm[i] {
			continue
		}
		kind, _, _ := splitRule(item.Rule)
		domain := domainOf(item.Rule)
		if domain != "" && (kind == "DOMAIN" || kind == "DOMAIN-SUFFIX") {
			parents := ancestors(domain)
			for j := len(parents) - 1; j >= 0; j-- {
				parentDomain := parents[j]
				if !domainCovered(kind, domain, parentDomain) {
					continue
				}
				parent, exists := suffixEntries[parentDomain]
				if !exists || parent.Section == item.Section && parent.Index == item.Index {
					continue
				}
				logRemoved(item.Rule, item.Source, "COVERED", parent.Rule, "custom "+parent.Source)
				d.Events = append(d.Events, event{"COVERED", item.Rule, parent.Rule, item.Source, "custom " + parent.Source, "该自定义规则已被覆盖并从输出中移除；请到自定义输入源手动删除"})
				rm[i] = true
				break
			}
			if rm[i] {
				continue
			}
		}
		if network, ok := ipOf(item.Rule); ok {
			for bits := network.Prefix.Bits() - 1; bits >= 0; bits-- {
				parentPrefix := netip.PrefixFrom(network.Prefix.Addr(), bits).Masked()
				parent, exists := netEntries[parentPrefix.String()]
				if !exists || parent.Section == item.Section && parent.Index == item.Index {
					continue
				}
				logRemoved(item.Rule, item.Source, "COVERED", parent.Rule, "custom "+parent.Source)
				d.Events = append(d.Events, event{"COVERED", item.Rule, parent.Rule, item.Source, "custom " + parent.Source, "该自定义规则已被覆盖并从输出中移除；请到自定义输入源手动删除"})
				rm[i] = true
				break
			}
		}
	}
	// 最后按规范化键分组，仅保留每组首次出现的本地规则。
	// 模块五：移除本地规则之间的所有完全重复项
	duplicates := map[string][]int{}
	for i, item := range d.Entries {
		if !rm[i] {
			key := canonical(item.Rule)
			duplicates[key] = append(duplicates[key], i)
		}
	}
	duplicateKeys := make([]string, 0, len(duplicates))
	for key, indices := range duplicates {
		if len(indices) > 1 {
			duplicateKeys = append(duplicateKeys, key)
		}
	}
	sort.Strings(duplicateKeys)
	for _, key := range duplicateKeys {
		indices := duplicates[key]
		for _, i := range indices[1:] {
			item := d.Entries[i]
			other := d.Entries[indices[0]]
			logRemoved(item.Rule, item.Source, "DUPLICATE", other.Rule, "custom "+other.Source)
			d.Events = append(d.Events, event{"DUPLICATE", item.Rule, other.Rule, item.Source, "custom " + other.Source, "与前一条自定义规则完全重复，已从输出中移除；请到自定义输入源手动删除"})
			rm[i] = true
		}
	}
	d.Removed = rm
	// 使用最终删除索引回算来源计数，确保报告与实际输出一致。
	// 模块六：统计各来源最终保留的规则数量
	updateSourceReportCounts(d, remoteEntries, rm)
}

// ------ 规则排序模块 ------
// sortRules 按规则类型和规则内容进行自然数值稳定排序。
func sortRules(rules []string) {
	splitRule, _, ipOf, _ := buildRuleHelpers()
	typeOrder := map[string]int{"DOMAIN": 0, "DOMAIN-SUFFIX": 1, "DOMAIN-KEYWORD": 2, "DOMAIN-WILDCARD": 3, "USER-AGENT": 4, "IP-CIDR": 5, "IP-CIDR6": 6, "IP-ASN": 7, "GEOIP": 8}
	digitPrefix := func(value string) string {
		index := 0
		for index < len(value) && value[index] >= '0' && value[index] <= '9' {
			index++
		}
		return value[:index]
	}
	domainSortTypes := ruleTypeSet("DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "USER-AGENT")
	// 模块一：自然数值比较
	naturalLess := func(a, b string) bool {
		a = strings.ToLower(a)
		b = strings.ToLower(b)
		i, j := 0, 0
		for i < len(a) && j < len(b) {
			if a[i] >= '0' && a[i] <= '9' && b[j] >= '0' && b[j] <= '9' {
				x, y := i, j
				for x < len(a) && a[x] >= '0' && a[x] <= '9' {
					x++
				}
				for y < len(b) && b[y] >= '0' && b[y] <= '9' {
					y++
				}
				na, nb := strings.TrimLeft(a[i:x], "0"), strings.TrimLeft(b[j:y], "0")
				if len(na) != len(nb) {
					return len(na) < len(nb)
				}
				if na != nb {
					return na < nb
				}
				i = x
				j = y
				continue
			}
			if a[i] != b[j] {
				return a[i] < b[j]
			}
			i++
			j++
		}
		return len(a)-i < len(b)-j
	}
	// 模块二：规则类型优先级
	lessRule := func(a, b string) bool {
		ka, va, oka := splitRule(a)
		kb, vb, okb := splitRule(b)
		if oka != okb {
			return !oka
		}
		if !oka {
			if len(a) != len(b) {
				return len(a) < len(b)
			}
			if naturalLess(a, b) {
				return true
			}
			if naturalLess(b, a) {
				return false
			}
			if !strings.EqualFold(a, b) {
				return strings.ToLower(a) < strings.ToLower(b)
			}
			return a < b
		}
		oa, oka := typeOrder[ka]
		ob, okb := typeOrder[kb]
		if !oka {
			oa = 98
		}
		if !okb {
			ob = 98
		}
		if oa != ob {
			return oa < ob
		}
		// 模块三：域名规则排序
		if domainSortTypes[ka] {
			a, b = va, vb
			pa := digitPrefix(a)
			pb := digitPrefix(b)
			ga, gb := 2, 2
			if pa != "" {
				ga = 0
			} else if len(a) > 0 && ((a[0] >= 'a' && a[0] <= 'z') || (a[0] >= 'A' && a[0] <= 'Z')) {
				ga = 1
			}
			if pb != "" {
				gb = 0
			} else if len(b) > 0 && ((b[0] >= 'a' && b[0] <= 'z') || (b[0] >= 'A' && b[0] <= 'Z')) {
				gb = 1
			}
			if ga != gb {
				return ga < gb
			}
			if ga == 1 && !strings.EqualFold(a[:1], b[:1]) {
				return strings.ToLower(a[:1]) < strings.ToLower(b[:1])
			}
			if len(a) != len(b) {
				return len(a) < len(b)
			}
			if ga == 0 && len(pa) != len(pb) {
				return len(pa) < len(pb)
			}
			if ga == 0 && pa != pb {
				return naturalLess(pa, pb)
			}
			labelA, labelB := a, b
			if index := strings.IndexByte(labelA, '.'); index >= 0 {
				labelA = labelA[:index]
			}
			if index := strings.IndexByte(labelB, '.'); index >= 0 {
				labelB = labelB[:index]
			}
			return len(labelA) < len(labelB)
		}
		// 模块四：IP-CIDR 和 IP-CIDR6 排序
		if ka == "IP-CIDR" || ka == "IP-CIDR6" {
			ia, validA := ipOf(ka + "," + va)
			ib, validB := ipOf(kb + "," + vb)
			if validA != validB {
				return validA
			}
			if validA {
				if c := ia.Prefix.Addr().Compare(ib.Prefix.Addr()); c != 0 {
					return c < 0
				}
				if ia.Prefix.Bits() != ib.Prefix.Bits() {
					return ia.Prefix.Bits() < ib.Prefix.Bits()
				}
				if !strings.EqualFold(va, vb) {
					return strings.ToLower(va) < strings.ToLower(vb)
				}
				return va < vb
			}
			if len(va) != len(vb) {
				return len(va) < len(vb)
			}
			if naturalLess(va, vb) {
				return true
			}
			if naturalLess(vb, va) {
				return false
			}
			if !strings.EqualFold(va, vb) {
				return strings.ToLower(va) < strings.ToLower(vb)
			}
			return va < vb
		}
		// 模块五：IP-ASN 排序
		if ka == "IP-ASN" {
			ma := asnPattern.FindStringSubmatch(va)
			mb := asnPattern.FindStringSubmatch(vb)
			matchA, matchB := len(ma) > 2, len(mb) > 2
			if matchA != matchB {
				return matchA
			}
			if matchA {
				na := strings.TrimLeft(ma[1], "0")
				nb := strings.TrimLeft(mb[1], "0")
				if len(na) != len(nb) {
					return len(na) < len(nb)
				}
				if na != nb {
					return na < nb
				}
				if !strings.EqualFold(ma[2], mb[2]) {
					return strings.ToLower(ma[2]) < strings.ToLower(mb[2])
				}
			} else {
				if naturalLess(va, vb) {
					return true
				}
				if naturalLess(vb, va) {
					return false
				}
			}
			if !strings.EqualFold(va, vb) {
				return strings.ToLower(va) < strings.ToLower(vb)
			}
			return va < vb
		}
		// 模块六：其他规则排序
		if len(va) != len(vb) {
			return len(va) < len(vb)
		}
		firstA, _ := utf8.DecodeRuneInString(va)
		firstB, _ := utf8.DecodeRuneInString(vb)
		if unicode.IsDigit(firstA) != unicode.IsDigit(firstB) {
			return unicode.IsDigit(firstA)
		}
		if naturalLess(va, vb) {
			return true
		}
		if naturalLess(vb, va) {
			return false
		}
		if !strings.EqualFold(va, vb) {
			return strings.ToLower(va) < strings.ToLower(vb)
		}
		return va < vb
	}
	// 模块七：统一稳定排序
	sort.SliceStable(rules, func(i, j int) bool {
		if lessRule(rules[i], rules[j]) {
			return true
		}
		if lessRule(rules[j], rules[i]) {
			return false
		}
		ai, aj := strings.ToLower(rules[i]), strings.ToLower(rules[j])
		if ai != aj {
			return ai < aj
		}
		return rules[i] < rules[j]
	})
}

// convertLoonRules 将通用域名规则转换为 Loon 简写格式。
func convertLoonRules(rules []string) []string {
	splitRule, _, _, _ := buildRuleHelpers()
	result := make([]string, len(rules))
	for i, rule := range rules {
		kind, value, ok := splitRule(rule)
		if ok && kind == "DOMAIN" {
			result[i] = value
		} else if ok && kind == "DOMAIN-SUFFIX" {
			result[i] = "." + value
		} else {
			result[i] = rule
		}
	}
	return result
}


// 配置结构
// 保存数据源的远程地址或本地文件路径。
type inputConfigArgs struct {
	URI  string `json:"uri"`
	Path string `json:"path"`
}

type outputConfigArgs struct {
	Path string `json:"path"`
}

// 定义一个输入源及其类型、目标和读取参数。
type inputConfig struct {
	Name    string     `json:"name"`
	Type    string     `json:"type"`
	Target  string     `json:"target"`
	Enabled *bool      `json:"enabled"`
	Args    inputConfigArgs `json:"args"`
}

// 定义一个输出目标及其生成路径。
type outputConfig struct {
	Target string     `json:"target"`
	Args   outputConfigArgs `json:"args"`
}

// 承载 config.json 中的输入源和输出配置。
type configFile struct {
	Input  []inputConfig  `json:"input"`
	Output []outputConfig `json:"output"`
}

// 来源数据结构
// 保存输入源配置、远程原始文本和本地文件行数据。
type sourceData struct {
	Config inputConfig
	Order  int
	Lines  []string
	Error  string
}

// 读取文本文件，统一换行符并移除 UTF-8 BOM。
func linesFromFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	content, readErr := io.ReadAll(io.LimitReader(file, (64<<20)+1))
	closeErr := file.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if len(content) > 64<<20 {
		return nil, fmt.Errorf("file exceeds %d-byte limit: %s", 64<<20, path)
	}
	if !utf8.Valid(content) {
		return nil, fmt.Errorf("file is not valid UTF-8: %s", path)
	}
	value := strings.TrimPrefix(string(content), "\ufeff")
	value = strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n")
	if value == "" {
		return []string{}, nil
	}
	lines := strings.Split(value, "\n")
	if strings.HasSuffix(value, "\n") {
		lines = lines[:len(lines)-1]
	}
	return lines, nil
}

// 三、公共辅助函数
// 文件写入
// 在目标目录内写入临时文件并原子替换，避免中断时留下半截文件。
func writeAtomicFile(path string, content []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	if err := file.Chmod(0644); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(content); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}

// 路径安全
// 解析仓库内路径，并阻止路径越界及符号链接逃逸。
func safePath(root, p string) (string, error) {
	if filepath.IsAbs(p) || strings.TrimSpace(p) == "" {
		return "", fmt.Errorf("invalid repository path: %s", p)
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	rootReal, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return "", fmt.Errorf("resolve repository root: %w", err)
	}
	out := filepath.Clean(filepath.Join(rootReal, p))
	rel, err := filepath.Rel(rootReal, out)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path escapes repository: %s", p)
	}
	current := rootReal
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		if part == "." || part == "" {
			continue
		}
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if os.IsNotExist(err) {
			break
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("repository path contains a symbolic link: %s", p)
		}
	}
	return out, nil
}

// ------ HTTP 传输模块 ------
// 来源地址由 config.json 固定配置，HTTP 模块仅负责 URL 校验、安全请求和内容获取，不负责动态发现或筛选来源。
// 仅允许 HTTPS；HTTP 仅用于本机回环地址上的模拟测试服务。
// HTTP 访问能力由主流程构建一次，并供配置校验和来源解析共用。
type httpHelpers struct {
	validSourceURL func(string) bool
	fetchSource    func(string) (string, error)
	fetchSourceRaw func(string) ([]byte, error)
}

// buildHTTPHelpers 构建远程来源校验和内容获取能力。
func buildHTTPHelpers() httpHelpers {
	var validSourceURL func(string) bool
	var fetchSource func(string) (string, error)
	var fetchSourceRaw func(string) ([]byte, error)
	// 解析并校验远程来源 URL。
	parseSourceURL := func(raw string) (*url.URL, bool) {
		parsed, err := url.Parse(strings.TrimSpace(raw))
		if err != nil || parsed.Host == "" || parsed.User != nil {
			return nil, false
		}
		host := parsed.Hostname()
		if host == "" {
			return nil, false
		}
		host = strings.TrimSuffix(host, ".")
		if parsed.Scheme == "https" {
			if address, err := netip.ParseAddr(host); err == nil {
				address = address.Unmap()
				if !address.IsGlobalUnicast() || address.IsPrivate() || address.IsLoopback() ||
					address.IsLinkLocalUnicast() || address.IsMulticast() ||
					carrierGradeNAT.Contains(address) {
					return nil, false
				}
			}
			return parsed, !strings.EqualFold(host, "localhost")
		}
		if parsed.Scheme != "http" {
			return nil, false
		}
		if strings.EqualFold(host, "localhost") {
			return parsed, true
		}
		address, err := netip.ParseAddr(host)
		return parsed, err == nil && address.Unmap().IsLoopback()
	}
	validSourceURL = func(raw string) bool {
		_, valid := parseSourceURL(raw)
		return valid
	}
	client := http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) == 0 {
				return fmt.Errorf("refusing unsafe source redirect")
			}
			_, valid := parseSourceURL(req.URL.String())
			if !valid || via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
				return fmt.Errorf("refusing unsafe source redirect")
			}
			if len(via) > 5 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}
	// 获取远程来源，处理重试和响应内容。
	fetchSourceRaw = func(raw string) ([]byte, error) {
		raw = strings.TrimSpace(raw)
		parsed, valid := parseSourceURL(raw)
		if !valid {
			return nil, fmt.Errorf("invalid source URL: %q", raw)
		}
		var last error
		for attempt := 0; attempt < 3; attempt++ {
			req, err := http.NewRequest(http.MethodGet, parsed.String(), nil)
			if err != nil {
				return nil, err
			}
			req.Header.Set("User-Agent", "Mozilla/5.0")
			req.Header.Set("Accept", "*/*")
			resp, err := client.Do(req)
			if err == nil {
				if resp.StatusCode != http.StatusOK {
					last = fmt.Errorf("HTTP %d", resp.StatusCode)
					resp.Body.Close()
					if resp.StatusCode != http.StatusTooManyRequests &&
						resp.StatusCode < 500 {
						return nil, fmt.Errorf("failed to fetch source %s: %w", raw, last)
					}
				} else {
					const absoluteMaxSize int64 = 128 << 20
					maxSize := resp.ContentLength
					if maxSize <= 0 {
						maxSize = absoluteMaxSize
					}
					if maxSize > absoluteMaxSize {
						resp.Body.Close()
						return nil, fmt.Errorf("remote source exceeds 128 MiB limit: %s", raw)
					}
					body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
					closeErr := resp.Body.Close()
					if readErr == nil && int64(len(body)) > maxSize {
						return nil, fmt.Errorf("remote source exceeds size limit: %s", raw)
					}
					if readErr != nil {
						last = readErr
					} else if closeErr != nil {
						last = closeErr
					} else if content := strings.TrimPrefix(string(body), "\ufeff"); strings.TrimSpace(content) != "" {
						return body, nil
					} else {
						last = fmt.Errorf("remote source is empty: %s", raw)
					}
				}
			} else {
				last = err
			}
			if attempt < 2 {
				time.Sleep(time.Duration(attempt+1) * time.Second)
			}
		}
		return nil, fmt.Errorf("failed to fetch source %s: %w", raw, last)
	}
	fetchSource = func(raw string) (string, error) {
		content, err := fetchSourceRaw(raw)
		return strings.TrimPrefix(string(content), "\ufeff"), err
	}
	return httpHelpers{validSourceURL: validSourceURL, fetchSource: fetchSource, fetchSourceRaw: fetchSourceRaw}
}

// ------ 配置加载模块 ------
// loadConfig 保留独立调用入口；主流程通过 loadConfigWithHTTP 复用 HTTP 能力。
func loadConfig(root string) (configFile, map[string]sourceData, []outputConfig, error) {
	return loadConfigWithHTTP(root, buildHTTPHelpers())
}

// parseConfig 严格解析 JSON 并检查基本结构。
func parseConfig(data []byte) (configFile, error) {
	var cfg configFile
	if len(data) > 1<<20 {
		return cfg, fmt.Errorf("config.json exceeds 1 MiB")
	}
	if !utf8.Valid(data) {
		return cfg, fmt.Errorf("config.json is not valid UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return cfg, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		if err == nil {
			err = fmt.Errorf("config.json contains multiple JSON values")
		}
		return cfg, err
	}
	if cfg.Input == nil || cfg.Output == nil {
		return cfg, fmt.Errorf("config.json must contain input and output arrays")
	}
	if len(cfg.Input) == 0 {
		return cfg, fmt.Errorf("config.json input must be a non-empty array")
	}
	return cfg, nil
}

// validateConfig 校验输入、输出字段及路径关系。
func validateConfig(root string, cfg configFile) ([]outputConfig, error) {
	sourceTypePattern := regexp.MustCompile("^[a-z][a-z0-9_]*$")
	configPath, err := safePath(root, "rules/scripts/config.json")
	if err != nil {
		return nil, err
	}
	pathContains := func(parent, child string) bool {
		relative, err := filepath.Rel(parent, child)
		return err == nil && (relative == "." || relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator)))
	}
	outputsByName := make(map[string]outputConfig, len(cfg.Output))
	outputPaths := make([]string, 0, len(cfg.Output))
	outputs := make([]outputConfig, 0, len(cfg.Output))
	for _, output := range cfg.Output {
		if !sourceTypePattern.MatchString(output.Target) {
			return nil, fmt.Errorf("invalid output target: %q", output.Target)
		}
		if _, exists := outputsByName[output.Target]; exists {
			return nil, fmt.Errorf("duplicate output target: %s", output.Target)
		}
		if output.Args.Path == "" {
			return nil, fmt.Errorf("output %s must define args.path", output.Target)
		}
		path, err := safePath(root, output.Args.Path)
		if err != nil {
			return nil, err
		}
		for _, existing := range outputPaths {
			if pathContains(existing, path) || pathContains(path, existing) {
				return nil, fmt.Errorf("output paths overlap: %s and %s", existing, path)
			}
		}
		outputPaths = append(outputPaths, path)
		outputsByName[output.Target] = output
		outputs = append(outputs, output)
	}
	// 校验输入名称、类型、目标关联和来源路径。
	inputNames := make(map[string]bool, len(cfg.Input))
	inputPaths := make(map[string]bool, len(cfg.Input))
	for _, in := range cfg.Input {
		if !sourceTypePattern.MatchString(in.Name) {
			return nil, fmt.Errorf("invalid input name: %q", in.Name)
		}
		if inputNames[in.Name] {
			return nil, fmt.Errorf("duplicate input name: %s", in.Name)
		}
		inputNames[in.Name] = true
		if in.Enabled == nil {
			return nil, fmt.Errorf("input %s must define enabled", in.Name)
		}
		if strings.TrimSpace(in.Type) == "" {
			return nil, fmt.Errorf("input %s must define a type", in.Name)
		}
		if _, exists := outputsByName[in.Target]; !exists {
			return nil, fmt.Errorf("input %s references unknown target: %s", in.Name, in.Target)
		}
		if in.Type == "geoip" {
			if in.Target != "direct" || in.Args.Path != "" || in.Args.URI != "" {
				return nil, fmt.Errorf("input %s: geoip requires output direct and no args", in.Name)
			}
		} else if (in.Args.Path == "") == (in.Args.URI == "") {
			return nil, fmt.Errorf("input %s must define exactly one of args.path or args.uri", in.Name)
		}
		if in.Args.Path != "" {
			path, err := safePath(root, in.Args.Path)
			if err != nil {
				return nil, err
			}
			inputPaths[path] = true
		}
	}
	// 检查输出路径是否与输入、配置文件或受保护目录冲突。
	protectedDirs := make([]string, 0, 3)
	for _, relative := range []string{"rules/scripts", "rules/reports", "rules/data/v2fly"} {
		protected, err := safePath(root, relative)
		if err != nil {
			return nil, err
		}
		protectedDirs = append(protectedDirs, protected)
	}
	for _, path := range outputPaths {
		if pathContains(path, configPath) || pathContains(configPath, path) {
			return nil, fmt.Errorf("output path conflicts with the configuration file: %s", path)
		}
		for inputPath := range inputPaths {
			if pathContains(path, inputPath) || pathContains(inputPath, path) {
				return nil, fmt.Errorf("output path conflicts with an input file: %s", path)
			}
		}
		for _, protected := range protectedDirs {
			if pathContains(protected, path) || pathContains(path, protected) {
				return nil, fmt.Errorf("output path overlaps a protected directory: %s", path)
			}
		}
	}
	return outputs, nil
}

// loadConfigWithHTTP 读取配置并校验输入、输出来源。
func loadConfigWithHTTP(root string, http httpHelpers) (configFile, map[string]sourceData, []outputConfig, error) {
	// 读取配置文件。
	configPath, err := safePath(root, "rules/scripts/config.json")
	if err != nil {
		return configFile{}, nil, nil, err
	}
	file, err := os.Open(configPath)
	if err != nil {
		return configFile{}, nil, nil, err
	}
	data, readErr := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	closeErr := file.Close()
	if readErr != nil {
		return configFile{}, nil, nil, readErr
	}
	if closeErr != nil {
		return configFile{}, nil, nil, closeErr
	}
	cfg, err := parseConfig(data)
	if err != nil {
		return cfg, nil, nil, err
	}
	outputs, err := validateConfig(root, cfg)
	if err != nil {
		return cfg, nil, nil, err
	}
	// 加载启用的来源并保留配置顺序。
	loaded := make(map[string]sourceData, len(cfg.Input))
	for index, in := range cfg.Input {
		if !*in.Enabled {
			continue
		}
		source := sourceData{Config: in, Order: index}
		if in.Type == "geoip" {
			// 内置 GeoIP 来源无需读取外部数据。
		} else if in.Args.Path != "" {
			path, err := safePath(root, in.Args.Path)
			if err != nil {
				return cfg, nil, nil, err
			}
			source.Lines, err = linesFromFile(path)
			if err != nil {
				source.Error = fmt.Sprintf("failed to read required input file: %s: %v", path, err)
			}
		} else {
			uri := strings.TrimSpace(in.Args.URI)
			if !http.validSourceURL(uri) {
				source.Error = fmt.Sprintf("input %s requires HTTPS or a loopback test URI: %q", in.Name, uri)
			}
		}
		loaded[in.Name] = source
	}
	return cfg, loaded, outputs, nil
}

// ------ 输出整理模块 ------
// prepareBody 合并所有有效规则，统一排序后输出。
func prepareBody(d *dataSet) {
	rules := make([]string, 0, len(d.Entries)+len(d.Upstream))
	comments := []string{}
	for _, section := range d.Sections {
		comments = append(comments, section.Comments...)
	}
	for index, item := range d.Entries {
		if !d.Removed[index] {
			rules = append(rules, item.Rule)
		}
	}
	rules = append(rules, d.Upstream...)
	sortRules(rules)
	d.Body = append(comments, rules...)
}

type outputStatistics struct {
	NewRules      map[string]bool
	Added         int
	Removed       int
	TypeCounts    map[string]int
	SourceSummary string
}

// 统计最终规则集合中各规则类型的数量，用于输出头部和报告。
func calculateOutputStatistics(d *dataSet) outputStatistics {
	splitRule, _, _, _ := buildRuleHelpers()
	stats := outputStatistics{
		NewRules:   map[string]bool{},
		TypeCounts: map[string]int{},
	}
	// 按配置顺序汇总各来源最终保留的规则数量
	sourceLabels := []string{}
	customCount := 0
	customAdded := false
	for _, report := range d.SourceReports {
		if report.Status == "失败" {
			continue
		}
		if report.Kind == "本地" {
			customCount += report.Count
			if !customAdded {
				sourceLabels = append(sourceLabels, "")
				customAdded = true
			}
			continue
		}
		sourceLabels = append(sourceLabels, fmt.Sprintf("%s:%d条", report.Type, report.Count))
	}
	if customAdded {
		for index, label := range sourceLabels {
			if label == "" {
				sourceLabels[index] = fmt.Sprintf("自定义:%d条", customCount)
				break
			}
		}
	}
	stats.SourceSummary = strings.Join(sourceLabels, " + ")
	for i, entry := range d.Entries {
		if !d.Removed[i] {
			stats.NewRules[entry.Rule] = true
		}
	}
	for _, rule := range d.Upstream {
		stats.NewRules[rule] = true
	}
	oldRules := map[string]bool{}
	for _, rule := range d.Old {
		rule = strings.TrimSpace(rule)
		if rule != "" && !strings.HasPrefix(rule, "#") && validRule(rule) {
			oldRules[rule] = true
		}
	}
	for rule := range stats.NewRules {
		if !oldRules[rule] {
			stats.Added++
		}
		kind, _, _ := splitRule(rule)
		stats.TypeCounts[kind]++
	}
	for rule := range oldRules {
		if !stats.NewRules[rule] {
			stats.Removed++
		}
	}
	return stats
}

// 根据规则统计和更新时间生成规则文件头部。
func buildOutputHeader(name string, stats outputStatistics, updated string) []string {
	typeCounts := stats.TypeCounts
	header := []string{"# NAME: " + name, "# UPDATED: " + updated, "# REPO: https://github.com/y20z/y"}
	order := []string{"DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "USER-AGENT", "IP-CIDR", "IP-CIDR6", "IP-ASN", "GEOIP"}
	extra := []string{}
	for kind := range typeCounts {
		found := false
		for _, item := range order {
			if item == kind {
				found = true
			}
		}
		if !found {
			extra = append(extra, kind)
		}
	}
	sort.Strings(extra)
	order = append(order, extra...)
	for _, kind := range order {
		if typeCounts[kind] > 0 {
			header = append(header, fmt.Sprintf("# %s: %d", kind, typeCounts[kind]))
		}
	}
	if stats.Added > 0 {
		header = append(header, fmt.Sprintf("# ADDED: %d", stats.Added))
	}
	if stats.Removed > 0 {
		header = append(header, fmt.Sprintf("# REMOVED: %d", stats.Removed))
	}
	total := fmt.Sprintf("# TOTAL: %d", len(stats.NewRules))
	if stats.SourceSummary != "" {
		total += " (" + stats.SourceSummary + ")"
	}
	header = append(header, total, "")
	return header
}

// ------ 文件输出模块 ------
// normalizeOutputForCompare 只忽略文件头部的动态统计字段。
func normalizeOutputForCompare(value string) string {
	lines := strings.Split(value, "\n")
	normalized := make([]string, 0, len(lines))
	inHeader := true
	for _, line := range lines {
		if inHeader && line == "" {
			inHeader = false
			normalized = append(normalized, line)
			continue
		}
		if inHeader && (strings.HasPrefix(line, "# UPDATED: ") ||
			strings.HasPrefix(line, "# ADDED: ") ||
			strings.HasPrefix(line, "# REMOVED: ")) {
			continue
		}
		normalized = append(normalized, line)
	}
	return strings.Join(normalized, "\n")
}

// writeOutputFile 统一生成规则文件，并避免内容无变化时重复写入。
func writeOutputFile(path string, body, old []string, stats outputStatistics, updated string) error {
	formatted := make([]string, 0, len(body))
	for _, line := range body {
		if line == "GEOIP,CN" && len(formatted) > 0 && formatted[len(formatted)-1] != "" {
			formatted = append(formatted, "")
		}
		formatted = append(formatted, line)
	}
	header := buildOutputHeader(filepath.Base(path), stats, updated)
	content := strings.TrimRight(strings.Join(append(header, formatted...), "\n"), "\n") + "\n"
	oldContent := strings.Join(old, "\n")
	newContent := strings.TrimSuffix(content, "\n")
	if len(old) > 0 && os.Getenv("RULE_FORCE_UPDATE") != "true" && normalizeOutputForCompare(oldContent) == normalizeOutputForCompare(newContent) {
		writeLog(filepath.Base(path) + " unchanged; skip writing.")
		return nil
	}
	if err := writeAtomicFile(path, []byte(content)); err != nil {
		return err
	}
	writeLog(fmt.Sprintf("Output: %s; added rules: %d; removed rules: %d; total unique rules: %d", path, stats.Added, stats.Removed, len(stats.NewRules)))
	return nil
}

// writeOutput 生成通用规则文件。
func writeOutput(d *dataSet, updated string) error {
	return writeOutputFile(d.Path, d.Body, d.Old, calculateOutputStatistics(d), updated)
}

// writeLoonOutput 生成 Loon 简写规则文件，统计沿用通用规则数据。
func writeLoonOutput(root string, d *dataSet, updated string) error {
	relative, err := filepath.Rel(root, d.Path)
	if err != nil {
		return err
	}
	ext := filepath.Ext(relative)
	relative = strings.TrimSuffix(relative, ext) + "-loon" + ext
	path, err := safePath(root, relative)
	if err != nil {
		return err
	}
	old, err := linesFromFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return writeOutputFile(path, convertLoonRules(d.Body), old, calculateOutputStatistics(d), updated)
}

// ------ 主流程模块 ------
// main 调度配置加载、规则处理、报告生成和文件输出。
func main() {
	// 从当前目录向上查找仓库根目录。
	rootDir := func() (string, error) {
		d, err := os.Getwd()
		if err != nil {
			return "", err
		}
		for {
			if _, e := os.Stat(filepath.Join(d, "rules", "scripts", "config.json")); e == nil {
				return d, nil
			}
			p := filepath.Dir(d)
			if p == d {
				break
			}
			d = p
		}
		return "", fmt.Errorf("cannot find repository root")
	}
	// 选择没有整源失败的输出；存在整源失败时保留已有文件。
	selectCompleteDataSets := func(dataSets []*dataSet) ([]*dataSet, bool) {
		successful := []*dataSet{}
		incomplete := false
		for _, data := range dataSets {
			if data.Incomplete {
				incomplete = true
			} else if len(data.Active) > 0 {
				successful = append(successful, data)
			}
		}
		return successful, incomplete
	}
	// 输出错误信息并以失败状态终止程序。
	fatal := func(e error) { writeLog(e.Error()); os.Exit(1) }
	root, e := rootDir()
	if e != nil {
		fatal(e)
	}
	httpTools := buildHTTPHelpers()
	_, loaded, outputs, e := loadConfigWithHTTP(root, httpTools)
	if e != nil {
		fatal(e)
	}
	if len(outputs) == 0 {
		writeLog("No enabled output; nothing to do.")
		return
	}
	prepared := []*dataSet{}
	for _, o := range outputs {
		d, e := buildDataWithHTTP(root, o, loaded, httpTools)
		if e != nil {
			fatal(e)
		}
		if len(d.Active) == 0 {
			if len(d.SourceReports) > 0 {
				prepared = append(prepared, d)
			}
			writeLog(fmt.Sprintf("No successful input sources for %s; existing output is left unchanged.", o.Target))
			continue
		}
		deduplicate(d)
		prepareBody(d)
		prepared = append(prepared, d)
	}
	if len(prepared) > 0 {
		if err := writeSourceReports(root, prepared); err != nil {
			writeLog(fmt.Sprintf("Source report: %v", err))
		}
	}
	successful, incomplete := selectCompleteDataSets(prepared)
	if incomplete {
		writeLog("At least one input source failed; affected outputs and the conflict report are preserved.")
	}
	if len(successful) > 0 {
		updated := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05")
		for _, d := range successful {
			if e := writeOutput(d, updated); e != nil {
				fatal(e)
			}
			if e := writeLoonOutput(root, d, updated); e != nil {
				fatal(e)
			}
		}
		if !incomplete {
			if e := writeReport(root, successful); e != nil {
				writeLog(fmt.Sprintf("Conflict report: %v", e))
			}
		} else {
			writeLog("Conflict report unchanged because the current source set is incomplete.")
		}
	}
}

// ------ 报告生成模块 ------
// 来源报告和冲突报告统一在主流程中生成并写入。
func reportFilePath(root string) (string, error) {
	return safePath(root, filepath.Join("rules", "data", "report.md"))
}

// 将不可信文本安全地放入 Markdown 行内代码。
func markdownCode(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	maxRun, currentRun := 0, 0
	for _, char := range value {
		if char == '`' {
			currentRun++
			if currentRun > maxRun {
				maxRun = currentRun
			}
		} else {
			currentRun = 0
		}
	}
	delimiter := strings.Repeat("`", maxRun+1)
	return delimiter + value + delimiter
}

// 报告列表最多显示两条；超过两条时默认全部折叠。
func appendReportList(lines *[]string, items []string) {
	if len(items) == 0 {
		return
	}
	clean := func(item string) string {
		item = strings.TrimPrefix(item, "- ")
		return html.EscapeString(strings.ReplaceAll(item, "`", ""))
	}
	if len(items) <= 2 {
		for _, item := range items {
			*lines = append(*lines, "<p>"+clean(item)+"</p>")
		}
		return
	}
	*lines = append(*lines, "<ul>", "<li style=\"list-style:none\"><details>", "<summary>展开更多</summary>", "<div>"+clean(items[0])+"</div>")
	for _, item := range items[1:] {
		*lines = append(*lines, "<p>"+clean(item)+"</p>")
	}
	*lines = append(*lines, "</details></li>", "</ul>")
}

// ------ 来源执行报告 ------
// 将所有来源的状态和异常集中写入一个 Markdown 文件。
func writeSourceReports(root string, ds []*dataSet) error {
	reports := map[string]sourceReport{}
	names := []string{}
	seen := map[string]bool{}
	for _, data := range ds {
		for _, report := range data.SourceReports {
			reports[report.Type] = report
			if !seen[report.Type] {
				names = append(names, report.Type)
				seen[report.Type] = true
			}
		}
	}
	sort.SliceStable(names, func(i, j int) bool {
		return reports[names[i]].Kind == "本地" && reports[names[j]].Kind != "本地"
	})

	path, err := reportFilePath(root)
	if err != nil {
		return err
	}
	previousLines, err := linesFromFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	previous := strings.Join(previousLines, "\n")
	// 更新来源报告时保留已有的规则冲突区段，避免两个报告模块互相覆盖。
	conflictSection := ""
	for index, line := range previousLines {
		if line == "## 规则冲突" || line == "## 规则冲突与白名单问题" {
			conflictSection = strings.TrimSpace(strings.Join(previousLines[index:], "\n"))
			break
		}
	}

	timestamp := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05")
	lines := []string{
		"# 规则处理报告",
		"",
		"> 更新时间：" + timestamp + "（北京时间）",
		"",
		"## 数据源",
		"",
		"| <small>来源</small> | <small>类&#8288;型</small> | <small>状态</small> | <small>保留<br>规则</small> | <small>关注<br>项</small> |",
		"|:---:|:---:|:---:|:---:|:---:|",
	}
	detailSections := []string{}
	// 按稳定后的来源顺序生成统计行和逐来源异常详情。
	for _, name := range names {
		report := reports[name]
		kind := report.Kind
		if kind == "" {
			kind = "远程"
		}
		attention := len(report.Warnings) + len(report.Cleanups)
		if report.Status == "失败" {
			attention++
		}
		count := "未完成"
		if report.Status != "失败" {
			count = strconv.Itoa(report.Count)
		}
		lines = append(lines, fmt.Sprintf("| <small>%s</small> | <small>%s</small> | <small>%s</small> | <small>%s</small> | <small>%d</small> |",
			strings.ReplaceAll(strings.ToUpper(name), "_", "<br>"), strings.ReplaceAll(strings.ReplaceAll(kind, "本地", "本&#8288;地"), "远程", "远&#8288;程"), strings.Replace(report.Status, "部分成功", "部&#8288;分<br>成&#8288;功", 1), count, attention))

		details := []string{}
		if report.Summary != "" {
			details = append(details, "- 全量分类处理："+strings.Join(strings.Fields(report.Summary), " "))
		}
		if report.Status == "失败" {
			details = append(details, "- 错误："+markdownCode(report.Error))
		}
		for _, cleanup := range report.Cleanups {
			line := ""
			if cleanup.Line > 0 {
				line = fmt.Sprintf("第 %d 行：", cleanup.Line)
			}
			details = append(details, fmt.Sprintf("- 自动清理：%s规则 %s；发现 %s；清理后域名 %s",
				line, markdownCode(cleanup.Original), strings.Join(cleanup.Characters, ", "), markdownCode(cleanup.Domain)))
		}
		for _, warning := range report.Warnings {
			details = append(details, "- 异常："+warning)
		}

		if len(details) > 0 {
			detailSections = append(detailSections, fmt.Sprintf("**%s · 处理详情（%d 项）**", markdownCode(strings.ToUpper(name)), len(details)), "")
			appendReportList(&detailSections, details)
			detailSections = append(detailSections, "")
		}
	}
	if len(detailSections) > 0 {
		lines = append(lines, "", "### 异常与处理详情", "")
		lines = append(lines, detailSections...)
	}
	if conflictSection != "" {
		lines = append(lines, "", conflictSection)
	}
	content := strings.Join(lines, "\n") + "\n"
	if strings.TrimSpace(previous) != strings.TrimSpace(content) {
		return writeAtomicFile(path, []byte(content))
	}
	return nil
}

// 汇总各输出文件的冲突和白名单处理结果，生成 Markdown 报告。

// ------ 规则冲突报告 ------
func writeReport(root string, ds []*dataSet) error {
	type item struct {
		name string
		e    event
	}
	all := []item{}
	// 汇总各输出的数据源冲突事件，并补充白名单过滤及未生效记录。
	for _, d := range ds {
		name := d.Output.Target
		for _, e := range d.Events {
			all = append(all, item{name, e})
		}
		for _, p := range d.WhiteRemoved {
			all = append(all, item{name, event{"WHITELIST_FILTER", p.Rule, p.Cover, "上游", "GFWList 白名单", "被白名单覆盖，已从上游规则中排除"}})
		}
		for _, p := range d.WhiteConflicts {
			all = append(all, item{name, event{"WHITELIST_NOT_EFFECTIVE", p.Rule, p.Cover, "GFWList 白名单", "上游", "白名单条目位于保留的上游父规则之下，无法完全排除"}})
		}
	}
	types := map[string]string{
		"DUPLICATE":               "完全重复",
		"COVERED":                 "自定义规则被覆盖",
		"UPSTREAM_DUPLICATE":      "远程规则重复",
		"UPSTREAM_COVERED":        "远程规则覆盖",
		"WHITELIST_FILTER":        "白名单过滤",
		"WHITELIST_NOT_EFFECTIVE": "白名单未生效",
	}
	typeOrder := []string{
		"UPSTREAM_COVERED",
		"UPSTREAM_DUPLICATE",
		"COVERED",
		"DUPLICATE",
		"WHITELIST_FILTER",
		"WHITELIST_NOT_EFFECTIVE",
	}
	lines := []string{
		"## 规则冲突",
		"",
		fmt.Sprintf("共 **%d 项**", len(all)),
	}
	byOutput := make(map[string][]item, len(ds))
	for _, x := range all {
		byOutput[x.name] = append(byOutput[x.name], x)
	}
	// 按输出目标分别统计冲突类型，并生成可折叠的详细列表。
	for _, d := range ds {
		name := d.Output.Target
		selected := byOutput[name]
		counts := make(map[string]int, len(selected))
		for _, x := range selected {
			counts[x.e.Type]++
		}
		lines = append(lines, "", "### "+name, "")
		if len(selected) == 0 {
			lines = append(lines, "无冲突或无效项。")
			continue
		}

		lines = append(lines, "| 类型 | 数量 |", "|---|---:|")
		details := []string{}
		for _, key := range typeOrder {
			if counts[key] == 0 {
				continue
			}
			lines = append(lines, fmt.Sprintf("| %s | %d |", types[key], counts[key]))
			details = append(details, "**"+types[key]+" · "+strconv.Itoa(counts[key])+" 项**", "")
			rows := []string{}
			for _, x := range selected {
				e := x.e
				if e.Type != key {
					continue
				}
				other := strings.Join(strings.Fields(e.Other), " ")
				action := strings.Join(strings.Fields(e.Action), " ")
				if key == "DUPLICATE" || key == "COVERED" {
					action = "该自定义规则已从输出中移除，请到对应的自定义输入文件中手动删除"
				}
				detail := markdownCode(e.Rule) + " → " + markdownCode(other)
				if key == "DUPLICATE" {
					sourceType := "自定义 ↔ 自定义"
					if strings.Contains(e.Action, "远程规则") {
						sourceType = "自定义 ↔ 远程"
					}
					source := sourceType
					if e.Source != "" || e.OtherSource != "" {
						source += "；来源：" + strings.TrimSpace(e.Source+" ↔ "+e.OtherSource)
					}
					detail += "（" + markdownCode(source) + "）"
				} else if e.Source != "" {
					source := e.Source
					if e.OtherSource != "" && e.OtherSource != e.Source {
						source += " ↔ " + e.OtherSource
					}
					detail += "（" + markdownCode(source) + "）"
				}
				if action != "" {
					detail += "；" + action
				}
				rows = append(rows, "- "+detail)
			}
			appendReportList(&details, rows)
			details = append(details, "")
		}
		lines = append(lines, "", fmt.Sprintf("**%s · 明细（%d 项）**", name, len(selected)), "")
		lines = append(lines, details...)
	}

	path, err := reportFilePath(root)
	if err != nil {
		return err
	}
	content := strings.Join(lines, "\n") + "\n"
	previousLines, err := linesFromFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	previous := strings.Join(previousLines, "\n")
	// 保留报告中冲突章节之前的数据源报告，仅替换冲突章节本身。
	sourceSection := previous
	for index, line := range previousLines {
		if line == "## 规则冲突" || line == "## 规则冲突与白名单问题" {
			sourceSection = strings.TrimRight(strings.Join(previousLines[:index], "\n"), "\n")
			break
		}
	}
	if strings.TrimSpace(sourceSection) == "" {
		content = strings.TrimRight(content, "\n") + "\n"
	} else {
		content = strings.TrimRight(sourceSection, "\n") + "\n\n" + strings.TrimRight(content, "\n") + "\n"
	}
	if strings.TrimSpace(previous) != strings.TrimSpace(content) {
		if err := writeAtomicFile(path, []byte(content)); err != nil {
			return err
		}
	}
	// 仅将需要人工复核的白名单问题追加到 Actions 摘要。
	summary := os.Getenv("GITHUB_STEP_SUMMARY")
	if summary != "" {
		rows := []string{}
		for _, x := range all {
			if x.e.Type == "WHITELIST_NOT_EFFECTIVE" {
				rows = append(rows, fmt.Sprintf("- %s：%s ← %s", x.name, markdownCode(x.e.Rule), markdownCode(x.e.Other)))
			}
		}
		if len(rows) > 0 {
			f, err := os.OpenFile(summary, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
			if err != nil {
				return fmt.Errorf("open GitHub step summary: %w", err)
			}
			details := []string{"## 白名单未生效（需人工复核）", ""}
			appendReportList(&details, rows)
			if _, err = fmt.Fprintf(f, "%s\n", strings.Join(details, "\n")); err != nil {
				f.Close()
				return fmt.Errorf("write GitHub step summary: %w", err)
			}
			if err = f.Close(); err != nil {
				return fmt.Errorf("close GitHub step summary: %w", err)
			}
		}
	}
	fmt.Printf("Rule conflict and invalid entries: %d\n", len(all))
	return nil
}

// ------ 过程报告 ------
var writeLog = func(message string) { fmt.Println(message) }

// 转义 GitHub Actions 命令参数，避免特殊字符被解释为工作流指令。
func escapeWorkflowCommand(value string, property bool) string {
	value = strings.ReplaceAll(value, "%", "%25")
	value = strings.ReplaceAll(value, "\r", "%0D")
	value = strings.ReplaceAll(value, "\n", "%0A")
	if property {
		value = strings.ReplaceAll(value, ":", "%3A")
		value = strings.ReplaceAll(value, ",", "%2C")
	}
	return value
}

// 将单条异常写入 GitHub Actions 日志，并保留标题和消息边界。
func writeGitHubWarning(title, message string) {
	fmt.Printf("::warning title=%s::%s\n", escapeWorkflowCommand(title, true), escapeWorkflowCommand(message, false))
}

// 输出指定来源的异常警告。
func writeSourceWarnings(title, sourceType string, warnings []string) {
	for _, warning := range warnings {
		writeGitHubWarning(title, sourceType+"："+warning)
	}
}
