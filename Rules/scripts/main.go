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
  "strconv"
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

func buildOutputHeader(name string, stats outputStatistics, updated string) []string {
  typeCounts := stats.TypeCounts
  header := []string{"# NAME: " + name, "# UPDATED: " + updated, "# REPO: https://github.com/Z0714Y/Y"}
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
// writeOutputFile 统一生成规则文件，并避免内容无变化时重复写入。
func writeOutputFile(path string, body, old []string, stats outputStatistics, updated string) error {
  formatted := make([]string, 0, len(body))
  for _, line := range body {
    if line == "GEOIP,CN" && len(formatted) > 0 && formatted[len(formatted)-1] != "" {
      formatted = append(formatted, "")
    }
    formatted = append(formatted, line)
  }
  header := buildOutputHeader(filepath.Base(path), stats, updated)
  content := strings.TrimRight(strings.Join(append(header, formatted...), "\n"), "\n") + "\n"
  oldContent := strings.Join(old, "\n")
  newContent := strings.TrimSuffix(content, "\n")
  normalizeTimestamp := func(value string) string {
    lines := strings.Split(value, "\n")
    for i, line := range lines {
      if strings.HasPrefix(line, "# UPDATED: ") {
        lines[i] = "# UPDATED: <timestamp>"
        break
      }
    }
    return strings.Join(lines, "\n")
  }
  if len(old) > 0 && os.Getenv("RULE_FORCE_UPDATE") != "true" && normalizeTimestamp(oldContent) == normalizeTimestamp(newContent) {
    writeLog(filepath.Base(path) + " unchanged; skip writing.")
    return nil
  }
  if err := writeAtomicFile(path, []byte(content)); err != nil {
    return err
  }
  writeLog(fmt.Sprintf("Output: %s; added rules: %d; removed rules: %d; total unique rules: %d", path, stats.Added, stats.Removed, len(stats.NewRules)))
  return nil
}

// writeOutput 生成通用规则文件。
func writeOutput(d *dataSet, updated string) error {
  return writeOutputFile(d.Path, d.Body, d.Old, calculateOutputStatistics(d), updated)
}

// writeLoonOutput 生成 Loon 简写规则文件，统计沿用通用规则数据。
func writeLoonOutput(root string, d *dataSet, updated string) error {
  relative, err := filepath.Rel(root, d.Path)
  if err != nil {
    return err
  }
  ext := filepath.Ext(relative)
  relative = strings.TrimSuffix(relative, ext) + "-loon" + ext
  path, err := safePath(root, relative)
  if err != nil {
    return err
  }
  old, err := linesFromFile(path)
  if err != nil && !os.IsNotExist(err) {
    return err
  }
  return writeOutputFile(path, convertLoonRules(d.Body), old, calculateOutputStatistics(d), updated)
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
    updated := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05")
    for _, d := range successful {
      if e := writeOutput(d, updated); e != nil {
        fatal(e)
      }
      if e := writeLoonOutput(root, d, updated); e != nil {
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

// ------ 报告生成模块 ------
// 来源报告和冲突报告统一在主流程中生成并写入。
var sourceCountPattern = regexp.MustCompile(`(?m)(?:^最终保留规则：\s*|^\|\s*[^|]+\|\s*[^|]+\|\s*[^|]+\|\s*(?:<small>)?)([0-9]+)`)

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

// 报告列表最多显示两条；超过两条时默认全部折叠。
func appendReportList(lines *[]string, items []string) {
  if len(items) == 0 {
    return
  }
  clean := func(item string) string {
    item = strings.TrimPrefix(item, "- ")
    return strings.ReplaceAll(item, "`", "")
  }
  if len(items) <= 2 {
    for _, item := range items {
      *lines = append(*lines, "<p>"+clean(item)+"</p>")
    }
    return
  }
  *lines = append(*lines, "<ul>", "<li style=\"list-style:none\"><details>", "<summary>展开更多</summary>", "<div>"+clean(items[0])+"</div>")
  for _, item := range items[1:] {
    *lines = append(*lines, "<p>"+clean(item)+"</p>")
  }
  *lines = append(*lines, "</details></li>", "</ul>")
}

// ------ 来源执行报告 ------
// 将所有来源的状态和异常集中写入一个 Markdown 文件。
func writeSourceReports(root string, ds []*dataSet) error {
	reports := map[string]sourceReport{}
	names := []string{}
	seen := map[string]bool{}
	for _, data := range ds {
		for _, report := range data.SourceReports {
			reports[report.Type] = report
			if !seen[report.Type] {
				names = append(names, report.Type)
				seen[report.Type] = true
			}
		}
	}
	sort.SliceStable(names, func(i, j int) bool {
		return reports[names[i]].Kind == "本地" && reports[names[j]].Kind != "本地"
	})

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
	for index, line := range previousLines {
		if line == "## 规则冲突" || line == "## 规则冲突与白名单问题" {
			conflictSection = strings.TrimSpace(strings.Join(previousLines[index:], "\n"))
			break
		}
	}

	timestamp := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05")
	lines := []string{
		"# 规则处理报告",
		"",
		"> 更新时间：" + timestamp + "（北京时间）",
		"",
		"## 数据源",
		"",
		"| <small>来源</small> | <small>类&#8288;型</small> | <small>状态</small> | <small>保留<br>规则</small> | <small>关注<br>项</small> |",
		"|:---:|:---:|:---:|:---:|:---:|",
	}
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

	detailSections := []string{}
	for _, name := range names {
		report := reports[name]
		kind := report.Kind
		if kind == "" {
			kind = "远程"
		}
		attention := len(report.Warnings) + len(report.Cleanups)
		if report.Status == "失败" {
			attention++
		}
		count := "未完成"
		if report.Status != "失败" {
			count = strconv.Itoa(report.Count)
		}
		lines = append(lines, fmt.Sprintf("| <small>%s</small> | <small>%s</small> | <small>%s</small> | <small>%s</small> | <small>%d</small> |",
			strings.ReplaceAll(strings.ToUpper(name), "_", "<br>"), strings.ReplaceAll(strings.ReplaceAll(kind, "本地", "本&#8288;地"), "远程", "远&#8288;程"), strings.Replace(report.Status, "部分成功", "部&#8288;分<br>成&#8288;功", 1), count, attention))

		details := []string{}
		if report.Summary != "" {
			details = append(details, "- 全量分类处理："+strings.Join(strings.Fields(report.Summary), " "))
		}
		if report.Status == "失败" {
			details = append(details, "- 错误："+markdownCode(report.Error))
		}
		for _, cleanup := range report.Cleanups {
			line := ""
			if cleanup.Line > 0 {
				line = fmt.Sprintf("第 %d 行：", cleanup.Line)
			}
			details = append(details, fmt.Sprintf("- 自动清理：%s规则 %s；发现 %s；清理后域名 %s",
				line, markdownCode(cleanup.Original), strings.Join(cleanup.Characters, ", "), markdownCode(cleanup.Domain)))
		}
		for _, warning := range report.Warnings {
			details = append(details, "- 异常："+warning)
		}

		previousSource := ""
		sourceTitle := "### 来源：" + strings.ToUpper(name)
		for index, line := range previousLines {
			if line != sourceTitle {
				continue
			}
			end := len(previousLines)
			for next := index + 1; next < len(previousLines); next++ {
				if strings.HasPrefix(previousLines[next], "### 来源：") ||
					previousLines[next] == "## 规则冲突" ||
					previousLines[next] == "## 规则冲突与白名单问题" {
					end = next
					break
				}
			}
			previousSource = strings.Join(previousLines[index:end], "\n")
			break
		}
		if previousSource == "" {
			sourceCell := "<small>" + strings.ReplaceAll(strings.ToUpper(name), "_", "<br>") + "</small>"
			for _, line := range previousLines {
				if strings.HasPrefix(line, "| "+sourceCell+" |") || strings.HasPrefix(line, "| "+markdownCode(strings.ToUpper(name))+" |") {
					previousSource = line
					break
				}
			}
		}
		if warning := sourceCountWarning(previousSource, report.Count); warning != "" && report.Status != "失败" {
			details = append(details, "- 数量变化提示："+warning)
		}
		if len(details) > 0 {
			detailSections = append(detailSections, fmt.Sprintf("**%s · 处理详情（%d 项）**", markdownCode(strings.ToUpper(name)), len(details)), "")
			appendReportList(&detailSections, details)
			detailSections = append(detailSections, "")
		}
	}
	if len(detailSections) > 0 {
		lines = append(lines, "", "### 异常与处理详情", "")
		lines = append(lines, detailSections...)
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
	types := map[string]string{
		"DUPLICATE": "完全重复",
		"COVERED": "自定义规则被覆盖",
		"UPSTREAM_DUPLICATE": "远程规则重复",
		"UPSTREAM_COVERED": "远程规则覆盖",
		"WHITELIST_FILTER": "白名单过滤",
		"WHITELIST_NOT_EFFECTIVE": "白名单未生效",
	}
	typeOrder := []string{
		"UPSTREAM_COVERED",
		"UPSTREAM_DUPLICATE",
		"COVERED",
		"DUPLICATE",
		"WHITELIST_FILTER",
		"WHITELIST_NOT_EFFECTIVE",
	}
	lines := []string{
		"## 规则冲突",
		"",
		fmt.Sprintf("共 **%d 项**", len(all)),
	}
	byOutput := make(map[string][]item, len(ds))
	for _, x := range all {
		byOutput[x.name] = append(byOutput[x.name], x)
	}
	for _, d := range ds {
		name := d.Output.Name
		selected := byOutput[name]
		counts := make(map[string]int, len(selected))
		for _, x := range selected {
			counts[x.e.Type]++
		}
		lines = append(lines, "", "### "+name, "")
		if len(selected) == 0 {
			lines = append(lines, "无冲突或无效项。")
			continue
		}

		lines = append(lines, "| 类型 | 数量 |", "|---|---:|")
		details := []string{}
		for _, key := range typeOrder {
			if counts[key] == 0 {
				continue
			}
			lines = append(lines, fmt.Sprintf("| %s | %d |", types[key], counts[key]))
			details = append(details, "**"+types[key]+" · "+strconv.Itoa(counts[key])+" 项**", "")
			rows := []string{}
			for _, x := range selected {
				e := x.e
				if e.Type != key {
					continue
				}
				other := strings.Join(strings.Fields(e.Other), " ")
				action := strings.Join(strings.Fields(e.Action), " ")
				if key == "DUPLICATE" || key == "COVERED" {
					action = "该自定义规则已从输出中移除，请到对应的自定义输入文件中手动删除"
				}
				detail := markdownCode(e.Rule) + " → " + markdownCode(other)
				if key == "DUPLICATE" {
					sourceType := "自定义 ↔ 自定义"
					if strings.Contains(e.Action, "远程规则") {
						sourceType = "自定义 ↔ 远程"
					}
					source := sourceType
					if e.Source != "" || e.OtherSource != "" {
						source += "；来源：" + strings.TrimSpace(e.Source+" ↔ "+e.OtherSource)
					}
					detail += "（" + markdownCode(source) + "）"
				} else if e.Source != "" {
					source := e.Source
					if e.OtherSource != "" && e.OtherSource != e.Source {
						source += " ↔ " + e.OtherSource
					}
					detail += "（" + markdownCode(source) + "）"
				}
				if action != "" {
					detail += "；" + action
				}
				rows = append(rows, "- "+detail)
			}
			appendReportList(&details, rows)
			details = append(details, "")
		}
		lines = append(lines, "", fmt.Sprintf("**%s · 明细（%d 项）**", name, len(selected)), "")
		lines = append(lines, details...)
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
	sourceSection := previous
	for index, line := range previousLines {
		if line == "## 规则冲突" || line == "## 规则冲突与白名单问题" {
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
				rows = append(rows, fmt.Sprintf("- %s：%s ← %s", x.name, markdownCode(x.e.Rule), markdownCode(x.e.Other)))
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
