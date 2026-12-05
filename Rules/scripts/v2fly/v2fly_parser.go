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
//  regexp:example\.com -> URL-REGEX,^https?://[^/?#]*example\.com[^/?#]*(?::[0-9]+)?(?:[/?#]|$)
// 5. 输出格式
//  输出统一使用通用规则类型；regexp 会包装为限定 HTTP/HTTPS 主机部分的 URL 正则，不是原样复制。

package v2fly

import (
  "bufio"
  "context"
  "crypto/sha256"
  "encoding/hex"
  "encoding/json"
  "fmt"
  "net/netip"
  "os"
  "os/exec"
  "path/filepath"
  "regexp"
  "sort"
  "strings"
  "time"
  "unicode"

  "golang.org/x/net/idna"
)

// 公共数据结构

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

// 公用基础解析模块

// 在指定目录执行 Git 命令，并返回包含命令输出的错误信息。
func runV2FlyGit(ctx context.Context, dir string, args ...string) error {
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

// 读取单个列表文件，解析规则行和 include 声明。
func parseV2FlyList(path string) (*v2flyList, error) {
  file, err := os.Open(path)
  if err != nil {
    return nil, err
  }
  defer file.Close()

  name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
  list := &v2flyList{name: strings.ToUpper(name)}
  scanner := bufio.NewScanner(file)
  scanner.Buffer(make([]byte, 4096), int(^uint(0)>>1))

  for lineNumber := 1; scanner.Scan(); lineNumber++ {
    line := strings.TrimSpace(scanner.Text())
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

// 解析 V2Fly 规则类型、规则值、属性和归属列表。
func parseV2FlyRule(line string) (v2flyRule, error) {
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
  case "full", "domain", "keyword", "regexp":
  default:
    return v2flyRule{}, fmt.Errorf("unknown V2Fly rule type: %s", kind)
  }
  if value == "" {
    return v2flyRule{}, fmt.Errorf("empty V2Fly rule value")
  }

  rule := v2flyRule{kind: kind, value: value}
  for _, field := range fields[1:] {
    if len(field) < 2 {
      return v2flyRule{}, fmt.Errorf("invalid V2Fly field: %s", field)
    }
    switch field[0] {
    case '@':
      rule.attrs = append(rule.attrs, strings.ToLower(field[1:]))
    case '&':
      rule.affiliations = append(rule.affiliations, strings.ToUpper(field[1:]))
    default:
      return v2flyRule{}, fmt.Errorf("invalid V2Fly field: %s", field)
    }
  }
  sort.Strings(rule.attrs)
  rule.attrs = compactStrings(rule.attrs)
  sort.Strings(rule.affiliations)
  rule.affiliations = compactStrings(rule.affiliations)
  return rule, nil
}

// 解析 include 目标及其属性筛选条件。
func parseV2FlyInclude(line string) (v2flyInclude, error) {
  fields := strings.Fields(strings.TrimSpace(line))
  if len(fields) == 0 {
    return v2flyInclude{}, fmt.Errorf("empty V2Fly include")
  }
  prefix, name, ok := strings.Cut(fields[0], ":")
  if !ok || !strings.EqualFold(prefix, "include") || strings.TrimSpace(name) == "" {
    return v2flyInclude{}, fmt.Errorf("invalid V2Fly include: %s", line)
  }
  include := v2flyInclude{name: strings.ToUpper(strings.TrimSpace(name))}
  for _, field := range fields[1:] {
    if len(field) < 2 || field[0] != '@' {
      return v2flyInclude{}, fmt.Errorf("invalid V2Fly include filter: %s", field)
    }
    attr := strings.ToLower(field[1:])
    if strings.HasPrefix(attr, "-") {
      attr = strings.TrimPrefix(attr, "-")
      if attr == "" {
        return v2flyInclude{}, fmt.Errorf("empty V2Fly excluded attribute")
      }
      include.banAttrs = append(include.banAttrs, attr)
    } else {
      include.mustAttrs = append(include.mustAttrs, attr)
    }
  }
  sort.Strings(include.mustAttrs)
  include.mustAttrs = compactStrings(include.mustAttrs)
  sort.Strings(include.banAttrs)
  include.banAttrs = compactStrings(include.banAttrs)
  return include, nil
}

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

  entries := make(map[string]v2flyRule, len(list.entries))
  for _, entry := range list.entries {
    entries[v2flyEntryKey(entry)] = entry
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
  return list.resolved, nil
}

// 判断规则是否满足 include 声明中的属性条件。
func v2flyMatchesInclude(entry v2flyRule, include v2flyInclude) bool {
  for _, wanted := range include.mustAttrs {
    if !containsString(entry.attrs, wanted) {
      return false
    }
  }
  for _, banned := range include.banAttrs {
    if containsString(entry.attrs, banned) {
      return false
    }
  }
  return true
}

// 判断字符串切片中是否包含指定值。
func containsString(values []string, wanted string) bool {
  for _, value := range values {
    if value == wanted {
      return true
    }
  }
  return false
}

// 共用规则处理模块

// 生成 V2Fly 规则的去重键。
func v2flyRuleKey(rule v2flyRule) string {
  return rule.kind + "\x00" + rule.value + "\x00" + strings.Join(rule.attrs, "\x00")
}

// 生成包含归属信息的解析条目键，避免重复规则覆盖不同分类归属。
func v2flyEntryKey(rule v2flyRule) string {
  return v2flyRuleKey(rule) + "\x00" + strings.Join(rule.affiliations, "\x00")
}

// V2Fly 域名使用与通用规则解析器一致的 IDNA 校验和 ASCII 标准化配置。
var v2flyDomainIDNA = idna.New(
  idna.MapForLookup(),
  idna.StrictDomainName(true),
  idna.ValidateLabels(true),
  idna.BidiRule(),
  idna.Transitional(false),
)

// 校验 V2Fly 域名并转换为标准 ASCII/IDNA 表示。
func normalizeV2FlyDomain(value string) (string, bool) {
  domain := strings.TrimFunc(value, func(r rune) bool {
    return unicode.IsSpace(r) || r >= '\u001c' && r <= '\u001f'
  })
  if domain == "" || strings.ContainsAny(domain, "/\\:*_,") {
    return "", false
  }
  domain = strings.TrimSuffix(domain, ".")
  if domain == "" || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") || strings.Contains(domain, "..") {
    return "", false
  }
  if _, err := netip.ParseAddr(domain); err == nil {
    return "", false
  }
  encoded, err := v2flyDomainIDNA.ToASCII(domain)
  if err != nil {
    return "", false
  }
  originalLabels := strings.Split(domain, ".")
  encodedLabels := strings.Split(encoded, ".")
  if len(originalLabels) == len(encodedLabels) {
    for i, label := range originalLabels {
      if v2flyIsASCII(label) {
        encodedLabels[i] = label
      }
    }
    encoded = strings.Join(encodedLabels, ".")
  }
  if encoded == "" || len(encoded) > 253 {
    return "", false
  }
  for _, label := range strings.Split(encoded, ".") {
    if label == "" || len(label) > 63 {
      return "", false
    }
  }
  if _, err := netip.ParseAddr(encoded); err == nil {
    return "", false
  }
  return encoded, true
}

// 判断字符串是否只包含 ASCII 字符。
func v2flyIsASCII(value string) bool {
  for _, r := range value {
    if r > unicode.MaxASCII {
      return false
    }
  }
  return true
}

// 按指定属性过滤规则，并转换为通用规则格式。
func formatV2FlyRulesWithExcludedAttrs(listName string, entries []v2flyRule, excludedAttrs map[string]bool) ([]string, error) {
  filtered := make([]v2flyRule, 0, len(entries))
  for _, entry := range entries {
    if v2flyHasExcludedAttr(entry, excludedAttrs) {
      continue
    }
    filtered = append(filtered, entry)
  }
  polished := polishV2FlyEntries(filtered)

  rules := make([]string, 0, len(polished))
  seen := make(map[string]bool, len(polished))
  for _, entry := range polished {
    value := strings.TrimSpace(entry.value)
    kind := ""
    switch entry.kind {
    case "full":
      domain, ok := normalizeV2FlyDomain(value)
      if !ok {
        return nil, fmt.Errorf("invalid V2Fly full domain: %s", value)
      }
      kind, value = "DOMAIN", domain
    case "domain":
      domain, ok := normalizeV2FlyDomain(value)
      if !ok {
        return nil, fmt.Errorf("invalid V2Fly domain: %s", value)
      }
      kind, value = "DOMAIN-SUFFIX", domain
    case "keyword":
      value = strings.ToLower(value)
      if value == "" || strings.ContainsAny(value, ",\\") || strings.ContainsAny(value, " \t\r\n") {
        return nil, fmt.Errorf("invalid V2Fly keyword: %s", value)
      }
      kind = "DOMAIN-KEYWORD"
    case "regexp":
      if _, err := regexp.Compile(value); err != nil {
        return nil, fmt.Errorf("invalid V2Fly regular expression %q: %w", value, err)
      }
      kind, value = "URL-REGEX", v2flyDomainRegexToURLRegex(value)
      if _, err := regexp.Compile(value); err != nil {
        return nil, fmt.Errorf("converted V2Fly URL regular expression %q is invalid: %w", value, err)
      }
    default:
      return nil, fmt.Errorf("unsupported V2Fly rule kind: %s", entry.kind)
    }
    rule := kind + "," + value
    if !seen[rule] {
      seen[rule] = true
      rules = append(rules, rule)
    }
  }
  if len(rules) == 0 {
    return nil, fmt.Errorf("V2Fly list %s contains no usable rules", listName)
  }
  sort.Strings(rules)
  return rules, nil
}

// 将仅匹配域名的 V2Fly 正则包装为限定 URL 主机部分的表达式。
func v2flyDomainRegexToURLRegex(pattern string) string {
  startAnchored := strings.HasPrefix(pattern, "^")
  endAnchored := strings.HasSuffix(pattern, "$")
  pattern = strings.TrimPrefix(pattern, "^")
  pattern = strings.TrimSuffix(pattern, "$")

  var result strings.Builder
  result.WriteString("^https?://")
  if !startAnchored {
    result.WriteString("[^/?#]*")
  }
  if strings.Contains(pattern, "|") {
    result.WriteString("(?:")
    result.WriteString(pattern)
    result.WriteString(")")
  } else {
    result.WriteString(pattern)
  }
  if !endAnchored {
    result.WriteString("[^/?#]*")
  }
  result.WriteString("(?::[0-9]+)?(?:[/?#]|$)")
  return result.String()
}

// 去除重复条目及被父级 domain 规则覆盖的冗余条目。
func polishV2FlyEntries(entries []v2flyRule) []v2flyRule {
  parents := make(map[string]bool)
  for _, entry := range entries {
    if entry.kind == "domain" {
      parents[entry.value] = true
    }
  }

  seen := make(map[string]bool, len(entries))
  result := make([]v2flyRule, 0, len(entries))
  for _, entry := range entries {
    key := v2flyRuleKey(entry)
    if seen[key] {
      continue
    }
    seen[key] = true
    if entry.kind != "domain" && entry.kind != "full" {
      result = append(result, entry)
      continue
    }
    parentKey := entry.value
    if entry.kind == "full" {
      parentKey = "." + parentKey
    }
    redundant := false
    for {
      _, parent, ok := strings.Cut(parentKey, ".")
      if !ok {
        break
      }
      parentKey = parent
      if parents[parentKey] {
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

// 检查规则是否包含需要排除的属性。
func v2flyHasExcludedAttr(rule v2flyRule, excluded map[string]bool) bool {
  for _, attr := range rule.attrs {
    if excluded[attr] {
      return true
    }
  }
  return false
}

// 压缩已排序字符串切片中的连续重复项。
func compactStrings(values []string) []string {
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

// 原有 CN → Direct 模块

// ParseV2Fly 浅克隆 V2Fly 仓库并解析 CN 规则列表。
func ParseV2Fly(uri string) ([]string, error) {
  uri = strings.TrimSpace(uri)
  if !strings.HasPrefix(uri, "https://") && !strings.HasPrefix(uri, "http://") {
    return nil, fmt.Errorf("invalid V2Fly repository URI: %q", uri)
  }
  ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
  defer cancel()

  workDir, err := os.MkdirTemp("", "v2fly-parser-")
  if err != nil {
    return nil, err
  }
  defer os.RemoveAll(workDir)

  repositoryDir := filepath.Join(workDir, "repository")
  if err := runV2FlyGit(ctx, "", "clone", "--depth=1", "--filter=blob:none", "--sparse", uri, repositoryDir); err != nil {
    return nil, err
  }
  if err := runV2FlyGit(ctx, repositoryDir, "sparse-checkout", "set", "data"); err != nil {
    return nil, err
  }
  return parseV2FlyData(filepath.Join(repositoryDir, "data"), "CN")
}

// 读取数据目录中的列表，处理归属关系和 include 后生成目标列表。
func parseV2FlyData(dataPath, listName string) ([]string, error) {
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
    return nil, err
  }
  if len(lists) == 0 {
    return nil, fmt.Errorf("V2Fly data directory is empty: %s", dataPath)
  }
  for _, parseError := range parseErrors {
    fmt.Printf("V2Fly unrelated list skipped: %s\n", strings.Join(strings.Fields(parseError), " "))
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
    return nil, err
  }
  return formatV2FlyRules(name, resolved)
}

// 过滤不需要的属性，将 V2Fly 规则映射为通用规则格式并去重排序。
func formatV2FlyRules(listName string, entries []v2flyRule) ([]string, error) {
  return formatV2FlyRulesWithExcludedAttrs(listName, entries, map[string]bool{"ads": true, "!cn": true})
}

// 新增全量分类模块

// 同步官方 data 目录并独立生成所有真实分类的解析文件。
func ProcessV2FlyCategories(uri, root string) error {
  uri = strings.TrimSpace(uri)
  if !strings.HasPrefix(uri, "https://") && !strings.HasPrefix(uri, "http://") {
    return fmt.Errorf("invalid V2Fly repository URI: %q", uri)
  }

  ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
  defer cancel()

  baseDir := filepath.Join(root, "Rules", "data", "v2fly")
  if err := os.MkdirAll(baseDir, 0755); err != nil {
    return err
  }
  workDir, err := os.MkdirTemp(baseDir, ".v2fly-sync-")
  if err != nil {
    return err
  }
  defer os.RemoveAll(workDir)

  repositoryDir := filepath.Join(workDir, "repository")
  if err := runV2FlyGit(ctx, "", "clone", "--depth=1", "--filter=blob:none", "--sparse", uri, repositoryDir); err != nil {
    return fmt.Errorf("sync V2Fly source: %w", err)
  }
  if err := runV2FlyGit(ctx, repositoryDir, "sparse-checkout", "set", "data"); err != nil {
    return fmt.Errorf("select V2Fly data directory: %w", err)
  }

  sourceDir := filepath.Join(repositoryDir, "data")
  if err := validateV2FlySource(sourceDir); err != nil {
    return fmt.Errorf("validate V2Fly source: %w", err)
  }

  nextSource := filepath.Join(workDir, "source")
  if err := copyV2FlyDirectory(sourceDir, nextSource); err != nil {
    return fmt.Errorf("copy V2Fly source: %w", err)
  }
  targetSource := filepath.Join(baseDir, "source")
  if err := replaceV2FlyDirectory(nextSource, targetSource); err != nil {
    return fmt.Errorf("update V2Fly source directory: %w", err)
  }

  manifestPath := filepath.Join(baseDir, "manifest.json")
  previous := readV2FlyManifest(manifestPath)
  parsedDir := filepath.Join(baseDir, "parsed")
  manifest, report := parseV2FlyCategories(targetSource, parsedDir, previous)
  if err := writeV2FlyManifest(manifestPath, manifest); err != nil {
    return err
  }
  reportPath := filepath.Join(root, "Rules", "reports", "v2fly_categories.md")
  if err := os.MkdirAll(filepath.Dir(reportPath), 0755); err != nil {
    return err
  }
  if err := writeV2FlyFile(reportPath, []byte(strings.Join(report, "\n")+"\n")); err != nil {
    return err
  }
  if len(report) > 2 && strings.HasPrefix(report[2], "状态：失败") {
    return fmt.Errorf("process V2Fly categories: %s", strings.Join(report[3:], "; "))
  }

  fmt.Printf("V2Fly categories: %d source files, %d parsed files\n", len(manifest.SourceFiles), len(manifest.ParsedFiles))
  return nil
}

// 检查官方数据目录结构，避免不完整同步覆盖现有数据。
func validateV2FlySource(sourceDir string) error {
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

// 复制官方目录中的普通文件，拒绝符号链接和其他特殊文件。
func copyV2FlyDirectory(source, target string) error {
  if err := os.MkdirAll(target, 0755); err != nil {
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
func replaceV2FlyDirectory(next, target string) error {
  backup := target + ".backup-" + strings.TrimPrefix(filepath.Base(filepath.Dir(next)), ".v2fly-sync-")
  if _, err := os.Lstat(backup); err == nil {
    return fmt.Errorf("V2Fly backup path already exists: %s", backup)
  } else if !os.IsNotExist(err) {
    return err
  }
  hadTarget := false
  if _, err := os.Stat(target); err == nil {
    if err := os.Rename(target, backup); err != nil {
      return err
    }
    hadTarget = true
  } else if !os.IsNotExist(err) {
    return err
  }
  if err := os.Rename(next, target); err != nil {
    if hadTarget {
      _ = os.Rename(backup, target)
    }
    return err
  }
  if hadTarget {
    return os.RemoveAll(backup)
  }
  return nil
}

// 读取上一次成功写入的 manifest；无效或不存在时返回空记录。
func readV2FlyManifest(path string) v2flyManifest {
  manifest := v2flyManifest{
    SourceFiles: map[string]string{},
    ParsedFiles: map[string]string{},
  }
  content, err := os.ReadFile(path)
  if err != nil {
    return manifest
  }
  if err := json.Unmarshal(content, &manifest); err != nil {
    return v2flyManifest{SourceFiles: map[string]string{}, ParsedFiles: map[string]string{}}
  }
  if manifest.SourceFiles == nil {
    manifest.SourceFiles = map[string]string{}
  }
  if manifest.ParsedFiles == nil {
    manifest.ParsedFiles = map[string]string{}
  }
  return manifest
}

// 逐个解析真实官方分类；单个分类失败时保留旧文件并继续处理。
func parseV2FlyCategories(sourceDir, parsedDir string, previous v2flyManifest) (v2flyManifest, []string) {
  manifest := v2flyManifest{
    SourceFiles: map[string]string{},
    ParsedFiles: map[string]string{},
  }
  report := []string{
    "## V2Fly 全量分类处理报告",
    "来源：v2fly/domain-list-community/data",
  }
  lists := make(map[string]*v2flyList)
  categoryErrors := map[string]string{}
  names := []string{}
  categoryNames := map[string]bool{}
  entries, err := os.ReadDir(sourceDir)
  if err != nil {
    report = append(report, "状态：失败", "错误："+err.Error())
    return previous, report
  }
  for _, entry := range entries {
    if !entry.Type().IsRegular() {
      report = append(report, "状态：失败", "错误：发现非普通文件 "+entry.Name())
      return previous, report
    }
    path := filepath.Join(sourceDir, entry.Name())
    content, err := os.ReadFile(path)
    if err != nil {
      report = append(report, "状态：失败", "错误："+err.Error())
      return previous, report
    }
    name := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
    if name == "" || filepath.Base(name) != name {
      report = append(report, "状态：失败", "错误：无效分类名称 "+entry.Name())
      return previous, report
    }
    key := strings.ToUpper(name)
    if categoryNames[key] {
      report = append(report, "状态：失败", "错误：重复分类 "+name)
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
      report = append(report, "状态：失败", "错误：重复分类 "+name)
      return previous, report
    }
    lists[key] = list
  }
  if len(names) == 0 {
    report = append(report, "状态：失败", "错误：官方分类目录为空")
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

  if err := os.MkdirAll(parsedDir, 0755); err != nil {
    report = append(report, "状态：失败", "错误："+err.Error())
    return previous, report
  }
  sort.Strings(names)
  succeeded, failed := 0, 0
  for _, name := range names {
    key := strings.ToUpper(name)
    var resolved []v2flyRule
    var err error
    if parseError, failed := categoryErrors[key]; failed {
      err = fmt.Errorf("%s", parseError)
    } else {
      resolved, err = resolveV2FlyList(key, lists, make(map[string]uint8))
    }
    var rules []string
    if err == nil {
      rules, err = formatV2FlyRulesWithExcludedAttrs(key, resolved, nil)
    }
    outputName := name + ".txt"
    outputPath := filepath.Join(parsedDir, outputName)
    if err == nil {
      content := strings.Join(rules, "\n") + "\n"
      if err = writeV2FlyFile(outputPath, []byte(content)); err == nil {
        manifest.ParsedFiles[outputName] = v2flySHA256([]byte(content))
        succeeded++
        continue
      }
    }
    failed++
    if _, exists := previous.ParsedFiles[outputName]; exists {
      if oldContent, readErr := os.ReadFile(outputPath); readErr == nil {
        manifest.ParsedFiles[outputName] = v2flySHA256(oldContent)
      }
    }
    report = append(report, "- 失败："+name+"；"+strings.Join(strings.Fields(err.Error()), " "))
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
      failed++
      report = append(report, "- 清理失败："+outputName+"；"+strings.Join(strings.Fields(err.Error()), " "))
    }
  }
  report = append([]string{report[0], report[1], fmt.Sprintf("状态：完成；成功 %d 个，失败 %d 个", succeeded, failed)}, append(report[2:], fmt.Sprintf("官方分类：%d 个", len(names)))...)
  return manifest, report
}

// 原子写入分类结果，避免中断时留下不完整文件。
func writeV2FlyFile(path string, content []byte) error {
  old, err := os.ReadFile(path)
  if err == nil && string(old) == string(content) {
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

// 原子写入 manifest。
func writeV2FlyManifest(path string, manifest v2flyManifest) error {
  content, err := json.MarshalIndent(manifest, "", "  ")
  if err != nil {
    return err
  }
  return writeV2FlyFile(path, append(content, '\n'))
}

// 计算文件内容的 SHA-256。
func v2flySHA256(content []byte) string {
  sum := sha256.Sum256(content)
  return hex.EncodeToString(sum[:])
}

// 统一执行 CN 规则解析和 V2Fly 全量分类处理。
func RunV2Fly(uri, root string) ([]string, error) {
  rules, err := ParseV2Fly(uri)
  if err != nil {
    return nil, err
  }

  if err := ProcessV2FlyCategories(uri, root); err != nil {
    reportPath := filepath.Join(root, "Rules", "reports", "v2fly_categories.md")
    report := "## V2Fly 全量分类处理报告\n状态：失败\n错误：" + strings.Join(strings.Fields(err.Error()), " ") + "\n"
    if mkdirErr := os.MkdirAll(filepath.Dir(reportPath), 0755); mkdirErr != nil {
      fmt.Printf("::warning title=V2Fly 分类报告目录创建失败::%s\n", mkdirErr)
    } else if writeErr := writeV2FlyFile(reportPath, []byte(report)); writeErr != nil {
      fmt.Printf("::warning title=V2Fly 分类报告写入失败::%s\n", writeErr)
    }
    fmt.Printf("::warning title=V2Fly 分类处理失败::%s\n", err)
  }

  return rules, nil
}
