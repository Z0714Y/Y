// 文件说明
// 1. 功能目标
//  保留 CN 到 Direct 的原有解析流程，并同步解析官方 data 目录中的全部分类。
// 2. 数据来源
//  从 V2Fly 官方仓库读取分类文件，处理 include、属性和归属声明。
// 3. 处理流程
//  共用规则解析能力；CN 流程保留原有属性过滤，全量分类独立输出且不应用 CN 专属过滤。
// 4. 转换示例
//  domain:example.com -> DOMAIN-SUFFIX,example.com
//  full:example.com -> DOMAIN,example.com
//  keyword:google -> DOMAIN-KEYWORD,google
//  regexp 类型无法安全映射到当前支持的五种规则类型，因此跳过。
// 5. 输出格式
//  输出统一使用 DOMAIN、DOMAIN-SUFFIX、DOMAIN-KEYWORD 等通用规则类型。

package main

import (
  "bufio"
  "bytes"
  "context"
  "crypto/sha256"
  "encoding/hex"
  "encoding/json"
  "fmt"
  "net/url"
  "os"
  "os/exec"
  "path/filepath"
  "regexp"
  "slices"
  "sort"
  "strings"
  "time"
  "unicode/utf8"
)


// ------ 公共定义 ------
// 保存一条 V2Fly 规则的类型、值、属性和归属列表。
type v2flyRule struct {
  // V2Fly 规则类型，如 full、domain、keyword 或 regexp。
  kind string
  // 规则匹配值。
  value string
  // 规则自身携带的属性标签。
  attrs []string
  // 需要将该规则追加到的其他列表名称。
  affiliations []string
}
// 保存 include 目标列表及必须满足、必须排除的属性。
type v2flyInclude struct {
  // 被引入的列表名称。
  name string
  // 引入规则必须具备的属性。
  mustAttrs []string
  // 引入规则不得具备的属性。
  banAttrs []string
}
// 保存一个 V2Fly 列表的原始条目、include 声明和解析结果。
type v2flyList struct {
  // 列表名称。
  name string
  // 文件中直接声明的规则。
  entries []v2flyRule
  // 文件中声明的 include 关系。
  includes []v2flyInclude
  // 展开 include 后的规则结果。
  resolved []v2flyRule
}
// 保存全量分类同步及解析结果的文件摘要。
type v2flyManifest struct {
  SourceFiles map[string]string `json:"source_files"`
  ParsedFiles map[string]string `json:"parsed_files"`
}


// ------ V2Fly 共享工具 ------
// 校验 V2Fly 分类名称及属性字符。
func validV2FlyName(value string) bool {
  if value == "" {
    return false
  }
  for i := range value {
    c := value[i]
    if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '!' || c == '-' {
      continue
    }
    return false
  }
  return true
}

// 校验 V2Fly 属性字符。
func validV2FlyAttr(value string) bool {
  if value == "" {
    return false
  }
  for i := range value {
    c := value[i]
    if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '!' {
      continue
    }
    return false
  }
  return true
}

// 校验 V2Fly 域名及 keyword 字符。
func validV2FlyDomainChars(value string) bool {
  if value == "" {
    return false
  }
  for i := range value {
    c := value[i]
    if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '.' || c == '-' {
      continue
    }
    return false
  }
  return true
}

// 校验完整域名，拒绝空标签、首尾连字符及超长标签。
func validV2FlyDomain(value string) bool {
  if !validV2FlyDomainChars(value) || len(value) > 253 {
    return false
  }
  for _, label := range strings.Split(value, ".") {
    if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
      return false
    }
  }
  return true
}
// 压缩已排序字符串切片中的连续重复项。
func compactV2FlyStrings(values []string) []string {
  if len(values) == 0 {
    return values
  }
  result := values[:1]
  for _, value := range values[1:] {
    if value != result[len(result)-1] {
      result = append(result, value)
    }
  }
  return result
}

// 判断规则是否满足 include 声明中的属性条件。
func v2flyMatchesInclude(entry v2flyRule, include v2flyInclude) bool {
  for _, wanted := range include.mustAttrs {
    if !slices.Contains(entry.attrs, wanted) {
      return false
    }
  }
  for _, banned := range include.banAttrs {
    if slices.Contains(entry.attrs, banned) {
      return false
    }
  }
  return true
}

// ------ V2Fly 列表解析模块 ------
// 读取单个列表文件，解析规则行和 include 声明。
func parseV2FlyList(path string) (*v2flyList, error) {
  // 解析 V2Fly 规则类型、规则值、属性和归属列表。
  parseV2FlyRule := func(line string) (v2flyRule, error) {
    fields := strings.Fields(line)
    if len(fields) == 0 {
      return v2flyRule{}, fmt.Errorf("empty rule")
    }
    kind, value, hasType := strings.Cut(fields[0], ":")
    if !hasType {
      kind, value = "domain", fields[0]
    }
    kind = strings.ToLower(strings.TrimSpace(kind))
    value = strings.TrimSpace(value)
    if kind == "full" || kind == "domain" || kind == "keyword" {
      value = strings.ToLower(value)
    }
    switch kind {
    case "full", "domain":
      if !validV2FlyDomain(value) {
        return v2flyRule{}, fmt.Errorf("invalid V2Fly domain: %q", value)
      }
    case "keyword":
      if !validV2FlyDomainChars(value) {
        return v2flyRule{}, fmt.Errorf("invalid V2Fly keyword: %q", value)
      }
    case "regexp":
      if _, err := regexp.Compile(value); err != nil {
        return v2flyRule{}, fmt.Errorf("invalid V2Fly regexp %q: %w", value, err)
      }
    default:
      return v2flyRule{}, fmt.Errorf("unknown V2Fly rule type: %s", kind)
    }
    rule := v2flyRule{kind: kind, value: value}
    for _, field := range fields[1:] {
      if len(field) < 2 {
        return v2flyRule{}, fmt.Errorf("invalid V2Fly field: %s", field)
      }
      switch field[0] {
      case '@':
        attr := strings.ToLower(field[1:])
        if !validV2FlyAttr(attr) {
          return v2flyRule{}, fmt.Errorf("invalid V2Fly attribute: %q", attr)
        }
        rule.attrs = append(rule.attrs, attr)
      case '&':
        affiliation := strings.ToUpper(field[1:])
        if !validV2FlyName(affiliation) {
          return v2flyRule{}, fmt.Errorf("invalid V2Fly affiliation: %q", affiliation)
        }
        rule.affiliations = append(rule.affiliations, affiliation)
      default:
        return v2flyRule{}, fmt.Errorf("invalid V2Fly field: %s", field)
      }
    }
    sort.Strings(rule.attrs)
    rule.attrs = compactV2FlyStrings(rule.attrs)
    sort.Strings(rule.affiliations)
    rule.affiliations = compactV2FlyStrings(rule.affiliations)
    return rule, nil
  }
  // 解析 include 目标及其属性筛选条件。
  parseV2FlyInclude := func(line string) (v2flyInclude, error) {
    fields := strings.Fields(strings.TrimSpace(line))
    if len(fields) == 0 {
      return v2flyInclude{}, fmt.Errorf("empty V2Fly include")
    }
    prefix, name, ok := strings.Cut(fields[0], ":")
    if !ok || !strings.EqualFold(prefix, "include") || strings.TrimSpace(name) == "" {
      return v2flyInclude{}, fmt.Errorf("invalid V2Fly include: %s", line)
    }
    includeName := strings.ToUpper(strings.TrimSpace(name))
    if !validV2FlyName(includeName) {
      return v2flyInclude{}, fmt.Errorf("invalid V2Fly included list name: %q", includeName)
    }
    include := v2flyInclude{name: includeName}
    for _, field := range fields[1:] {
      if len(field) < 2 || field[0] != '@' {
        return v2flyInclude{}, fmt.Errorf("invalid V2Fly include filter: %s", field)
      }
      attr := strings.ToLower(field[1:])
      if strings.HasPrefix(attr, "-") {
        attr = strings.TrimPrefix(attr, "-")
        if !validV2FlyAttr(attr) {
          return v2flyInclude{}, fmt.Errorf("invalid V2Fly excluded attribute: %q", attr)
        }
        include.banAttrs = append(include.banAttrs, attr)
      } else {
        if !validV2FlyAttr(attr) {
          return v2flyInclude{}, fmt.Errorf("invalid V2Fly required attribute: %q", attr)
        }
        include.mustAttrs = append(include.mustAttrs, attr)
      }
    }
    sort.Strings(include.mustAttrs)
    include.mustAttrs = compactV2FlyStrings(include.mustAttrs)
    sort.Strings(include.banAttrs)
    include.banAttrs = compactV2FlyStrings(include.banAttrs)
    return include, nil
  }
  file, err := os.Open(path)
  if err != nil {
    return nil, err
  }
  defer file.Close()
  name := strings.ToUpper(filepath.Base(path))
  if !validV2FlyName(name) {
    return nil, fmt.Errorf("invalid V2Fly list name: %q", name)
  }
  list := &v2flyList{name: name}
  scanner := bufio.NewScanner(file)
  scanner.Buffer(make([]byte, 4096), 4<<20)
  for lineNumber := 1; scanner.Scan(); lineNumber++ {
    line := strings.TrimSpace(scanner.Text())
    if !utf8.ValidString(line) {
      return nil, fmt.Errorf("%s:%d: invalid UTF-8", path, lineNumber)
    }
    if index := strings.IndexByte(line, '#'); index >= 0 {
      line = strings.TrimSpace(line[:index])
    }
    if line == "" {
      continue
    }
    if strings.HasPrefix(strings.ToLower(line), "include:") {
      include, err := parseV2FlyInclude(line)
      if err != nil {
        return nil, fmt.Errorf("%s:%d: %w", path, lineNumber, err)
      }
      list.includes = append(list.includes, include)
      continue
    }
    rule, err := parseV2FlyRule(line)
    if err != nil {
      return nil, fmt.Errorf("%s:%d: %w", path, lineNumber, err)
    }
    list.entries = append(list.entries, rule)
  }
  if err := scanner.Err(); err != nil {
    return nil, fmt.Errorf("read V2Fly list %s: %w", path, err)
  }
  return list, nil
}


// ------ V2Fly 规则展开模块 ------
// 递归展开 include，按属性筛选并检测循环引用。
func resolveV2FlyList(name string, lists map[string]*v2flyList, states map[string]uint8) ([]v2flyRule, error) {
  list := lists[name]
  if list == nil {
    return nil, fmt.Errorf("V2Fly included list not found: %s", name)
  }
  if states[name] == 2 {
    return list.resolved, nil
  }
  if states[name] == 1 {
    return nil, fmt.Errorf("cyclic V2Fly inclusion detected at %s", name)
  }
  states[name] = 1
  resolvedOK := false
  defer func() {
    if !resolvedOK {
      states[name] = 0
    }
  }()
  entries := make(map[string]v2flyRule, len(list.entries))
  for _, entry := range list.entries {
    entries[v2flyRuleKey(entry)] = entry
  }
  for _, include := range list.includes {
    childEntries, err := resolveV2FlyList(include.name, lists, states)
    if err != nil {
      return nil, fmt.Errorf("%s includes %s: %w", name, include.name, err)
    }
    for _, entry := range childEntries {
      if v2flyMatchesInclude(entry, include) {
        entries[v2flyRuleKey(entry)] = entry
      }
    }
  }
  list.resolved = make([]v2flyRule, 0, len(entries))
  for _, entry := range entries {
    list.resolved = append(list.resolved, entry)
  }
  states[name] = 2
  resolvedOK = true
  return list.resolved, nil
}


// ------ V2Fly 共享规则键工具 ------
// 生成 V2Fly 规则的去重键。
func v2flyRuleKey(rule v2flyRule) string {
  return rule.kind + "\x00" + rule.value + "\x00" + strings.Join(rule.attrs, "\x00")
}


// 按官方算法去除冗余子域名；属性规则只与相同属性的父级规则匹配。
func polishV2FlyEntries(entries []v2flyRule) []v2flyRule {
  parents := make(map[string]bool)
  queued := make([]v2flyRule, 0, len(entries))
  seen := make(map[string]bool, len(entries))
  result := make([]v2flyRule, 0, len(entries))
  for _, entry := range entries {
    key := v2flyRuleKey(entry)
    if seen[key] {
      continue
    }
    seen[key] = true
    switch entry.kind {
    case "regexp", "keyword":
      result = append(result, entry)
    case "domain":
      parents[entry.value] = true
      if len(entry.attrs) > 0 {
        parents[entry.value+":"+"@"+strings.Join(entry.attrs, ",@")] = true
      }
      queued = append(queued, entry)
    case "full":
      queued = append(queued, entry)
    }
  }
  for _, entry := range queued {
    parent := entry.value
    if len(entry.attrs) > 0 {
      parent += ":" + "@" + strings.Join(entry.attrs, ",@")
    }
    if entry.kind == "full" {
      parent = "." + parent
    }
    redundant := false
    for {
      _, next, ok := strings.Cut(parent, ".")
      if !ok {
        break
      }
      parent = next
      if parents[parent] {
        redundant = true
        break
      }
    }
    if !redundant {
      result = append(result, entry)
    }
  }
  sort.Slice(result, func(i, j int) bool {
    return v2flyRuleKey(result[i]) < v2flyRuleKey(result[j])
  })
  return result
}

// ------ V2Fly 规则格式化模块 ------
// 按指定属性过滤规则，并转换为通用规则格式。
func formatV2FlyRulesWithExcludedAttrs(listName string, entries []v2flyRule, excludedAttrs map[string]bool) ([]string, int, error) {
  filtered := make([]v2flyRule, 0, len(entries))
  for _, entry := range entries {
    excluded := false
    for _, attr := range entry.attrs {
      if excludedAttrs[attr] {
        excluded = true
        break
      }
    }
    if !excluded {
      filtered = append(filtered, entry)
    }
  }
  polished := polishV2FlyEntries(filtered)
  rules := make([]string, 0, len(polished))
  seen := make(map[string]bool, len(polished))
  skippedRegexp := 0
  for _, entry := range polished {
    value := strings.TrimSpace(entry.value)
    kind := ""
    switch entry.kind {
    case "full":
      domain, ok := NormalizeDomain(value)
      if !ok {
        return nil, skippedRegexp, fmt.Errorf("invalid V2Fly full domain: %s", value)
      }
      kind, value = "DOMAIN", domain
    case "domain":
      domain, ok := NormalizeDomain(value)
      if !ok {
        return nil, skippedRegexp, fmt.Errorf("invalid V2Fly domain: %s", value)
      }
      kind, value = "DOMAIN-SUFFIX", domain
    case "keyword":
      value = strings.ToLower(value)
      if value == "" || strings.ContainsAny(value, ",\\") || strings.ContainsAny(value, " \t\r\n") {
        return nil, skippedRegexp, fmt.Errorf("invalid V2Fly keyword: %s", value)
      }
      kind = "DOMAIN-KEYWORD"
    case "regexp":
      skippedRegexp++
      continue
    default:
      return nil, skippedRegexp, fmt.Errorf("unsupported V2Fly rule kind: %s", entry.kind)
    }
    rule := kind + "," + value
    if !seen[rule] {
      seen[rule] = true
      rules = append(rules, rule)
    }
  }
  if len(rules) == 0 {
    return nil, skippedRegexp, fmt.Errorf("V2Fly list %s contains no usable rules", listName)
  }
  sort.Strings(rules)
  return rules, skippedRegexp, nil
}


// ------ V2Fly CN 数据构建模块 ------
// 读取数据目录中的列表，处理归属关系和 include 后生成目标列表。
func parseV2FlyData(dataPath, listName string) ([]string, []string, error) {
  lists := make(map[string]*v2flyList)
  parseErrors := []string{}
  err := filepath.WalkDir(dataPath, func(path string, entry os.DirEntry, walkErr error) error {
    if walkErr != nil {
      return walkErr
    }
    if entry.IsDir() {
      return nil
    }
    list, err := parseV2FlyList(path)
    if err != nil {
      if strings.EqualFold(filepath.Base(path), strings.TrimSpace(listName)) {
        return err
      }
      parseErrors = append(parseErrors, err.Error())
      return nil
    }
    if _, exists := lists[list.name]; exists {
      return fmt.Errorf("duplicate V2Fly list name: %s", list.name)
    }
    lists[list.name] = list
    return nil
  })
  if err != nil {
    return nil, nil, err
  }
  if len(lists) == 0 {
    return nil, nil, fmt.Errorf("V2Fly data directory is empty: %s", dataPath)
  }
  warnings := make([]string, 0, len(parseErrors)+1)
  for _, parseError := range parseErrors {
    warnings = append(warnings, "非目标分类解析失败，已跳过："+strings.Join(strings.Fields(parseError), " "))
  }
  // 归属声明会将规则追加到目标列表，同时保留原列表中的条目。
  for _, list := range lists {
    for _, entry := range list.entries {
      for _, targetName := range entry.affiliations {
        target := lists[targetName]
        if target == nil {
          target = &v2flyList{name: targetName}
          lists[targetName] = target
        }
        affiliated := entry
        affiliated.affiliations = nil
        target.entries = append(target.entries, affiliated)
      }
    }
  }
  name := strings.ToUpper(strings.TrimSpace(listName))
  resolved, err := resolveV2FlyList(name, lists, make(map[string]uint8))
  if err != nil {
    return nil, warnings, err
  }
  rules, skippedRegexp, err := formatV2FlyRulesWithExcludedAttrs(name, resolved, map[string]bool{"ads": true, "!cn": true})
  if skippedRegexp > 0 {
    warnings = append(warnings, fmt.Sprintf("%s 跳过 %d 条无法安全转换的正则表达式规则。", name, skippedRegexp))
  }
  return rules, warnings, err
}
// ------ V2Fly 分类文件构建模块 ------
// 解析官方分类并生成独立规则文件及 manifest。
func parseV2FlyCategories(sourceDir, parsedDir string, previous v2flyManifest) (v2flyManifest, v2flyCategoryReport) {
  // 计算文件内容的 SHA-256。
  v2flySHA256 := func(content []byte) string {
    sum := sha256.Sum256(content)
    return hex.EncodeToString(sum[:])
  }
  manifest := v2flyManifest{
    SourceFiles: map[string]string{},
    ParsedFiles: map[string]string{},
  }
  report := v2flyCategoryReport{}
  lists := make(map[string]*v2flyList)
  categoryErrors := map[string]string{}
  names := []string{}
  categoryNames := map[string]bool{}
  entries, err := os.ReadDir(sourceDir)
  if err != nil {
    report.Failed = true
    report.Error = err.Error()
    return previous, report
  }
  for _, entry := range entries {
    if !entry.Type().IsRegular() {
      report.Failed = true
      report.Error = "发现非普通文件 " + entry.Name()
      return previous, report
    }
    path := filepath.Join(sourceDir, entry.Name())
    content, err := os.ReadFile(path)
    if err != nil {
      report.Failed = true
      report.Error = err.Error()
      return previous, report
    }
    name := entry.Name()
    if name == "" || filepath.Base(name) != name {
      report.Failed = true
      report.Error = "无效分类名称 " + entry.Name()
      return previous, report
    }
    key := strings.ToUpper(name)
    if categoryNames[key] {
      report.Failed = true
      report.Error = "重复分类 " + name
      return previous, report
    }
    categoryNames[key] = true
    manifest.SourceFiles[entry.Name()] = v2flySHA256(content)
    names = append(names, name)
    list, parseErr := parseV2FlyList(path)
    if parseErr != nil {
      categoryErrors[key] = parseErr.Error()
      continue
    }
    if _, exists := lists[key]; exists {
      report.Failed = true
      report.Error = "重复分类 " + name
      return previous, report
    }
    lists[key] = list
  }
  if len(names) == 0 {
    report.Failed = true
    report.Error = "官方分类目录为空"
    return previous, report
  }
  // 归属规则只追加到真实分类；不为不存在的目标创建可输出分类。
  for _, list := range lists {
    for _, rule := range list.entries {
      for _, targetName := range rule.affiliations {
        if target := lists[targetName]; target != nil {
          affiliated := rule
          affiliated.affiliations = nil
          target.entries = append(target.entries, affiliated)
        }
      }
    }
  }
  if err := ensureV2FlyDirectory(parsedDir); err != nil {
    report.Failed = true
    report.Error = err.Error()
    return previous, report
  }
  sort.Strings(names)
  report.Total = len(names)
  states := make(map[string]uint8, len(lists))
  for _, name := range names {
    key := strings.ToUpper(name)
    var resolved []v2flyRule
    var err error
    if parseError, failed := categoryErrors[key]; failed {
      err = fmt.Errorf("%s", parseError)
    } else {
      resolved, err = resolveV2FlyList(key, lists, states)
    }
    var rules []string
    if err == nil {
      var skippedRegexp int
      rules, skippedRegexp, err = formatV2FlyRulesWithExcludedAttrs(key, resolved, nil)
      if skippedRegexp > 0 {
        report.Warnings = append(report.Warnings, fmt.Sprintf("%s 跳过 %d 条无法安全转换的正则表达式规则。", key, skippedRegexp))
      }
    }
    outputName := name + ".txt"
    outputPath := filepath.Join(parsedDir, outputName)
    if err == nil {
      content := strings.Join(rules, "\n") + "\n"
      if err = writeV2FlyFile(outputPath, []byte(content)); err == nil {
        manifest.ParsedFiles[outputName] = v2flySHA256([]byte(content))
        report.Succeeded++
        continue
      }
    }
    report.FailedCount++
    if _, exists := previous.ParsedFiles[outputName]; exists {
      if oldContent, readErr := os.ReadFile(outputPath); readErr == nil {
        manifest.ParsedFiles[outputName] = v2flySHA256(oldContent)
      }
    }
    report.Issues = append(report.Issues, v2flyCategoryIssue{Name: name, Error: strings.Join(strings.Fields(err.Error()), " ")})
  }
  // 只清理上次 manifest 管理且已不属于官方目录的解析文件。
  for outputName, oldHash := range previous.ParsedFiles {
    if filepath.Base(outputName) != outputName || !strings.HasSuffix(outputName, ".txt") {
      continue
    }
    category := strings.TrimSuffix(outputName, ".txt")
    if categoryNames[strings.ToUpper(category)] {
      continue
    }
    if err := os.Remove(filepath.Join(parsedDir, outputName)); err != nil && !os.IsNotExist(err) {
      manifest.ParsedFiles[outputName] = oldHash
      report.FailedCount++
      report.Issues = append(report.Issues, v2flyCategoryIssue{Name: outputName, Error: strings.Join(strings.Fields(err.Error()), " "), Cleanup: true})
    }
  }
  return manifest, report
}


// ------ V2Fly 仓库地址校验模块 ------
// 仅允许从 GitHub HTTPS 仓库同步 V2Fly 数据。
func validV2FlyURI(raw string) bool {
  parsed, err := url.Parse(strings.TrimSpace(raw))
  if err != nil || parsed.Scheme != "https" ||
    !strings.EqualFold(parsed.Hostname(), "github.com") ||
    parsed.Port() != "" || parsed.User != nil ||
    parsed.RawQuery != "" || parsed.Fragment != "" {
    return false
  }
  parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
  return len(parts) == 2 && parts[0] != "" && parts[1] != ""
}


// ------ V2Fly 来源同步模块 ------
// RunV2Fly 同步仓库并生成 CN 规则；分类快照由独立输出模块维护。
func RunV2Fly(uri, root string) ([]string, string, []string, error) {
  categorySummary := ""
  categoryWarnings := []string{}
  // 在指定目录执行 Git 命令，并返回包含命令输出的错误信息。
  runV2FlyGit := func(ctx context.Context, dir string, args ...string) error {
    command := exec.CommandContext(ctx, "git", args...)
    if dir != "" {
      command.Dir = dir
    }
    output, err := command.CombinedOutput()
    if err != nil {
      return fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(output)))
    }
    return nil
  }
  // 检查官方数据目录结构，避免不完整同步覆盖现有数据。
  validateV2FlySource := func(sourceDir string) error {
    info, err := os.Lstat(sourceDir)
    if err != nil {
      return err
    }
    if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
      return fmt.Errorf("V2Fly data path is not a regular directory")
    }
    entries, err := os.ReadDir(sourceDir)
    if err != nil {
      return err
    }
    foundCN := false
    count := 0
    for _, entry := range entries {
      if entry.IsDir() || !entry.Type().IsRegular() {
        return fmt.Errorf("unexpected entry in V2Fly data directory: %s", entry.Name())
      }
      if strings.TrimSpace(entry.Name()) == "" || strings.ContainsAny(entry.Name(), "/\\") {
        return fmt.Errorf("invalid V2Fly category filename: %q", entry.Name())
      }
      if entry.Name() == "cn" {
        foundCN = true
      }
      count++
    }
    if count == 0 || !foundCN {
      return fmt.Errorf("V2Fly data directory is incomplete: %d files, cn present: %t", count, foundCN)
    }
    return nil
  }
  uri = strings.TrimSpace(uri)
  if !validV2FlyURI(uri) {
    return nil, "", nil, fmt.Errorf("invalid V2Fly GitHub repository URI: %q", uri)
  }
  ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
  defer cancel()
  workDir, err := os.MkdirTemp("", "v2fly-sync-")
  if err != nil {
    return nil, "", nil, err
  }
  defer os.RemoveAll(workDir)
  repositoryDir := filepath.Join(workDir, "repository")
  if err := runV2FlyGit(ctx, "", "clone", "--depth=1", "--filter=blob:none", "--sparse", uri, repositoryDir); err != nil {
    return nil, "", nil, err
  }
  if err := runV2FlyGit(ctx, repositoryDir, "sparse-checkout", "set", "data"); err != nil {
    return nil, "", nil, err
  }
  sourceDir := filepath.Join(repositoryDir, "data")
  if err := validateV2FlySource(sourceDir); err != nil {
    return nil, "", nil, fmt.Errorf("validate V2Fly source: %w", err)
  }
  rules, parseWarnings, err := parseV2FlyData(sourceDir, "CN")
  categoryWarnings = append(categoryWarnings, parseWarnings...)
  if err != nil {
    return nil, "", categoryWarnings, err
  }
  categorySummary, snapshotWarnings, snapshotErr := processV2FlyCategories(sourceDir, root, workDir)
  categoryWarnings = append(categoryWarnings, snapshotWarnings...)
  if snapshotErr != nil {
    if categorySummary == "" {
      categorySummary = "全量分类同步未完成"
    }
    categoryWarnings = append(categoryWarnings, "分类处理异常："+strings.Join(strings.Fields(snapshotErr.Error()), " "))
  }
  return rules, categorySummary, categoryWarnings, nil
}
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


// ------ V2Fly 来源适配模块 ------
// 将 V2Fly 解析结果转换为主流程使用的统一来源数据。
func parseV2FlySource(source sourceData, root string) (parsedSource, error) {
  rules, summary, warnings, err := RunV2Fly(source.Config.Args.URI, root)
  if err != nil {
    return parsedSource{Summary: summary, Warnings: warnings}, err
  }
  return parsedSource{Rules: rules, Summary: summary, Warnings: warnings}, nil
}


// ------ V2Fly 独立快照辅助模块 ------
// 确保快照目录是普通目录，拒绝文件和符号链接。
func ensureV2FlyDirectory(path string) error {
  info, err := os.Lstat(path)
  if err == nil {
    if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
      return fmt.Errorf("V2Fly snapshot path is not a regular directory: %s", path)
    }
    return nil
  }
  if !os.IsNotExist(err) {
    return err
  }
  if err := os.MkdirAll(path, 0755); err != nil {
    return err
  }
  info, err = os.Lstat(path)
  if err != nil {
    return err
  }
  if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
    return fmt.Errorf("V2Fly snapshot path is not a regular directory: %s", path)
  }
  return nil
}

// ------ V2Fly 公共文件写入工具 ------
// 原子写入分类结果，避免中断时留下不完整文件。
func writeV2FlyFile(path string, content []byte) error {
  old, err := os.ReadFile(path)
  if err == nil && bytes.Equal(old, content) {
    return nil
  }
  if err != nil && !os.IsNotExist(err) {
    return err
  }
  temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
  if err != nil {
    return err
  }
  tempPath := temp.Name()
  defer os.Remove(tempPath)
  if err := temp.Chmod(0644); err != nil {
    temp.Close()
    return err
  }
  if _, err := temp.Write(content); err != nil {
    temp.Close()
    return err
  }
  if err := temp.Sync(); err != nil {
    temp.Close()
    return err
  }
  if err := temp.Close(); err != nil {
    return err
  }
  return os.Rename(tempPath, path)
}

// ------ V2Fly 独立原始数据输出模块 ------
// 仅维护 V2Fly 原始分类快照及解析结果，不参与 CN 主规则处理。
func processV2FlyCategories(sourceDir, root, workDir string) (string, []string, error) {
  categorySummary := ""
  categoryWarnings := []string{}
  // 读取上一次成功写入的 manifest；不存在时使用空记录，其他错误直接返回。
  readV2FlyManifest := func(path string) (v2flyManifest, error) {
    manifest := v2flyManifest{
      SourceFiles: map[string]string{},
      ParsedFiles: map[string]string{},
    }
    content, err := os.ReadFile(path)
    if os.IsNotExist(err) {
      return manifest, nil
    }
    if err != nil {
      return manifest, err
    }
    if err := json.Unmarshal(content, &manifest); err != nil {
      return manifest, fmt.Errorf("decode V2Fly manifest: %w", err)
    }
    if manifest.SourceFiles == nil {
      manifest.SourceFiles = map[string]string{}
    }
    if manifest.ParsedFiles == nil {
      manifest.ParsedFiles = map[string]string{}
    }
    return manifest, nil
  }
  // 复制官方目录中的普通文件，拒绝符号链接和其他特殊文件。
  copyV2FlyDirectory := func(source, target string) error {
    if err := ensureV2FlyDirectory(target); err != nil {
      return err
    }
    entries, err := os.ReadDir(source)
    if err != nil {
      return err
    }
    for _, entry := range entries {
      if !entry.Type().IsRegular() {
        return fmt.Errorf("unsupported V2Fly source entry: %s", entry.Name())
      }
      content, err := os.ReadFile(filepath.Join(source, entry.Name()))
      if err != nil {
        return err
      }
      if err := os.WriteFile(filepath.Join(target, entry.Name()), content, 0644); err != nil {
        return err
      }
    }
    return nil
  }
  // 原子替换程序管理的目录；替换失败时恢复旧目录。
  replaceV2FlyDirectory := func(next, target string) error {
    backup := target + ".backup-" + filepath.Base(next)
    if _, err := os.Lstat(backup); err == nil {
      return fmt.Errorf("V2Fly backup path already exists: %s", backup)
    } else if !os.IsNotExist(err) {
      return err
    }
    hadTarget := false
    if info, err := os.Lstat(target); err == nil {
      if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
        return fmt.Errorf("V2Fly target is not a regular directory: %s", target)
      }
      if err := os.Rename(target, backup); err != nil {
        return err
      }
      hadTarget = true
    } else if !os.IsNotExist(err) {
      return err
    }
    if err := os.Rename(next, target); err != nil {
      if hadTarget {
        if restoreErr := os.Rename(backup, target); restoreErr != nil {
          return fmt.Errorf("replace V2Fly directory: %w; restore backup: %v", err, restoreErr)
        }
      }
      return err
    }
    if hadTarget {
      return os.RemoveAll(backup)
    }
    return nil
  }
  // 原子写入 manifest。
  writeV2FlyManifest := func(path string, manifest v2flyManifest) error {
    content, err := json.MarshalIndent(manifest, "", "  ")
    if err != nil {
      return err
    }
    return writeV2FlyFile(path, append(content, '\n'))
  }
  baseDir := filepath.Join(root, "Rules", "data", "v2fly")
  if err := ensureV2FlyDirectory(baseDir); err != nil {
    return categorySummary, categoryWarnings, err
  }
  nextSource, err := os.MkdirTemp(baseDir, ".source-next-")
  if err != nil {
    return categorySummary, categoryWarnings, err
  }
  defer os.RemoveAll(nextSource)
  if err := copyV2FlyDirectory(sourceDir, nextSource); err != nil {
    return categorySummary, categoryWarnings, fmt.Errorf("copy V2Fly source: %w", err)
  }
  targetSource := filepath.Join(baseDir, "source")
  if err := replaceV2FlyDirectory(nextSource, targetSource); err != nil {
    return categorySummary, categoryWarnings, fmt.Errorf("update V2Fly source directory: %w", err)
  }
  manifestPath := filepath.Join(baseDir, "manifest.json")
  previous, err := readV2FlyManifest(manifestPath)
  if err != nil {
    return categorySummary, categoryWarnings, err
  }
  parsedDir := filepath.Join(baseDir, "parsed")
  manifest, report := parseV2FlyCategories(targetSource, parsedDir, previous)
  categorySummary = formatV2FlyCategorySummary(report)
  categoryWarnings = append(categoryWarnings, formatV2FlyCategoryWarnings(report)...)
  if err := writeV2FlyManifest(manifestPath, manifest); err != nil {
    return categorySummary, categoryWarnings, err
  }
  if report.Failed {
    return categorySummary, categoryWarnings, fmt.Errorf("process V2Fly categories: %s", report.Error)
  }
  writeLog(fmt.Sprintf("V2Fly categories: %d source files, %d parsed files", len(manifest.SourceFiles), len(manifest.ParsedFiles)))
  return categorySummary, categoryWarnings, nil
}
