// 文件说明：custom_parser.go
// 1. 功能目标
//  识别统一规则类型及 Quantumult X 类型别名，转换为统一规则格式。
// 2. 支持规则类型
//  DOMAIN、DOMAIN-SUFFIX、DOMAIN-KEYWORD、DOMAIN-WILDCARD、USER-AGENT、
//  IP-CIDR、IP-CIDR6、IP-ASN 和 GEOIP。
// 3. 简写规则
//  .example.com -> DOMAIN-SUFFIX,example.com
//  www.example.com -> DOMAIN,www.example.com
//  HOST-SUFFIX,example.com -> DOMAIN-SUFFIX,example.com
//  IP6-CIDR,2001:db8::/32 -> IP-CIDR6,2001:db8::/32
// 4. 处理边界
//  只负责规则字段解析、校验和标准化；不负责下载数据、合并规则或写入文件。

package main
import (
  "fmt"
  "net/netip"
  "regexp"
  "strconv"
  "strings"
  "unicode"
  "unicode/utf8"

  "golang.org/x/net/idna"
  "golang.org/x/text/cases"
  "golang.org/x/text/language"
)


// ------ 公共定义 ------
// 规则标准化使用的大小写转换器、IDNA 配置和字段校验表达式。
var (
  ruleCaseFold = cases.Fold()
  ruleUpper    = cases.Upper(language.Und)
  domainIDNA   = idna.New(
    idna.MapForLookup(),
    idna.StrictDomainName(true),
    idna.ValidateLabels(true),
    idna.BidiRule(),
    idna.Transitional(false),
  )
  reASN      = regexp.MustCompile("^[0-9]+$")
  reASPrefix = regexp.MustCompile("^AS\\s*[0-9]+$")
  reGeoIP    = regexp.MustCompile("^[A-Z]{2}$")
)
// Quantumult X 专用规则类型别名。
var quantumultXRuleTypes = ruleTypeSet(
  "HOST", "HOST-SUFFIX", "HOST-KEYWORD", "HOST-WILDCARD", "IP6-CIDR",
)
// 可作为域名规则处理的规则类型集合。
var domainRuleTypes = ruleTypeSet("DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD")
// 判断字符是否属于 Python 兼容的空白字符。
func isPythonSpace(r rune) bool {
  return unicode.IsSpace(r) || r >= '\u001c' && r <= '\u001f'
}
// 按 Python 的空白字符规则去除字符串两端空白。
func pythonTrimSpace(value string) string {
  return strings.TrimFunc(value, isPythonSpace)
}
// 校验域名并转换为标准 ASCII/IDNA 表示。


// ------ 域名标准化模块 ------
func NormalizeDomain(value string) (string, bool) {
  domain := pythonTrimSpace(value)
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
  encoded, err := domainIDNA.ToASCII(domain)
  if err != nil {
    return "", false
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
  return strings.ToLower(encoded), true
}
// ParseRuleListAuto 逐行识别规则类型并解析混合规则列表。


// ------ 规则列表解析模块 ------
func ParseRuleListAuto(content string) ([]string, error) {
  // 拆分文本行并统一处理换行边界。
  splitLines := func(content string) []string {
    if content == "" {
      return nil
    }
    var lines []string
    start := 0
    for index := 0; index < len(content); {
      r, size := utf8.DecodeRuneInString(content[index:])
      if r != '\n' && r != '\r' && r != '\v' && r != '\f' &&
        r != '\u001c' && r != '\u001d' && r != '\u001e' &&
        r != '\u0085' && r != '\u2028' && r != '\u2029' {
        index += size
        continue
      }
      lines = append(lines, content[start:index])
      index += size
      if r == '\r' && index < len(content) && content[index] == '\n' {
        index++
      }
      start = index
    }
    if start < len(content) {
      lines = append(lines, content[start:])
    }
    return lines
  }
  // 判断字符是否为 ASCII 数字。
  isASCIIDigit := func(r rune) bool        { return r >= '0' && r <= '9' }
  // 判断字符是否为 ASCII 字母。
  isASCIIAlpha := func(r rune) bool        { return r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' }
  // 判断字符是否为 ASCII 大写字母。
  isASCIIUpper := func(r rune) bool        { return r >= 'A' && r <= 'Z' }
  // 判断字符是否为 ASCII 字母或数字。
  isASCIIAlphaNumeric := func(r rune) bool { return isASCIIAlpha(r) || isASCIIDigit(r) }
  // 校验并标准化 IPv4 或 IPv6 地址及网段。
  normalizeIP := func(value string, version int) (string, bool) {
    value = pythonTrimSpace(value)
    var prefix netip.Prefix
    var zone string
    var err error
    if slash := strings.IndexByte(value, '/'); slash >= 0 {
      addressText, prefixText := value[:slash], value[slash+1:]
      if percent := strings.IndexByte(addressText, '%'); percent >= 0 {
        zone = addressText[percent+1:]
        if zone == "" || strings.Contains(zone, "%") || strings.Contains(zone, "/") {
          return "", false
        }
        addressText = addressText[:percent]
      }
      prefix, err = netip.ParsePrefix(addressText + "/" + prefixText)
      if err != nil {
        return "", false
      }
      prefix = prefix.Masked()
    } else {
      var addr netip.Addr
      addr, err = netip.ParseAddr(value)
      if err != nil {
        return "", false
      }
      zone = addr.Zone()
      if zone != "" {
        addr = addr.WithZone("")
      }
      bits := 128
      if addr.Is4() {
        bits = 32
      }
      prefix = netip.PrefixFrom(addr, bits)
    }
    if version == 4 && !prefix.Addr().Is4() {
      return "", false
    }
    if version == 6 && !prefix.Addr().Is6() {
      return "", false
    }
    if zone != "" && !prefix.Addr().Is6() {
      return "", false
    }
    // IPv6 区域标识仅在主机地址 /128 时保留。
    if zone != "" && prefix.Bits() == 128 {
      return prefix.Addr().String() + "%" + zone + "/128", true
    }
    return prefix.String(), true
  }
  // 校验并标准化域名通配表达式。
  normalizeDomainWildcard := func(value string) (string, bool) {
    source := pythonTrimSpace(value)
    if source == "" {
      return "", false
    }
    for _, r := range source {
      if isPythonSpace(r) {
        return "", false
      }
    }
    var chars []rune
    inSet := false
    for _, r := range source {
      switch {
      case r == '[' && !inSet:
        inSet = true
        chars = append(chars, r)
      case r == ']' && inSet:
        inSet = false
        chars = append(chars, r)
      case r == '.' && !inSet:
        if len(chars) == 0 || chars[len(chars)-1] == '.' {
          return "", false
        }
        chars = append(chars, r)
      default:
        chars = append(chars, r)
      }
    }
    if inSet || (len(chars) > 0 && chars[len(chars)-1] == '.') {
      return "", false
    }
    pattern := string(chars)
    if pattern == "" || len(pattern) > 253 {
      return "", false
    }
    allowed := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789.-_*?[]"
    allowed += "!^"
    for _, r := range pattern {
      if !strings.ContainsRune(allowed, r) {
        return "", false
      }
    }
    for index := 0; index < len(pattern); {
      char := pattern[index]
      if char == ']' || char == '!' || char == '^' {
        return "", false
      }
      if char != '[' {
        index++
        continue
      }
      end := strings.IndexByte(pattern[index+1:], ']')
      if end < 0 {
        return "", false
      }
      end += index + 1
      expression := pattern[index+1 : end]
      if expression == "" || strings.Contains(expression, "[") {
        return "", false
      }
      if strings.HasPrefix(expression, "!") || strings.HasPrefix(expression, "^") {
        expression = expression[1:]
      }
      if expression == "" || strings.ContainsAny(expression, "!^") {
        return "", false
      }
      for _, r := range expression {
        if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._-", r) {
          return "", false
        }
      }
      rangeEndpoints := make(map[int]bool)
      for pos := 0; pos < len(expression); pos++ {
        if expression[pos] != '-' {
          continue
        }
        if pos == 0 || pos == len(expression)-1 {
          return "", false
        }
        left, right := rune(expression[pos-1]), rune(expression[pos+1])
        if !isASCIIAlphaNumeric(left) || !isASCIIAlphaNumeric(right) {
          return "", false
        }
        if isASCIIDigit(left) != isASCIIDigit(right) {
          return "", false
        }
        if isASCIIAlpha(left) && (isASCIIUpper(left) != isASCIIUpper(right)) {
          return "", false
        }
        if unicode.ToLower(left) >= unicode.ToLower(right) || rangeEndpoints[pos-1] || rangeEndpoints[pos+1] {
          return "", false
        }
        rangeEndpoints[pos-1], rangeEndpoints[pos+1] = true, true
      }
      index = end + 1
    }
    return strings.ToLower(pattern), true
  }
  // 校验并标准化 ASN 编号或允许的 ASN 表达形式。
  normalizeASN := func(value string) (string, bool) {
    original := pythonTrimSpace(value)
    asn := ruleUpper.String(original)
    if asn == "UNKNOWN" {
      return "UNKNOWN", true
    }
    if asn == "AS" {
      return "", false
    }
    if reASPrefix.MatchString(asn) {
      asn = strings.TrimSpace(asn[2:])
    }
    if reASN.MatchString(asn) {
      asn = strings.TrimLeft(asn, "0")
      if asn == "" {
        asn = "0"
      }
      if len(asn) > 10 {
        return "", false
      }
      number, err := strconv.ParseUint(asn, 10, 32)
      if err != nil || number < 1 || number > 4294967295 {
        return "", false
      }
      return strconv.FormatUint(number, 10), true
    }
    return "", false
  }
  // 检查字符串中是否包含空白字符。
  containsWhitespace := func(value string) bool {
    for _, r := range value {
      if isPythonSpace(r) {
        return true
      }
    }
    return false
  }
  // 检查字符串中是否包含控制字符。
  containsControl := func(value string) bool {
    for _, r := range value {
      if unicode.IsControl(r) {
        return true
      }
    }
    return false
  }
  // 按规则类型校验字段，并生成统一格式的规则。
  normalizeRule := func(ruleType, value string, line int) (string, error) {
    if value == "" {
      return "", fmt.Errorf("missing rule value at line %d", line)
    }
    switch ruleType {
    case "DOMAIN", "DOMAIN-SUFFIX":
      domain, ok := NormalizeDomain(value)
      if !ok {
        return "", fmt.Errorf("invalid domain at line %d: %s", line, value)
      }
      return ruleType + "," + domain, nil
    case "DOMAIN-WILDCARD":
      pattern, ok := normalizeDomainWildcard(value)
      if !ok {
        return "", fmt.Errorf("invalid domain wildcard at line %d: %s", line, value)
      }
      return ruleType + "," + pattern, nil
    case "DOMAIN-KEYWORD":
      keyword := pythonTrimSpace(value)
      if keyword == "" || strings.ContainsAny(keyword, ",\\") || containsWhitespace(keyword) || containsControl(keyword) {
        return "", fmt.Errorf("invalid domain keyword at line %d: %s", line, value)
      }
      return ruleType + "," + strings.ToLower(keyword), nil
    case "USER-AGENT":
      ua := pythonTrimSpace(value)
      if ua == "" || strings.ContainsRune(ua, '\\') || containsControl(ua) {
        return "", fmt.Errorf("invalid user-agent at line %d: %s", line, value)
      }
      if strings.ContainsAny(ua, ",\"") {
        ua = "\"" + strings.ReplaceAll(ua, "\"", "\"\"") + "\""
      }
      return ruleType + "," + ua, nil
    case "IP-CIDR", "IP-CIDR6":
      version, label := 4, "IPv4"
      if ruleType == "IP-CIDR6" {
        version, label = 6, "IPv6"
      }
      network, ok := normalizeIP(value, version)
      if !ok {
        return "", fmt.Errorf("invalid %s address or network at line %d: %s", label, line, value)
      }
      return ruleType + "," + network, nil
    case "IP-ASN":
      asn, ok := normalizeASN(value)
      if !ok {
        return "", fmt.Errorf("invalid ASN at line %d: %s", line, value)
      }
      return ruleType + "," + asn, nil
    case "GEOIP":
      region := ruleUpper.String(pythonTrimSpace(value))
      if region != "LAN" && region != "UNKNOWN" && !reGeoIP.MatchString(region) {
        return "", fmt.Errorf("invalid GeoIP country or region code at line %d: %s", line, value)
      }
      return ruleType + "," + region, nil
    default:
      return "", fmt.Errorf("unsupported rule type at line %d: %s", line, ruleType)
    }
  }
  // 按统一规则语法拆分字段。
  splitRuleFields := func(line string, lineNumber int) ([]string, error) {
    var fields []string
    var field strings.Builder
    quoted, closedQuote := false, false
    runes := []rune(line)
    for i := 0; i < len(runes); i++ {
      char := runes[i]
      if quoted {
        if char == '"' {
          if i+1 < len(runes) && runes[i+1] == '"' {
            field.WriteRune('"')
            i++
          } else {
            quoted, closedQuote = false, true
          }
        } else {
          field.WriteRune(char)
        }
      } else if closedQuote {
        if char == ',' {
          fields = append(fields, pythonTrimSpace(field.String()))
          field.Reset()
          closedQuote = false
        } else if !isPythonSpace(char) {
          return nil, fmt.Errorf("invalid quoted field at line %d", lineNumber)
        }
      } else if char == '"' && pythonTrimSpace(field.String()) == "" {
        quoted = true
        field.Reset()
      } else if char == '"' {
        return nil, fmt.Errorf("unexpected quote at line %d", lineNumber)
      } else if char == ',' {
        fields = append(fields, pythonTrimSpace(field.String()))
        field.Reset()
      } else {
        field.WriteRune(char)
      }
    }
    if quoted {
      return nil, fmt.Errorf("unclosed quoted field at line %d", lineNumber)
    }
    fields = append(fields, pythonTrimSpace(field.String()))
    return fields, nil
  }
  // 将规则字段转换为统一类型并校验规则内容。
  normalizeRuleFields := func(parts []string, lineNumber int) (string, error) {
    if len(parts) < 2 {
      return "", fmt.Errorf("missing rule value at line %d", lineNumber)
    }
    sourceType := ruleUpper.String(parts[0])
    if !knownTypes[sourceType] && !quantumultXRuleTypes[sourceType] {
      return "", fmt.Errorf("unsupported rule type at line %d: %s", lineNumber, sourceType)
    }
    mapped := sourceType
    switch sourceType {
    case "HOST":
      mapped = "DOMAIN"
    case "HOST-SUFFIX":
      mapped = "DOMAIN-SUFFIX"
    case "HOST-KEYWORD":
      mapped = "DOMAIN-KEYWORD"
    case "HOST-WILDCARD":
      mapped = "DOMAIN-WILDCARD"
    case "IP6-CIDR":
      mapped = "IP-CIDR6"
    }
    if !knownTypes[mapped] {
      return "", fmt.Errorf("unsupported rule type at line %d: %s", lineNumber, sourceType)
    }
    if mapped == "USER-AGENT" {
      return normalizeRule(mapped, strings.Join(parts[1:], ","), lineNumber)
    }
    if parts[1] == "" {
      return "", fmt.Errorf("missing rule value at line %d", lineNumber)
    }
    for _, field := range parts[2:] {
      if pythonTrimSpace(field) == "" {
        return "", fmt.Errorf("empty policy or parameter at line %d", lineNumber)
      }
    }
    return normalizeRule(mapped, parts[1], lineNumber)
  }
  // 解析带规则类型的一行规则。
  parseTypedRule := func(line string, lineNumber int) (string, error) {
    parts, err := splitRuleFields(line, lineNumber)
    if err != nil {
      return "", err
    }
    return normalizeRuleFields(parts, lineNumber)
  }
  // 解析点号后缀或裸域名简写。
  parseBareDomainRule := func(line string, lineNumber int) (string, error) {
    if strings.HasPrefix(line, ".") {
      domain, ok := NormalizeDomain(line[1:])
      if !ok {
        return "", fmt.Errorf("invalid domain suffix at line %d: %s", lineNumber, line)
      }
      return "DOMAIN-SUFFIX," + domain, nil
    }
    domain, ok := NormalizeDomain(line)
    if !ok {
      return "", fmt.Errorf("invalid domain at line %d: %s", lineNumber, line)
    }
    return "DOMAIN," + domain, nil
  }
  // 解析没有显式规则类型的域名、IP 地址或网段。
  parseStandaloneRule := func(line string, lineNumber int) (string, error) {
    if strings.HasPrefix(line, ".") {
      return parseBareDomainRule(line, lineNumber)
    }
    if prefix, err := netip.ParsePrefix(line); err == nil {
      ruleType := "IP-CIDR6"
      if prefix.Addr().Is4() {
        ruleType = "IP-CIDR"
      }
      return normalizeRule(ruleType, line, lineNumber)
    }
    if address, err := netip.ParseAddr(line); err == nil {
      ruleType := "IP-CIDR6"
      if address.Is4() {
        ruleType = "IP-CIDR"
      }
      return normalizeRule(ruleType, line, lineNumber)
    }
    if _, ok := NormalizeDomain(line); ok {
      return parseBareDomainRule(line, lineNumber)
    }
    return "", fmt.Errorf("unrecognized standalone domain or IP at line %d: %s", lineNumber, line)
  }
  if !utf8.ValidString(content) {
    return nil, fmt.Errorf("source is not valid UTF-8")
  }
  content = strings.TrimPrefix(content, "\ufeff")
  seen := make(map[string]bool)
  rules := make([]string, 0)
  hasRules := false
  for lineNumber, raw := range splitLines(content) {
    line := pythonTrimSpace(raw)
    if line == "" || strings.HasPrefix(line, "#") ||
      strings.HasPrefix(line, "//") || strings.HasPrefix(line, ";") {
      continue
    }
    hasRules = true
    var rule string
    var err error
    if strings.Contains(line, ",") {
      rule, err = parseTypedRule(line, lineNumber+1)
    } else {
      rule, err = parseStandaloneRule(line, lineNumber+1)
    }
    if err != nil {
      return nil, err
    }
    kind, value, _ := strings.Cut(rule, ",")
    key := rule
    if domainRuleTypes[kind] {
      key = kind + "," + ruleCaseFold.String(value)
    }
    if !seen[key] {
      seen[key] = true
      rules = append(rules, rule)
    }
  }
  if !hasRules {
    return nil, fmt.Errorf("source contains no rules")
  }
  return rules, nil
}
// 使用通用解析器自动识别规则格式。


// ------ 自定义来源适配模块 ------
func parseCustomSource(source sourceData, root string, fetchSource func(string) (string, error), report *sourceReport) (parsedSource, error) {
  content, err := fetchSource(source.Config.Args.URI)
  if err != nil {
    return parsedSource{}, err
  }
  rules := []string{}
  warnings := []string{}
  for lineNumber, line := range strings.Split(content, "\n") {
    line = strings.TrimSpace(line)
    if line == "" || strings.HasPrefix(line, "#") ||
      strings.HasPrefix(line, "//") || strings.HasPrefix(line, ";") {
      continue
    }
    parsed, err := ParseRuleListAuto(line)
    if err != nil || len(parsed) != 1 {
      if err == nil {
        err = fmt.Errorf("expected exactly one normalized rule, got %d", len(parsed))
      }
      warnings = append(warnings, fmt.Sprintf("第 %d 行 %q：%v", lineNumber+1, line, err))
      continue
    }
    rules = append(rules, parsed[0])
  }
  report.Warnings = append(report.Warnings, warnings...)
  if len(rules) == 0 {
    return parsedSource{}, fmt.Errorf("automatic rule format detection found no valid rules")
  }
  return parsedSource{Rules: rules}, nil
}
