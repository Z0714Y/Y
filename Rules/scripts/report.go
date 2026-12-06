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

type sourceReport struct {
  Type string
  Kind string
  Count int
  Status string
  Error string
}


// 保存规则文件生成所需的各项统计结果。
type outputStatistics struct {
  SectionCounts map[int]int
  NewRules      map[string]bool
  Added         int
  Removed       int
  TypeCounts    map[string]int
  UpstreamCount int
}

// 统计本地分组中的有效规则数量。
func countSectionRules(sections []section) int {
  total := 0
  for _, item := range sections {
    total += len(item.Rules)
  }
  return total
}

// 统计规则文件的新增、删除、分组和类型数量。
func calculateOutputStatistics(d *dataSet) outputStatistics {
  stats := outputStatistics{
    SectionCounts: map[int]int{},
    NewRules:      map[string]bool{},
    TypeCounts:    map[string]int{},
    UpstreamCount: len(d.Upstream),
  }
  for i, entry := range d.Entries {
    if !d.Removed[i] {
      stats.SectionCounts[entry.Section]++
      stats.NewRules[entry.Rule] = true
    }
  }
  for i, item := range d.Sections {
    for _, comment := range item.Comments {
      if validRule(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(comment), "#"))) {
        stats.SectionCounts[i]++
      }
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

// 为规则分组标题添加规则数量。
func formatOutputSections(body []string, sections []section, stats outputStatistics) []string {
  headers := make([]struct {
    i int
    h string
  }, 0, len(sections))
  headerSet := make(map[string]bool, len(sections))
  for i, item := range sections {
    if item.HasHeader {
      headers = append(headers, struct {
        i int
        h string
      }{i, item.Header})
      headerSet[item.Header] = true
    }
  }
  formatted := make([]string, 0, len(body))
  cursor := 0
  for _, line := range body {
    if line == "GEOIP,CN" && len(formatted) > 0 && formatted[len(formatted)-1] != "" {
      formatted = append(formatted, "")
    }
    if cursor < len(headers) && line == headers[cursor].h {
      header := headers[cursor]
      formatted = append(formatted, fmt.Sprintf("%s  %d条", header.h, stats.SectionCounts[header.i]))
      cursor++
    } else if strings.HasPrefix(line, "# ") && !commentedRule.MatchString(line) {
      if !headerSet[line] {
        formatted = append(formatted, fmt.Sprintf("%s  %d条", line, stats.UpstreamCount))
      } else {
        formatted = append(formatted, line)
      }
    } else {
      formatted = append(formatted, line)
    }
  }
  return formatted
}

// 生成规则文件头部的分类、增删和总量统计。
func buildOutputHeader(name string, stats outputStatistics) []string {
  typeCounts := stats.TypeCounts
  header := []string{"# NAME: " + name, "# AUTHOR: Z0714Y", "# REPO: https://github.com/Z0714Y/Y", "# UPDATED: " + time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05")}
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
  header = append(header, fmt.Sprintf("# TOTAL: %d", len(stats.NewRules)), "")
  return header
}

// 汇总不支持规则类型的数量并生成稳定排序的提示文本。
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

// 根据上次成功记录提示规则数量的大幅变化，但不阻止更新。
func sourceCountWarning(previous string, current int) string {
  match := regexp.MustCompile(`(?m)^(?:解析规则|读取规则)：\s*([0-9]+)\s*条`).FindStringSubmatch(previous)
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

// 写入所有远程和本地来源的规则数量及执行状态报告。
func writeSourceReports(root string, ds []*dataSet) error {
  reports := map[string]sourceReport{}
  for _, data := range ds {
    for _, report := range data.SourceReports {
      reports[report.Type] = report
    }
  }
  names := make([]string, 0, len(reports))
  for name := range reports {
    names = append(names, name)
  }
  sort.Strings(names)
  timestamp := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05")
  for _, name := range names {
    report := reports[name]
    kind := report.Kind
    if kind == "" {
      kind = "远程"
    }
    path := filepath.Join(root, "Rules", "reports", name+".md")
    old, err := os.ReadFile(path)
    if err != nil && !os.IsNotExist(err) {
      return err
    }
    warning := ""
    if err == nil && report.Status == "成功" {
      warning = sourceCountWarning(string(old), report.Count)
    }
    lines := []string{"## " + strings.ToUpper(name) + " 数据源处理报告", "更新时间：" + timestamp + "（北京时间）", "来源类型：" + kind, "状态：" + report.Status}
    if report.Status == "成功" {
      label := "解析规则"
      if kind == "本地" {
        label = "读取规则"
      }
      lines = append(lines, fmt.Sprintf("%s：%d 条", label, report.Count))
    } else {
      lines = append(lines, "规则数量：未完成", "错误："+strings.Join(strings.Fields(report.Error), " "))
    }
    if warning != "" {
      lines = append(lines, "数量变化警告："+warning)
    }
    content := strings.Join(lines, "\n") + "\n"
    if err == nil {
      pattern := regexp.MustCompile("(?m)^更新时间：.*$")
      if pattern.ReplaceAllString(string(old), "更新时间：<timestamp>") == pattern.ReplaceAllString(content, "更新时间：<timestamp>") {
        content = string(old)
      }
    }
    if err != nil || string(old) != content {
      if err := writeAtomicFile(path, []byte(content)); err != nil {
        return err
      }
    }
  }
  return nil
}

// 将内容安全地包装为 Markdown 行内代码。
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

// 汇总各输出文件的冲突和白名单处理结果，生成 Markdown 报告。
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
  types := map[string]string{"DUPLICATE": "完全重复", "COVERED": "自定义规则被覆盖", "UPSTREAM_DUPLICATE": "远程来源重复", "UPSTREAM_COVERED": "远程来源覆盖", "WHITELIST_FILTER": "白名单过滤", "WHITELIST_NOT_EFFECTIVE": "白名单未生效"}
  lines := []string{"## 规则冲突报告", "更新：" + time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05") + "（北京时间）", fmt.Sprintf("总计：%d 项", len(all))}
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
  path := filepath.Join(root, "Rules", "reports", "rule_conflicts.md")
  content := strings.Join(lines, "\n") + "\n"
  if old, e := os.ReadFile(path); e == nil {
    re := regexp.MustCompile("更新：.*?（北京时间）")
    if re.ReplaceAllString(string(old), "更新：<timestamp>（北京时间）") == re.ReplaceAllString(content, "更新：<timestamp>（北京时间）") {
      content = string(old)
    }
  }
  old, e := os.ReadFile(path)
  if e != nil || string(old) != content {
    if e = writeAtomicFile(path, []byte(content)); e != nil {
      return e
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
