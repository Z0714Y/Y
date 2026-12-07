package main

import (
  "os"
  "path/filepath"
  "testing"
)

func TestV2FlyOfficialPolish(t *testing.T) {
  entries := []v2flyRule{
    {kind: "domain", value: "example.com", attrs: []string{"a"}},
    {kind: "domain", value: "sub.example.com", attrs: []string{"a"}},
    {kind: "domain", value: "other.example.com", attrs: []string{"b"}},
    {kind: "domain", value: "plain.example.com"},
    {kind: "domain", value: "root.test"},
    {kind: "domain", value: "sub.root.test", attrs: []string{"x"}},
    {kind: "full", value: "root.test"},
    {kind: "full", value: "sub.root.test"},
  }
  got := polishV2FlyEntries(entries)
  want := map[string]bool{
    "domain\x00example.com\x00a": true,
    "domain\x00other.example.com\x00b": true,
    "domain\x00root.test\x00": true,
    "domain\x00sub.root.test\x00x": true,
  }
  if len(got) != len(want) {
    t.Fatalf("got %d entries, want %d: %#v", len(got), len(want), got)
  }
  for _, entry := range got {
    if !want[v2flyRuleKey(entry)] {
      t.Errorf("unexpected retained rule: %#v", entry)
    }
  }
}

func TestV2FlyValidation(t *testing.T) {
  if !validV2FlyDomain("a.example.com") || validV2FlyDomain("a..example.com") || validV2FlyDomain("-a.example.com") {
    t.Fatal("domain validation mismatch")
  }
  if !validV2FlyAttr("ads1") || validV2FlyAttr("bad_attr") {
    t.Fatal("attribute validation mismatch")
  }
  if !validV2FlyName("CN-LIST") || validV2FlyName("bad.list") {
    t.Fatal("list name validation mismatch")
  }
  path := filepath.Join(t.TempDir(), "bad.list")
  if err := os.WriteFile(path, []byte("example.com\\n"), 0600); err != nil {
    t.Fatal(err)
  }
  if _, err := parseV2FlyList(path); err == nil {
    t.Fatal("category filename with extension was accepted")
  }
}

func TestV2FlyParseRejectsInvalidInput(t *testing.T) {
  cases := []string{
    "domain:a..example.com",
    "domain:example.com @bad_attr",
    "regexp:[",
    "include:bad.list",
    "include:child @bad_attr",
  }
  for i, line := range cases {
    path := filepath.Join(t.TempDir(), "test")
    if err := os.WriteFile(path, []byte(line+"\n"), 0600); err != nil {
      t.Fatal(err)
    }
    if _, err := parseV2FlyList(path); err == nil {
      t.Errorf("case %d accepted invalid input %q", i, line)
    }
  }
}

func TestV2FlyCNParseErrorIsFatal(t *testing.T) {
  dir := t.TempDir()
  if err := os.WriteFile(filepath.Join(dir, "cn"), []byte("domain:bad..example.com\\n"), 0600); err != nil {
    t.Fatal(err)
  }
  if err := os.WriteFile(filepath.Join(dir, "other"), []byte("example.com &CN\\n"), 0600); err != nil {
    t.Fatal(err)
  }
  if _, _, err := parseV2FlyData(dir, "CN"); err == nil {
    t.Fatal("invalid CN list was masked by an affiliation")
  }
}

func TestV2FlyIncludeAttributeFilter(t *testing.T) {
  lists := map[string]*v2flyList{
    "CHILD": {name: "CHILD", entries: []v2flyRule{
      {kind: "domain", value: "a.example.com", attrs: []string{"ads"}},
      {kind: "domain", value: "b.example.com", attrs: []string{"cn"}},
      {kind: "domain", value: "c.example.com"},
    }},
    "PARENT": {name: "PARENT", includes: []v2flyInclude{
      {name: "CHILD", mustAttrs: []string{"cn"}, banAttrs: []string{"ads"}},
    }},
  }
  got, err := resolveV2FlyList("PARENT", lists, map[string]uint8{})
  if err != nil {
    t.Fatal(err)
  }
  if len(got) != 1 || got[0].value != "b.example.com" {
    t.Fatalf("unexpected included rules: %#v", got)
  }
}
