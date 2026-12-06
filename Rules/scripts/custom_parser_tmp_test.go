package main

import (
  "bufio"
  "os"
  "strings"
  "testing"
)

// ------ 临时自定义规则解析测试 ------
// 测试结束后删除本文件及对应 testdata 文件。
func TestTemporaryCustomParserRules(t *testing.T) {
  file, err := os.Open("testdata/custom_parser_tmp_rules.txt")
  if err != nil {
    t.Fatal(err)
  }
  defer file.Close()

  scanner := bufio.NewScanner(file)
  for line := 1; scanner.Scan(); line++ {
    fields := strings.SplitN(scanner.Text(), "\t", 2)
    if len(fields) != 2 {
      t.Fatalf("test data line %d has invalid format", line)
    }

    got, err := ParseRuleListAuto(fields[0])
    if fields[1] == "!" {
      if err == nil {
        t.Errorf("line %d: expected rejection for %q, got %#v", line, fields[0], got)
      }
      continue
    }
    if err != nil {
      t.Errorf("line %d: ParseRuleListAuto(%q): %v", line, fields[0], err)
      continue
    }
    if len(got) != 1 || got[0] != fields[1] {
      t.Errorf("line %d: got %#v, want %q", line, got, fields[1])
    }
  }
  if err := scanner.Err(); err != nil {
    t.Fatal(err)
  }
}
