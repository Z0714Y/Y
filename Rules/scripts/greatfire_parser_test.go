package main

import (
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
