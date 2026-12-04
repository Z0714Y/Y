// 文件说明：greatfire_parser_test.go
// 1. 测试目标
//  验证 GreatFire 域名标准化、分页重试和分页一致性。

package greatfire

import (
  "fmt"
  "net/http"
  "net/http/httptest"
  "reflect"
  "strings"
  "sync/atomic"
  "testing"
  "time"
)

// TestGreatFireDomainNormalization 验证 GreatFire 域名标准化及无效值过滤。
func TestGreatFireDomainNormalization(t *testing.T) {
  if got := normalizeGreatFireDomain(" Example.COM. "); got != "example.com" {
    t.Fatalf("unexpected normalized domain: %q", got)
  }
  if got := normalizeGreatFireDomain("192.0.2.1"); got != "" {
    t.Fatalf("IP address should be rejected: %q", got)
  }
  if got := normalizeGreatFireDomain("example.123"); got != "" {
    t.Fatalf("numeric top-level label should be rejected: %q", got)
  }
}

// 生成 GreatFire 分页测试用的模拟 API 响应。
func greatFireTestPayload(total, start, end int) string {
  var b strings.Builder
  fmt.Fprintf(&b, "{\"total\":%d,\"items\":[", total)
  for i := start; i < end; i++ {
    if i > start {
      b.WriteByte(',')
    }
    fmt.Fprintf(&b, "{\"registrable\":\"gf%03d.example\"}", i)
  }
  b.WriteString("]}")
  return b.String()
}

// TestFetchGreatFirePageRetries429 验证 GreatFire 请求遇到 HTTP 429 时会按策略重试。
func TestFetchGreatFirePageRetries429(t *testing.T) {
  var requests int32
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
    if atomic.AddInt32(&requests, 1) == 1 {
      w.Header().Set("Retry-After", "0")
      w.WriteHeader(http.StatusTooManyRequests)
      return
    }
    w.Header().Set("Content-Type", "application/json")
    _, _ = w.Write([]byte(greatFireTestPayload(1, 0, 1)))
  }))
  defer server.Close()

  total, domains, err := fetchGreatFirePage(server.URL, 0, server.Client())
  if err != nil {
    t.Fatal(err)
  }
  if total != 1 || !reflect.DeepEqual(domains, []string{"gf000.example"}) {
    t.Fatalf("unexpected GreatFire result: total=%d domains=%#v", total, domains)
  }
  if got := atomic.LoadInt32(&requests); got != 2 {
    t.Fatalf("expected one retry after 429, got %d requests", got)
  }
}

// TestParseGreatFireRejectsChangingPaginationTotal 验证分页过程中总条目数变化时解析会失败。
func TestParseGreatFireRejectsChangingPaginationTotal(t *testing.T) {
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    if r.URL.Query().Get("limit") != "200" {
      t.Errorf("expected page limit 200, got %q", r.URL.Query().Get("limit"))
    }
    if r.URL.Query().Get("offset") == "0" {
      _, _ = w.Write([]byte(greatFireTestPayload(201, 0, 200)))
      return
    }
    _, _ = w.Write([]byte(greatFireTestPayload(202, 200, 202)))
  }))
  defer server.Close()

  _, err := ParseGreatFire(server.URL)
  if err == nil || !strings.Contains(err.Error(), "total changed") {
    t.Fatalf("expected pagination total-change error, got %v", err)
  }
}

// TestGreatFireRetryDelayIsBounded 验证服务端不能通过 Retry-After 无限延长工作流等待时间。
func TestGreatFireRetryDelayIsBounded(t *testing.T) {
  header := make(http.Header)
  header.Set("Retry-After", "3600")
  got := greatFireRetryDelay(&http.Response{Header: header}, 0)
  if got != greatFireMaxRetryDelay || got > 30*time.Second {
    t.Fatalf("retry delay was not capped: %s", got)
  }
}

// TestFetchGreatFirePageAcceptsTotalAboveFormerLimit 验证 GreatFire 总记录数不再受固定上限限制。
func TestFetchGreatFirePageAcceptsTotalAboveFormerLimit(t *testing.T) {
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    _, _ = w.Write([]byte(greatFireTestPayload(500001, 0, 200)))
  }))
  defer server.Close()

  total, domains, err := fetchGreatFirePage(server.URL, 0, server.Client())
  if err != nil {
    t.Fatal(err)
  }
  if total != 500001 || len(domains) != 200 {
    t.Fatalf("unexpected result above former limit: total=%d domains=%d", total, len(domains))
  }
}

// TestFetchGreatFirePageAcceptsLargeResponse 验证 GreatFire API 响应不再受固定字节数限制。
func TestFetchGreatFirePageAcceptsLargeResponse(t *testing.T) {
  payload := "{\"total\":1,\"items\":[{\"registrable\":\"example.com\"}],\"padding\":\"" +
    strings.Repeat("x", 8<<20) + "\"}"
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    _, _ = w.Write([]byte(payload))
  }))
  defer server.Close()

  total, domains, err := fetchGreatFirePage(server.URL, 0, server.Client())
  if err != nil {
    t.Fatal(err)
  }
  if total != 1 || !reflect.DeepEqual(domains, []string{"example.com"}) {
    t.Fatalf("unexpected large response result: total=%d domains=%#v", total, domains)
  }
}

// TestParseGreatFireRejectsUnsafeAPIURLs 验证 API 地址不允许外部明文 HTTP 或私网 HTTPS。
func TestParseGreatFireRejectsUnsafeAPIURLs(t *testing.T) {
  for _, raw := range []string{
    "http://example.com/api/tags",
    "https://127.0.0.1/api/tags",
    "https://192.168.1.10/api/tags",
  } {
    if _, err := ParseGreatFire(raw); err == nil {
      t.Errorf("unsafe API URL was accepted: %s", raw)
    }
  }
}
