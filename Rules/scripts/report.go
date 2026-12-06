// 文件说明：report.go
// 统一负责规则数量统计、变更统计及各类处理报告生成。

package main

import (
  "fmt"
  "os"
  "path/filepath"
  "regexp"
  "sort"
  "strconv"
  "strings"
  "time"
)


// 保存 V2Fly 分类处理中的单项异常。
type v2flyCategoryIssue struct {
  Name string
  Error string
  Cleanup bool
}

// 保存 V2Fly 全量分类处理的结构化结果。
type v2flyCategoryReport struct {
  Failed bool
  Error string
  Succeeded int
  FailedCount int
  Total int
  Issues []v2flyCategoryIssue
  Warnings []string
}

// 格式化 V2Fly 分类处理摘要。
func formatV2FlyCategorySummary(report v2flyCategoryReport) string {
  if report.Failed {
    return "状态：失败"
  }
  return fmt.Sprintf("状态：完成；成功 %d 个，失败 %d 个；官方分类：%d 个", report.Succeeded, report.FailedCount, report.Total)
}

// 格式化 V2Fly 分类处理异常。
func formatV2FlyCategoryWarnings(report v2flyCategoryReport) []string {
  warnings := append([]string{}, report.Warnings...)
  for _, issue := range report.Issues {
    prefix := "失败："
    if issue.Cleanup {
      prefix = "清理失败："
    }
    warnings = append(warnings, prefix+issue.Name+"；"+issue.Error)
  }
  return warnings
}

// 输出统一格式的 GitHub Actions 警告。
func writeGitHubWarning(title, message string) {
  fmt.Printf("::warning title=%s::%s\n", title, message)
}

// 输出指定来源的异常警告。
func writeSourceWarnings(title, sourceType string, warnings []string) {
  for _, warning := range warnings {
    writeGitHubWarning(title, sourceType+"："+warning)
  }
}

// 保存单个来源的处理状态、统计结果及异常信息。
type sourceReport struct {
  Type string
  Kind string
  Count int
  Status string
  Error string
  Summary string
  Warnings []string
  Skipped int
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
  report.Skipped = len(report.Warnings)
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
  report.Skipped = len(report.Warnings)
  if report.Status == "成功" {
    report.Status = "部分成功"
  }
}

// 统计去重后各来源最终保留的规则数量。
func updateSourceReportCounts(data *dataSet, remoteEntries []entry, removed []bool) {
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

type outputStatistics struct {
  NewRules map[string]bool
  Added int
  Removed int
  TypeCounts map[string]int
  SourceSummary string
}

func calculateOutputStatistics(d *dataSet) outputStatistics {
  splitRule, _, _, _ := buildRuleHelpers()
  stats := outputStatistics{
    NewRules:      map[string]bool{},
    TypeCounts:    map[string]int{},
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

func buildOutputHeader(name string, stats outputStatistics) []string {
  typeCounts := stats.TypeCounts
  header := []string{"# NAME: " + name, "# UPDATED: " + time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05"), "# REPO: https://github.com/Z0714Y/Y"}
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

// 写入所有远程和本地来源的规则数量及执行状态报告。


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
  path := filepath.Join(root, "Rules", "reports", "report.md")
  old, err := os.ReadFile(path)
  if err != nil && !os.IsNotExist(err) {
    return err
  }
  previous := string(old)
  conflictSection := ""
  marker := "## 规则冲突与白名单问题"
  if index := strings.Index(previous, marker); index >= 0 {
    conflictSection = strings.TrimSpace(previous[index:])
  }
  timestamp := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05")
  lines := []string{"# 规则处理报告", "更新时间：" + timestamp + "（北京时间）", "", "## 数据源处理情况"}
  sourceCountWarning := func(previous string, current int) string {
    match := regexp.MustCompile(`(?m)^最终保留规则：\s*([0-9]+)\s*条`).FindStringSubmatch(previous)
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
    if absolute < 100 || absolute*2 < oldCount {
      return ""
    }
    percentage := (absolute*100 + oldCount/2) / oldCount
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
    if index := strings.Index(previous, sourceTitle); index >= 0 {
      previousSource = previous[index:]
      if next := strings.Index(previousSource[len(sourceTitle):], "\n### 来源："); next >= 0 {
        previousSource = previousSource[:len(sourceTitle)+next]
      }
      if next := strings.Index(previousSource, "\n"+marker); next >= 0 {
        previousSource = previousSource[:next]
      }
    }
    lines = append(lines, "", sourceTitle, "来源类型："+kind, "状态："+report.Status)
    if report.Summary != "" {
      lines = append(lines, "全量分类处理："+strings.Join(strings.Fields(report.Summary), " "))
    }
    if report.Status != "失败" {
      lines = append(lines, fmt.Sprintf("最终保留规则：%d 条", report.Count))
    } else {
      lines = append(lines, "规则数量：未完成", "错误："+strings.Join(strings.Fields(report.Error), " "))
    }
    if report.Skipped > 0 {
      lines = append(lines, fmt.Sprintf("异常项：%d 条已跳过", report.Skipped))
      for _, warning := range report.Warnings {
        lines = append(lines, "- "+strings.Join(strings.Fields(warning), " "))
      }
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
  // 将内容安全地包装为 Markdown 行内代码。
  markdownCode := func(value string) string {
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
  for _, d := range ds {
    name := d.Output.Name
    selected := []item{}
    count := map[string]int{}
    for _, x := range all {
      if x.name == name {
        selected = append(selected, x)
        count[x.e.Type]++
      }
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
      lines = append(lines, "", fmt.Sprintf("#### %s · %d", types[k], count[k]))
      if k == "UPSTREAM_DUPLICATE" || k == "UPSTREAM_COVERED" {
        lines = append(lines, fmt.Sprintf("- 共移除 %d 条远程规则，不展开明细。", count[k]))
        continue
      }
      for _, x := range selected {
        e := x.e
        if e.Type != k {
          continue
        }
        other := strings.Join(strings.Fields(e.Other), " ")
        action := strings.Join(strings.Fields(e.Action), " ")
        if k == "DUPLICATE" || k == "COVERED" {
          action = "该自定义规则已从输出中移除，请检查对应的自定义输入来源"
        }
        detail := markdownCode(e.Rule) + " → " + markdownCode(other)
        if e.Source != "" {
          source := e.Source
          if e.OtherSource != "" && e.OtherSource != e.Source {
            source += " ↔ " + e.OtherSource
          }
          detail += "（" + source + "）"
        }
        if action != "" {
          detail += "；" + action
        }
        lines = append(lines, "- "+detail)
      }
    }
  }
  path := filepath.Join(root, "Rules", "reports", "report.md")
  content := strings.Join(lines, "\n") + "\n"
  old, err := os.ReadFile(path)
  if err != nil && !os.IsNotExist(err) {
    return err
  }
  previous := string(old)
  marker := "## 规则冲突与白名单问题"
  sourceSection := previous
  if index := strings.Index(previous, marker); index >= 0 {
    sourceSection = strings.TrimRight(previous[:index], "\n")
  }
  content = strings.TrimRight(sourceSection, "\n") + "\n\n" + strings.TrimRight(content, "\n") + "\n"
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
      f, e := os.OpenFile(summary, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
      if e == nil {
        fmt.Fprintln(f, "## 白名单未生效（需人工复核）")
        fmt.Fprintln(f, strings.Join(rows, "\n"))
        fmt.Fprintln(f)
        f.Close()
      }
    }
  }
  fmt.Printf("Rule conflict and invalid entries: %d\n", len(all))
  return nil
}
