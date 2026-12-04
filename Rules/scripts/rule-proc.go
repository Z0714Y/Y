// 文件说明：rule-proc.go
// 1. 功能目标
//  读取配置并调度规则源，统一完成规则过滤、合并、去重、排序和文件输出。
// 2. 数据来源
//  以 Rules/scripts/config.json 中启用且被输出项引用的输入源为准。
//  GreatFire、GFWList、V2Fly 使用专用解析器；其他远程规则源交由 custom 子包自动识别格式。
// 3. 处理流程
//  读取上游规则和本地自定义规则，保留自定义分组，并按 Direct、Proxy 输出配置分别处理。
//  上游规则与自定义规则进行覆盖判断、白名单过滤、重复清理和冲突记录。
// 4. 转换示例
//  GreatFire 域名：example.com -> DOMAIN-SUFFIX,example.com
//  GFWList 条目：||example.com^ -> DOMAIN-SUFFIX,example.com
//  V2Fly 条目：domain:example.com -> DOMAIN-SUFFIX,example.com
//  通用规则：HOST-SUFFIX,example.com -> DOMAIN-SUFFIX,example.com
// 5. 输出格式
//  输出使用 Loon 规则格式，例如 DOMAIN,example.com、DOMAIN-SUFFIX,example.com、IP-CIDR,192.0.2.0/24,no-resolve。
//  具体输出路径由 config.json 决定；同时生成规则统计信息和冲突报告。

package main

import (
  "io"
  "encoding/json"
  "fmt"
  "net"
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

  "rules.local/parsers/custom"
  "rules.local/parsers/gfwlist"
  "rules.local/parsers/greatfire"
  "rules.local/parsers/v2fly"
)

// 支持写入最终规则文件的规则类型集合。
var knownTypes = ruleTypeSet("DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "URL-REGEX", "USER-AGENT", "IP-CIDR", "IP-CIDR6", "IP-ASN", "GEOIP")
// 最终规则文件中各规则类型的固定排序优先级。
var typeOrder = map[string]int{"DOMAIN": 0, "DOMAIN-SUFFIX": 1, "DOMAIN-KEYWORD": 2, "DOMAIN-WILDCARD": 3, "URL-REGEX": 4, "USER-AGENT": 5, "IP-CIDR": 6, "IP-CIDR6": 7, "IP-ASN": 8, "GEOIP": 9}
// 匹配规则值开头的连续数字，用于数字分组排序。
var digitPrefix = regexp.MustCompile("^[0-9]+")
// 提取 ASN 编号及其后缀文本，供 IP-ASN 排序使用。
var asnSortPattern = regexp.MustCompile(`(?i)^AS\s*([0-9]+)\s*(.*)$`)
var asnPattern = regexp.MustCompile(`(?i)^AS\s*([0-9]+)$`)
// 使用域名排序规则处理的规则类型。
var domainSortTypes = ruleTypeSet("DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "USER-AGENT")
// 识别被注释掉的规则行，以便保留其规则类型信息。
var commentedRule = regexp.MustCompile(`^#\s*([A-Z-]+)\s*,`)
// 限定来源标识符，避免报告文件路径逃逸。
var sourceTypePattern = regexp.MustCompile("^[a-z][a-z0-9_]*$")
// 将规则类型列表转换为便于查询的集合。
func ruleTypeSet(values ...string) map[string]bool {
  result := make(map[string]bool, len(values))
  for _, value := range values {
    result[value] = true
  }
  return result
}

// 保存数据源或输出项的路径、地址及关联来源配置。
type configArgs struct {
  // 远程数据源地址。
  URI string
  // 本地输入文件或输出文件路径。
  Path string
  // 当前输出项引用的输入源类型。
  Sources []string
}
// 定义一个输入源及其启用状态、分组和读取参数。
type inputConfig struct {
  // 输入源类型，对应 config.json 中的 type。
  Type string
  // 输入源所属的 Direct 或 Proxy 分组。
  Group string
  // 是否启用该输入源。
  Enabled bool
  // 输入源的地址或本地路径参数。
  Args configArgs
}
// 定义一个规则输出项及其启用状态和生成参数。
type outputConfig struct {
  // 输出类型，当前为 direct 或 proxy。
  Type string
  // 是否生成该输出文件。
  Enabled bool
  // 输出路径及关联的输入源。
  Args configArgs
}
// 承载 config.json 中的输入源和输出配置。
type configFile struct {
  Input  []inputConfig
  Output []outputConfig
}
// 保存输入源配置、远程原始文本和本地文件行数据。
type sourceData struct {
  // 当前输入源的配置项。
  Config inputConfig
  // 从本地输入文件读取的文本行。
  Lines []string
  // 读取输入源时发生的错误。
  Error string
}
// 保存解析后的规则，以及供后续过滤使用的白名单。
type parsedSource struct {
  // 转换后的 Loon 规则。
  Rules []string
  // 从来源中提取、用于过滤规则的白名单域名。
  WhitelistDomains []string
  // 从来源中提取、用于过滤规则的白名单 IP 或网段。
  WhitelistIPs []string
}
// 保存数据源的类型、处理状态和规则数量。
type sourceReport struct {
  Type string
  Kind string
  Count int
  Status string
  Error string
}

// 根据输入参数判断来源属于远程数据还是本地文件。
func sourceKind(source inputConfig) string {
  if source.Args.Path != "" {
    return "本地"
  }
  return "远程"
}
// 统一专用解析器的函数签名。
type sourceParser func(sourceData) (parsedSource, error)

// 按来源类型注册三个需要专用解析流程的数据源解析器。
var dedicatedParserRegistry = map[string]sourceParser{
  "greatfire": parseGreatFireSource,
  "gfwlist": parseGFWListSource,
  "v2fly": parseV2FlySource,
}


// 将 GFWList 解析结果转换为主流程使用的统一来源数据。
func parseGFWListSource(source sourceData) (parsedSource, error) {
  content, err := fetchSource(source.Config.Args.URI)
  if err != nil {
    return parsedSource{}, err
  }
  domainBlack, domainWhite, ipBlack, ipWhite := gfwlist.ParseGFWList(content)
  domains := map[string]bool{}
  for _, original := range domainBlack {
    fixed := stripWildcard(original)
    if fixed == "" {
      if strings.Contains(original, "*") {
        fmt.Printf("[WILDCARD] GFWList %s -> (dropped)\n", original)
      }
      continue
    }
    normalized, ok := custom.NormalizeDomain(fixed)
    if !ok {
      fmt.Printf("[INVALID] GFWList domain dropped: %s\n", original)
      continue
    }
    domains["DOMAIN-SUFFIX,"+strings.ToLower(normalized)] = true
  }
  for _, rule := range gfwlist.FormatGFWIPCIDRRules(ipBlack) {
    domains[rule] = true
  }
  result := parsedSource{Rules: make([]string, 0, len(domains)), WhitelistDomains: domainWhite, WhitelistIPs: ipWhite}
  for rule := range domains {
    result.Rules = append(result.Rules, rule)
  }
  return result, nil
}

// 将 GreatFire 解析结果转换为主流程使用的统一来源数据。
func parseGreatFireSource(source sourceData) (parsedSource, error) {
  domains, err := greatfire.ParseGreatFire(source.Config.Args.URI)
  if err != nil {
    return parsedSource{}, err
  }
  result := parsedSource{Rules: make([]string, 0, len(domains))}
  for domain := range domains {
    result.Rules = append(result.Rules, "DOMAIN-SUFFIX,"+domain)
  }
  return result, nil
}

// 将 V2Fly 解析结果转换为主流程使用的统一来源数据。
func parseV2FlySource(source sourceData) (parsedSource, error) {
  rules, err := v2fly.ParseV2Fly(source.Config.Args.URI)
  if err != nil {
    return parsedSource{}, err
  }
  return parsedSource{Rules: rules}, nil
}

// 按来源类型调用专用解析器；未注册专用解析器时自动识别规则格式。
func parseSource(source sourceData) (parsedSource, error) {
  if parser, ok := dedicatedParserRegistry[source.Config.Type]; ok { return parser(source) }
  content, err := fetchSource(source.Config.Args.URI)
  if err != nil { return parsedSource{}, err }
  rules, err := custom.ParseRuleListAuto(content)
  if err != nil { return parsedSource{}, fmt.Errorf("automatic rule format detection failed: %w", err) }
  return parsedSource{Rules: rules}, nil
}
// 保存规则文件中的一个分组，包括标题、注释、规则和来源。
type section struct {
  Header    string
  HasHeader bool
  Rules     []string
  Comments  []string
  Source    string
}
// 记录单条规则及其来源、所在分组、位置和有效性。
type entry struct {
  Rule, Source   string
  Section, Index int
  Valid          bool
}
// 记录规则重复、覆盖、过滤或无效等处理事件。
type event struct{ Type, Rule, Other, Source, OtherSource, Action string }
// 记录一条规则及与之重复或覆盖的关联规则。
type pair struct{ Rule, Cover string }
// 保存单个输出文件从读取到生成所需的完整处理状态。
type dataSet struct {
  Output         outputConfig
  Path           string
  Old            []string
  Sections       []section
  Entries        []entry
  Upstream       []string
  Removed        map[int]bool
  Body           []string
  Events         []event
  WhiteRemoved   []pair
  WhiteConflicts []pair
  UpstreamCount  int
  Active         []string
  SourceReports  []sourceReport
  UpstreamLabel  string
}
// 保存标准化后的 IP 网段及规则选项。
type ipInfo struct {
  Prefix  netip.Prefix
  Options string
}

// 从当前目录向上查找仓库根目录。
func rootDir() (string, error) {
  d, err := os.Getwd()
  if err != nil {
    return "", err
  }
  for {
    if _, e := os.Stat(filepath.Join(d, "Rules", "scripts", "config.json")); e == nil {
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
  if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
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
// 读取文本文件，统一换行符并移除 UTF-8 BOM。
func linesFromFile(path string) ([]string, error) {
  b, e := os.ReadFile(path)
  if e != nil {
    return nil, e
  }
  s := strings.TrimPrefix(string(b), "\ufeff")
  s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
  if s == "" {
    return []string{}, nil
  }
  a := strings.Split(s, "\n")
  if strings.HasSuffix(s, "\n") {
    a = a[:len(a)-1]
  }
  return a, nil
}
// 仅允许 HTTPS；HTTP 仅用于本机回环地址上的模拟测试服务。
func validSourceURL(raw string) bool {
  parsed, err := url.Parse(strings.TrimSpace(raw))
  if err != nil || parsed.Host == "" || parsed.User != nil {
    return false
  }
  host := strings.Trim(parsed.Hostname(), "[]")
  ip := net.ParseIP(host)
  if parsed.Scheme == "https" {
    if strings.EqualFold(host, "localhost") {
      return false
    }
    return ip == nil || !ip.IsLoopback() && !ip.IsPrivate() &&
      !ip.IsLinkLocalUnicast() && !ip.IsUnspecified() && !ip.IsMulticast()
  }
  if parsed.Scheme != "http" {
    return false
  }
  if strings.EqualFold(host, "localhost") {
    return true
  }
  return ip != nil && ip.IsLoopback()
}

// 通过 HTTPS 获取远程规则内容并仅重试临时错误。
func fetchSource(raw string) (string, error) {
  raw = strings.TrimSpace(raw)
  parsed, err := url.Parse(raw)
  if err != nil || !validSourceURL(raw) {
    return "", fmt.Errorf("invalid source URL: %q", raw)
  }

  client := http.Client{
    Timeout: 30 * time.Second,
    CheckRedirect: func(req *http.Request, via []*http.Request) error {
      if !validSourceURL(req.URL.String()) ||
        parsed.Scheme == "https" && req.URL.Scheme != "https" {
        return fmt.Errorf("refusing unsafe source redirect")
      }
      if len(via) >= 5 {
        return fmt.Errorf("too many redirects")
      }
      return nil
    },
  }
  var last error
  for attempt := 0; attempt < 3; attempt++ {
    req, err := http.NewRequest(http.MethodGet, parsed.String(), nil)
    if err != nil {
      return "", err
    }
    req.Header.Set("User-Agent", "Mozilla/5.0")
    req.Header.Set("Accept", "*/*")
    resp, requestErr := client.Do(req)
    if requestErr != nil {
      last = requestErr
    } else if resp.StatusCode != http.StatusOK {
      last = fmt.Errorf("HTTP %d", resp.StatusCode)
      resp.Body.Close()
      if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
        return "", fmt.Errorf("failed to fetch source %s: %w", raw, last)
      }
    } else {
      body, readErr := io.ReadAll(resp.Body)
      closeErr := resp.Body.Close()
      if readErr != nil {
        last = readErr
      } else if closeErr != nil {
        last = closeErr
      } else {
        content := strings.TrimPrefix(string(body), "\ufeff")
        if strings.TrimSpace(content) != "" {
          return content, nil
        }
        last = fmt.Errorf("remote source is empty: %s", raw)
      }
    }
    if attempt < 2 {
      time.Sleep(time.Duration(attempt+1) * time.Second)
    }
  }
  return "", fmt.Errorf("failed to fetch source %s: %w", raw, last)
}
// 读取并校验配置，确定启用的输入源和输出项，并加载本地输入文件。
func loadConfig(root string) (configFile, map[string]sourceData, []outputConfig, error) {
  var cfg configFile
  b, err := os.ReadFile(filepath.Join(root, "Rules/scripts/config.json"))
  if err != nil { return cfg, nil, nil, err }
  if err = json.Unmarshal(b, &cfg); err != nil { return cfg, nil, nil, err }
  if cfg.Input == nil || cfg.Output == nil { return cfg, nil, nil, fmt.Errorf("config.json must contain input and output arrays") }

  inputs := make(map[string]inputConfig, len(cfg.Input))
  for _, in := range cfg.Input {
    if !sourceTypePattern.MatchString(in.Type) { return cfg, nil, nil, fmt.Errorf("invalid input type: %q", in.Type) }
    if _, exists := inputs[in.Type]; exists { return cfg, nil, nil, fmt.Errorf("duplicate input type: %s", in.Type) }
    if in.Group != "" && !strings.EqualFold(in.Group, "direct") && !strings.EqualFold(in.Group, "proxy") {
      return cfg, nil, nil, fmt.Errorf("input %s has invalid group %q", in.Type, in.Group)
    }
    if in.Args.Path != "" && in.Args.URI != "" { return cfg, nil, nil, fmt.Errorf("input %s cannot define both args.path and args.uri", in.Type) }
    inputs[in.Type] = in
  }

  outputs := make([]outputConfig, 0, len(cfg.Output))
  outputTypes, outputPaths, sourceOwners := map[string]bool{}, map[string]bool{}, map[string]string{}
  for _, output := range cfg.Output {
    outType := strings.ToLower(output.Type)
    if strings.TrimSpace(output.Type) == "" || output.Type != strings.TrimSpace(output.Type) || outputTypes[outType] { return cfg, nil, nil, fmt.Errorf("invalid or duplicate output type: %s", output.Type) }
    if outType != "proxy" && outType != "direct" { return cfg, nil, nil, fmt.Errorf("unsupported output type: %s", output.Type) }
    outputTypes[outType] = true
    if strings.TrimSpace(output.Args.Path) == "" || len(output.Args.Sources) == 0 { return cfg, nil, nil, fmt.Errorf("output %s has invalid path or empty sources", output.Type) }
    path, err := safePath(root, output.Args.Path)
    if err != nil { return cfg, nil, nil, err }
    if outputPaths[path] { return cfg, nil, nil, fmt.Errorf("multiple outputs target the same path: %s", path) }
    outputPaths[path] = true
    seen := map[string]bool{}
    for _, sourceType := range output.Args.Sources {
      if seen[sourceType] { return cfg, nil, nil, fmt.Errorf("output %s contains duplicate source: %s", output.Type, sourceType) }
      seen[sourceType] = true
      input, exists := inputs[sourceType]
      if !exists { return cfg, nil, nil, fmt.Errorf("output %s references unknown input: %s", output.Type, sourceType) }
      if owner, exists := sourceOwners[sourceType]; exists {
        return cfg, nil, nil, fmt.Errorf("input %s is assigned to multiple outputs: %s and %s", sourceType, owner, output.Type)
      }
      sourceOwners[sourceType] = output.Type
      if input.Group != "" && !strings.EqualFold(input.Group, output.Type) {
        return cfg, nil, nil, fmt.Errorf("input %s group %s does not match output %s", sourceType, input.Group, output.Type)
      }
    }
    if output.Enabled { outputs = append(outputs, output) }
  }
  for _, in := range cfg.Input {
    if _, exists := sourceOwners[in.Type]; !exists { return cfg, nil, nil, fmt.Errorf("input %s is not assigned to an output source list", in.Type) }
  }

  required := map[string]bool{}
  for _, output := range outputs {
    for _, sourceType := range output.Args.Sources {
      if inputs[sourceType].Enabled { required[sourceType] = true }
    }
  }
  loaded := make(map[string]sourceData, len(required))
  for _, in := range cfg.Input {
    if !required[in.Type] { continue }
    source := sourceData{Config: in}
    if in.Args.Path != "" {
      path, err := safePath(root, in.Args.Path)
      if err != nil { return cfg, nil, nil, err }
      source.Lines, err = linesFromFile(path)
      if err != nil {
        source.Error = fmt.Sprintf("required input file not found: %s: %v", path, err)
      }
    } else {
      uri := strings.TrimSpace(in.Args.URI)
      if !validSourceURL(uri) {
        source.Error = fmt.Sprintf("input %s requires HTTPS or a loopback test URI: %q", in.Type, uri)
      }
    }
    loaded[in.Type] = source
  }
  return cfg, loaded, outputs, nil
}
// 将一条规则拆分为类型和值。
func splitRule(r string) (string, string, bool) {
  i := strings.IndexByte(r, ',')
  if i < 0 {
    return "", "", false
  }
  return strings.TrimSpace(r[:i]), strings.TrimSpace(r[i+1:]), true
}
// 检查规则是否包含已知类型及非空值。
func validRule(r string) bool {
  kind, value, ok := splitRule(r)
  return ok && value != "" && knownTypes[kind]
}
// 提取并标准化 DOMAIN 或 DOMAIN-SUFFIX 规则中的域名。
func domainOf(r string) string {
  k, v, ok := splitRule(r)
  if !ok || (k != "DOMAIN" && k != "DOMAIN-SUFFIX") {
    return ""
  }
  v = strings.ToLower(stripOptions(v))
  v = strings.TrimSuffix(v, ".")
  if v == "" || strings.ContainsAny(v, "*_") {
    return ""
  }
  d, ok := custom.NormalizeDomain(v)
  if !ok {
    return ""
  }
  return strings.ToLower(d)
}
// 移除规则值后的附加选项。
func stripOptions(v string) string {
  if i := strings.IndexByte(v, ','); i >= 0 {
    return strings.TrimSpace(v[:i])
  }
  return strings.TrimSpace(v)
}
// 解析 IP-CIDR/IP-CIDR6 规则，并标准化网段和选项。
func ipOf(r string) (ipInfo, bool) {
  k, v, ok := splitRule(r)
  if !ok || (k != "IP-CIDR" && k != "IP-CIDR6") {
    return ipInfo{}, false
  }
  p := strings.Split(v, ",")
  a := strings.TrimSpace(p[0])
  var n netip.Prefix
  var e error
  if strings.Contains(a, "/") {
    n, e = netip.ParsePrefix(a)
  } else {
    var ip netip.Addr
    ip, e = netip.ParseAddr(a)
    if e == nil {
      bits := 128
      if ip.Is4() {
        bits = 32
      }
      n = netip.PrefixFrom(ip, bits)
    }
  }
  if e != nil {
    return ipInfo{}, false
  }
  n = n.Masked()
  if k == "IP-CIDR" && !n.Addr().Is4() || k == "IP-CIDR6" && !n.Addr().Is6() {
    return ipInfo{}, false
  }
  opts := []string{}
  for _, x := range p[1:] {
    if x = strings.TrimSpace(x); x != "" {
      opts = append(opts, strings.ToLower(x))
    }
  }
  sort.Strings(opts)
  return ipInfo{n, strings.Join(opts, "|")}, true
}
// 生成规则的规范化键，用于识别等价规则。
func canonical(r string) string {
  k, v, ok := splitRule(r)
  if !ok {
    return "raw|" + r
  }
  switch k {
  case "DOMAIN", "DOMAIN-SUFFIX":
    if d := domainOf(r); d != "" {
      return k + "|" + d
    }
  case "DOMAIN-WILDCARD", "GEOIP":
    return k + "|" + strings.ToLower(v)
  case "IP-CIDR", "IP-CIDR6":
    if n, ok := ipOf(r); ok {
      return k + "|" + n.Prefix.String() + "|" + n.Options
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
// 判断域名规则是否被指定后缀覆盖；域名相同时仅精确规则视为被覆盖。
func domainCovered(kind, d, s string) bool {
  if d == s {
    return kind == "DOMAIN"
  }
  return strings.HasSuffix(d, "."+s)
}
// 判断一个 IP 网段是否被另一个网段覆盖，并比较规则选项。
func ipCovered(c, p ipInfo) bool {
  return c.Prefix.Addr().Is4() == p.Prefix.Addr().Is4() && c.Options == p.Options && p.Prefix.Bits() <= c.Prefix.Bits() && p.Prefix.Contains(c.Prefix.Addr())
}
// 按层级生成域名自身及其父级域名。
func ancestors(d string) []string {
  p := strings.Split(d, ".")
  a := []string{}
  for i := range p {
    a = append(a, strings.Join(p[i:], "."))
  }
  return a
}
// 按自然数值顺序比较字符串中的数字段和普通字符。
func naturalLess(a, b string) bool {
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
// 按规则类型及各类型的专用排序条件比较两条规则。
func lessRule(a, b string) bool {
  ka, va, oka := splitRule(a)
  kb, vb, okb := splitRule(b)
  if !oka {
    if okb {
      return true
    }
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
  if !okb {
    return true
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
  if domainSortTypes[ka] {
    a = stripOptions(va)
    b = stripOptions(vb)
    pa := digitPrefix.FindString(a)
    pb := digitPrefix.FindString(b)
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
    return len(strings.Split(a, ".")[0]) < len(strings.Split(b, ".")[0])
  }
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
      if ia.Options != ib.Options {
        return ia.Options < ib.Options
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
  if ka == "IP-ASN" {
    ma := asnSortPattern.FindStringSubmatch(va)
    mb := asnSortPattern.FindStringSubmatch(vb)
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
// 按统一规则顺序稳定排序。
func sortRuleList(a []string) {
  sort.SliceStable(a, func(i, j int) bool { return lessRule(a[i], a[j]) })
}
// 按规则顺序排序，并为相同排序键提供确定性次序。
func sortUpstreamRuleList(a []string) {
  sort.SliceStable(a, func(i, j int) bool {
    if lessRule(a[i], a[j]) {
      return true
    }
    if lessRule(a[j], a[i]) {
      return false
    }
    ai, aj := strings.ToLower(a[i]), strings.ToLower(a[j])
    if ai != aj {
      return ai < aj
    }
    return a[i] < a[j]
  })
}
// 根据注释标题和规则内容恢复输入文件的分组结构。
func parseSections(lines []string, source string) []section {
  out := []section{}
  idx := -1
  for _, line := range lines {
    t := strings.TrimSpace(line)
    m := commentedRule.FindStringSubmatch(t)
    if len(m) > 1 && knownTypes[m[1]] {
      if idx < 0 {
        out = append(out, section{})
        idx = len(out) - 1
      }
      out[idx].Comments = append(out[idx].Comments, strings.TrimRight(line, " \t\r\n"))
      continue
    }
    if strings.HasPrefix(t, "#") {
      out = append(out, section{Header: strings.TrimRight(line, " \t\r\n"), HasHeader: true, Source: source})
      idx = len(out) - 1
    } else if t != "" {
      if idx < 0 {
        out = append(out, section{Source: source})
        idx = len(out) - 1
      }
      out[idx].Rules = append(out[idx].Rules, t)
    }
  }
  for i := range out {
    out[i].Source = source
  }
  return out
}
// 从通配域名中提取可用于后缀判断的固定域名部分。
func stripWildcard(d string) string {
  if !strings.Contains(d, "*") {
    return d
  }
  parts := strings.Split(strings.TrimSpace(d), ".")
  last := -1
  for i, part := range parts {
    if strings.Contains(part, "*") {
      last = i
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
// 将白名单域名和 IP 转换为便于匹配的集合及网段列表。
func makeWhitelist(ds, ips []string) (map[string]bool, []netip.Prefix) {
  domains := map[string]bool{}
  for _, raw := range ds {
    raw = strings.TrimSpace(raw)
    if raw == "" {
      continue
    }
    if strings.HasPrefix(raw, "*.") && !strings.Contains(raw[2:], "*") {
      raw = raw[2:]
    } else if strings.Contains(raw, "*") {
      fmt.Printf("::warning title=白名单通配符::白名单条目 %s 含非标准通配符，已跳过。\n", raw)
      continue
    }
    if d := domainOf("DOMAIN-SUFFIX," + raw); d != "" {
      domains[d] = true
    } else {
      fmt.Printf("::warning title=白名单无效::白名单条目 %s 不是合法域名，已跳过。\n", raw)
    }
  }
  nets := []netip.Prefix{}
  for _, r := range gfwlist.FormatGFWIPCIDRRules(ips) {
    if n, ok := ipOf(r); ok {
      nets = append(nets, n.Prefix)
    }
  }
  sort.Slice(nets, func(i, j int) bool {
    if cmp := nets[i].Addr().Compare(nets[j].Addr()); cmp != 0 {
      return cmp < 0
    }
    return nets[i].Bits() < nets[j].Bits()
  })
  return domains, nets
}
// 根据白名单过滤规则，并记录被移除及未生效的条目。
func filterWhitelist(rules []string, ds map[string]bool, nets []netip.Prefix) ([]string, []pair, []pair) {
  kept := []string{}
  removed := []pair{}
  sortUpstreamRuleList(rules)
  for _, r := range rules {
    k, _, _ := splitRule(r)
    d := domainOf(r)
    if d != "" && (k == "DOMAIN" || k == "DOMAIN-SUFFIX") {
      cover := ""
      for _, a := range ancestors(d) {
        if ds[a] {
          cover = a
          break
        }
      }
      if cover != "" {
        removed = append(removed, pair{r, cover})
        continue
      }
      kept = append(kept, r)
      continue
    }
    if n, ok := ipOf(r); ok {
      cover := ""
      for _, w := range nets {
        if n.Prefix.Addr().Is4() == w.Addr().Is4() && w.Bits() <= n.Prefix.Bits() && w.Contains(n.Prefix.Addr()) {
          cover = w.String()
          break
        }
      }
      if cover != "" {
        removed = append(removed, pair{r, cover})
        continue
      }
    }
    kept = append(kept, r)
  }
  conflicts := []pair{}
  suffix := map[string]string{}
  for _, r := range kept {
    k, _, _ := splitRule(r)
    if k == "DOMAIN-SUFFIX" {
      if d := domainOf(r); d != "" {
        suffix[d] = r
      }
    }
  }
  keys := []string{}
  for d := range ds {
    keys = append(keys, d)
  }
  sort.Strings(keys)
  for _, w := range keys {
    a := ancestors(w)
    for _, p := range a[1:] {
      if r, ok := suffix[p]; ok {
        conflicts = append(conflicts, pair{w, r})
        break
      }
    }
  }
  for _, w := range nets {
    for _, r := range kept {
      if n, ok := ipOf(r); ok && n.Prefix != w && n.Prefix.Addr().Is4() == w.Addr().Is4() && n.Prefix.Bits() <= w.Bits() && n.Prefix.Contains(w.Addr()) {
        conflicts = append(conflicts, pair{w.String(), r})
        break
      }
    }
  }
  return kept, removed, conflicts
}
// 查找能够覆盖指定规则的域名后缀规则。
func suffixCover(r string, suffixes []string) string {
  k, _, _ := splitRule(r)
  d := domainOf(r)
  if d == "" || (k != "DOMAIN" && k != "DOMAIN-SUFFIX") {
    return ""
  }
  matches := []string{}
  for _, s := range suffixes {
    if domainCovered(k, d, s) {
      matches = append(matches, s)
    }
  }
  sort.Slice(matches, func(i, j int) bool {
    if len(matches[i]) != len(matches[j]) {
      return len(matches[i]) < len(matches[j])
    }
    return naturalLess(matches[i], matches[j])
  })
  if len(matches) > 0 {
    return matches[0]
  }
  return ""
}
// 移除上游规则中的重复项和被覆盖项，并记录处理事件。
func reduceUpstream(rules []string, events *[]event) []string {
  sortUpstreamRuleList(rules)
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
  suffixes := []string{}
  for _, r := range uniq {
    if k, _, _ := splitRule(r); k == "DOMAIN-SUFFIX" {
      if d := domainOf(r); d != "" {
        suffixes = append(suffixes, d)
      }
    }
  }
  kept := []string{}
  for _, r := range uniq {
    if s := suffixCover(r, suffixes); s != "" {
      cover := "DOMAIN-SUFFIX," + s
      for _, x := range uniq {
        if k, _, _ := splitRule(x); k == "DOMAIN-SUFFIX" && domainOf(x) == s {
          cover = x
          break
        }
      }
      *events = append(*events, event{"UPSTREAM_COVERED", r, cover, "上游", "上游", "被上游域名后缀规则覆盖，已移除"})
    } else {
      kept = append(kept, r)
    }
  }
  type pairNet struct {
    r string
    n ipInfo
  }
  ns := []pairNet{}
  for _, r := range kept {
    if n, ok := ipOf(r); ok {
      ns = append(ns, pairNet{r, n})
    }
  }
  rm := map[string]bool{}
  for _, child := range ns {
    var best *pairNet
    for i := range ns {
      parent := ns[i]
      if child.r != parent.r && ipCovered(child.n, parent.n) && (child.n.Prefix != parent.n.Prefix || canonical(child.r) != canonical(parent.r)) {
        if best == nil || parent.n.Prefix.Bits() > best.n.Prefix.Bits() {
          copy := parent
          best = &copy
        }
      }
    }
    if best != nil {
      rm[child.r] = true
      *events = append(*events, event{"UPSTREAM_COVERED", child.r, best.r, "上游", "上游", "被上游 IP 网段覆盖，已移除"})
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
// 记录一条规则被移除的原因及其覆盖来源。
func logRemoved(rule, source, reason, cover, coverSource string) {
  fmt.Printf("[%s] custom %s: %s -> %s: %s; custom rule removed.\n", reason, source, rule, coverSource, cover)
}
// 统一处理自定义规则与上游规则的重复、覆盖、白名单过滤和冲突记录。
func deduplicate(d *dataSet) {
  d.Upstream = reduceUpstream(d.Upstream, &d.Events)
  d.UpstreamCount = len(d.Upstream)
  upKeys := map[string]string{}
  suffixes := []string{}
  upNets := []ipInfo{}
  for _, r := range d.Upstream {
    upKeys[canonical(r)] = r
    if k, _, _ := splitRule(r); k == "DOMAIN-SUFFIX" {
      if x := domainOf(r); x != "" {
        suffixes = append(suffixes, x)
      }
    }
    if n, ok := ipOf(r); ok {
      upNets = append(upNets, n)
    }
  }
  rm := map[int]bool{}
  for i, e := range d.Entries {
    if !e.Valid {
      continue
    }
    if c, ok := upKeys[canonical(e.Rule)]; ok {
      logRemoved(e.Rule, e.Source, "DUPLICATE", c, "Upstream")
      d.Events = append(d.Events, event{"DUPLICATE", e.Rule, c, e.Source, "Upstream", "冲突规则已移除，保留覆盖规则或先出现规则"})
      rm[i] = true
      continue
    }
    if s := suffixCover(e.Rule, suffixes); s != "" {
      cover := "DOMAIN-SUFFIX," + s
      for _, x := range d.Upstream {
        if k, _, _ := splitRule(x); k == "DOMAIN-SUFFIX" && domainOf(x) == s {
          cover = x
          break
        }
      }
      logRemoved(e.Rule, e.Source, "COVERED", cover, "Upstream")
      d.Events = append(d.Events, event{"COVERED", e.Rule, cover, e.Source, "Upstream", "冲突规则已移除，保留覆盖规则或先出现规则"})
      rm[i] = true
      continue
    }
    if n, ok := ipOf(e.Rule); ok {
      for _, p := range upNets {
        if ipCovered(n, p) {
          cover := findNetRule(d.Upstream, p)
          logRemoved(e.Rule, e.Source, "COVERED", cover, "Upstream")
          d.Events = append(d.Events, event{"COVERED", e.Rule, cover, e.Source, "Upstream", "冲突规则已移除，保留覆盖规则或先出现规则"})
          rm[i] = true
          break
        }
      }
    }
  }
  suffixEntries := []entry{}
  netEntries := []entry{}
  for i, e := range d.Entries {
    if rm[i] || !e.Valid {
      continue
    }
    if k, _, _ := splitRule(e.Rule); k == "DOMAIN-SUFFIX" && domainOf(e.Rule) != "" {
      suffixEntries = append(suffixEntries, e)
    }
    if _, ok := ipOf(e.Rule); ok {
      netEntries = append(netEntries, e)
    }
  }
  for i, e := range d.Entries {
    if rm[i] || !e.Valid {
      continue
    }
    k, _, _ := splitRule(e.Rule)
    dom := domainOf(e.Rule)
    if dom != "" && (k == "DOMAIN" || k == "DOMAIN-SUFFIX") {
      var best *entry
      bestDomain := ""
      for j := range suffixEntries {
        p := suffixEntries[j]
        pd := domainOf(p.Rule)
        if p.Section == e.Section && p.Index == e.Index {
          continue
        }
        if domainCovered(k, dom, pd) && (best == nil || len(pd) < len(bestDomain) || len(pd) == len(bestDomain) && (p.Section < best.Section || p.Section == best.Section && p.Index < best.Index)) {
          x := p
          best = &x
          bestDomain = pd
        }
      }
      if best != nil {
        logRemoved(e.Rule, e.Source, "COVERED", best.Rule, "custom "+best.Source)
        d.Events = append(d.Events, event{"COVERED", e.Rule, best.Rule, e.Source, "custom " + best.Source, "冲突规则已移除，保留覆盖规则或先出现规则"})
        rm[i] = true
        continue
      }
    }
    if n, ok := ipOf(e.Rule); ok {
      var best *entry
      var bestBits int
      for j := range netEntries {
        p := netEntries[j]
        pn, _ := ipOf(p.Rule)
        if p.Section == e.Section && p.Index == e.Index || n.Prefix == pn.Prefix || !ipCovered(n, pn) {
          continue
        }
        if best == nil || pn.Prefix.Bits() > bestBits || pn.Prefix.Bits() == bestBits && (p.Section < best.Section || p.Section == best.Section && p.Index < best.Index) {
          x := p
          best = &x
          bestBits = pn.Prefix.Bits()
        }
      }
      if best != nil {
        logRemoved(e.Rule, e.Source, "COVERED", best.Rule, "custom "+best.Source)
        d.Events = append(d.Events, event{"COVERED", e.Rule, best.Rule, e.Source, "custom " + best.Source, "冲突规则已移除，保留覆盖规则或先出现规则"})
        rm[i] = true
      }
    }
  }
  seen := map[string]entry{}
  for i, e := range d.Entries {
    if rm[i] || !e.Valid {
      continue
    }
    k := canonical(e.Rule)
    if p, ok := seen[k]; ok {
      logRemoved(e.Rule, e.Source, "DUPLICATE", p.Rule, "custom "+p.Source)
      d.Events = append(d.Events, event{"DUPLICATE", e.Rule, p.Rule, e.Source, "custom " + p.Source, "冲突规则已移除，保留覆盖规则或先出现规则"})
      rm[i] = true
    } else {
      seen[k] = e
    }
  }
  d.Removed = rm
}
// 查找能够覆盖指定 IP 网段的现有规则。
func findNetRule(rules []string, n ipInfo) string {
  for _, r := range rules {
    if x, ok := ipOf(r); ok && x.Prefix == n.Prefix && x.Options == n.Options {
      return r
    }
  }
  return ""
}
// 整理最终输出内容，合并规则分组并完成排序和统计。
func prepareBody(d *dataSet) {
  body := []string{}
  cursor := 0
  for _, s := range d.Sections {
    if s.HasHeader {
      if len(body) > 0 {
        body = append(body, "")
      }
      body = append(body, s.Header)
    }
    body = append(body, s.Comments...)
    bad, good := []string{}, []string{}
    for _, r := range s.Rules {
      if !d.Removed[cursor] {
        if validRule(r) {
          good = append(good, r)
        } else {
          bad = append(bad, r)
        }
      }
      cursor++
    }
    sortRuleList(good)
    body = append(body, bad...)
    body = append(body, good...)
  }
  if len(body) > 0 {
    body = append(body, "")
  }
  body = append(body, "# "+d.UpstreamLabel)
  up := append([]string{}, d.Upstream...)
  sortUpstreamRuleList(up)
  body = append(body, up...)
  d.Body = body
}
// 根据输出配置加载来源、解析规则并构建待输出数据集。
func buildData(root string, output outputConfig, loaded map[string]sourceData) (*dataSet, error) {
  path, err := safePath(root, output.Args.Path)
  if err != nil { return nil, err }
  data := &dataSet{Output: output, Path: path, Removed: map[int]bool{}}
  if old, err := linesFromFile(path); err == nil { data.Old = old } else if !os.IsNotExist(err) { return nil, err }

  upstream := map[string]bool{}
  for _, sourceType := range output.Args.Sources {
    source, ok := loaded[sourceType]
    if !ok { continue }
    if source.Error != "" {
      data.SourceReports = append(data.SourceReports, sourceReport{
        Type: sourceType,
        Kind: sourceKind(source.Config),
        Status: "失败",
        Error: source.Error,
      })
      fmt.Printf("::warning title=数据源读取失败::%s 读取失败，已跳过该来源并继续处理其他来源：%s\n", sourceType, source.Error)
      continue
    }
    if source.Config.Args.Path != "" {
      sections := parseSections(source.Lines, sourceType)
      count := 0
      for _, item := range sections {
        count += len(item.Rules)
      }
      if count == 0 {
        message := "local source contains no rules"
        data.SourceReports = append(data.SourceReports, sourceReport{
          Type: sourceType,
          Kind: "本地",
          Status: "失败",
          Error: message,
        })
        fmt.Printf("::warning title=本地数据源为空::%s 没有可读取的规则，已跳过该来源并继续处理其他来源。\n", sourceType)
        continue
      }
      data.Active = append(data.Active, sourceType)
      data.Sections = append(data.Sections, sections...)
      data.SourceReports = append(data.SourceReports, sourceReport{
        Type: sourceType,
        Kind: "本地",
        Count: count,
        Status: "成功",
      })
      continue
    }
    result, err := parseSource(source)
    if err == nil && len(result.Rules) == 0 {
      err = fmt.Errorf("parser returned no rules")
    }
    if err == nil {
      for index, rule := range result.Rules {
        if !validRule(rule) {
          err = fmt.Errorf("parser returned invalid rule at index %d: %q", index, rule)
          break
        }
      }
    }
    if err != nil {
      data.SourceReports = append(data.SourceReports, sourceReport{
        Type: sourceType,
        Kind: "远程",
        Status: "失败",
        Error: err.Error(),
      })
      fmt.Printf("::warning title=数据源解析失败::%s 解析失败或数据无效，已跳过该来源并继续处理其他来源：%s\n", sourceType, err)
      continue
    }
    data.Active = append(data.Active, sourceType)
    data.SourceReports = append(data.SourceReports, sourceReport{
      Type: sourceType,
      Kind: "远程",
      Count: len(result.Rules),
      Status: "成功",
    })
    if len(result.WhitelistDomains) > 0 || len(result.WhitelistIPs) > 0 {
      whiteDomains, whiteNetworks := makeWhitelist(result.WhitelistDomains, result.WhitelistIPs)
      kept, removed, conflicts := filterWhitelist(result.Rules, whiteDomains, whiteNetworks)
      for _, item := range removed {
        fmt.Printf("[WHITELIST] upstream %s -> whitelist: %s; upstream rule excluded.\n", item.Rule, item.Cover)
      }
      data.WhiteRemoved = append(data.WhiteRemoved, removed...)
      data.WhiteConflicts = append(data.WhiteConflicts, conflicts...)
      result.Rules = kept
    }
    for _, rule := range result.Rules { upstream[rule] = true }
  }
  for rule := range upstream { data.Upstream = append(data.Upstream, rule) }
  for _, section := range data.Sections {
    for _, rule := range section.Rules {
      if !validRule(rule) {
        fmt.Printf("::warning title=无效规则::%s 中的 %q 不是合法的 “类型,值” 格式，已原样置于该分组顶部，不参与排序、去重和统计。\n", sectionName(section), rule)
      }
    }
  }
  for sectionIndex, section := range data.Sections {
    for ruleIndex, rule := range section.Rules {
      data.Entries = append(data.Entries, entry{rule, sectionName(section), sectionIndex, ruleIndex, validRule(rule)})
    }
  }
  labels := []string{}
  defaults := map[string]string{"gfwlist": "GFWList", "greatfire": "GreatFire", "blackmatrix7": "BlackMatrix7", "telegram_cidr": "Telegram CIDR"}
  for _, sourceType := range output.Args.Sources {
    if source, ok := loaded[sourceType]; ok && source.Config.Args.Path == "" {
      label := defaults[sourceType]
      if label == "" {
        label = sourceType
      }
      labels = append(labels, label)
    }
  }
  data.UpstreamLabel = "Upstream"
  if len(labels) > 0 { data.UpstreamLabel = strings.Join(labels, " + ") }
  return data, nil
}
// 确定规则分组的显示名称。
func sectionName(s section) string {
  if s.HasHeader {
    return s.Header
  }
  return "(未分组)"
}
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

// 生成规则文件及统计信息；内容无变化时保留原文件。
func writeOutput(d *dataSet) error {
  name := filepath.Base(d.Path)
  body := append([]string{}, d.Body...)
  counts := map[int]int{}
  for i, e := range d.Entries {
    if e.Valid && !d.Removed[i] {
      counts[e.Section]++
    }
  }
  for i, s := range d.Sections {
    for _, c := range s.Comments {
      if validRule(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(c), "#"))) {
        counts[i]++
      }
    }
  }
  headers := []struct {
    i int
    h string
  }{}
  for i, s := range d.Sections {
    if s.HasHeader {
      headers = append(headers, struct {
        i int
        h string
      }{i, s.Header})
    }
  }
  formatted := []string{}
  cursor := 0
  for _, line := range body {
    if cursor < len(headers) && line == headers[cursor].h {
      h := headers[cursor]
      formatted = append(formatted, fmt.Sprintf("%s  %d条", h.h, counts[h.i]))
      cursor++
    } else if strings.HasPrefix(line, "# ") && !commentedRule.MatchString(line) {
      isHeader := false
      for _, h := range headers {
        if line == h.h {
          isHeader = true
        }
      }
      if !isHeader {
        formatted = append(formatted, fmt.Sprintf("%s  %d条", line, d.UpstreamCount))
      } else {
        formatted = append(formatted, line)
      }
    } else {
      formatted = append(formatted, line)
    }
  }
  body = formatted
  if name == "Direct.txt" {
    x := []string{}
    for _, l := range body {
      if strings.TrimSpace(l) != "GEOIP,CN" {
        x = append(x, l)
      }
    }
    for len(x) > 0 && strings.TrimSpace(x[len(x)-1]) == "" {
      x = x[:len(x)-1]
    }
    body = append(x, "", "GEOIP,CN")
  }
  rules := func(lines []string) []string {
    a := []string{}
    for _, l := range lines {
      l = strings.TrimSpace(l)
      if l != "" && !strings.HasPrefix(l, "#") {
        a = append(a, l)
      }
    }
    return a
  }
  newRules, oldRules := map[string]bool{}, map[string]bool{}
  for _, r := range rules(body) {
    if validRule(r) {
      newRules[r] = true
    }
  }
  for _, r := range rules(d.Old) {
    if validRule(r) {
      oldRules[r] = true
    }
  }
  added, removed := 0, 0
  for r := range newRules {
    if !oldRules[r] {
      added++
    }
  }
  for r := range oldRules {
    if !newRules[r] {
      removed++
    }
  }
  total := -1
  for i, l := range d.Old {
    if strings.HasPrefix(l, "# TOTAL:") {
      total = i
      break
    }
  }
  oldBody := []string{}
  if total >= 0 && total+1 < len(d.Old) {
    oldBody = d.Old[total+2:]
  }
  hasName := false
  for i, l := range d.Old {
    if i < 15 && l == "# NAME: "+name {
      hasName = true
    }
  }
  if strings.Join(oldBody, "\n") == strings.Join(body, "\n") && hasName {
    fmt.Println(name + " unchanged; skip writing.")
    return nil
  }
  typeCounts := map[string]int{}
  for r := range newRules {
    k, _, _ := splitRule(r)
    typeCounts[k]++
  }
  header := []string{"# NAME: " + name, "# AUTHOR: Z0714Y", "# REPO: https://github.com/Z0714Y/Y", "# UPDATED: " + time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05")}
  order := []string{"DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "USER-AGENT", "IP-CIDR", "IP-CIDR6", "IP-ASN", "GEOIP"}
  extra := []string{}
  for k := range typeCounts {
    found := false
    for _, x := range order {
      if x == k {
        found = true
      }
    }
    if !found {
      extra = append(extra, k)
    }
  }
  sort.Strings(extra)
  order = append(order, extra...)
  for _, k := range order {
    if typeCounts[k] > 0 {
      header = append(header, fmt.Sprintf("# %s: %d", k, typeCounts[k]))
    }
  }
  if added > 0 {
    header = append(header, fmt.Sprintf("# ADDED: %d", added))
  }
  if removed > 0 {
    header = append(header, fmt.Sprintf("# REMOVED: %d", removed))
  }
  header = append(header, fmt.Sprintf("# TOTAL: %d", len(newRules)), "")
  content := strings.TrimRight(strings.Join(append(header, body...), "\n"), "\n") + "\n"
  if err := writeAtomicFile(d.Path, []byte(content)); err != nil {
    return err
  }
  fmt.Printf("Output: %s\nAdded rules: %d\nRemoved rules: %d\nTotal unique rules: %d\n", d.Path, added, removed, len(newRules))
  return nil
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

// 汇总各输出文件的冲突和无效规则，生成 Markdown 报告。
func writeReport(root string, ds []*dataSet) error {
  type item struct {
    name string
    e    event
  }
  all := []item{}
  for _, d := range ds {
    name := filepath.Base(d.Path)
    for _, e := range d.Events {
      all = append(all, item{name, e})
    }
    for _, p := range d.WhiteRemoved {
      all = append(all, item{name, event{"WHITELIST_FILTER", p.Rule, p.Cover, "上游", "GFWList 白名单", "被白名单覆盖，已从上游规则中排除"}})
    }
    for _, p := range d.WhiteConflicts {
      all = append(all, item{name, event{"WHITELIST_NOT_EFFECTIVE", p.Rule, p.Cover, "GFWList 白名单", "上游", "白名单条目位于保留的上游父规则之下，无法完全排除"}})
    }
    for _, s := range d.Sections {
      for _, r := range s.Rules {
        if !validRule(r) {
          label := "自定义"
          if s.Source == "custom_proxy" {
            label = "自定义代理"
          }
          if s.Source == "custom_direct" {
            label = "自定义直连"
          }
          all = append(all, item{name, event{"INVALID", r, "分组：" + sectionName(s), label, "", "格式无效；原样保留在分组顶部，不参与排序、去重、覆盖判断和统计"}})
        }
      }
    }
  }
  labels := map[string]string{"Proxy.txt": "Proxy", "Direct.txt": "Direct"}
  types := map[string]string{"DUPLICATE": "完全重复", "COVERED": "自定义规则被覆盖", "UPSTREAM_DUPLICATE": "上游内部重复", "UPSTREAM_COVERED": "上游内部覆盖", "WHITELIST_FILTER": "白名单过滤", "WHITELIST_NOT_EFFECTIVE": "白名单未生效", "INVALID": "格式无效"}
  lines := []string{"## 规则冲突报告", "更新：" + time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05") + "（北京时间）", fmt.Sprintf("总计：%d 项", len(all))}
  for _, d := range ds {
    name := filepath.Base(d.Path)
    selected := []item{}
    count := map[string]int{}
    for _, x := range all {
      if x.name == name {
        selected = append(selected, x)
        count[x.e.Type]++
      }
    }
    label := labels[name]
    if label == "" {
      label = name
    }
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
        code := func(s string) string {
          return "\x60" + strings.ReplaceAll(strings.Join(strings.Fields(s), " "), "\x60", "\\\x60") + "\x60"
        }
        other := strings.Join(strings.Fields(e.Other), " ")
        action := strings.Join(strings.Fields(e.Action), " ")
        if k == "DUPLICATE" || k == "COVERED" {
          if name == "Proxy.txt" {
            action = "该自定义规则已从输出中移除，请从 Rules/data/proxy.txt 删除此规则"
          } else if name == "Direct.txt" {
            action = "该自定义规则已从输出中移除，请从 Rules/data/direct.txt 删除此规则"
          }
        }
        detail := code(e.Rule)
        if k == "INVALID" {
          detail += fmt.Sprintf("（%s；%s；%s）", e.Source, other, action)
        } else {
          detail += " → " + code(other)
          if e.Source != "" {
            detail += "（" + e.Source + "）"
          }
          if action != "" {
            detail += "；" + action
          }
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
        label := labels[x.name]
        if label == "" {
          label = x.name
        }
        rows = append(rows, fmt.Sprintf("- %s：\x60%s\x60 ← \x60%s\x60", label, x.e.Rule, x.e.Other))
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
// 选择来源全部成功的输出；不完整输出保留已有文件。
func selectCompleteDataSets(dataSets []*dataSet) ([]*dataSet, bool) {
  successful := []*dataSet{}
  incomplete := false
  for _, data := range dataSets {
    failed := false
    for _, report := range data.SourceReports {
      if report.Status != "成功" {
        failed = true
        incomplete = true
        break
      }
    }
    if !failed && len(data.Active) > 0 {
      successful = append(successful, data)
    }
  }
  return successful, incomplete
}

// 执行配置加载、数据构建、规则整理、报告生成和文件输出的主流程。
func main() {
  root, e := rootDir()
  if e != nil {
    fatal(e)
  }
  _, loaded, outputs, e := loadConfig(root)
  if e != nil {
    fatal(e)
  }
  if len(outputs) == 0 {
    fmt.Println("No enabled output; nothing to do.")
    return
  }
  prepared := []*dataSet{}
  for _, o := range outputs {
    d, e := buildData(root, o, loaded)
    if e != nil {
      fatal(e)
    }
    if len(d.Active) == 0 {
      if len(d.SourceReports) > 0 {
        prepared = append(prepared, d)
      }
      fmt.Printf("No successful input sources for %s; existing output is left unchanged.\n", o.Type)
      continue
    }
    deduplicate(d)
    prepareBody(d)
    prepared = append(prepared, d)
  }
  if len(prepared) > 0 {
    if e := writeSourceReports(root, prepared); e != nil {
      fatal(e)
    }
  }

  successful, incomplete := selectCompleteDataSets(prepared)
  if incomplete {
    fmt.Println("At least one input source failed; affected outputs and the conflict report are preserved.")
  }
  if len(successful) > 0 {
    if !incomplete {
      if e := writeReport(root, successful); e != nil {
        fatal(e)
      }
    } else {
      fmt.Println("Conflict report unchanged because the current source set is incomplete.")
    }
    for _, d := range successful {
      if e := writeOutput(d); e != nil {
        fatal(e)
      }
    }
  }

  // 全量分类处理独立运行，失败时不影响 Direct 和 Proxy 输出。
  if source, ok := loaded["v2fly"]; ok && source.Config.Enabled && source.Config.Args.URI != "" {
    if err := v2fly.ProcessV2FlyCategories(source.Config.Args.URI, root); err != nil {
      reportPath := filepath.Join(root, "Rules", "reports", "v2fly_categories.md")
      report := "## V2Fly 全量分类处理报告\n状态：失败\n错误：" + strings.Join(strings.Fields(err.Error()), " ") + "\n"
      if old, readErr := os.ReadFile(reportPath); readErr == nil && string(old) == report {
        fmt.Println("V2Fly failure report unchanged; skip writing.")
      } else if readErr != nil && !os.IsNotExist(readErr) {
        fmt.Printf("::warning title=V2Fly 分类报告读取失败::%s\n", readErr)
      } else if writeErr := writeAtomicFile(reportPath, []byte(report)); writeErr != nil {
        fmt.Printf("::warning title=V2Fly 分类报告写入失败::%s\n", writeErr)
      }
      fmt.Printf("::warning title=V2Fly 分类处理失败::%s\n", err)
    }
  }
}
// 输出错误信息并以失败状态终止程序。
func fatal(e error) { fmt.Fprintln(os.Stderr, e); os.Exit(1) }
