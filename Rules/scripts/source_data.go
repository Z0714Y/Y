// 文件说明：source_data.go
// 独立保存各来源原始数据和解析结果，不参与主规则处理流程。

package main

import (
  "fmt"
  "os"
  "path/filepath"
  "strings"
)

// ------ 独立原始数据输出模块 ------
// 仅维护 Rules/data 下的来源快照；保存失败由调用方记录，不影响规则处理。
func writeSourceData(root, name string, rawFiles map[string][]byte, parsedName string, parsed []byte) error {
  if name != "greatfire" && name != "gfwlist" || len(rawFiles) == 0 ||
    parsedName == "" || filepath.Base(parsedName) != parsedName {
    return fmt.Errorf("invalid source data snapshot")
  }
  root, err := filepath.Abs(root)
  if err != nil {
    return err
  }
  rulesDir := filepath.Join(root, "Rules")
  for _, dir := range []string{rulesDir, filepath.Join(rulesDir, "data")} {
    if err := os.Mkdir(dir, 0755); err != nil && !os.IsExist(err) {
      return err
    }
    info, err := os.Lstat(dir)
    if err != nil {
      return err
    }
    if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
      return fmt.Errorf("snapshot parent is not a regular directory: %s", dir)
    }
  }
  parent := filepath.Join(rulesDir, "data")
  target := filepath.Join(parent, name)
  if info, err := os.Lstat(target); err == nil {
    if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
      return fmt.Errorf("snapshot target is not a regular directory: %s", target)
    }
  } else if !os.IsNotExist(err) {
    return err
  }
  backup := target + ".backup"
  if info, err := os.Lstat(backup); err == nil {
    if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
      return fmt.Errorf("snapshot backup is not a regular directory: %s", backup)
    }
    if _, targetErr := os.Lstat(target); os.IsNotExist(targetErr) {
      if err := os.Rename(backup, target); err != nil {
        return err
      }
    } else if targetErr == nil {
      if err := os.RemoveAll(backup); err != nil {
        return err
      }
    } else {
      return targetErr
    }
  } else if !os.IsNotExist(err) {
    return err
  }
  staging, err := os.MkdirTemp(parent, "."+name+".tmp-*")
  if err != nil {
    return err
  }
  defer os.RemoveAll(staging)
  sourceDir := filepath.Join(staging, "source")
  parsedDir := filepath.Join(staging, "parsed")
  if err := os.MkdirAll(sourceDir, 0755); err != nil {
    return err
  }
  if err := os.MkdirAll(parsedDir, 0755); err != nil {
    return err
  }
  for filename, data := range rawFiles {
    if filename == "" || filepath.Base(filename) != filename || strings.ContainsAny(filename, "/\\") {
      return fmt.Errorf("invalid snapshot filename: %q", filename)
    }
    if err := os.WriteFile(filepath.Join(sourceDir, filename), data, 0644); err != nil {
      return err
    }
  }
  if err := os.WriteFile(filepath.Join(parsedDir, parsedName), parsed, 0644); err != nil {
    return err
  }
  hadOld := false
  if _, err := os.Lstat(target); err == nil {
    if err := os.Rename(target, backup); err != nil {
      return err
    }
    hadOld = true
  } else if !os.IsNotExist(err) {
    return err
  }
  if err := os.Rename(staging, target); err != nil {
    if hadOld {
      if restoreErr := os.Rename(backup, target); restoreErr != nil {
        return fmt.Errorf("replace snapshot: %v; restore previous snapshot: %w", err, restoreErr)
      }
    }
    return err
  }
  if hadOld {
    if err := os.RemoveAll(backup); err != nil {
      return fmt.Errorf("snapshot updated but backup cleanup failed: %w", err)
    }
  }
  return nil
}
