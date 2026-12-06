// 文件说明
// 1. 功能目标
//  分页获取 GreatFire API 返回的域名数据，校验、标准化并转换为统一 DOMAIN-SUFFIX 规则。
// 2. 数据来源
//  从配置提供的 GreatFire API 地址读取分页 JSON，提取 items[].registrable 字段。
// 3. 处理流程
//  检查分页总数、处理请求重试、过滤非法域名，并将国际化域名转换为 ASCII/Punycode。
// 4. 转换示例
//  主流程转换示例：example.com -> DOMAIN-SUFFIX,example.com
//  国际化域名转换示例：例子.测试 -> xn--fsqu00a.xn--0zwm56d
// 5. 输出格式
//  ParseGreatFire 返回标准化域名集合；ParseGreatFireRules 将其转换为统一 DOMAIN-SUFFIX 规则。

package main

import (
  "context"
  "encoding/json"
  "fmt"
  "io"
  "net/http"
  "net/url"
  "sort"
  "strconv"
  "strings"
  "sync"
  "time"

  "golang.org/x/net/idna"
  "os"
  "path/filepath"
)
// ParseGreatFire 遍历 GreatFire 全部分页，检查分页总数一致性并汇总域名。


// ------ GreatFire 解析模块 ------
func ParseGreatFire(apiURL string, validSourceURL func(string) bool) (map[string]struct{}, error) {
  return parseGreatFire(apiURL, validSourceURL, nil)
}

func parseGreatFire(apiURL string, validSourceURL func(string) bool, capture func(int, []byte)) (map[string]struct{}, error) {
  const greatFirePageSize = 200
  const greatFireMaxRetryDelay = 30 * time.Second
  const greatFireMaxResponseSize = 8 << 20
  const greatFireMaxTotal = 2000000
  type greatFirePage struct {
    Total int `json:"total"`
    Items []struct {
      Registrable string `json:"registrable"`
    } `json:"items"`
  }
  // 校验并标准化 GreatFire 返回的域名，过滤不支持的字符。
  normalizeGreatFireDomain := func(value string) string {
    domain := strings.TrimSpace(value)
    if domain == "" || strings.ContainsAny(domain, "/*_") {
      return ""
    }
    domain = strings.TrimSuffix(domain, ".")
    ascii, err := idna.Lookup.ToASCII(domain)
    if err != nil {
      return ""
    }
    ascii = strings.ToLower(ascii)
    if len(ascii) == 0 || len(ascii) > 253 {
      return ""
    }
    labels := strings.Split(ascii, ".")
    for _, label := range labels {
      if label == "" || len(label) > 63 {
        return ""
      }
      for i, r := range label {
        if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' && i > 0 && i < len(label)-1) {
          return ""
        }
      }
    }
    last := labels[len(labels)-1]
    allDigits := true
    for _, r := range last {
      if r < '0' || r > '9' {
        allDigits = false
        break
      }
    }
    if allDigits {
      return ""
    }
    return ascii
  }
  // 根据响应头和重试次数计算下一次请求前的等待时间。
  greatFireRetryDelay := func(resp *http.Response, attempt int) time.Duration {
    if resp != nil {
      value := strings.TrimSpace(resp.Header.Get("Retry-After"))
      if seconds, err := strconv.ParseFloat(value, 64); err == nil && seconds >= 0 {
        if seconds >= greatFireMaxRetryDelay.Seconds() {
          return greatFireMaxRetryDelay
        }
        return time.Duration(seconds * float64(time.Second))
      }
      if target, err := http.ParseTime(value); err == nil {
        if delay := time.Until(target); delay > 0 {
          if delay > greatFireMaxRetryDelay {
            return greatFireMaxRetryDelay
          }
          return delay
        }
        return 0
      }
    }
    delay := time.Second << attempt
    if delay > 8*time.Second {
      return 8 * time.Second
    }
    return delay
  }
  // 等待重试间隔，同时允许整体任务及时取消。
  waitGreatFire := func(ctx context.Context, delay time.Duration) error {
    timer := time.NewTimer(delay)
    defer timer.Stop()
    select {
    case <-timer.C:
      return nil
    case <-ctx.Done():
      return ctx.Err()
    }
  }
  // 请求指定分页，校验响应并提取该页域名。
  fetchGreatFirePage := func(ctx context.Context, apiURL string, offset int, client *http.Client) (int, []string, error) {
    u, err := url.Parse(apiURL)
    if err != nil {
      return 0, nil, err
    }
    q := u.Query()
    q.Set("status", "blocked")
    q.Set("limit", strconv.Itoa(greatFirePageSize))
    q.Set("offset", strconv.Itoa(offset))
    u.RawQuery = q.Encode()
  
    var lastErr error
    for attempt := 0; attempt <= 3; attempt++ {
      req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
      if err != nil {
        return 0, nil, err
      }
      req.Header.Set("Accept", "application/json")
      req.Header.Set("User-Agent", "Mozilla/5.0")
      resp, err := client.Do(req)
      if err != nil {
        lastErr = err
      } else {
        var data greatFirePage
        if resp.StatusCode == http.StatusOK {
          body, readErr := io.ReadAll(io.LimitReader(resp.Body, greatFireMaxResponseSize+1))
          closeErr := resp.Body.Close()
          if readErr == nil && len(body) > greatFireMaxResponseSize {
            return 0, nil, fmt.Errorf("GreatFire response exceeds %d bytes at offset %d", greatFireMaxResponseSize, offset)
          }
          if readErr != nil {
            err = readErr
          } else if closeErr != nil {
            err = closeErr
          } else {
            err = json.Unmarshal(body, &data)
          }
          if err == nil {
            if data.Total < 0 || data.Items == nil {
              return 0, nil, fmt.Errorf("invalid API response at offset %d: total=%d", offset, data.Total)
            }
            if offset > 0 && offset >= data.Total {
              return 0, nil, fmt.Errorf("offset %d is outside total %d", offset, data.Total)
            }
            expected := data.Total - offset
            if expected > greatFirePageSize {
              expected = greatFirePageSize
            }
            if len(data.Items) != expected {
              return 0, nil, fmt.Errorf("incomplete API page at offset %d: got %d, expected %d", offset, len(data.Items), expected)
            }
            if capture != nil {
              capture(offset, body)
            }
            domains := make([]string, 0, len(data.Items))
            for _, item := range data.Items {
              domain := normalizeGreatFireDomain(item.Registrable)
              if domain != "" {
                domains = append(domains, domain)
              }
            }
            return data.Total, domains, nil
          }
          lastErr = err
        } else {
          lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
          retryable := resp.StatusCode == http.StatusTooManyRequests ||
            resp.StatusCode >= http.StatusInternalServerError
          delay := greatFireRetryDelay(resp, attempt)
          resp.Body.Close()
          if !retryable {
            return 0, nil, lastErr
          }
          if attempt < 3 {
            if err := waitGreatFire(ctx, delay); err != nil {
              return 0, nil, err
            }
            continue
          }
        }
      }
      if attempt < 3 {
        if err := waitGreatFire(ctx, time.Second<<attempt); err != nil {
          return 0, nil, err
        }
      }
    }
    return 0, nil, fmt.Errorf("greatFire request failed at offset %d: %w", offset, lastErr)
  }
  apiURL = strings.TrimSpace(apiURL)
  parsed, err := url.Parse(apiURL)
  if err != nil || !validSourceURL(apiURL) {
    return nil, fmt.Errorf("invalid GreatFire HTTPS API URL: %q", apiURL)
  }
  client := &http.Client{
    Timeout: 15 * time.Second,
    CheckRedirect: func(req *http.Request, via []*http.Request) error {
      if !validSourceURL(req.URL.String()) ||
        parsed.Scheme == "https" && req.URL.Scheme != "https" {
        return fmt.Errorf("refusing unsafe GreatFire redirect")
      }
      if len(via) >= 5 {
        return fmt.Errorf("too many GreatFire redirects")
      }
      return nil
    },
  }
  ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
  defer cancel()
  total, first, err := fetchGreatFirePage(ctx, apiURL, 0, client)
  if err != nil {
    return nil, err
  }
  domains := make(map[string]struct{}, len(first))
  for _, domain := range first {
    domains[domain] = struct{}{}
  }
  if total > greatFireMaxTotal {
    return nil, fmt.Errorf("GreatFire total %d exceeds the %d record limit", total, greatFireMaxTotal)
  }
  if total <= greatFirePageSize {
    return domains, nil
  }
  type result struct {
    total   int
    domains []string
    err     error
  }
  pageCount := (total - 1) / greatFirePageSize
  workerCount := min(10, pageCount)
  offsets := make(chan int)
  results := make(chan result, workerCount)
  var wg sync.WaitGroup
  for range workerCount {
    wg.Add(1)
    go func() {
      defer wg.Done()
      for offset := range offsets {
        if ctx.Err() != nil {
          return
        }
        pageTotal, pageDomains, pageErr := fetchGreatFirePage(ctx, apiURL, offset, client)
        select {
        case results <- result{pageTotal, pageDomains, pageErr}:
        case <-ctx.Done():
          return
        }
      }
    }()
  }
  go func() {
    defer close(offsets)
    for offset := greatFirePageSize; offset < total; offset += greatFirePageSize {
      select {
      case offsets <- offset:
      case <-ctx.Done():
        return
      }
    }
  }()
  go func() {
    wg.Wait()
    close(results)
  }()
  var firstErr error
  for item := range results {
    if item.err != nil {
      if firstErr == nil {
        firstErr = item.err
        cancel()
      }
      continue
    }
    if item.total != total {
      if firstErr == nil {
        firstErr = fmt.Errorf("greatFire total changed during pagination")
        cancel()
      }
      continue
    }
    for _, domain := range item.domains {
      domains[domain] = struct{}{}
    }
  }
  if firstErr != nil {
    return nil, firstErr
  }
  if err := ctx.Err(); err != nil {
    return nil, err
  }
  return domains, nil
}
// ParseGreatFireRules 获取 GreatFire 数据并转换为统一规则格式。


// ------ GreatFire 规则转换模块 ------
func greatFireRules(domains map[string]struct{}) []string {
  rules := make([]string, 0, len(domains))
  for domain := range domains {
    rules = append(rules, "DOMAIN-SUFFIX,"+domain)
  }
  sort.Strings(rules)
  return rules
}

func ParseGreatFireRules(apiURL string, validSourceURL func(string) bool) ([]string, error) {
  domains, err := ParseGreatFire(apiURL, validSourceURL)
  if err != nil {
    return nil, err
  }
  return greatFireRules(domains), nil
}

// ------ 独立原始数据输出模块 ------
// 仅将 greatfire 原始响应和解析结果写入 Rules/data/greatfire，不参与主规则处理。
func writeGreatFireData(root string, rawFiles map[string][]byte, parsedName string, parsed []byte) error {
  parent := filepath.Join(root, "Rules", "data")
  if err := os.MkdirAll(parent, 0755); err != nil {
    return err
  }
  target := filepath.Join(parent, "greatfire")
  if info, err := os.Lstat(target); err == nil {
    if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
      return fmt.Errorf("greatfire snapshot target is not a regular directory")
    }
  } else if !os.IsNotExist(err) {
    return err
  }
  staging, err := os.MkdirTemp(parent, ".greatfire.tmp-*")
  if err != nil {
    return err
  }
  defer os.RemoveAll(staging)
  sourceDir := filepath.Join(staging, "source")
  parsedDir := filepath.Join(staging, "parsed")
  if err := os.MkdirAll(sourceDir, 0755); err != nil {
    return err
  }
  if err := os.MkdirAll(parsedDir, 0755); err != nil {
    return err
  }
  for filename, content := range rawFiles {
    if filename == "" || filepath.Base(filename) != filename || strings.ContainsAny(filename, "/\\") {
      return fmt.Errorf("invalid greatfire snapshot filename: %q", filename)
    }
    if err := os.WriteFile(filepath.Join(sourceDir, filename), content, 0644); err != nil {
      return err
    }
  }
  if err := os.WriteFile(filepath.Join(parsedDir, parsedName), parsed, 0644); err != nil {
    return err
  }
  backup := target + ".backup"
  if info, err := os.Lstat(backup); err == nil {
    if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
      return fmt.Errorf("greatfire snapshot backup is not a regular directory")
    }
    if _, targetErr := os.Lstat(target); os.IsNotExist(targetErr) {
      if err := os.Rename(backup, target); err != nil {
        return err
      }
    } else if targetErr == nil {
      if err := os.RemoveAll(backup); err != nil {
        return err
      }
    } else {
      return targetErr
    }
  } else if !os.IsNotExist(err) {
    return err
  }
  hadOld := false
  if _, err := os.Lstat(target); err == nil {
    if err := os.Rename(target, backup); err != nil {
      return err
    }
    hadOld = true
  } else if !os.IsNotExist(err) {
    return err
  }
  if err := os.Rename(staging, target); err != nil {
    if hadOld {
      if restoreErr := os.Rename(backup, target); restoreErr != nil {
        return fmt.Errorf("replace greatfire snapshot: %v; restore previous snapshot: %w", err, restoreErr)
      }
    }
    return err
  }
  if hadOld {
    if err := os.RemoveAll(backup); err != nil {
      return fmt.Errorf("greatfire snapshot updated but backup cleanup failed: %w", err)
    }
  }
  return nil
}

// 将 GreatFire 解析结果转换为主流程使用的统一来源数据。


// ------ GreatFire 来源适配模块 ------
func parseGreatFireSource(source sourceData, root string, validSourceURL func(string) bool) (parsedSource, error) {
  rawPages := map[int][]byte{}
  var rawMu sync.Mutex
  domains, err := parseGreatFire(source.Config.Args.URI, validSourceURL, func(offset int, content []byte) {
    rawMu.Lock()
    rawPages[offset] = append([]byte(nil), content...)
    rawMu.Unlock()
  })
  if err != nil {
    return parsedSource{}, err
  }
  rules := greatFireRules(domains)
  // ------ 独立原始数据输出模块 ------
  // 仅将已完整获取的分页原文和解析结果写入 Rules/data/greatfire，不参与主规则处理。
  rawFiles := make(map[string][]byte, len(rawPages))
  for offset, content := range rawPages {
    rawFiles[fmt.Sprintf("%06d.json", offset)] = content
  }
  if err := writeGreatFireData(root, rawFiles, "greatfire.txt", []byte(strings.Join(rules, "\n")+"\n")); err != nil {
    reportLog(fmt.Sprintf("GreatFire 原始数据独立输出失败：%v；规则处理继续。", err))
  }
  return parsedSource{Rules: rules}, nil
}
