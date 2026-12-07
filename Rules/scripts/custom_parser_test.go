package main

import (
	"reflect"
	"testing"
)

func TestParseRuleListAuto(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr bool
	}{
		{
			name:  "normalize domain and alias",
			input: "example.COM\nHOST-SUFFIX,Example.ORG",
			want:  []string{"DOMAIN,example.com", "DOMAIN-SUFFIX,example.org"},
		},
		{
			name:  "normalize IP network",
			input: "192.0.2.7/24",
			want:  []string{"IP-CIDR,192.0.2.0/24"},
		},
		{
			name:  "quoted user agent",
			input: `USER-AGENT,"Mozilla/5.0"`,
			want:  []string{"USER-AGENT,Mozilla/5.0"},
		},
		{
			name:    "user agent with trailing field",
			input:   `USER-AGENT,"A,B",policy`,
			wantErr: true,
		},
		{
			name:    "user agent with unquoted trailing field",
			input:   "USER-AGENT,A,B",
			wantErr: true,
		},
		{
			name:    "unclosed quoted field",
			input:   `USER-AGENT,"Mozilla/5.0`,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRuleListAuto(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseRuleListAuto() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("ParseRuleListAuto() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
