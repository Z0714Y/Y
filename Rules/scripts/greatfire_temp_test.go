package main

import (
  "fmt"
  "net/http"
  "net/http/httptest"
  "strconv"
  "strings"
  "sync/atomic"
  "testing"
)

func greatFireTestItems(total int, value string) string {
  var b strings.Builder
  b.WriteString(`{"total":`)
  b.WriteString(strconv.Itoa(total))
  b.WriteString(`,"items":[`)
  for i := 0; i < min(total, 200); i++ {
    if i > 0 {
      b.WriteByte(',')
    }
    fmt.Fprintf(&b, `{"registrable":%q}`, value)
  }
  b.WriteString(`]}`)
  return b.String()
}

func TestGreatFireResponseOverFormer8MiBLimit(t *testing.T) {
  body := greatFireTestItems(200, strings.Repeat("a", 50000))
  if len(body) <= 8<<20 {
    t.Fatalf("test response is only %d bytes", len(body))
  }
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    fmt.Fprint(w, body)
  }))
  defer server.Close()

  var captured int
  domains, err := parseGreatFire(server.URL, func(string) bool { return true }, func(_ int, data []byte) {
    captured = len(data)
  })
  if err != nil {
    t.Fatal(err)
  }
  if captured <= 8<<20 {
    t.Fatalf("captured response is only %d bytes", captured)
  }
  if len(domains) != 0 {
    t.Fatalf("expected invalid oversized domain values to be rejected, got %d", len(domains))
  }
}

func TestGreatFireTotalOverFormerTwoMillionLimit(t *testing.T) {
  var extraRequests atomic.Int32
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
    if offset > 0 {
      extraRequests.Add(1)
      http.Error(w, "stop pagination test", http.StatusBadRequest)
      return
    }
    w.Header().Set("Content-Type", "application/json")
    fmt.Fprint(w, greatFireTestItems(2000001, "example.com"))
  }))
  defer server.Close()

  _, err := ParseGreatFire(server.URL, func(string) bool { return true })
  if err == nil {
    t.Fatal("expected pagination request to fail")
  }
  if strings.Contains(err.Error(), "exceeds") {
    t.Fatalf("fixed total limit is still active: %v", err)
  }
  if extraRequests.Load() == 0 {
    t.Fatal("parser rejected the total before requesting subsequent pages")
  }
}

func TestGreatFireRejectsNilURLValidator(t *testing.T) {
  if _, err := ParseGreatFire("https://example.com/api", nil); err == nil {
    t.Fatal("expected nil URL validator to be rejected")
  }
}
