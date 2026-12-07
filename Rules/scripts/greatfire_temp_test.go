package main

import (
  "bytes"
  "fmt"
  "io"
  "net/http"
  "net/http/httptest"
  "os"
  "path/filepath"
  "strconv"
  "strings"
  "sync/atomic"
  "testing"
)

type greatFireTestWriteCloser struct {
  io.Writer
}

func (w greatFireTestWriteCloser) Close() error {
  return nil
}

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

  var captured bytes.Buffer
  domains, err := parseGreatFire(server.URL, func(string) bool { return true }, func(int) io.WriteCloser {
    return greatFireTestWriteCloser{Writer: &captured}
  })
  if err != nil {
    t.Fatal(err)
  }
  if captured.Len() <= 8<<20 {
    t.Fatalf("captured response is only %d bytes", captured.Len())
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

func TestWriteGreatFireDataReplacesSnapshot(t *testing.T) {
  root := t.TempDir()
  base := filepath.Join(root, "Rules", "data", "greatfire")
  if err := os.MkdirAll(base, 0755); err != nil {
    t.Fatal(err)
  }
  sourceDir := filepath.Join(base, "source")
  tempDir, err := os.MkdirTemp(base, ".source-*")
  if err != nil {
    t.Fatal(err)
  }
  defer os.RemoveAll(tempDir)
  if err := os.MkdirAll(sourceDir, 0755); err != nil {
    t.Fatal(err)
  }
  if err := os.WriteFile(filepath.Join(sourceDir, "old.json"), []byte("old"), 0644); err != nil {
    t.Fatal(err)
  }
  if err := os.WriteFile(filepath.Join(tempDir, "000000.json"), []byte("new"), 0644); err != nil {
    t.Fatal(err)
  }

  if err := writeGreatFireData(root, tempDir, []string{"DOMAIN-SUFFIX,example.com"}); err != nil {
    t.Fatal(err)
  }
  if _, err := os.Stat(filepath.Join(sourceDir, "old.json")); !os.IsNotExist(err) {
    t.Fatal("old snapshot was not replaced")
  }
  data, err := os.ReadFile(filepath.Join(sourceDir, "000000.json"))
  if err != nil || string(data) != "new" {
    t.Fatalf("new snapshot mismatch: %q, %v", data, err)
  }
  data, err = os.ReadFile(filepath.Join(base, "parsed", "greatfire.txt"))
  if err != nil || string(data) != "DOMAIN-SUFFIX,example.com\n" {
    t.Fatalf("parsed output mismatch: %q, %v", data, err)
  }
}

func TestWriteGreatFireDataRejectsSymlinkSource(t *testing.T) {
  root := t.TempDir()
  base := filepath.Join(root, "Rules", "data", "greatfire")
  if err := os.MkdirAll(base, 0755); err != nil {
    t.Fatal(err)
  }
  target := filepath.Join(root, "target")
  if err := os.Mkdir(target, 0755); err != nil {
    t.Fatal(err)
  }
  if err := os.WriteFile(filepath.Join(target, "sentinel"), []byte("keep"), 0644); err != nil {
    t.Fatal(err)
  }
  sourceDir := filepath.Join(base, "source")
  if err := os.Symlink(target, sourceDir); err != nil {
    t.Skipf("symlink unavailable: %v", err)
  }
  tempDir, err := os.MkdirTemp(base, ".source-*")
  if err != nil {
    t.Fatal(err)
  }
  defer os.RemoveAll(tempDir)

  if err := writeGreatFireData(root, tempDir, nil); err == nil {
    t.Fatal("expected symlink output path to be rejected")
  }
  if _, err := os.Stat(filepath.Join(target, "sentinel")); err != nil {
    t.Fatal("symlink target was unexpectedly modified")
  }
}
