package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigRequiresEnabled(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "Rules", "scripts", "config.json")
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		t.Fatal(err)
	}

	config := `{"input":[{"name":"geoip","type":"geoip","target":"direct","enabled":true}],"output":[{"target":"direct","args":{"path":"Rules/Direct.txt"}}]}`
	if err := os.WriteFile(configPath, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := loadConfigWithHTTP(root, httpHelpers{}); err != nil {
		t.Fatalf("valid config was rejected: %v", err)
	}

	config = `{"input":[{"name":"geoip","type":"geoip","target":"direct","enabled":true}],"output":[{"target":"direct","args":{"path":"Rules/Direct.txt","uri":"https://example.com"}}]}`
	if err := os.WriteFile(configPath, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := loadConfigWithHTTP(root, httpHelpers{}); err == nil {
		t.Fatal("output args with unsupported uri field were accepted")
	}

	config = `{"input":[{"name":"geoip","type":"geoip","target":"direct"}],"output":[{"target":"direct","args":{"path":"Rules/Direct.txt"}}]}`
	if err := os.WriteFile(configPath, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := loadConfigWithHTTP(root, httpHelpers{}); err == nil {
		t.Fatal("config without enabled was accepted")
	}

	config = `{"input":[],"output":[{"target":"direct","args":{"path":"Rules/Direct.txt"}}]}`
	if err := os.WriteFile(configPath, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := loadConfigWithHTTP(root, httpHelpers{}); err == nil {
		t.Fatal("config with empty input was accepted")
	}
}
