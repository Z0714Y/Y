package main

import "testing"

func TestReportTextEscaping(t *testing.T) {
	if got, want := escapeWorkflowCommand("a:b,c", true), "a%3Ab%2Cc"; got != want {
		t.Fatalf("escapeWorkflowCommand() = %q, want %q", got, want)
	}
	if got, want := markdownCode("value"), "`value`"; got != want {
		t.Fatalf("markdownCode() = %q, want %q", got, want)
	}
}
