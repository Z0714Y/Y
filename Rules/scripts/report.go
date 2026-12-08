// 文件说明：report.go
// 独立负责错误提示、异常统计及处理报告输出。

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


// 注册可选报告功能；移除此文件不会影响规则处理。
func init() {
  reportLog = writeLog
  reportWarning = writeGitHubWarning
  reportSourceWarning = writeSourceWarnings
  reportSourceReports = writeSourceReports
  reportConflictReport = writeReport
}

// 输出统一格式的 GitHub Actions 警告。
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

// 输出普通运行日志。
func writeLog(message string) {
  fmt.Println(message)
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
