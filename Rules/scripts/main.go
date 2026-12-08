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

// 文件说明：main.go
// 程序入口、配置加载、输出整理及文件写入。

package main

import (
  "bytes"
  "encoding/json"
  "fmt"
  "io"
  "net/http"
  "net/netip"
  "net/url"
  "os"
  "path/filepath"
  "regexp"
  "sort"
  "strings"
  "time"
  "unicode/utf8"
)

// 配置结构
// 保存数据源的远程地址或本地文件路径。
type configArgs struct {
  URI  string
  Path string
}
// 定义一个输入源及其解析器、输出目标和读取参数。
type inputConfig struct {
  Name    string
  Parser  string
  Output  string
  Enabled bool
  Args    configArgs
}
// 定义一个输出项及其生成路径和启用状态。
type outputConfig struct {
  Name    string
  Path    string
  Enabled bool
}
// 承载 config.json 中的输入源和输出配置。
type configFile struct {
  Input  []inputConfig
  Output []outputConfig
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
  fetchSource func(string) (string, error)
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

// loadConfigWithHTTP 读取配置并校验输入、输出来源。
func loadConfigWithHTTP(root string, http httpHelpers) (configFile, map[string]sourceData, []outputConfig, error) {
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
  // 加载并解析配置文件。
  var cfg configFile
  configPath, err := safePath(root, "Rules/scripts/config.json")
  if err != nil {
    return cfg, nil, nil, err
  }
  b, err := readLimitedFile(configPath, 1<<20)
  if err != nil {
    return cfg, nil, nil, err
  }
  if !utf8.Valid(b) {
    return cfg, nil, nil, fmt.Errorf("config.json is not valid UTF-8")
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
  // 校验输出名称、路径并收集启用的输出项。
  pathContains := func(parent, child string) bool {
    relative, err := filepath.Rel(parent, child)
    return err == nil && (relative == "." || relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator)))
  }
  outputsByName := make(map[string]outputConfig, len(cfg.Output))
  outputPaths := make([]string, 0, len(cfg.Output))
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
    for _, existing := range outputPaths {
      if pathContains(existing, path) || pathContains(path, existing) {
        return cfg, nil, nil, fmt.Errorf("output paths overlap: %s and %s", existing, path)
      }
    }
    outputPaths = append(outputPaths, path)
    outputsByName[output.Name] = output
    if output.Enabled {
      outputs = append(outputs, output)
    }
  }
  // 校验输入名称、解析器、输出关联和来源路径。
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
  // 检查输出路径是否与输入、配置文件或受保护目录冲突。
  protectedDirs := make([]string, 0, 3)
  for _, relative := range []string{"Rules/scripts", "Rules/reports", "Rules/data/v2fly"} {
    protected, err := safePath(root, relative)
    if err != nil {
      return cfg, nil, nil, err
    }
    protectedDirs = append(protectedDirs, protected)
  }
  for _, path := range outputPaths {
    if pathContains(path, configPath) || pathContains(configPath, path) {
      return cfg, nil, nil, fmt.Errorf("output path conflicts with the configuration file: %s", path)
    }
    for inputPath := range inputPaths {
      if pathContains(path, inputPath) || pathContains(inputPath, path) {
        return cfg, nil, nil, fmt.Errorf("output path conflicts with an input file: %s", path)
      }
    }
    for _, protected := range protectedDirs {
      if pathContains(protected, path) || pathContains(path, protected) {
        return cfg, nil, nil, fmt.Errorf("output path overlaps a protected directory: %s", path)
      }
    }
  }
  // 加载启用的来源并保留配置顺序。
  loaded := make(map[string]sourceData, len(cfg.Input))
  for index, in := range cfg.Input {
    if !in.Enabled || !outputsByName[in.Output].Enabled {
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

// ------ 文件输出模块 ------
// writeOutput 生成规则文件及统计信息，并避免无变化时重复写入。
func writeOutput(d *dataSet) error {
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
  body := formatOutputBody(d.Body)
  header := buildOutputHeader(name, stats)
  content := strings.TrimRight(strings.Join(append(header, body...), "\n"), "\n") + "\n"
  oldContent := strings.Join(d.Old, "\n")
  newContent := strings.TrimSuffix(content, "\n")
  if len(d.Old) > 0 && normalizeOutputTimestamp(oldContent) == normalizeOutputTimestamp(newContent) {
    reportLog(name + " unchanged; skip writing.")
    return nil
  }
  if err := writeAtomicFile(d.Path, []byte(content)); err != nil {
    return err
  }
  reportLog(fmt.Sprintf("Output: %s; added rules: %d; removed rules: %d; total unique rules: %d", d.Path, stats.Added, stats.Removed, len(stats.NewRules)))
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
  http := buildHTTPHelpers()
  _, loaded, outputs, e := loadConfigWithHTTP(root, http)
  if e != nil {
    fatal(e)
  }
  if len(outputs) == 0 {
    writeLog("No enabled output; nothing to do.")
    return
  }
  prepared := []*dataSet{}
  for _, o := range outputs {
    d, e := buildDataWithHTTP(root, o, loaded, http)
    if e != nil {
      fatal(e)
    }
    if len(d.Active) == 0 {
      if len(d.SourceReports) > 0 {
        prepared = append(prepared, d)
        if err := writeSourceReports(root, prepared); err != nil {
          writeLog(fmt.Sprintf("Source report: %v", err))
        }
      }
      writeLog(fmt.Sprintf("No successful input sources for %s; existing output is left unchanged.", o.Name))
      continue
    }
    deduplicate(d)
    prepareBody(d)
    prepared = append(prepared, d)
    if err := writeSourceReports(root, prepared); err != nil {
      writeLog(fmt.Sprintf("Source report: %v", err))
    }
  }
  successful, incomplete := selectCompleteDataSets(prepared)
  if incomplete {
    writeLog("At least one input source failed; affected outputs and the conflict report are preserved.")
  }
  if len(successful) > 0 {
    for _, d := range successful {
      if e := writeOutput(d); e != nil {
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
