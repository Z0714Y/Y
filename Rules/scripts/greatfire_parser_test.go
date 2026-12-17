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

func TestParseGreatFireRules(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("status") != "blocked" || r.URL.Query().Get("limit") != "200" || r.URL.Query().Get("offset") != "0" {
			t.Errorf("unexpected query: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"total":3,"items":[{"registrable":"Example.COM"},{"registrable":"例子.测试"},{"registrable":"bad_domain"}]}`)
	}))
	defer server.Close()

	got, err := ParseGreatFireRules(server.URL, func(string) bool { return true })
	if err != nil {
		t.Fatalf("ParseGreatFireRules() error = %v", err)
	}
	want := []string{
		"DOMAIN-SUFFIX,example.com",
		"DOMAIN-SUFFIX,xn--fsqu00a.xn--0zwm56d",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("rules = %#v, want %#v", got, want)
	}
}

func TestParseGreatFireRejectsOversizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"total":0,"items":[]}`)
		fmt.Fprint(w, strings.Repeat(" ", int(greatFireMaxPageBytes)))
	}))
	defer server.Close()

	if _, err := ParseGreatFire(server.URL, func(string) bool { return true }); err == nil || !strings.Contains(err.Error(), "16 MiB") {
		t.Fatalf("expected oversized response error, got %v", err)
	}
}

type testWriteCloser struct{ io.Writer }

func (testWriteCloser) Close() error { return nil }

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
	if _, _, err := parseGreatFire(server.URL, func(string) bool { return true }, capture); err == nil || !strings.Contains(err.Error(), "16 MiB") {
		t.Fatalf("expected oversized captured response error, got %v", err)
	}
}

func TestParseGreatFireRejectsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad request", http.StatusBadRequest)
	}))
	defer server.Close()

	if _, err := ParseGreatFire(server.URL, func(string) bool { return true }); err == nil {
		t.Fatal("expected non-200 API response to fail")
	}
}
