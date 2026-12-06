// 文件说明：rule-proc.go
// 1. 功能目标
//  读取配置并调度规则源，统一完成规则过滤、合并、去重、排序和文件输出。
// 2. 数据来源
//  以 Rules/scripts/config.json 中启用且被输出项引用的输入源为准。
//  GreatFire、GFWList、V2Fly 使用专用解析器；其他远程规则源交由 custom_parser.go 自动识别格式。
// 3. 处理流程
//  读取上游规则和本地自定义规则，保留自定义分组，并按 Direct、Proxy 输出配置分别处理。
//  上游规则与自定义规则进行覆盖判断、白名单过滤、重复清理和冲突记录。
// 4. 转换示例
//  GreatFire 域名：example.com -> DOMAIN-SUFFIX,example.com
//  GFWList 条目：||example.com^ -> DOMAIN-SUFFIX,example.com
//  V2Fly 条目：domain:example.com -> DOMAIN-SUFFIX,example.com
//  通用规则：HOST-SUFFIX,example.com -> DOMAIN-SUFFIX,example.com
// 5. 输出格式
//  输出统一使用 类型,值 两字段格式，例如 DOMAIN,example.com、DOMAIN-SUFFIX,example.com、IP-CIDR,192.0.2.0/24。
//  具体输出路径由 config.json 决定；同时生成规则统计信息和冲突报告。

package main

import (
  "bytes"
  "context"
  "encoding/json"
  "fmt"
  "io"
  "net"
  "net/http"
  "net/netip"
  "net/url"
  "os"
  "path/filepath"
  "regexp"
  "sort"
  "strings"
  "time"
  "unicode"
  "unicode/utf8"
)

// ------ 公共定义 ------
// 支持写入最终规则文件的规则类型集合。
var knownTypes = ruleTypeSet("DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "USER-AGENT", "IP-CIDR", "IP-CIDR6", "IP-ASN", "GEOIP")
// 专用域名解析器允许输出的通用规则类型。
// 最终规则文件中各规则类型的固定排序优先级。
// 匹配规则值开头的连续数字，用于数字分组排序。
// 提取 ASN 编号及其后缀文本，供 IP-ASN 排序使用。
var asnPattern = regexp.MustCompile(`(?i)^AS\s*([0-9]+)$`)
// 使用域名排序规则处理的规则类型。
// 识别被注释掉的规则行，以便保留其规则类型信息。
// 限定来源标识符，避免报告文件路径逃逸。
// 将规则类型列表转换为便于查询的集合。
func ruleTypeSet(values ...string) map[string]bool {
  result := make(map[string]bool, len(values))
  for _, value := range values {
    result[value] = true
  }
  return result
}

// 保存数据源的远程地址或本地文件路径。
type configArgs struct {
  // 远程数据源地址。
  URI string
  // 本地输入文件路径。
  Path string
}
// 定义一个输入源及其解析器、输出目标和读取参数。
type inputConfig struct {
  // 数据源唯一名称。
  Name string
  // 对应的 Go 解析器文件名。
  Parser string
  // 所属输出项名称。
  Output string
  // 是否启用该数据源。
  Enabled bool
  // 数据源地址或本地路径参数。
  Args configArgs
}
// 定义一个输出项及其生成路径和启用状态。
type outputConfig struct {
  // 输出项唯一名称。
  Name string
  // 生成文件路径。
  Path string
  // 是否生成该输出文件。
  Enabled bool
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
  // 输入源在配置文件中的顺序。
  Order int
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

// 统一专用解析器的函数签名。
type sourceParser func(sourceData, string) (parsedSource, error)

// 保存规则文件中的一个分组，包括标题、注释、规则和来源。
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
  OrderedEntries []entry
  Upstream       []string
  Removed        map[int]bool
  Body           []string
  Events         []event
  WhiteRemoved   []pair
  WhiteConflicts []pair
  Active         []string
  SourceReports  []sourceReport
  SourceSections map[string][]int
  SourceTypes    map[string]string
}
// 保存标准化后的 IP 网段。
type ipInfo struct {
  Prefix netip.Prefix
}

var sharedAddressRange = netip.MustParsePrefix("100.64.0.0/10")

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
    if ip != nil {
      address, err := netip.ParseAddr(host)
      if err != nil || sharedAddressRange.Contains(address.Unmap()) {
        return false
      }
    }
    return ip == nil || !ip.IsLoopback() && !ip.IsPrivate() &&
      !ip.IsLinkLocalUnicast() && !ip.IsLinkLocalMulticast() &&
      !ip.IsUnspecified() && !ip.IsMulticast()
  }
  if parsed.Scheme != "http" {
    return false
  }
  if strings.EqualFold(host, "localhost") {
    return true
  }
  return ip != nil && ip.IsLoopback()
}



// 创建使用受限 DNS 解析和 IP 固定的 HTTP 传输层。
func safeHTTPTransport() *http.Transport {
  // 解析并固定远程主机 IP，阻止 DNS 将请求重定向到内网地址。
  safeDialContext := func(ctx context.Context, network, address string) (net.Conn, error) {
    host, port, err := net.SplitHostPort(address)
    if err != nil {
      return nil, err
    }
    literal := net.ParseIP(host)
    loopbackHost := strings.EqualFold(host, "localhost") || literal != nil && literal.IsLoopback()
    var addresses []net.IPAddr
    if literal != nil {
      addresses = []net.IPAddr{{IP: literal}}
    } else {
      addresses, err = net.DefaultResolver.LookupIPAddr(ctx, host)
      if err != nil {
        return nil, err
      }
    }
    if len(addresses) == 0 {
      return nil, fmt.Errorf("host has no IP addresses: %s", host)
    }
    for _, address := range addresses {
      ip := address.IP
      parsedIP, validIP := netip.AddrFromSlice(ip)
      if !validIP || sharedAddressRange.Contains(parsedIP.Unmap()) ||
        ip.IsPrivate() ||
        ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
        ip.IsUnspecified() || ip.IsMulticast() ||
        loopbackHost && !ip.IsLoopback() ||
        !loopbackHost && (!ip.IsGlobalUnicast() || ip.IsLoopback()) {
        return nil, fmt.Errorf("host resolves to a disallowed IP address: %s", ip)
      }
    }
    dialer := net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
    var last error
    for _, address := range addresses {
      conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(address.IP.String(), port))
      if dialErr == nil {
        return conn, nil
      }
      last = dialErr
    }
    return nil, last
  }

  transport := http.DefaultTransport.(*http.Transport).Clone()
  transport.Proxy = nil
  transport.DialContext = safeDialContext
  return transport
}

// 通过 HTTPS 获取远程规则内容并仅重试临时错误。
func fetchSource(raw string) (string, error) {
  raw = strings.TrimSpace(raw)
  parsed, err := url.Parse(raw)
  if err != nil || !validSourceURL(raw) {
    return "", fmt.Errorf("invalid source URL: %q", raw)
  }

  client := http.Client{
    Transport: safeHTTPTransport(),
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
      body, readErr := io.ReadAll(io.LimitReader(resp.Body, (64<<20)+1))
      closeErr := resp.Body.Close()
      if readErr == nil && len(body) > 64<<20 {
        return "", fmt.Errorf("remote source exceeds 64 MiB limit: %s", raw)
      }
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

// 将一条规则拆分为类型和值。
func splitRule(r string) (string, string, bool) {
  i := strings.IndexByte(r, ',')
  if i < 0 {
    return "", "", false
  }
  return strings.TrimSpace(r[:i]), strings.TrimSpace(r[i+1:]), true
}

// 检查规则类型、规则值及统一输出格式是否有效。
func validRule(r string) bool {
  kind, _, ok := splitRule(r)
  if !ok || !knownTypes[kind] {
    return false
  }
  normalized, err := ParseRuleListAuto(strings.TrimSpace(r))
  return err == nil && len(normalized) == 1 && normalized[0] == strings.TrimSpace(r)
}

// 提取并标准化 DOMAIN 或 DOMAIN-SUFFIX 规则中的域名。
func domainOf(r string) string {
  k, v, ok := splitRule(r)
  if !ok || (k != "DOMAIN" && k != "DOMAIN-SUFFIX") {
    return ""
  }
  v = strings.ToLower(v)
  v = strings.TrimSuffix(v, ".")
  if v == "" || strings.ContainsAny(v, "*_") {
    return ""
  }
  d, ok := NormalizeDomain(v)
  if !ok {
    return ""
  }
  return strings.ToLower(d)
}

// 解析 IP-CIDR/IP-CIDR6 规则，并标准化网段。
func ipOf(rule string) (ipInfo, bool) {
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

// 判断域名规则是否被指定后缀覆盖；域名相同时仅精确规则视为被覆盖。
func domainCovered(kind, d, s string) bool {
  if d == s {
    return kind == "DOMAIN"
  }
  return strings.HasSuffix(d, "."+s)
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

// ------ 配置加载模块 ------
// loadConfig 读取配置并校验输入、输出来源。
func loadConfig(root string) (configFile, map[string]sourceData, []outputConfig, error) {
  sourceTypePattern := regexp.MustCompile("^[a-z][a-z0-9_]*$")

  // 按指定上限读取文件，避免不受控的内存分配。
  readLimitedFile := func(path string, limit int64) ([]byte, error) {
    file, err := os.Open(path)
    if err != nil {
      return nil, err
    }
    content, readErr := io.ReadAll(io.LimitReader(file, limit+1))
    closeErr := file.Close()
    if readErr != nil {
      return nil, readErr
    }
    if closeErr != nil {
      return nil, closeErr
    }
    if int64(len(content)) > limit {
      return nil, fmt.Errorf("file exceeds %d-byte limit: %s", limit, path)
    }
    return content, nil
  }

  // 读取文本文件，统一换行符并移除 UTF-8 BOM。
  linesFromFile := func(path string) ([]string, error) {
    b, err := readLimitedFile(path, 64<<20)
    if err != nil {
      return nil, err
    }
    if !utf8.Valid(b) {
      return nil, fmt.Errorf("file is not valid UTF-8: %s", path)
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

  var cfg configFile
  b, err := readLimitedFile(filepath.Join(root, "Rules/scripts/config.json"), 1<<20)
  if err != nil {
    return cfg, nil, nil, err
  }
  decoder := json.NewDecoder(bytes.NewReader(b))
  decoder.DisallowUnknownFields()
  if err = decoder.Decode(&cfg); err != nil {
    return cfg, nil, nil, err
  }
  if err = decoder.Decode(new(any)); err != io.EOF {
    if err == nil {
      err = fmt.Errorf("config.json contains multiple JSON values")
    }
    return cfg, nil, nil, err
  }
  if cfg.Input == nil || cfg.Output == nil {
    return cfg, nil, nil, fmt.Errorf("config.json must contain input and output arrays")
  }

  outputsByName := make(map[string]outputConfig, len(cfg.Output))
  outputPaths := make(map[string]bool, len(cfg.Output))
  outputs := make([]outputConfig, 0, len(cfg.Output))
  for _, output := range cfg.Output {
    if !sourceTypePattern.MatchString(output.Name) {
      return cfg, nil, nil, fmt.Errorf("invalid output name: %q", output.Name)
    }
    if _, exists := outputsByName[output.Name]; exists {
      return cfg, nil, nil, fmt.Errorf("duplicate output name: %s", output.Name)
    }
    path, err := safePath(root, output.Path)
    if err != nil {
      return cfg, nil, nil, err
    }
    if outputPaths[path] {
      return cfg, nil, nil, fmt.Errorf("multiple outputs target the same path: %s", path)
    }
    outputPaths[path] = true
    outputsByName[output.Name] = output
    if output.Enabled {
      outputs = append(outputs, output)
    }
  }

  inputNames := make(map[string]bool, len(cfg.Input))
  inputPaths := make(map[string]bool, len(cfg.Input))
  for _, in := range cfg.Input {
    if !sourceTypePattern.MatchString(in.Name) {
      return cfg, nil, nil, fmt.Errorf("invalid input name: %q", in.Name)
    }
    if inputNames[in.Name] {
      return cfg, nil, nil, fmt.Errorf("duplicate input name: %s", in.Name)
    }
    inputNames[in.Name] = true
    if strings.TrimSpace(in.Parser) == "" {
      return cfg, nil, nil, fmt.Errorf("input %s must define a parser", in.Name)
    }
    if _, exists := outputsByName[in.Output]; !exists {
      return cfg, nil, nil, fmt.Errorf("input %s references unknown output: %s", in.Name, in.Output)
    }
    if (in.Args.Path == "") == (in.Args.URI == "") {
      return cfg, nil, nil, fmt.Errorf("input %s must define exactly one of args.path or args.uri", in.Name)
    }
    if in.Args.Path != "" {
      path, err := safePath(root, in.Args.Path)
      if err != nil {
        return cfg, nil, nil, err
      }
      inputPaths[path] = true
    }
  }
  configPath, err := safePath(root, "Rules/scripts/config.json")
  if err != nil {
    return cfg, nil, nil, err
  }
  protectedDirs := make([]string, 0, 3)
  for _, relative := range []string{"Rules/scripts", "Rules/reports", "Rules/data/v2fly"} {
    protected, err := safePath(root, relative)
    if err != nil {
      return cfg, nil, nil, err
    }
    protectedDirs = append(protectedDirs, protected)
  }
  for path := range outputPaths {
    if inputPaths[path] || path == configPath {
      return cfg, nil, nil, fmt.Errorf("output path conflicts with an input or configuration file: %s", path)
    }
    for _, protected := range protectedDirs {
      relative, err := filepath.Rel(protected, path)
      if err == nil && (relative == "." || relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator))) {
        return cfg, nil, nil, fmt.Errorf("output path targets a protected directory: %s", path)
      }
    }
  }

  required := map[string]bool{}
  for _, in := range cfg.Input {
    output, exists := outputsByName[in.Output]
    if in.Enabled && exists && output.Enabled {
      required[in.Name] = true
    }
  }

  loaded := make(map[string]sourceData, len(required))
  for index, in := range cfg.Input {
    if !required[in.Name] {
      continue
    }
    source := sourceData{Config: in, Order: index}
    if in.Args.Path != "" {
      path, err := safePath(root, in.Args.Path)
      if err != nil {
        return cfg, nil, nil, err
      }
      source.Lines, err = linesFromFile(path)
      if err != nil {
        source.Error = fmt.Sprintf("required input file not found: %s: %v", path, err)
      }
    } else {
      uri := strings.TrimSpace(in.Args.URI)
      if !validSourceURL(uri) {
        source.Error = fmt.Sprintf("input %s requires HTTPS or a loopback test URI: %q", in.Name, uri)
      }
    }
    loaded[in.Name] = source
  }

  return cfg, loaded, outputs, nil
}

// ------ 数据构建模块 ------
// buildData 加载指定输出的来源并构建规则数据集。
func buildData(root string, output outputConfig, loaded map[string]sourceData) (*dataSet, error) {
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

  // 模块一：处理来源类型和本地规则分组
  sourceKind := func(source inputConfig) string {
    if source.Args.Path != "" {
      return "本地"
    }
    return "远程"
  }
  parseSections := func(lines []string) []section {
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
  sectionName := func(s section) string {
    if s.HasHeader {
      return s.Header
    }
    return "(未分组)"
  }

  // 模块二：注册并调度来源解析器
  parserRegistry := map[string]sourceParser{
    "custom_parser.go": parseCustomSource,
    "greatfire_parser.go": parseGreatFireSource,
    "gfwlist_parser.go": parseGFWListSource,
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
  validateRules := func(source sourceData, rules []string) ([]string, map[string]int, error) {
    filtered := make([]string, 0, len(rules))
    skipped := map[string]int{}
    for index, rule := range rules {
      if !validRule(rule) {
        return nil, skipped, fmt.Errorf("parser returned invalid rule at index %d: %q", index, rule)
      }
      kind, _, _ := splitRule(rule)
      if source.Config.Parser != "custom_parser.go" && !dedicatedRuleTypes[kind] {
        skipped[kind]++
        continue
      }
      filtered = append(filtered, rule)
    }
    return filtered, skipped, nil
  }

  // 模块四：执行白名单过滤并记录冲突
  filterRules := func(rules, whitelistDomains, whitelistIPs []string) ([]string, []pair, []pair) {
    // 步骤一：标准化白名单
    domains := map[string]bool{}
    for _, raw := range whitelistDomains {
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
      if domain := domainOf("DOMAIN-SUFFIX," + raw); domain != "" {
        domains[domain] = true
      } else {
        fmt.Printf("::warning title=白名单无效::白名单条目 %s 不是合法域名，已跳过。\n", raw)
      }
    }
    networks := []netip.Prefix{}
    for _, raw := range whitelistIPs {
      raw = strings.TrimSpace(raw)
      if raw == "" {
        continue
      }
      if prefix, err := netip.ParsePrefix(raw); err == nil && prefix.IsValid() {
        networks = append(networks, prefix.Masked())
        continue
      }
      if address, err := netip.ParseAddr(raw); err == nil && address.IsValid() {
        networks = append(networks, netip.PrefixFrom(address, address.BitLen()))
        continue
      }
      fmt.Printf("::warning title=白名单 IP 无效::白名单条目 %s 不是合法 IP 或网段，已跳过。\n", raw)
    }
    sort.Slice(networks, func(i, j int) bool {
      if cmp := networks[i].Addr().Compare(networks[j].Addr()); cmp != 0 {
        return cmp < 0
      }
      return networks[i].Bits() < networks[j].Bits()
    })

    // 步骤二：过滤白名单覆盖的规则
    kept := []string{}
    removed := []pair{}
    sortRules(rules)
    for _, rule := range rules {
      kind, _, _ := splitRule(rule)
      domain := domainOf(rule)
      if domain != "" && (kind == "DOMAIN" || kind == "DOMAIN-SUFFIX") {
        cover := ""
        for _, ancestor := range ancestors(domain) {
          if domains[ancestor] {
            cover = ancestor
            break
          }
        }
        if cover != "" {
          removed = append(removed, pair{rule, cover})
          continue
        }
        kept = append(kept, rule)
        continue
      }
      if network, ok := ipOf(rule); ok {
        cover := ""
        for _, whitelist := range networks {
          if network.Prefix.Addr().Is4() == whitelist.Addr().Is4() &&
            whitelist.Bits() <= network.Prefix.Bits() &&
            whitelist.Contains(network.Prefix.Addr()) {
            cover = whitelist.String()
            break
          }
        }
        if cover != "" {
          removed = append(removed, pair{rule, cover})
          continue
        }
      }
      kept = append(kept, rule)
    }

    // 步骤三：记录域名白名单与保留规则的冲突
    conflicts := []pair{}
    suffixRules := map[string]string{}
    for _, rule := range kept {
      kind, _, _ := splitRule(rule)
      if kind == "DOMAIN-SUFFIX" {
        if domain := domainOf(rule); domain != "" {
          suffixRules[domain] = rule
        }
      }
    }
    domainKeys := []string{}
    for domain := range domains {
      domainKeys = append(domainKeys, domain)
    }
    sort.Strings(domainKeys)
    for _, whitelist := range domainKeys {
      for _, parent := range ancestors(whitelist)[1:] {
        if rule, exists := suffixRules[parent]; exists {
          conflicts = append(conflicts, pair{whitelist, rule})
          break
        }
      }
    }

    // 步骤四：记录 IP 白名单与保留网段的冲突
    for _, whitelist := range networks {
      for _, rule := range kept {
        if network, ok := ipOf(rule); ok &&
          network.Prefix != whitelist &&
          network.Prefix.Addr().Is4() == whitelist.Addr().Is4() &&
          network.Prefix.Bits() <= whitelist.Bits() &&
          network.Prefix.Contains(whitelist.Addr()) {
          conflicts = append(conflicts, pair{whitelist.String(), rule})
          break
        }
      }
    }
    return kept, removed, conflicts
  }
  if old, err := linesFromFile(path); err == nil { data.Old = old } else if !os.IsNotExist(err) { return nil, err }

  upstream := map[string]bool{}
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
      sections := parseSections(source.Lines)
      invalidRules := []string{}
      for sectionIndex := range sections {
        for ruleIndex, rule := range sections[sectionIndex].Rules {
          normalized, parseErr := ParseRuleListAuto(rule)
          if parseErr != nil || len(normalized) != 1 {
            if parseErr == nil {
              parseErr = fmt.Errorf("expected exactly one normalized rule, got %d", len(normalized))
            }
            invalidRules = append(invalidRules, fmt.Sprintf("%q: %v", rule, parseErr))
            continue
          }
          sections[sectionIndex].Rules[ruleIndex] = normalized[0]
        }
      }
      if len(invalidRules) > 0 {
        message := fmt.Sprintf("local source contains %d invalid rules: %s", len(invalidRules), strings.Join(invalidRules, "; "))
        data.SourceReports = append(data.SourceReports, sourceReport{
          Type: sourceType,
          Kind: "本地",
          Status: "失败",
          Error: message,
        })
        fmt.Printf("::warning title=本地规则规范化失败::%s 包含无法解析的规则，已跳过整个来源：%s\n", sourceType, message)
        continue
      }
      count := 0
      for _, section := range sections {
        count += len(section.Rules)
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
      data.SourceReports = append(data.SourceReports, sourceReport{
        Type: sourceType,
        Kind: "本地",
        Count: count,
        Status: "成功",
      })
      continue
    }
    result, err := parseSource(source)
    if err == nil {
      result.Rules, skipped, err := validateRules(source, result.Rules)
      if len(skipped) > 0 {
        total, details := formatSkippedRuleCounts(skipped)
        fmt.Printf("::warning title=跳过不支持的规则类型::%s 跳过 %d 条不支持的规则：%s\n", sourceType, total, details)
      }
    }
    if err == nil && len(result.Rules) == 0 {
      err = fmt.Errorf("parser returned no supported rules")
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
      kept, removed, conflicts := filterRules(result.Rules, result.WhitelistDomains, result.WhitelistIPs)
      for _, item := range removed {
        fmt.Printf("[WHITELIST] upstream %s -> whitelist: %s; upstream rule excluded.\n", item.Rule, item.Cover)
      }
      data.WhiteRemoved = append(data.WhiteRemoved, removed...)
      data.WhiteConflicts = append(data.WhiteConflicts, conflicts...)
      result.Rules = kept
    }
    for ruleIndex, rule := range result.Rules {
      upstream[rule] = true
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
    upstream["GEOIP,CN"] = true
    data.OrderedEntries = append(data.OrderedEntries, entry{
      Rule: "GEOIP,CN",
      Source: "系统",
      Section: nextSection,
      Index: 0,
    })
  }
  for rule := range upstream { data.Upstream = append(data.Upstream, rule) }
  for sectionIndex, section := range data.Sections {
    for ruleIndex, rule := range section.Rules {
      data.Entries = append(data.Entries, entry{rule, sectionName(section), sectionIndex, ruleIndex})
    }
  }
  return data, nil
}

// ------ 规则排序模块 ------
// sortRules 按规则类型和规则内容进行自然数值稳定排序。
func sortRules(rules []string) {
  typeOrder := map[string]int{"DOMAIN": 0, "DOMAIN-SUFFIX": 1, "DOMAIN-KEYWORD": 2, "DOMAIN-WILDCARD": 3, "USER-AGENT": 4, "IP-CIDR": 5, "IP-CIDR6": 6, "IP-ASN": 7, "GEOIP": 8}
  digitPrefix := regexp.MustCompile("^[0-9]+")
  asnSortPattern := regexp.MustCompile(`(?i)^AS\s*([0-9]+)\s*(.*)$`)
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
    // 模块三：域名规则排序
    if domainSortTypes[ka] {
      a, b = va, vb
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

// ------ 规则去重模块 ------
// deduplicate 处理重复规则、覆盖规则并记录冲突。
func deduplicate(d *dataSet) {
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
    fmt.Printf("[%s] custom %s: %s -> %s: %s; custom rule removed.\n", reason, source, rule, coverSource, cover)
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

  // remoteSourceForRule 返回远程规则所属的数据源名称。
  remoteSourceForRule := func(entries []entry, rule string) string {
    for _, item := range entries {
      if item.Rule == rule {
        return item.Source
      }
    }
    return "远程"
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

  remoteEntries := []entry{}
  for _, group := range groups {
    groupEvents := []event{}
    rules := reduceUpstream(group.rules, &groupEvents)
    for _, item := range groupEvents {
      item.Source = group.name
      item.OtherSource = group.name
      d.Events = append(d.Events, item)
    }

    suffixes := map[string]string{}
    networkRules := map[string]string{}
    keys := map[string]string{}
    for _, item := range remoteEntries {
      keys[canonical(item.Rule)] = item.Rule
      if kind, _, _ := splitRule(item.Rule); kind == "DOMAIN-SUFFIX" {
        if domain := domainOf(item.Rule); domain != "" {
          suffixes[domain] = item.Rule
        }
      }
      if network, ok := ipOf(item.Rule); ok {
        networkRules[network.Prefix.String()] = item.Rule
      }
    }
    for _, rule := range rules {
      if cover, exists := keys[canonical(rule)]; exists {
        d.Events = append(d.Events, event{"UPSTREAM_DUPLICATE", rule, cover, group.name, remoteSourceForRule(remoteEntries, cover), "与较早远程来源重复，已移除"})
        continue
      }
      if cover := suffixCoverRule(rule, suffixes); cover != "" {
        d.Events = append(d.Events, event{"UPSTREAM_COVERED", rule, cover, group.name, remoteSourceForRule(remoteEntries, cover), "被较早远程来源的域名后缀规则覆盖，已移除"})
        continue
      }
      if network, ok := ipOf(rule); ok {
        cover := ""
        for bits := network.Prefix.Bits() - 1; bits >= 0; bits-- {
          parent := netip.PrefixFrom(network.Prefix.Addr(), bits).Masked()
          if networkRules[parent.String()] != "" {
            cover = networkRules[parent.String()]
            break
          }
        }
        if cover != "" {
          d.Events = append(d.Events, event{"UPSTREAM_COVERED", rule, cover, group.name, remoteSourceForRule(remoteEntries, cover), "被较早远程来源的 IP 网段覆盖，已移除"})
          continue
        }
      }
      remoteEntries = append(remoteEntries, entry{Rule: rule, Source: group.name})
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
  upKeys := make(map[string]entry, len(remoteEntries))
  suffixes := make(map[string]string)
  upNetRules := make(map[string]string)
  for _, item := range remoteEntries {
    upKeys[canonical(item.Rule)] = item
    if kind, _, _ := splitRule(item.Rule); kind == "DOMAIN-SUFFIX" {
      if domain := domainOf(item.Rule); domain != "" {
        suffixes[domain] = item.Rule
      }
    }
    if network, ok := ipOf(item.Rule); ok {
      upNetRules[network.Prefix.String()] = item.Rule
    }
  }
  rm := map[int]bool{}
  for i, item := range d.Entries {
    if cover, exists := upKeys[canonical(item.Rule)]; exists {
      logRemoved(item.Rule, item.Source, "DUPLICATE", cover.Rule, cover.Source)
      d.Events = append(d.Events, event{"DUPLICATE", item.Rule, cover.Rule, item.Source, cover.Source, "与远程规则重复，已移除本地规则；请检查并清理本地输入"})
      rm[i] = true
      continue
    }
    if cover := suffixCoverRule(item.Rule, suffixes); cover != "" {
      source := remoteSourceForRule(remoteEntries, cover)
      logRemoved(item.Rule, item.Source, "COVERED", cover, source)
      d.Events = append(d.Events, event{"COVERED", item.Rule, cover, item.Source, source, "被远程域名后缀规则覆盖，已移除本地规则；请检查并清理本地输入"})
      rm[i] = true
      continue
    }
    if network, ok := ipOf(item.Rule); ok {
      for bits := network.Prefix.Bits() - 1; bits >= 0; bits-- {
        parent := netip.PrefixFrom(network.Prefix.Addr(), bits).Masked()
        if cover := upNetRules[parent.String()]; cover != "" {
          source := remoteSourceForRule(remoteEntries, cover)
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
        d.Events = append(d.Events, event{"COVERED", item.Rule, parent.Rule, item.Source, "custom " + parent.Source, "冲突规则已移除，保留覆盖规则或先出现规则"})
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
        d.Events = append(d.Events, event{"COVERED", item.Rule, parent.Rule, item.Source, "custom " + parent.Source, "冲突规则已移除，保留覆盖规则或先出现规则"})
        rm[i] = true
        break
      }
    }
  }

  // 模块五：处理本地规则之间的完全重复
  seen := map[string]entry{}
  for i, item := range d.Entries {
    if rm[i] {
      continue
    }
    key := canonical(item.Rule)
    if previous, exists := seen[key]; exists {
      logRemoved(item.Rule, item.Source, "DUPLICATE", previous.Rule, "custom "+previous.Source)
      d.Events = append(d.Events, event{"DUPLICATE", item.Rule, previous.Rule, item.Source, "custom " + previous.Source, "冲突规则已移除，保留覆盖规则或先出现规则"})
      rm[i] = true
    } else {
      seen[key] = item
    }
  }
  d.Removed = rm

  // 模块六：统计各来源最终保留的规则数量
  sourceCounts := map[string]int{}
  for _, item := range remoteEntries {
    if sourceType := d.SourceTypes[item.Source]; sourceType != "" {
      sourceCounts[sourceType]++
    }
  }
  sectionSources := map[int]string{}
  for sourceType, sections := range d.SourceSections {
    for _, sectionIndex := range sections {
      sectionSources[sectionIndex] = sourceType
    }
  }
  for index, item := range d.Entries {
    if rm[index] {
      continue
    }
    if sourceType := sectionSources[item.Section]; sourceType != "" {
      sourceCounts[sourceType]++
    }
  }
  for index := range d.SourceReports {
    if d.SourceReports[index].Status == "成功" {
      d.SourceReports[index].Count = sourceCounts[d.SourceReports[index].Type]
    }
  }
}

// ------ 输出整理模块 ------
// prepareBody 整理规则内容并生成待输出数据。
func prepareBody(d *dataSet) error {
  // 模块一：保留自定义来源中的普通注释
  body := []string{}
  for _, section := range d.Sections {
    body = append(body, section.Comments...)
  }

  // 模块二：合并本地和远程规则
  rules := make([]string, 0, len(d.Entries)+len(d.Upstream))
  for index, item := range d.Entries {
    if !d.Removed[index] {
      rules = append(rules, item.Rule)
    }
  }
  rules = append(rules, d.Upstream...)

  // 模块三：统一排序并整理系统规则间距
  sortRules(rules)
  for _, rule := range rules {
    if rule == "GEOIP,CN" && len(body) > 0 && body[len(body)-1] != "" {
      body = append(body, "")
    }
    body = append(body, rule)
  }
  d.Body = body
  return nil
}

// ------ 文件输出模块 ------
// writeOutput 生成规则文件及统计信息，并避免无变化时重复写入。
func writeOutput(d *dataSet) error {


// 保存数据源的远程地址或本地文件路径。
type configArgs struct {
  // 远程数据源地址。
  URI string
  // 本地输入文件路径。
  Path string
}
// 定义一个输入源及其解析器、输出目标和读取参数。
type inputConfig struct {
  // 数据源唯一名称。
  Name string
  // 对应的 Go 解析器文件名。
  Parser string
  // 所属输出项名称。
  Output string
  // 是否启用该数据源。
  Enabled bool
  // 数据源地址或本地路径参数。
  Args configArgs
}
// 定义一个输出项及其生成路径和启用状态。
type outputConfig struct {
  // 输出项唯一名称。
  Name string
  // 生成文件路径。
  Path string
  // 是否生成该输出文件。
  Enabled bool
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
  // 输入源在配置文件中的顺序。
  Order int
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

// 统一专用解析器的函数签名。
type sourceParser func(sourceData, string) (parsedSource, error)

// 保存规则文件中的一个分组，包括标题、注释、规则和来源。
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
  OrderedEntries []entry
  Upstream       []string
  Removed        map[int]bool
  Body           []string
  Events         []event
  WhiteRemoved   []pair
  WhiteConflicts []pair
  Active         []string
  SourceReports  []sourceReport
  SourceSections map[string][]int
  SourceTypes    map[string]string
}
// 保存标准化后的 IP 网段。
type ipInfo struct {
  Prefix netip.Prefix
}

var sharedAddressRange = netip.MustParsePrefix("100.64.0.0/10")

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
    if ip != nil {
      address, err := netip.ParseAddr(host)
      if err != nil || sharedAddressRange.Contains(address.Unmap()) {
        return false
      }
    }
    return ip == nil || !ip.IsLoopback() && !ip.IsPrivate() &&
      !ip.IsLinkLocalUnicast() && !ip.IsLinkLocalMulticast() &&
      !ip.IsUnspecified() && !ip.IsMulticast()
  }
  if parsed.Scheme != "http" {
    return false
  }
  if strings.EqualFold(host, "localhost") {
    return true
  }
  return ip != nil && ip.IsLoopback()
}



// 创建使用受限 DNS 解析和 IP 固定的 HTTP 传输层。
func safeHTTPTransport() *http.Transport {
  // 解析并固定远程主机 IP，阻止 DNS 将请求重定向到内网地址。
  safeDialContext := func(ctx context.Context, network, address string) (net.Conn, error) {
    host, port, err := net.SplitHostPort(address)
    if err != nil {
      return nil, err
    }
    literal := net.ParseIP(host)
    loopbackHost := strings.EqualFold(host, "localhost") || literal != nil && literal.IsLoopback()
    var addresses []net.IPAddr
    if literal != nil {
      addresses = []net.IPAddr{{IP: literal}}
    } else {
      addresses, err = net.DefaultResolver.LookupIPAddr(ctx, host)
      if err != nil {
        return nil, err
      }
    }
    if len(addresses) == 0 {
      return nil, fmt.Errorf("host has no IP addresses: %s", host)
    }
    for _, address := range addresses {
      ip := address.IP
      parsedIP, validIP := netip.AddrFromSlice(ip)
      if !validIP || sharedAddressRange.Contains(parsedIP.Unmap()) ||
        ip.IsPrivate() ||
        ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
        ip.IsUnspecified() || ip.IsMulticast() ||
        loopbackHost && !ip.IsLoopback() ||
        !loopbackHost && (!ip.IsGlobalUnicast() || ip.IsLoopback()) {
        return nil, fmt.Errorf("host resolves to a disallowed IP address: %s", ip)
      }
    }
    dialer := net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
    var last error
    for _, address := range addresses {
      conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(address.IP.String(), port))
      if dialErr == nil {
        return conn, nil
      }
      last = dialErr
    }
    return nil, last
  }

  transport := http.DefaultTransport.(*http.Transport).Clone()
  transport.Proxy = nil
  transport.DialContext = safeDialContext
  return transport
}

// 通过 HTTPS 获取远程规则内容并仅重试临时错误。
func fetchSource(raw string) (string, error) {
  raw = strings.TrimSpace(raw)
  parsed, err := url.Parse(raw)
  if err != nil || !validSourceURL(raw) {
    return "", fmt.Errorf("invalid source URL: %q", raw)
  }

  client := http.Client{
    Transport: safeHTTPTransport(),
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
      body, readErr := io.ReadAll(io.LimitReader(resp.Body, (64<<20)+1))
      closeErr := resp.Body.Close()
      if readErr == nil && len(body) > 64<<20 {
        return "", fmt.Errorf("remote source exceeds 64 MiB limit: %s", raw)
      }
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

// 将一条规则拆分为类型和值。
func splitRule(r string) (string, string, bool) {
  i := strings.IndexByte(r, ',')
  if i < 0 {
    return "", "", false
  }
  return strings.TrimSpace(r[:i]), strings.TrimSpace(r[i+1:]), true
}

// 检查规则类型、规则值及统一输出格式是否有效。
func validRule(r string) bool {
  kind, _, ok := splitRule(r)
  if !ok || !knownTypes[kind] {
    return false
  }
  normalized, err := ParseRuleListAuto(strings.TrimSpace(r))
  return err == nil && len(normalized) == 1 && normalized[0] == strings.TrimSpace(r)
}

// 提取并标准化 DOMAIN 或 DOMAIN-SUFFIX 规则中的域名。
func domainOf(r string) string {
  k, v, ok := splitRule(r)
  if !ok || (k != "DOMAIN" && k != "DOMAIN-SUFFIX") {
    return ""
  }
  v = strings.ToLower(v)
  v = strings.TrimSuffix(v, ".")
  if v == "" || strings.ContainsAny(v, "*_") {
    return ""
  }
  d, ok := NormalizeDomain(v)
  if !ok {
    return ""
  }
  return strings.ToLower(d)
}

// 解析 IP-CIDR/IP-CIDR6 规则，并标准化网段。
func ipOf(rule string) (ipInfo, bool) {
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

// 判断域名规则是否被指定后缀覆盖；域名相同时仅精确规则视为被覆盖。
func domainCovered(kind, d, s string) bool {
  if d == s {
    return kind == "DOMAIN"
  }
  return strings.HasSuffix(d, "."+s)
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

// ------ 配置加载模块 ------
// loadConfig 读取配置并校验输入、输出来源。
func loadConfig(root string) (configFile, map[string]sourceData, []outputConfig, error) {
  sourceTypePattern := regexp.MustCompile("^[a-z][a-z0-9_]*$")

  // 按指定上限读取文件，避免不受控的内存分配。
  readLimitedFile := func(path string, limit int64) ([]byte, error) {
    file, err := os.Open(path)
    if err != nil {
      return nil, err
    }
    content, readErr := io.ReadAll(io.LimitReader(file, limit+1))
    closeErr := file.Close()
    if readErr != nil {
      return nil, readErr
    }
    if closeErr != nil {
      return nil, closeErr
    }
    if int64(len(content)) > limit {
      return nil, fmt.Errorf("file exceeds %d-byte limit: %s", limit, path)
    }
    return content, nil
  }

  // 读取文本文件，统一换行符并移除 UTF-8 BOM。
  linesFromFile := func(path string) ([]string, error) {
    b, err := readLimitedFile(path, 64<<20)
    if err != nil {
      return nil, err
    }
    if !utf8.Valid(b) {
      return nil, fmt.Errorf("file is not valid UTF-8: %s", path)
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

  var cfg configFile
  b, err := readLimitedFile(filepath.Join(root, "Rules/scripts/config.json"), 1<<20)
  if err != nil {
    return cfg, nil, nil, err
  }
  decoder := json.NewDecoder(bytes.NewReader(b))
  decoder.DisallowUnknownFields()
  if err = decoder.Decode(&cfg); err != nil {
    return cfg, nil, nil, err
  }
  if err = decoder.Decode(new(any)); err != io.EOF {
    if err == nil {
      err = fmt.Errorf("config.json contains multiple JSON values")
    }
    return cfg, nil, nil, err
  }
  if cfg.Input == nil || cfg.Output == nil {
    return cfg, nil, nil, fmt.Errorf("config.json must contain input and output arrays")
  }

  outputsByName := make(map[string]outputConfig, len(cfg.Output))
  outputPaths := make(map[string]bool, len(cfg.Output))
  outputs := make([]outputConfig, 0, len(cfg.Output))
  for _, output := range cfg.Output {
    if !sourceTypePattern.MatchString(output.Name) {
      return cfg, nil, nil, fmt.Errorf("invalid output name: %q", output.Name)
    }
    if _, exists := outputsByName[output.Name]; exists {
      return cfg, nil, nil, fmt.Errorf("duplicate output name: %s", output.Name)
    }
    path, err := safePath(root, output.Path)
    if err != nil {
      return cfg, nil, nil, err
    }
    if outputPaths[path] {
      return cfg, nil, nil, fmt.Errorf("multiple outputs target the same path: %s", path)
    }
    outputPaths[path] = true
    outputsByName[output.Name] = output
    if output.Enabled {
      outputs = append(outputs, output)
    }
  }

  inputNames := make(map[string]bool, len(cfg.Input))
  inputPaths := make(map[string]bool, len(cfg.Input))
  for _, in := range cfg.Input {
    if !sourceTypePattern.MatchString(in.Name) {
      return cfg, nil, nil, fmt.Errorf("invalid input name: %q", in.Name)
    }
    if inputNames[in.Name] {
      return cfg, nil, nil, fmt.Errorf("duplicate input name: %s", in.Name)
    }
    inputNames[in.Name] = true
    if strings.TrimSpace(in.Parser) == "" {
      return cfg, nil, nil, fmt.Errorf("input %s must define a parser", in.Name)
    }
    if _, exists := outputsByName[in.Output]; !exists {
      return cfg, nil, nil, fmt.Errorf("input %s references unknown output: %s", in.Name, in.Output)
    }
    if (in.Args.Path == "") == (in.Args.URI == "") {
      return cfg, nil, nil, fmt.Errorf("input %s must define exactly one of args.path or args.uri", in.Name)
    }
    if in.Args.Path != "" {
      path, err := safePath(root, in.Args.Path)
      if err != nil {
        return cfg, nil, nil, err
      }
      inputPaths[path] = true
    }
  }
  configPath, err := safePath(root, "Rules/scripts/config.json")
  if err != nil {
    return cfg, nil, nil, err
  }
  protectedDirs := make([]string, 0, 3)
  for _, relative := range []string{"Rules/scripts", "Rules/reports", "Rules/data/v2fly"} {
    protected, err := safePath(root, relative)
    if err != nil {
      return cfg, nil, nil, err
    }
    protectedDirs = append(protectedDirs, protected)
  }
  for path := range outputPaths {
    if inputPaths[path] || path == configPath {
      return cfg, nil, nil, fmt.Errorf("output path conflicts with an input or configuration file: %s", path)
    }
    for _, protected := range protectedDirs {
      relative, err := filepath.Rel(protected, path)
      if err == nil && (relative == "." || relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator))) {
        return cfg, nil, nil, fmt.Errorf("output path targets a protected directory: %s", path)
      }
    }
  }

  required := map[string]bool{}
  for _, in := range cfg.Input {
    output, exists := outputsByName[in.Output]
    if in.Enabled && exists && output.Enabled {
      required[in.Name] = true
    }
  }

  loaded := make(map[string]sourceData, len(required))
  for index, in := range cfg.Input {
    if !required[in.Name] {
      continue
    }
    source := sourceData{Config: in, Order: index}
    if in.Args.Path != "" {
      path, err := safePath(root, in.Args.Path)
      if err != nil {
        return cfg, nil, nil, err
      }
      source.Lines, err = linesFromFile(path)
      if err != nil {
        source.Error = fmt.Sprintf("required input file not found: %s: %v", path, err)
      }
    } else {
      uri := strings.TrimSpace(in.Args.URI)
      if !validSourceURL(uri) {
        source.Error = fmt.Sprintf("input %s requires HTTPS or a loopback test URI: %q", in.Name, uri)
      }
    }
    loaded[in.Name] = source
  }

  return cfg, loaded, outputs, nil
}

// ------ 数据构建模块 ------
// buildData 加载指定输出的来源并构建规则数据集。
func buildData(root string, output outputConfig, loaded map[string]sourceData) (*dataSet, error) {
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

  // 模块一：处理来源类型和本地规则分组
  sourceKind := func(source inputConfig) string {
    if source.Args.Path != "" {
      return "本地"
    }
    return "远程"
  }
  parseSections := func(lines []string) []section {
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
  sectionName := func(s section) string {
    if s.HasHeader {
      return s.Header
    }
    return "(未分组)"
  }

  // 模块二：注册并调度来源解析器
  parserRegistry := map[string]sourceParser{
    "custom_parser.go": parseCustomSource,
    "greatfire_parser.go": parseGreatFireSource,
    "gfwlist_parser.go": parseGFWListSource,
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
  validateRules := func(source sourceData, rules []string) ([]string, map[string]int, error) {
    filtered := make([]string, 0, len(rules))
    skipped := map[string]int{}
    for index, rule := range rules {
      if !validRule(rule) {
        return nil, skipped, fmt.Errorf("parser returned invalid rule at index %d: %q", index, rule)
      }
      kind, _, _ := splitRule(rule)
      if source.Config.Parser != "custom_parser.go" && !dedicatedRuleTypes[kind] {
        skipped[kind]++
        continue
      }
      filtered = append(filtered, rule)
    }
    return filtered, skipped, nil
  }

  // 模块四：执行白名单过滤并记录冲突
  filterRules := func(rules, whitelistDomains, whitelistIPs []string) ([]string, []pair, []pair) {
    // 步骤一：标准化白名单
    domains := map[string]bool{}
    for _, raw := range whitelistDomains {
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
      if domain := domainOf("DOMAIN-SUFFIX," + raw); domain != "" {
        domains[domain] = true
      } else {
        fmt.Printf("::warning title=白名单无效::白名单条目 %s 不是合法域名，已跳过。\n", raw)
      }
    }
    networks := []netip.Prefix{}
    for _, raw := range whitelistIPs {
      raw = strings.TrimSpace(raw)
      if raw == "" {
        continue
      }
      if prefix, err := netip.ParsePrefix(raw); err == nil && prefix.IsValid() {
        networks = append(networks, prefix.Masked())
        continue
      }
      if address, err := netip.ParseAddr(raw); err == nil && address.IsValid() {
        networks = append(networks, netip.PrefixFrom(address, address.BitLen()))
        continue
      }
      fmt.Printf("::warning title=白名单 IP 无效::白名单条目 %s 不是合法 IP 或网段，已跳过。\n", raw)
    }
    sort.Slice(networks, func(i, j int) bool {
      if cmp := networks[i].Addr().Compare(networks[j].Addr()); cmp != 0 {
        return cmp < 0
      }
      return networks[i].Bits() < networks[j].Bits()
    })

    // 步骤二：过滤白名单覆盖的规则
    kept := []string{}
    removed := []pair{}
    sortRules(rules)
    for _, rule := range rules {
      kind, _, _ := splitRule(rule)
      domain := domainOf(rule)
      if domain != "" && (kind == "DOMAIN" || kind == "DOMAIN-SUFFIX") {
        cover := ""
        for _, ancestor := range ancestors(domain) {
          if domains[ancestor] {
            cover = ancestor
            break
          }
        }
        if cover != "" {
          removed = append(removed, pair{rule, cover})
          continue
        }
        kept = append(kept, rule)
        continue
      }
      if network, ok := ipOf(rule); ok {
        cover := ""
        for _, whitelist := range networks {
          if network.Prefix.Addr().Is4() == whitelist.Addr().Is4() &&
            whitelist.Bits() <= network.Prefix.Bits() &&
            whitelist.Contains(network.Prefix.Addr()) {
            cover = whitelist.String()
            break
          }
        }
        if cover != "" {
          removed = append(removed, pair{rule, cover})
          continue
        }
      }
      kept = append(kept, rule)
    }

    // 步骤三：记录域名白名单与保留规则的冲突
    conflicts := []pair{}
    suffixRules := map[string]string{}
    for _, rule := range kept {
      kind, _, _ := splitRule(rule)
      if kind == "DOMAIN-SUFFIX" {
        if domain := domainOf(rule); domain != "" {
          suffixRules[domain] = rule
        }
      }
    }
    domainKeys := []string{}
    for domain := range domains {
      domainKeys = append(domainKeys, domain)
    }
    sort.Strings(domainKeys)
    for _, whitelist := range domainKeys {
      for _, parent := range ancestors(whitelist)[1:] {
        if rule, exists := suffixRules[parent]; exists {
          conflicts = append(conflicts, pair{whitelist, rule})
          break
        }
      }
    }

    // 步骤四：记录 IP 白名单与保留网段的冲突
    for _, whitelist := range networks {
      for _, rule := range kept {
        if network, ok := ipOf(rule); ok &&
          network.Prefix != whitelist &&
          network.Prefix.Addr().Is4() == whitelist.Addr().Is4() &&
          network.Prefix.Bits() <= whitelist.Bits() &&
          network.Prefix.Contains(whitelist.Addr()) {
          conflicts = append(conflicts, pair{whitelist.String(), rule})
          break
        }
      }
    }
    return kept, removed, conflicts
  }
  if old, err := linesFromFile(path); err == nil { data.Old = old } else if !os.IsNotExist(err) { return nil, err }

  upstream := map[string]bool{}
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
      sections := parseSections(source.Lines)
      invalidRules := []string{}
      for sectionIndex := range sections {
        for ruleIndex, rule := range sections[sectionIndex].Rules {
          normalized, parseErr := ParseRuleListAuto(rule)
          if parseErr != nil || len(normalized) != 1 {
            if parseErr == nil {
              parseErr = fmt.Errorf("expected exactly one normalized rule, got %d", len(normalized))
            }
            invalidRules = append(invalidRules, fmt.Sprintf("%q: %v", rule, parseErr))
            continue
          }
          sections[sectionIndex].Rules[ruleIndex] = normalized[0]
        }
      }
      if len(invalidRules) > 0 {
        message := fmt.Sprintf("local source contains %d invalid rules: %s", len(invalidRules), strings.Join(invalidRules, "; "))
        data.SourceReports = append(data.SourceReports, sourceReport{
          Type: sourceType,
          Kind: "本地",
          Status: "失败",
          Error: message,
        })
        fmt.Printf("::warning title=本地规则规范化失败::%s 包含无法解析的规则，已跳过整个来源：%s\n", sourceType, message)
        continue
      }
      count := 0
      for _, section := range sections {
        count += len(section.Rules)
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
      data.SourceReports = append(data.SourceReports, sourceReport{
        Type: sourceType,
        Kind: "本地",
        Count: count,
        Status: "成功",
      })
      continue
    }
    result, err := parseSource(source)
    if err == nil {
      result.Rules, skipped, err := validateRules(source, result.Rules)
      if len(skipped) > 0 {
        total, details := formatSkippedRuleCounts(skipped)
        fmt.Printf("::warning title=跳过不支持的规则类型::%s 跳过 %d 条不支持的规则：%s\n", sourceType, total, details)
      }
    }
    if err == nil && len(result.Rules) == 0 {
      err = fmt.Errorf("parser returned no supported rules")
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
      kept, removed, conflicts := filterRules(result.Rules, result.WhitelistDomains, result.WhitelistIPs)
      for _, item := range removed {
        fmt.Printf("[WHITELIST] upstream %s -> whitelist: %s; upstream rule excluded.\n", item.Rule, item.Cover)
      }
      data.WhiteRemoved = append(data.WhiteRemoved, removed...)
      data.WhiteConflicts = append(data.WhiteConflicts, conflicts...)
      result.Rules = kept
    }
    for ruleIndex, rule := range result.Rules {
      upstream[rule] = true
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
    upstream["GEOIP,CN"] = true
    data.OrderedEntries = append(data.OrderedEntries, entry{
      Rule: "GEOIP,CN",
      Source: "系统",
      Section: nextSection,
      Index: 0,
    })
  }
  for rule := range upstream { data.Upstream = append(data.Upstream, rule) }
  for sectionIndex, section := range data.Sections {
    for ruleIndex, rule := range section.Rules {
      data.Entries = append(data.Entries, entry{rule, sectionName(section), sectionIndex, ruleIndex})
    }
  }
  return data, nil
}

// ------ 规则排序模块 ------
// sortRules 按规则类型和规则内容进行自然数值稳定排序。
func sortRules(rules []string) {
  typeOrder := map[string]int{"DOMAIN": 0, "DOMAIN-SUFFIX": 1, "DOMAIN-KEYWORD": 2, "DOMAIN-WILDCARD": 3, "USER-AGENT": 4, "IP-CIDR": 5, "IP-CIDR6": 6, "IP-ASN": 7, "GEOIP": 8}
  digitPrefix := regexp.MustCompile("^[0-9]+")
  asnSortPattern := regexp.MustCompile(`(?i)^AS\s*([0-9]+)\s*(.*)$`)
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
    // 模块三：域名规则排序
    if domainSortTypes[ka] {
      a, b = va, vb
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

// ------ 规则去重模块 ------
// deduplicate 处理重复规则、覆盖规则并记录冲突。
func deduplicate(d *dataSet) {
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
    fmt.Printf("[%s] custom %s: %s -> %s: %s; custom rule removed.\n", reason, source, rule, coverSource, cover)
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

  // remoteSourceForRule 返回远程规则所属的数据源名称。
  remoteSourceForRule := func(entries []entry, rule string) string {
    for _, item := range entries {
      if item.Rule == rule {
        return item.Source
      }
    }
    return "远程"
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

  remoteEntries := []entry{}
  for _, group := range groups {
    groupEvents := []event{}
    rules := reduceUpstream(group.rules, &groupEvents)
    for _, item := range groupEvents {
      item.Source = group.name
      item.OtherSource = group.name
      d.Events = append(d.Events, item)
    }

    suffixes := map[string]string{}
    networkRules := map[string]string{}
    keys := map[string]string{}
    for _, item := range remoteEntries {
      keys[canonical(item.Rule)] = item.Rule
      if kind, _, _ := splitRule(item.Rule); kind == "DOMAIN-SUFFIX" {
        if domain := domainOf(item.Rule); domain != "" {
          suffixes[domain] = item.Rule
        }
      }
      if network, ok := ipOf(item.Rule); ok {
        networkRules[network.Prefix.String()] = item.Rule
      }
    }
    for _, rule := range rules {
      if cover, exists := keys[canonical(rule)]; exists {
        d.Events = append(d.Events, event{"UPSTREAM_DUPLICATE", rule, cover, group.name, remoteSourceForRule(remoteEntries, cover), "与较早远程来源重复，已移除"})
        continue
      }
      if cover := suffixCoverRule(rule, suffixes); cover != "" {
        d.Events = append(d.Events, event{"UPSTREAM_COVERED", rule, cover, group.name, remoteSourceForRule(remoteEntries, cover), "被较早远程来源的域名后缀规则覆盖，已移除"})
        continue
      }
      if network, ok := ipOf(rule); ok {
        cover := ""
        for bits := network.Prefix.Bits() - 1; bits >= 0; bits-- {
          parent := netip.PrefixFrom(network.Prefix.Addr(), bits).Masked()
          if networkRules[parent.String()] != "" {
            cover = networkRules[parent.String()]
            break
          }
        }
        if cover != "" {
          d.Events = append(d.Events, event{"UPSTREAM_COVERED", rule, cover, group.name, remoteSourceForRule(remoteEntries, cover), "被较早远程来源的 IP 网段覆盖，已移除"})
          continue
        }
      }
      remoteEntries = append(remoteEntries, entry{Rule: rule, Source: group.name})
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
  upKeys := make(map[string]entry, len(remoteEntries))
  suffixes := make(map[string]string)
  upNetRules := make(map[string]string)
  for _, item := range remoteEntries {
    upKeys[canonical(item.Rule)] = item
    if kind, _, _ := splitRule(item.Rule); kind == "DOMAIN-SUFFIX" {
      if domain := domainOf(item.Rule); domain != "" {
        suffixes[domain] = item.Rule
      }
    }
    if network, ok := ipOf(item.Rule); ok {
      upNetRules[network.Prefix.String()] = item.Rule
    }
  }
  rm := map[int]bool{}
  for i, item := range d.Entries {
    if cover, exists := upKeys[canonical(item.Rule)]; exists {
      logRemoved(item.Rule, item.Source, "DUPLICATE", cover.Rule, cover.Source)
      d.Events = append(d.Events, event{"DUPLICATE", item.Rule, cover.Rule, item.Source, cover.Source, "与远程规则重复，已移除本地规则；请检查并清理本地输入"})
      rm[i] = true
      continue
    }
    if cover := suffixCoverRule(item.Rule, suffixes); cover != "" {
      source := remoteSourceForRule(remoteEntries, cover)
      logRemoved(item.Rule, item.Source, "COVERED", cover, source)
      d.Events = append(d.Events, event{"COVERED", item.Rule, cover, item.Source, source, "被远程域名后缀规则覆盖，已移除本地规则；请检查并清理本地输入"})
      rm[i] = true
      continue
    }
    if network, ok := ipOf(item.Rule); ok {
      for bits := network.Prefix.Bits() - 1; bits >= 0; bits-- {
        parent := netip.PrefixFrom(network.Prefix.Addr(), bits).Masked()
        if cover := upNetRules[parent.String()]; cover != "" {
          source := remoteSourceForRule(remoteEntries, cover)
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
        d.Events = append(d.Events, event{"COVERED", item.Rule, parent.Rule, item.Source, "custom " + parent.Source, "冲突规则已移除，保留覆盖规则或先出现规则"})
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
        d.Events = append(d.Events, event{"COVERED", item.Rule, parent.Rule, item.Source, "custom " + parent.Source, "冲突规则已移除，保留覆盖规则或先出现规则"})
        rm[i] = true
        break
      }
    }
  }

  // 模块五：处理本地规则之间的完全重复
  seen := map[string]entry{}
  for i, item := range d.Entries {
    if rm[i] {
      continue
    }
    key := canonical(item.Rule)
    if previous, exists := seen[key]; exists {
      logRemoved(item.Rule, item.Source, "DUPLICATE", previous.Rule, "custom "+previous.Source)
      d.Events = append(d.Events, event{"DUPLICATE", item.Rule, previous.Rule, item.Source, "custom " + previous.Source, "冲突规则已移除，保留覆盖规则或先出现规则"})
      rm[i] = true
    } else {
      seen[key] = item
    }
  }
  d.Removed = rm

  // 模块六：统计各来源最终保留的规则数量
  sourceCounts := map[string]int{}
  for _, item := range remoteEntries {
    if sourceType := d.SourceTypes[item.Source]; sourceType != "" {
      sourceCounts[sourceType]++
    }
  }
  sectionSources := map[int]string{}
  for sourceType, sections := range d.SourceSections {
    for _, sectionIndex := range sections {
      sectionSources[sectionIndex] = sourceType
    }
  }
  for index, item := range d.Entries {
    if rm[index] {
      continue
    }
    if sourceType := sectionSources[item.Section]; sourceType != "" {
      sourceCounts[sourceType]++
    }
  }
  for index := range d.SourceReports {
    if d.SourceReports[index].Status == "成功" {
      d.SourceReports[index].Count = sourceCounts[d.SourceReports[index].Type]
    }
  }
}

// ------ 输出整理模块 ------
// prepareBody 整理规则内容并生成待输出数据。
func prepareBody(d *dataSet) error {
  // 模块一：保留自定义来源中的普通注释
  body := []string{}
  for _, section := range d.Sections {
    body = append(body, section.Comments...)
  }

  // 模块二：合并本地和远程规则
  rules := make([]string, 0, len(d.Entries)+len(d.Upstream))
  for index, item := range d.Entries {
    if !d.Removed[index] {
      rules = append(rules, item.Rule)
    }
  }
  rules = append(rules, d.Upstream...)

  // 模块三：统一排序并整理系统规则间距
  sortRules(rules)
  for _, rule := range rules {
    if rule == "GEOIP,CN" && len(body) > 0 && body[len(body)-1] != "" {
      body = append(body, "")
    }
    body = append(body, rule)
  }
  d.Body = body
  return nil
}

// ------ 文件输出模块 ------
// writeOutput 生成规则文件及统计信息，并避免无变化时重复写入。
func writeOutput(d *dataSet) error {
    type outputStatistics struct {
      NewRules map[string]bool
      Added int
      Removed int
      TypeCounts map[string]int
      SourceSummary string
    }

    // 统计规则文件的新增、删除、分组和类型数量。
  calculateOutputStatistics := func(d *dataSet) outputStatistics {
    stats := outputStatistics{
      NewRules:      map[string]bool{},
      TypeCounts:    map[string]int{},
    }
    // 按配置顺序汇总各来源最终保留的规则数量
    sourceLabels := []string{}
    customCount := 0
    customAdded := false
    for _, report := range d.SourceReports {
      if report.Status != "成功" {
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
      sourceLabels = append(sourceLabels, fmt.Sprintf("%s(%d条)", report.Type, report.Count))
    }
    if customAdded {
      for index, label := range sourceLabels {
        if label == "" {
          sourceLabels[index] = fmt.Sprintf("自定义(%d条)", customCount)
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

  // 为系统规则 GEOIP,CN 添加必要的前置空行。
  formatOutputBody := func(body []string) []string {
    formatted := make([]string, 0, len(body))
    for _, line := range body {
      if line == "GEOIP,CN" && len(formatted) > 0 && formatted[len(formatted)-1] != "" {
        formatted = append(formatted, "")
      }
      formatted = append(formatted, line)
    }
    return formatted
  }

  // 生成规则文件头部的分类、增删和总量统计。
  buildOutputHeader := func(name string, stats outputStatistics) []string {
    typeCounts := stats.TypeCounts
    header := []string{"# NAME: " + name, "# AUTHOR: Z0714Y", "# REPO: https://github.com/Z0714Y/Y", "# UPDATED: " + time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05")}
    if stats.SourceSummary != "" {
      header = append(header, "# "+stats.SourceSummary)
    }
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

  // 比较规则文件内容时忽略更新时间，避免无变化时重复写入。
  normalizeOutputTimestamp := func(content string) string {
    lines := strings.Split(content, "\n")
    for i, line := range lines {
      if strings.HasPrefix(line, "# UPDATED: ") {
        lines[i] = "# UPDATED: <timestamp>"
        break
      }
    }
    return strings.Join(lines, "\n")
  }

  name := filepath.Base(d.Path)
  stats := calculateOutputStatistics(d)
  body := formatOutputBody(append([]string{}, d.Body...))
  header := buildOutputHeader(name, stats)
  content := strings.TrimRight(strings.Join(append(header, body...), "\n"), "\n") + "\n"

  oldContent := strings.Join(d.Old, "\n")
  newContent := strings.TrimSuffix(content, "\n")
  if len(d.Old) > 0 && normalizeOutputTimestamp(oldContent) == normalizeOutputTimestamp(newContent) {
    fmt.Println(name + " unchanged; skip writing.")
    return nil
  }
  if err := writeAtomicFile(d.Path, []byte(content)); err != nil {
    return err
  }
  fmt.Printf("Output: %s\nAdded rules: %d\nRemoved rules: %d\nTotal unique rules: %d\n", d.Path, stats.Added, stats.Removed, len(stats.NewRules))
  return nil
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

    // 选择来源全部成功的输出；不完整输出保留已有文件。
  selectCompleteDataSets := func(dataSets []*dataSet) ([]*dataSet, bool) {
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

  // 输出错误信息并以失败状态终止程序。
  fatal := func(e error) { fmt.Fprintln(os.Stderr, e); os.Exit(1) }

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
      fmt.Printf("No successful input sources for %s; existing output is left unchanged.\n", o.Name)
      continue
    }
    deduplicate(d)
    if e := prepareBody(d); e != nil {
      fatal(e)
    }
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

}
