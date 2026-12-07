package main

import (
  "fmt"
  "net/http"
  "net/http/httptest"
  "runtime"
  "strconv"
  "strings"
  "sync/atomic"
  "testing"
  "time"
)

func TestGreatFireMemoryStress(t *testing.T) {
  const total = 500000
  server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
    limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
    end := min(offset+limit, total)
    w.Header().Set("Content-Type", "application/json")
    fmt.Fprintf(w, `{"total":%d,"items":[`, total)
    for i := offset; i < end; i++ {
      if i > offset {
        _, _ = w.Write([]byte(","))
      }
      fmt.Fprintf(w, `{"registrable":"gf%07d.example.com"}`, i)
    }
    _, _ = w.Write([]byte("]}"))
  }))
  defer server.Close()

  var peak atomic.Uint64
  done := make(chan struct{})
  go func() {
    ticker := time.NewTicker(5 * time.Millisecond)
    defer ticker.Stop()
    for {
      select {
      case <-ticker.C:
        var stats runtime.MemStats
        runtime.ReadMemStats(&stats)
        for old := peak.Load(); stats.HeapAlloc > old && !peak.CompareAndSwap(old, stats.HeapAlloc); old = peak.Load() {
        }
      case <-done:
        return
      }
    }
  }()

  start := time.Now()
  domains, err := ParseGreatFire(server.URL, func(raw string) bool {
    return strings.HasPrefix(raw, server.URL)
  })
  elapsed := time.Since(start)
  close(done)

  if err != nil {
    t.Fatal(err)
  }
  if len(domains) != total {
    t.Fatalf("got %d domains, want %d", len(domains), total)
  }

  var stats runtime.MemStats
  runtime.ReadMemStats(&stats)
  t.Logf("records=%d elapsed=%s peak_heap=%.1f MiB final_heap=%.1f MiB heap_sys=%.1f MiB", total, elapsed, float64(peak.Load())/1024/1024, float64(stats.HeapAlloc)/1024/1024, float64(stats.HeapSys)/1024/1024)
}
