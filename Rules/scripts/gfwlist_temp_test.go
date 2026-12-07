package main

import (
  "net/http"
  "net/http/httptest"
  "reflect"
  "strings"
  "testing"
)

// ------ GFWList 白名单过滤测试 ------
func TestGFWWhitelistFiltersOnlyMatchingDomains(t *testing.T) {
  result := ParseGFWListRules(strings.Join([]string{
    "||example.com^",
    "||api.example.com^",
    "||sub.api.example.com^",
    "||notexample.com^",
  }, "\n") + "\n@@||example.com^")

  want := []string{"DOMAIN-SUFFIX,notexample.com"}
  if !reflect.DeepEqual(result.Rules, want) {
    t.Fatalf("rules = %#v, want %#v", result.Rules, want)
  }
  if len(result.WhiteRemoved) != 3 {
    t.Fatalf("removed = %#v, want 3 entries", result.WhiteRemoved)
  }
  for _, item := range result.WhiteRemoved {
    if item.Cover != "example.com" {
      t.Errorf("removed rule %q covered by %q, want example.com", item.Rule, item.Cover)
    }
  }
}

func TestGFWWhitelistNormalizesWildcardAndDeduplicates(t *testing.T) {
  result := ParseGFWListRules(strings.Join([]string{
    "||api.example.com^",
    "@@||*.example.com^",
    "@@||example.com^",
  }, "\n"))

  if len(result.Rules) != 0 || len(result.WhiteRemoved) != 1 {
    t.Fatalf("unexpected result: %#v", result)
  }
  if result.WhiteRemoved[0].Cover != "example.com" {
    t.Fatalf("wildcard whitelist normalized to %q, want example.com", result.WhiteRemoved[0].Cover)
  }
}

func TestGFWWhitelistRejectsInvalidWildcardAndDomain(t *testing.T) {
  result := ParseGFWListRules(strings.Join([]string{
    "||api.example.com^",
    "@@||foo.*.example.com^",
    "@@||bad..example.com^",
  }, "\n"))

  if len(result.Rules) != 1 || result.Rules[0] != "DOMAIN-SUFFIX,api.example.com" {
    t.Fatalf("invalid whitelist changed rules: %#v", result.Rules)
  }
  if len(result.Warnings) != 2 {
    t.Fatalf("warnings = %#v, want 2 warnings", result.Warnings)
  }
}

func TestGFWWhitelistReportsParentSuffixConflict(t *testing.T) {
  result := ParseGFWListRules(strings.Join([]string{
    "||example.com^",
    "@@||api.example.com^",
  }, "\n"))

  want := []string{"DOMAIN-SUFFIX,example.com"}
  if !reflect.DeepEqual(result.Rules, want) {
    t.Fatalf("rules = %#v, want %#v", result.Rules, want)
  }
  if len(result.WhiteConflicts) != 1 ||
    result.WhiteConflicts[0].Rule != "api.example.com" ||
    result.WhiteConflicts[0].Cover != "DOMAIN-SUFFIX,example.com" {
    t.Fatalf("unexpected whitelist conflicts: %#v", result.WhiteConflicts)
  }
}

func TestGFWWhitelistAllRemovedSourceSucceedsAndDoesNotAffectOtherSources(t *testing.T) {
  gfwServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    _, _ = w.Write([]byte("||api.example.com^\n@@||example.com^\n"))
  }))
  defer gfwServer.Close()

  customServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    _, _ = w.Write([]byte("DOMAIN,api.example.com\n"))
  }))
  defer customServer.Close()

  sources := map[string]sourceData{
    "gfwlist": {
      Config: inputConfig{
        Name: "gfwlist",
        Parser: "gfwlist_parser.go",
        Output: "proxy",
        Args: configArgs{URI: gfwServer.URL},
      },
      Order: 0,
    },
    "custom_proxy": {
      Config: inputConfig{
        Name: "custom_proxy",
        Parser: "custom_parser.go",
        Output: "proxy",
        Args: configArgs{URI: customServer.URL},
      },
      Order: 1,
    },
  }

  data, err := buildData(t.TempDir(), outputConfig{Name: "proxy", Path: "output/proxy.txt"}, sources)
  if err != nil {
    t.Fatal(err)
  }
  if !reflect.DeepEqual(data.Active, []string{"gfwlist", "custom_proxy"}) {
    t.Fatalf("active sources = %#v", data.Active)
  }
  if len(data.WhiteRemoved) != 1 ||
    data.WhiteRemoved[0].Rule != "DOMAIN-SUFFIX,api.example.com" {
    t.Fatalf("GFWList removal report = %#v", data.WhiteRemoved)
  }
  if len(data.OrderedEntries) != 1 ||
    data.OrderedEntries[0].Rule != "DOMAIN,api.example.com" ||
    data.OrderedEntries[0].Source != "custom_proxy" {
    t.Fatalf("GFWList whitelist affected another source: %#v", data.OrderedEntries)
  }
}
