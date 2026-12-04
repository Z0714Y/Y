// 文件说明
// 1. 功能目标
//  拉取 V2Fly 规则仓库，解析 data 目录中的列表，并生成指定列表的 Loon 规则。
// 2. 数据来源
//  当前主流程调用 CN 列表；解析器读取仓库列表文件，并处理 include、属性和归属声明。
// 3. 处理流程
//  展开 include、按属性筛选、处理归属关系，过滤 ads 和 !cn 属性，再校验、去重和排序。
// 4. 转换示例
//  domain:example.com -> DOMAIN-SUFFIX,example.com
//  full:example.com -> DOMAIN,example.com
//  keyword:google -> DOMAIN-KEYWORD,google
//  regexp:example\.com -> URL-REGEX,^https?://[^/?#]*example\.com[^/?#]*(?::[0-9]+)?(?:[/?#]|$)
// 5. 输出格式
//  输出统一使用 Loon 规则格式；regexp 会包装为限定 HTTP/HTTPS 主机部分的 URL 正则，不是原样复制。

package v2fly

import (
  "bufio"
  "context"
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
  err := filepath.WalkDir(dataPath, func(path string, entry os.DirEntry, walkErr error) error {
    if walkErr != nil {
      return walkErr
    }
    if entry.IsDir() {
      return nil
    }
    list, err := parseV2FlyList(path)
    if err != nil {
      return err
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
  scanner.Buffer(make([]byte, 4096), 4*1024*1024)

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

// 生成 V2Fly 规则的去重键。
func v2flyRuleKey(rule v2flyRule) string {
  return rule.kind + "\x00" + rule.value + "\x00" + strings.Join(rule.attrs, "\x00")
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
  if strings.HasSuffix(domain, ".") {
    domain = strings.TrimSuffix(domain, ".")
  }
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

// 过滤不需要的属性，将 V2Fly 规则映射为统一格式并去重排序。
func formatV2FlyRules(listName string, entries []v2flyRule) ([]string, error) {
  excludedAttrs := map[string]bool{"ads": true, "!cn": true}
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

// 检查关键字规则值是否符合当前转换所允许的字符范围。
func validV2FlyKeyword(value string) bool {
  if value == "" {
    return false
  }
  for _, char := range value {
    if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '.' || char == '-' {
      continue
    }
    return false
  }
  return true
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
  result.WriteString(pattern)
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
    if entry.kind != "domain" {
      continue
    }
    parents[entry.value] = true
    if len(entry.attrs) > 0 {
      parents[entry.value+"@"+strings.Join(entry.attrs, ",")] = true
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
    if len(entry.attrs) > 0 {
      parentKey += "@" + strings.Join(entry.attrs, ",")
    }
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

// 判断字符串切片中是否包含指定值。
func containsString(values []string, wanted string) bool {
  for _, value := range values {
    if value == wanted {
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
