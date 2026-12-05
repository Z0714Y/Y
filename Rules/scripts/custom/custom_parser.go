// 文件说明：custom_parser.go
// 1. 功能目标
//  自动识别并解析常见代理客户端规则及纯域名、IP/CIDR 列表，统一转换为通用规则格式。
// 2. 支持格式
//  Loon、Quantumult X、Egern、Shadowrocket、Surge、Stash、Clash、Mihomo、Standard。
//  同时支持纯域名列表和纯 IP/CIDR 列表；具体语法以解析器实际校验范围为准。
// 3. 转换示例
//  HOST-SUFFIX,example.com -> DOMAIN-SUFFIX,example.com
//  DOMAIN,example.com -> DOMAIN,example.com
//  .example.com -> DOMAIN-SUFFIX,example.com
//  www.example.com -> DOMAIN,www.example.com
//  192.0.2.0/24 -> IP-CIDR,192.0.2.0/24
// 4. 输出格式
//  统一通用规则类型包括 DOMAIN、DOMAIN-SUFFIX、DOMAIN-KEYWORD、DOMAIN-WILDCARD、URL-REGEX、USER-AGENT、
//  IP-CIDR、IP-CIDR6、IP-ASN 和 GEOIP。
// 5. 处理边界
//  只负责格式识别、字段解析、校验和标准化；不负责下载数据、合并规则或写入文件。

package custom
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
  reASPrefix = regexp.MustCompile("^AS[0-9]+$")
  reGeoIP    = regexp.MustCompile("^[A-Z]{2}$")
)

// 保存不同客户端格式解析时使用的兼容选项。
type clientOptions struct {
  types                 map[string]bool
  errorName             string
  missingName           string
  wildcardErrorName     string
  rejectWildcardClasses map[string]bool
  allowWildcardNegation bool
  allowGeoIPLAN         bool
  allowGeoIPUnknown     bool
  allowASNUnknown       bool
  allowASPrefix         bool
  allowASNNames         bool
}

// 通用客户端格式可使用的标准规则类型集合。
var commonRuleTypes = typeSet(
  "DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "URL-REGEX",
  "USER-AGENT", "IP-CIDR", "IP-CIDR6", "IP-ASN", "GEOIP",
)

// 可作为域名规则处理的规则类型集合。
var domainRuleTypes = typeSet("DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD")

// 将规则类型列表转换为便于查询的集合。
func typeSet(values ...string) map[string]bool {
  result := make(map[string]bool, len(values))
  for _, value := range values {
    result[value] = true
  }
  return result
}

// 各客户端规则格式对应的类型映射和兼容性选项。
var clientConfigs = map[string]clientOptions{
  "loon": {
    types: commonRuleTypes, errorName: "Loon", allowWildcardNegation: true,
  },
  "quantumult-x": {
    types:     typeSet("HOST", "HOST-SUFFIX", "HOST-KEYWORD", "HOST-WILDCARD", "USER-AGENT", "IP-CIDR", "IP6-CIDR", "IP-ASN", "GEOIP"),
    errorName: "Quantumult X", missingName: "Quantumult X rule",
    rejectWildcardClasses: typeSet("HOST-WILDCARD"),
  },
  "egern": {
    types: commonRuleTypes, errorName: "Egern", missingName: "Egern rule",
    allowASNNames: true, allowASPrefix: true,
  },
  "shadowrocket": {
    types: commonRuleTypes, errorName: "Shadowrocket", missingName: "Shadowrocket rule",
    rejectWildcardClasses: typeSet("DOMAIN-WILDCARD"),
  },
  "surge": {
    types: commonRuleTypes, errorName: "Surge", missingName: "Surge rule",
    allowGeoIPUnknown: true, allowASNUnknown: true, allowASPrefix: true,
  },
  "stash": {
    types: commonRuleTypes, errorName: "Stash", missingName: "Stash classical rule",
    rejectWildcardClasses: typeSet("DOMAIN-WILDCARD"),
    allowGeoIPLAN:         true, allowGeoIPUnknown: true, allowASNUnknown: true,
  },
  "standard": {
    types: commonRuleTypes, errorName: "standard",
    allowGeoIPUnknown: true, allowASNUnknown: true, allowASPrefix: true,
  },
  "clash": {
    types:     typeSet("DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "IP-CIDR", "IP-CIDR6", "GEOIP"),
    errorName: "Clash", missingName: "Clash classical rule",
  },
  "mihomo": {
    types:     typeSet("DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "IP-CIDR", "IP-CIDR6", "IP-ASN", "GEOIP"),
    errorName: "Mihomo classical", missingName: "Mihomo classical rule",
    wildcardErrorName: "Mihomo", rejectWildcardClasses: typeSet("DOMAIN-WILDCARD"),
  },
}

// 保存纯域名列表解析时使用的格式选项。
type domainListOptions struct {
  suffixPrefix    string
  rejectDotPrefix bool
  dotPrefix       bool
}

// 纯域名列表格式对应的前缀和校验选项。
var domainListConfigs = map[string]domainListOptions{
  "Stash":  {suffixPrefix: "+.", rejectDotPrefix: true},
  "Mihomo": {suffixPrefix: "+.", dotPrefix: true},
}

// 校验域名并转换为标准 ASCII/IDNA 表示。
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
  originalLabels := strings.Split(domain, ".")
  encodedLabels := strings.Split(encoded, ".")
  if len(originalLabels) == len(encodedLabels) {
    for i, label := range originalLabels {
      if isASCII(label) {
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
func isASCII(value string) bool {
  for _, r := range value {
    if r > unicode.MaxASCII {
      return false
    }
  }
  return true
}

// 校验并标准化 IPv4 或 IPv6 地址及网段。
func normalizeIP(value string, version int) (string, bool) {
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
  // Python ipaddress preserves an IPv6 scope ID only for a host-sized /128.
  if zone != "" && prefix.Bits() == 128 {
    return prefix.Addr().String() + "%" + zone + "/128", true
  }
  return prefix.String(), true
}
// 校验并标准化域名通配表达式。
func normalizeDomainWildcard(value string, allowNegation bool) (string, bool) {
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
  if allowNegation {
    allowed += "!^"
  }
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
      if !allowNegation {
        return "", false
      }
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
  return pattern, true
}

// 判断字符是否为 ASCII 字母或数字。
func isASCIIAlphaNumeric(r rune) bool { return isASCIIAlpha(r) || isASCIIDigit(r) }
// 判断字符是否为 ASCII 数字。
func isASCIIDigit(r rune) bool        { return r >= '0' && r <= '9' }
// 判断字符是否为 ASCII 字母。
func isASCIIAlpha(r rune) bool        { return r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' }
// 判断字符是否为 ASCII 大写字母。
func isASCIIUpper(r rune) bool        { return r >= 'A' && r <= 'Z' }

// 校验并标准化 ASN 编号或允许的 ASN 表达形式。
func normalizeASN(value string, allowPrefix, allowUnknown, allowName bool) (string, bool) {
  original := pythonTrimSpace(value)
  asn := ruleUpper.String(original)
  if asn == "UNKNOWN" {
    return "UNKNOWN", allowUnknown
  }
  if asn == "AS" {
    return "", false
  }
  if reASPrefix.MatchString(asn) {
    if !allowPrefix {
      return "", false
    }
    asn = asn[2:]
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
  if allowName && original != "" && isAlphaNumericRune([]rune(original)[0]) && containsLetter(original) {
    for _, r := range original {
      if !(unicode.IsLetter(r) || unicode.IsNumber(r) || strings.ContainsRune(" .,&()'/_-+", r)) {
        return "", false
      }
    }
    return original, true
  }
  return "", false
}

// 判断 Unicode 字符是否为字母或数字。
func isAlphaNumericRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }
// 检查字符串中是否包含字母字符。
func containsLetter(value string) bool {
  for _, r := range value {
    if unicode.IsLetter(r) {
      return true
    }
  }
  return false
}

// 按规则类型校验字段，并生成统一格式的规则。
func normalizeRule(ruleType, value string, line int, options clientOptions) (string, error) {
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
    pattern, ok := normalizeDomainWildcard(value, options.allowWildcardNegation)
    if !ok {
      return "", fmt.Errorf("invalid domain wildcard at line %d: %s", line, value)
    }
    return ruleType + "," + pattern, nil
  case "DOMAIN-KEYWORD":
    keyword := pythonTrimSpace(value)
    if keyword == "" || strings.ContainsAny(keyword, ",\\") || containsWhitespace(keyword) {
      return "", fmt.Errorf("invalid domain keyword at line %d: %s", line, value)
    }
    return ruleType + "," + keyword, nil
  case "URL-REGEX":
    pattern := pythonTrimSpace(value)
    if pattern == "" {
      return "", fmt.Errorf("invalid URL regular expression at line %d: empty pattern", line)
    }
    if _, err := regexp.Compile(pattern); err != nil {
      return "", fmt.Errorf("invalid URL regular expression at line %d: %w", line, err)
    }
    return ruleType + "," + pattern, nil
  case "USER-AGENT":
    ua := pythonTrimSpace(value)
    if ua == "" || strings.ContainsAny(ua, "\\\n\r") {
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
    asn, ok := normalizeASN(value, options.allowASPrefix, options.allowASNUnknown, options.allowASNNames)
    if !ok {
      return "", fmt.Errorf("invalid ASN at line %d: %s", line, value)
    }
    return ruleType + "," + asn, nil
  case "GEOIP":
    region := ruleUpper.String(pythonTrimSpace(value))
    if region != "LAN" || !options.allowGeoIPLAN {
      if region != "UNKNOWN" || !options.allowGeoIPUnknown {
        if !reGeoIP.MatchString(region) {
          return "", fmt.Errorf("invalid GeoIP country or region code at line %d: %s", line, value)
        }
      }
    }
    return ruleType + "," + region, nil
  default:
    return "", fmt.Errorf("unsupported rule type at line %d: %s", line, ruleType)
  }
}

// 判断字符是否属于 Python 兼容的空白字符。
func isPythonSpace(r rune) bool {
  return unicode.IsSpace(r) || r >= '\u001c' && r <= '\u001f'
}

// 按 Python 的空白字符规则去除字符串两端空白。
func pythonTrimSpace(value string) string {
  return strings.TrimFunc(value, isPythonSpace)
}

// 按 Python 的空白字符规则去除字符串右侧空白。
func pythonTrimRightSpace(value string) string {
  return strings.TrimRightFunc(value, isPythonSpace)
}

// 检查字符串中是否包含空白字符。
func containsWhitespace(value string) bool {
  for _, r := range value {
    if isPythonSpace(r) {
      return true
    }
  }
  return false
}

// 按通用规则语法拆分字段，并检查字段结构。
func splitRuleFields(line string, lineNumber int) ([]string, error) {
  parts := strings.Split(line, ",")
  for i := range parts {
    parts[i] = pythonTrimSpace(parts[i])
  }
  if len(parts) > 1 && (strings.Contains(parts[1], "\"") || strings.Contains(parts[1], "'")) {
    return nil, fmt.Errorf("quoted rule values are not supported at line %d", lineNumber)
  }
  return parts, nil
}

// 移除 Surge 规则行中位于规则内容之后的行内注释。
func stripSurgeInlineComment(line string) string {
  var quote rune
  atFieldStart := true
  runes := []rune(line)
  for i := 0; i < len(runes); i++ {
    char := runes[i]
    if quote != 0 {
      if char == quote {
        if i+1 < len(runes) && runes[i+1] == quote {
          i++
        } else {
          quote = 0
        }
      }
    } else if char == ',' {
      atFieldStart = true
    } else if isPythonSpace(char) && atFieldStart {
    } else if (char == '"' || char == '\'') && atFieldStart {
      quote = char
      atFieldStart = false
    } else if char == '#' || char == ';' || (char == '/' && i+1 < len(runes) && runes[i+1] == '/') {
      return pythonTrimRightSpace(string(runes[:i]))
    } else {
      atFieldStart = false
    }
  }
  return pythonTrimRightSpace(line)
}

// 按 Standard 规则语法拆分字段。
func splitStandardRuleFields(line string, lineNumber int) ([]string, error) {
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

// 按 Surge 规则语法拆分字段，并处理其专用注释规则。
func splitSurgeRuleFields(line string, lineNumber int) ([]string, error) {
  var fields []string
  var field strings.Builder
  var quote rune
  closedQuote := false
  runes := []rune(line)
  for i := 0; i < len(runes); i++ {
    char := runes[i]
    if quote != 0 {
      if char == quote {
        if i+1 < len(runes) && runes[i+1] == quote {
          field.WriteRune(char)
          i++
        } else {
          quote = 0
          closedQuote = true
        }
      } else {
        field.WriteRune(char)
      }
    } else if closedQuote {
      if char == ',' {
        fields = append(fields, pythonTrimSpace(field.String()))
        fields = append(fields, pythonTrimSpace(string(runes[i+1:])))
        return fields, nil
      } else if !isPythonSpace(char) {
        return nil, fmt.Errorf("invalid quoted field at line %d", lineNumber)
      }
    } else if (char == '"' || char == '\'') && pythonTrimSpace(field.String()) == "" {
      quote = char
      field.Reset()
    } else if char == '"' {
      return nil, fmt.Errorf("unexpected quote at line %d", lineNumber)
    } else if char == '\'' {
      field.WriteRune(char)
    } else if char == ',' {
      fields = append(fields, pythonTrimSpace(field.String()))
      field.Reset()
      if len(fields) == 2 {
        fields = append(fields, pythonTrimSpace(string(runes[i+1:])))
        return fields, nil
      }
    } else {
      field.WriteRune(char)
    }
  }
  if quote != 0 {
    return nil, fmt.Errorf("unclosed quoted field at line %d", lineNumber)
  }
  fields = append(fields, pythonTrimSpace(field.String()))
  return fields, nil
}

// 按指定客户端的字段约定转换并校验规则字段。
func normalizeClientFields(parts []string, lineNumber int, client string) (string, error) {
  options := clientConfigs[client]
  sourceType := ruleUpper.String(parts[0])
  if !options.types[sourceType] {
    return "", fmt.Errorf("unsupported %s rule type at line %d: %s", options.errorName, lineNumber, sourceType)
  }
  if len(parts) < 2 || parts[1] == "" {
    if options.missingName != "" {
      return "", fmt.Errorf("invalid %s at line %d: expected type,value[,policy][,parameters]", options.missingName, lineNumber)
    }
    return "", fmt.Errorf("missing rule value at line %d", lineNumber)
  }
  if len(parts) > 2 {
    for _, field := range strings.Split(strings.Join(parts[2:], ","), ",") {
      if pythonTrimSpace(field) == "" {
        return "", fmt.Errorf("empty policy or parameter at line %d", lineNumber)
      }
    }
  }
  if options.rejectWildcardClasses[sourceType] && strings.ContainsAny(parts[1], "[]") {
    errorName := options.wildcardErrorName
    if errorName == "" {
      errorName = options.errorName
    }
    return "", fmt.Errorf("unsupported %s domain wildcard syntax at line %d: %s", errorName, lineNumber, parts[1])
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
  return normalizeRule(mapped, parts[1], lineNumber, options)
}

// 解析指定客户端格式的一条规则。
func parseClientRule(line string, lineNumber int, client string) (string, error) {
  parts, err := splitRuleFields(line, lineNumber)
  if err != nil {
    return "", err
  }
  return normalizeClientFields(parts, lineNumber, client)
}

// 将纯域名列表中的一行转换为统一域名规则。
func parseDomainListRule(line string, lineNumber int, client string) (string, error) {
  options := domainListConfigs[client]
  if options.rejectDotPrefix && strings.HasPrefix(line, ".") {
    return "", fmt.Errorf("invalid %s domain rule at line %d: use +. for suffix matching", client, lineNumber)
  }
  if strings.Contains(line, ",") {
    message := "one domain or wildcard per line"
    if client == "Mihomo" {
      message = "one domain per line"
    }
    return "", fmt.Errorf("invalid %s domain rule at line %d: expected %s", client, lineNumber, message)
  }
  if strings.HasPrefix(line, options.suffixPrefix) {
    domain, ok := NormalizeDomain(line[2:])
    if !ok {
      return "", fmt.Errorf("invalid %s domain suffix at line %d: %s", client, lineNumber, line)
    }
    return "DOMAIN-SUFFIX," + domain, nil
  }
  if options.dotPrefix && strings.HasPrefix(line, ".") {
    domain, ok := NormalizeDomain(line[1:])
    if !ok {
      return "", fmt.Errorf("invalid Mihomo subdomain rule at line %d: %s", lineNumber, line)
    }
    return "DOMAIN-WILDCARD,*." + domain, nil
  }
  if strings.ContainsAny(line, "*?") {
    if strings.ContainsAny(line, "[]") {
      return "", fmt.Errorf("unsupported %s domain wildcard syntax at line %d: %s", client, lineNumber, line)
    }
    pattern, ok := normalizeDomainWildcard(line, false)
    if !ok {
      return "", fmt.Errorf("invalid %s domain wildcard at line %d: %s", client, lineNumber, line)
    }
    return "DOMAIN-WILDCARD," + pattern, nil
  }
  domain, ok := NormalizeDomain(line)
  if !ok {
    return "", fmt.Errorf("invalid %s domain at line %d: %s", client, lineNumber, line)
  }
  return "DOMAIN-SUFFIX," + domain, nil
}

// 将纯 IP/CIDR 列表中的一行转换为统一 IP 规则。
func parseIPCIDRListRule(line string, lineNumber int, client string) (string, error) {
  if !strings.Contains(line, "/") {
    return "", fmt.Errorf("invalid %s IP-CIDR rule at line %d: CIDR prefix is required", client, lineNumber)
  }
  if strings.Contains(line, ",") {
    return "", fmt.Errorf("invalid %s IP-CIDR rule at line %d: expected one IP address or network per line", client, lineNumber)
  }
  version, kind := 4, "IP-CIDR"
  if strings.Contains(line, ":") {
    version, kind = 6, "IP-CIDR6"
  }
  network, ok := normalizeIP(line, version)
  if !ok {
    return "", fmt.Errorf("invalid %s IP-CIDR address or network at line %d: %s", client, lineNumber, line)
  }
  return kind + "," + network, nil
}

// 解析与 Surge 语法兼容的单条规则。
func parseSurgeCompatibleRule(line string, lineNumber int, client string) (string, error) {
  line = stripSurgeInlineComment(line)
  parts, err := splitSurgeRuleFields(line, lineNumber)
  if err != nil {
    return "", err
  }
  return normalizeClientFields(parts, lineNumber, client)
}

// 解析一条 Loon 规则。
func parseLoonRule(line string, lineNumber int) (string, error) {
  if !strings.Contains(line, ",") {
    if strings.HasPrefix(line, ".") {
      domain, ok := NormalizeDomain(line[1:])
      if !ok {
        return "", fmt.Errorf("invalid Loon domain suffix at line %d: %s", lineNumber, line)
      }
      return "DOMAIN-SUFFIX," + domain, nil
    }
    domain, ok := NormalizeDomain(line)
    if !ok {
      return "", fmt.Errorf("invalid Loon domain at line %d: %s", lineNumber, line)
    }
    return "DOMAIN," + domain, nil
  }
  parts, err := splitRuleFields(line, lineNumber)
  if err != nil {
    return "", err
  }
  return normalizeClientFields(parts, lineNumber, "loon")
}

// 解析一条 Standard 格式规则。
func parseStandardRule(line string, lineNumber int) (string, error) {
  if !strings.Contains(line, ",") {
    if domain, ok := NormalizeDomain(line); ok {
      return "DOMAIN-SUFFIX," + domain, nil
    }
    if network, ok := normalizeIP(line, 4); ok {
      return "IP-CIDR," + network, nil
    }
    if network, ok := normalizeIP(line, 6); ok {
      return "IP-CIDR6," + network, nil
    }
    return "", fmt.Errorf("invalid standalone domain or IP at line %d: %s", lineNumber, line)
  }
  parts, err := splitStandardRuleFields(line, lineNumber)
  if err != nil {
    return "", err
  }
  if len(parts) != 2 {
    return "", fmt.Errorf("standard rules must contain exactly two fields at line %d", lineNumber)
  }
  return normalizeClientFields(parts, lineNumber, "standard")
}

// ParseRuleList 按指定格式解析规则列表；未提供格式时使用默认格式。
func ParseRuleList(content string, formats ...string) ([]string, error) {
  format := "standard"
  if len(formats) > 1 {
    return nil, fmt.Errorf("parseRuleList accepts at most one format")
  }
  if len(formats) == 1 {
    format = formats[0]
  }
  format = strings.ToLower(pythonTrimSpace(format))
  if _, ok := parserFormats[format]; !ok {
    return nil, fmt.Errorf("unsupported input format: %s", format)
  }
  content = strings.TrimPrefix(content, "\ufeff")
  seen := make(map[string]bool)
  rules := make([]string, 0)
  for lineNumber, raw := range splitLines(content) {
    line := pythonTrimSpace(raw)
    if line == "" || strings.HasPrefix(line, "#") {
      continue
    }
    if (format == "quantumult-x" || format == "surge" || format == "egern") &&
      (strings.HasPrefix(line, "//") || strings.HasPrefix(line, ";")) {
      continue
    }
    rule, err := parseByFormat(line, lineNumber+1, format)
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
  return rules, nil
}

// ParseRuleListAuto 根据规则内容自动判断格式并解析整个规则列表。
func ParseRuleListAuto(content string) ([]string, error) {
  format, err := detectRuleFormat(content)
  if err != nil { return nil, err }
  return ParseRuleList(content, format)
}

// 根据规则行特征判断输入内容所属的规则格式。
func detectRuleFormat(content string) (string, error) {
  hasRules, allIP, allDomainList, hasLoonSuffix := false, true, true, false
  for _, raw := range splitLines(content) {
    line := pythonTrimSpace(raw)
    if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") || strings.HasPrefix(line, ";") {
      continue
    }
    hasRules = true
    if strings.Contains(line, ",") {
      allIP, allDomainList = false, false
      continue
    }
    if _, err := netip.ParseAddr(line); err == nil {
      allDomainList = false
      continue
    }
    if _, err := netip.ParsePrefix(line); err == nil {
      allDomainList = false
      continue
    }
    domain := line
    if strings.HasPrefix(line, ".") {
      hasLoonSuffix = true
      domain = line[1:]
    }
    if _, ok := NormalizeDomain(domain); !ok {
      allIP, allDomainList = false, false
      continue
    }
    allIP = false
  }
  if !hasRules {
    return "", fmt.Errorf("source contains no rules")
  }
  if allIP {
    return "standard", nil
  }
  if allDomainList {
    return "loon", nil
  }
  if hasLoonSuffix {
    return "loon", nil
  }
  candidates := []string{"standard", "loon", "clash", "mihomo", "mihomo-domain", "stash-domain", "surge", "stash", "egern", "quantumult-x", "shadowrocket"}
  var firstErr error
  for _, format := range candidates {
    if _, err := ParseRuleList(content, format); err == nil {
      return format, nil
    } else if firstErr == nil {
      firstErr = err
    }
  }
  return "", fmt.Errorf("no supported rule format matched: %w", firstErr)
}

// ParseDomainList 解析纯域名列表，并保留旧解析入口的兼容性。
func ParseDomainList(content string) ([]string, error) {
  return ParseRuleList(content, "loon")
}

// 自动识别和显式解析支持的格式名称集合。
var parserFormats = typeSet(
  "loon", "quantumult-x", "egern", "shadowrocket", "surge", "stash",
  "standard", "clash", "mihomo", "mihomo-domain", "mihomo-ipcidr",
  "stash-domain", "stash-ipcidr",
)

// 根据格式名称分派单行规则解析器。
func parseByFormat(line string, lineNumber int, format string) (string, error) {
  switch format {
  case "loon":
    return parseLoonRule(line, lineNumber)
  case "quantumult-x":
    return parseClientRule(line, lineNumber, "quantumult-x")
  case "egern":
    return parseSurgeCompatibleRule(line, lineNumber, "egern")
  case "shadowrocket":
    return parseClientRule(line, lineNumber, "shadowrocket")
  case "surge":
    return parseSurgeCompatibleRule(line, lineNumber, "surge")
  case "stash":
    return parseClientRule(line, lineNumber, "stash")
  case "standard":
    return parseStandardRule(line, lineNumber)
  case "clash":
    return parseClientRule(line, lineNumber, "clash")
  case "mihomo":
    return parseClientRule(line, lineNumber, "mihomo")
  case "mihomo-domain":
    return parseDomainListRule(line, lineNumber, "Mihomo")
  case "mihomo-ipcidr":
    return parseIPCIDRListRule(line, lineNumber, "Mihomo")
  case "stash-domain":
    return parseDomainListRule(line, lineNumber, "Stash")
  case "stash-ipcidr":
    return parseIPCIDRListRule(line, lineNumber, "Stash")
  default:
    return "", fmt.Errorf("unsupported input format: %s", format)
  }
}

// 拆分文本行并统一处理换行边界。
func splitLines(content string) []string {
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
