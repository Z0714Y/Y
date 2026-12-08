// 文件说明：rule-proc.go
// 1. 功能目标
//  读取配置并调度规则源，统一完成规则过滤、合并、去重、排序和文件输出。
// 2. 数据来源
//  以 Rules/scripts/config.json 中启用且被输出项引用的输入源为准。
//  GreatFire、GFWList、V2Fly 使用专用解析器；其他远程规则源交由 custom_parser.go 自动识别格式。
// 3. 处理流程
//  读取上游规则和本地自定义规则，按 Direct、Proxy 输出配置分别处理。
//  保留来源优先级和自定义冲突过滤逻辑，所有有效规则最终合并、统一排序和输出。
// 4. 转换示例
//  GreatFire 域名：example.com -> DOMAIN-SUFFIX,example.com
//  GFWList 条目：||example.com^ -> DOMAIN-SUFFIX,example.com
//  V2Fly 条目：domain:example.com -> DOMAIN-SUFFIX,example.com
//  通用规则：HOST-SUFFIX,example.com -> DOMAIN-SUFFIX,example.com
// 5. 输出格式
//  输出统一使用 类型,值 两字段格式，例如 DOMAIN,example.com、DOMAIN-SUFFIX,example.com、IP-CIDR,192.0.2.0/24。
//  具体输出路径由 config.json 决定；同时生成规则统计信息和冲突报告。

// 文件说明：rule-proc.go
// 规则解析调度、数据构建、规则去重及规则排序。

package main

import (
  "errors"
  "fmt"
  "net/netip"
  "os"
  "path/filepath"
  "regexp"
  "sort"
  "strconv"
  "strings"
  "time"
  "unicode"
)

// 保存单个来源的处理状态、统计结果及异常信息。
type sourceReport struct {
  Type string
  Kind string
  Count int
  Status string
  Error string
  Summary string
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

// 追加报告异常并同步更新异常数量和来源状态。
func addSourceReportWarnings(report *sourceReport, warnings []string) {
  if len(warnings) == 0 {
    return
  }
  report.Warnings = append(report.Warnings, warnings...)
  if report.Status == "成功" {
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
  path, err := safePath(root, output.Path)
  if err != nil {
    return nil, err
  }
  data := &dataSet{
    Output: output,
    Path: path,
    Removed: map[int]bool{},
    SourceSections: map[string][]int{},
    SourceTypes: map[string]string{},
  }
  // 模块一：处理本地规则分组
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
  }
  parseSource := func(source sourceData) (parsedSource, error) {
    parser, ok := parserRegistry[source.Config.Parser]
    if !ok {
      return parsedSource{}, fmt.Errorf("unsupported parser: %s", source.Config.Parser)
    }
    return parser(source, root)
  }
  // 模块三：校验解析器输出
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
      if source.Config.Parser != "custom_parser.go" && !dedicatedRuleTypes[kind] {
        skipped[kind]++
        warnings = append(warnings, fmt.Sprintf("第 %d 条规则 %q：解析器不支持规则类型 %s", index+1, rule, kind))
        continue
      }
      filtered = append(filtered, rule)
    }
    return filtered, skipped, warnings
  }
  if old, err := linesFromFile(path); err == nil { data.Old = old } else if !os.IsNotExist(err) { return nil, err }
  nextSection := 0
  sourceNames := make([]string, 0, len(loaded))
  for name, source := range loaded {
    if source.Config.Output == output.Name {
      sourceNames = append(sourceNames, name)
    }
  }
  sort.Slice(sourceNames, func(i, j int) bool {
    return loaded[sourceNames[i]].Order < loaded[sourceNames[j]].Order
  })
  for _, sourceType := range sourceNames {
    source := loaded[sourceType]
    data.SourceTypes[source.Config.Name] = sourceType
    if source.Error != "" {
      kind := "远程"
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
            Rule: rule,
            Source: "自定义",
            Section: nextSection,
            Index: ruleIndex,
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
    sourceReport := newSourceReport(sourceType, "远程")
    result, err := parseSource(source)
    sourceReport.Summary = result.Summary
    sourceReport.Warnings = append(sourceReport.Warnings, result.Warnings...)
    sourceReport.Cleanups = append(sourceReport.Cleanups, result.Cleanups...)
    warnings := sourceReport.Warnings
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
        Rule: rule,
        Source: source.Config.Name,
        Section: nextSection,
        Index: ruleIndex,
      })
    }
    nextSection++
  }
  if output.Name == "direct" {
    data.OrderedEntries = append(data.OrderedEntries, entry{
      Rule: "GEOIP,CN",
      Source: "系统",
      Section: nextSection,
      Index: 0,
    })
  }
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
  // 模块五：移除本地规则之间的所有完全重复项
  duplicates := map[string][]int{}
  for i, item := range d.Entries {
    if !rm[i] {
      key := canonical(item.Rule)
      duplicates[key] = append(duplicates[key], i)
    }
  }
  for _, indices := range duplicates {
    if len(indices) < 2 {
      continue
    }
    for _, i := range indices {
      item := d.Entries[i]
      other := d.Entries[indices[0]]
      if i == indices[0] {
        other = d.Entries[indices[1]]
      }
      logRemoved(item.Rule, item.Source, "DUPLICATE", other.Rule, "custom "+other.Source)
      d.Events = append(d.Events, event{"DUPLICATE", item.Rule, other.Rule, item.Source, "custom " + other.Source, "与另一条自定义规则完全重复，已从输出中移除；请到自定义输入源手动删除"})
      rm[i] = true
    }
  }
  d.Removed = rm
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



// ------ 过程报告 ------
var writeLog = func(message string) { fmt.Println(message) }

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

func writeGitHubWarning(title, message string) {
  fmt.Printf("::warning title=%s::%s\n", escapeWorkflowCommand(title, true), escapeWorkflowCommand(message, false))
}

// 输出指定来源的异常警告。
func writeSourceWarnings(title, sourceType string, warnings []string) {
  for _, warning := range warnings {
    writeGitHubWarning(title, sourceType+"："+warning)
  }
}

var sourceCountPattern = regexp.MustCompile(`(?m)^最终保留规则：\s*([0-9]+)\s*条$`)

func reportFilePath(root string) (string, error) {
  return safePath(root, filepath.Join("Rules", "data", "report.md"))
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

// 列表最多直接显示两条，超过两条时折叠剩余内容。
func appendReportList(lines *[]string, items []string) {
  if len(items) <= 2 {
    *lines = append(*lines, items...)
    return
  }
  *lines = append(*lines, items[:2]...)
  *lines = append(*lines, "", "<details>", "<summary><small>展开更多</small></summary>", "")
  *lines = append(*lines, items[2:]...)
  *lines = append(*lines, "", "</details>")
}

// ------ 来源执行报告 ------
// 将所有来源的状态和异常集中写入一个 Markdown 文件。
func writeSourceReports(root string, ds []*dataSet) error {
  reports := map[string]sourceReport{}
  for _, data := range ds {
    for _, report := range data.SourceReports {
      reports[report.Type] = report
    }
  }
  names := make([]string, 0, len(reports))
  seen := make(map[string]bool, len(reports))
  for _, data := range ds {
    for _, report := range data.SourceReports {
      if !seen[report.Type] {
        names = append(names, report.Type)
        seen[report.Type] = true
      }
    }
  }
  path, err := reportFilePath(root)
  if err != nil {
    return err
  }
  previousLines, err := linesFromFile(path)
  if err != nil && !os.IsNotExist(err) {
    return err
  }
  previous := strings.Join(previousLines, "\n")
  conflictSection := ""
  marker := "## 规则冲突与白名单问题"
  for index, line := range previousLines {
    if line == marker {
      conflictSection = strings.TrimSpace(strings.Join(previousLines[index:], "\n"))
      break
    }
  }
  timestamp := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05")
  lines := []string{"# 规则处理报告", "更新时间：" + timestamp + "（北京时间）", "", "## 数据源处理情况"}
  sourceCountWarning := func(previous string, current int) string {
    match := sourceCountPattern.FindStringSubmatch(previous)
    if len(match) < 2 {
      return ""
    }
    oldCount, err := strconv.Atoi(match[1])
    if err != nil || oldCount < 100 {
      return ""
    }
    difference := current - oldCount
    absolute := difference
    if absolute < 0 {
      absolute = -absolute
    }
    if absolute < 100 || float64(absolute)*2 < float64(oldCount) {
      return ""
    }
    percentage := int(float64(absolute)*100/float64(oldCount) + 0.5)
    direction := "增加"
    if difference < 0 {
      direction = "减少"
    }
    return fmt.Sprintf("较上次成功记录%s %d 条（%d%%，%d → %d）；仅提示，不阻止更新。", direction, absolute, percentage, oldCount, current)
  }
  for _, name := range names {
    report := reports[name]
    kind := report.Kind
    if kind == "" {
      kind = "远程"
    }
    previousSource := ""
    sourceTitle := "### 来源：" + strings.ToUpper(name)
    for index, line := range previousLines {
      if line != sourceTitle {
        continue
      }
      end := len(previousLines)
      for next := index + 1; next < len(previousLines); next++ {
        if strings.HasPrefix(previousLines[next], "### 来源：") || previousLines[next] == marker {
          end = next
          break
        }
      }
      previousSource = strings.Join(previousLines[index:end], "\n")
      break
    }
    lines = append(lines, "", sourceTitle, "来源类型："+kind, "状态："+report.Status)
    if report.Summary != "" {
      lines = append(lines, "全量分类处理："+strings.Join(strings.Fields(report.Summary), " "))
    }
    if report.Status != "失败" {
      lines = append(lines, fmt.Sprintf("最终保留规则：%d 条", report.Count))
    } else {
      lines = append(lines, "规则数量：未完成", "错误："+markdownCode(report.Error))
    }
    if len(report.Cleanups) > 0 {
      lines = append(lines, fmt.Sprintf("自动清理：%d 条", len(report.Cleanups)), "")
      cleanups := make([]string, 0, len(report.Cleanups))
      for _, cleanup := range report.Cleanups {
        line := ""
        if cleanup.Line > 0 {
          line = fmt.Sprintf("第 %d 行：", cleanup.Line)
        }
        cleanups = append(cleanups, fmt.Sprintf(
          "- %s规则 %s；发现 %s；清理后域名 %s",
          line,
          markdownCode(cleanup.Original),
          strings.Join(cleanup.Characters, ", "),
          markdownCode(cleanup.Domain),
        ))
      }
      appendReportList(&lines, cleanups)
    }
    if len(report.Warnings) > 0 {
      lines = append(lines, fmt.Sprintf("异常项：%d 条", len(report.Warnings)), "")
      warnings := make([]string, 0, len(report.Warnings))
      for _, warning := range report.Warnings {
        warnings = append(warnings, "- "+markdownCode(warning))
      }
      appendReportList(&lines, warnings)
    }
    if warning := sourceCountWarning(previousSource, report.Count); warning != "" && report.Status != "失败" {
      lines = append(lines, "数量变化警告："+warning)
    }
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
  for _, d := range ds {
    name := d.Output.Name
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
  types := map[string]string{"DUPLICATE": "完全重复", "COVERED": "自定义规则被覆盖", "UPSTREAM_DUPLICATE": "远程规则重复", "UPSTREAM_COVERED": "远程规则覆盖", "WHITELIST_FILTER": "白名单过滤", "WHITELIST_NOT_EFFECTIVE": "白名单未生效"}
  lines := []string{"## 规则冲突与白名单问题", "更新时间：" + time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05") + "（北京时间）", fmt.Sprintf("总计：%d 项", len(all))}
  byOutput := make(map[string][]item, len(ds))
  for _, x := range all {
    byOutput[x.name] = append(byOutput[x.name], x)
  }
  for _, d := range ds {
    name := d.Output.Name
    selected := byOutput[name]
    count := make(map[string]int, len(selected))
    for _, x := range selected {
      count[x.e.Type]++
    }
    label := d.Output.Name
    lines = append(lines, "", fmt.Sprintf("### %s · %d 项", label, len(selected)))
    if len(selected) == 0 {
      lines = append(lines, "- 无冲突或无效项")
      continue
    }
    keys := []string{}
    for k := range count {
      keys = append(keys, k)
    }
    sort.Strings(keys)
    for _, k := range keys {
      lines = append(lines, "", fmt.Sprintf("#### %s · %d", types[k], count[k]), "")
      details := []string{}
      for _, x := range selected {
        e := x.e
        if e.Type != k {
          continue
        }
        other := strings.Join(strings.Fields(e.Other), " ")
        action := strings.Join(strings.Fields(e.Action), " ")
        if k == "DUPLICATE" || k == "COVERED" {
          action = "该自定义规则已从输出中移除，请到对应的自定义输入文件中手动删除"
        }
        detail := markdownCode(e.Rule) + " → " + markdownCode(other)
        if e.Source != "" {
          source := e.Source
          if e.OtherSource != "" && e.OtherSource != e.Source {
            source += " ↔ " + e.OtherSource
          }
          detail += "（" + markdownCode(source) + "）"
        }
        if action != "" {
          detail += "；" + action
        }
        details = append(details, "- "+detail)
      }
      appendReportList(&lines, details)
    }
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
  marker := "## 规则冲突与白名单问题"
  sourceSection := previous
  for index, line := range previousLines {
    if line == marker {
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
  summary := os.Getenv("GITHUB_STEP_SUMMARY")
  if summary != "" {
    rows := []string{}
    for _, x := range all {
      if x.e.Type == "WHITELIST_NOT_EFFECTIVE" {
        label := x.name
        rows = append(rows, fmt.Sprintf("- %s：%s ← %s", label, markdownCode(x.e.Rule), markdownCode(x.e.Other)))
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
