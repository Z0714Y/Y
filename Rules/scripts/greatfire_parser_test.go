package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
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

func TestParseGreatFireRejectsIncompletePage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"total":2,"items":[{"registrable":"example.com"}]}`)
	}))
	defer server.Close()

	if _, err := ParseGreatFire(server.URL, func(string) bool { return true }); err == nil {
		t.Fatal("expected incomplete API page to fail")
	}
}
