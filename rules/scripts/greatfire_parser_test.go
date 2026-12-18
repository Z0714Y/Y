package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// 验证 GreatFire 规则数据的基本定义。
func TestGreatFireRules(t *testing.T) {
	domains := map[string]struct{}{
		"b.example": {},
		"a.example": {},
	}
	want := []string{
		"DOMAIN-SUFFIX,a.example",
		"DOMAIN-SUFFIX,b.example",
	}
	if got := greatFireRules(domains); !reflect.DeepEqual(got, want) {
		t.Fatalf("greatFireRules() = %#v, want %#v", got, want)
	}
}

// 验证 GreatFire 规则内容解析。
func TestParseGreatFireRules(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("status") != "blocked" || r.URL.Query().Get("limit") != "200" || r.URL.Query().Get("offset") != "0" {
			t.Errorf("unexpected query: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"total":3,"items":[{"registrable":"Example.COM"},{"registrable":"例子.测试"},{"registrable":"bad_domain"}]}`)
	}))
	defer server.Close()

	got, err := parseGreatFireRules(server.URL, func(string) bool { return true })
	if err != nil {
		t.Fatalf("parseGreatFireRules() error = %v", err)
	}
	want := []string{
		"DOMAIN-SUFFIX,example.com",
		"DOMAIN-SUFFIX,xn--fsqu00a.xn--0zwm56d",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("rules = %#v, want %#v", got, want)
	}
}

// 验证拒绝超过大小限制的 HTTP 响应。
func TestParseGreatFireRejectsOversizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"total":0,"items":[]}`)
		fmt.Fprint(w, strings.Repeat(" ", int(greatFireMaxPageBytes)))
	}))
	defer server.Close()

	if _, err := parseGreatFireDomains(server.URL, func(string) bool { return true }); err == nil || !strings.Contains(err.Error(), "16 MiB") {
		t.Fatalf("expected oversized response error, got %v", err)
	}
}

type testWriteCloser struct{ io.Writer }

// Close 满足 io.WriteCloser 接口，供响应捕获测试使用。
func (testWriteCloser) Close() error { return nil }

// 验证拒绝读取后超过大小限制的响应内容。
func TestParseGreatFireRejectsOversizedCapturedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"total":0,"items":[]}`)
		w.(http.Flusher).Flush()
		fmt.Fprint(w, strings.Repeat(" ", int(greatFireMaxPageBytes)))
	}))
	defer server.Close()

	capture := func(int) io.WriteCloser { return testWriteCloser{io.Discard} }
	if _, err := parseGreatFire(server.URL, func(string) bool { return true }, capture); err == nil || !strings.Contains(err.Error(), "16 MiB") {
		t.Fatalf("expected oversized captured response error, got %v", err)
	}
}

// 验证 HTTP 错误状态不会被当作有效规则数据。
func TestParseGreatFireRejectsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad request", http.StatusBadRequest)
	}))
	defer server.Close()

	if _, err := parseGreatFireDomains(server.URL, func(string) bool { return true }); err == nil {
		t.Fatal("expected non-200 API response to fail")
	}
}
