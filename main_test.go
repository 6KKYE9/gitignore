package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKnownLanguages(t *testing.T) {
	ls := knownLanguages()
	if len(ls) == 0 {
		t.Fatal("该有支持的语言")
	}
	for _, l := range []string{"go", "node", "python"} {
		found := false
		for _, x := range ls {
			if x == l {
				found = true
			}
		}
		if !found {
			t.Fatalf("缺语言 %q", l)
		}
	}
}

func TestAppendToFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, ".gitignore")
	os.WriteFile(p, []byte("*.exe\n"), 0o644)

	// 追加 go 模板，*.exe 应去重
	if err := appendToFile(p, strings.Join(templates["go"], "\n")+"\n"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(p)
	// 精确统计整行等于 "*.exe" 的次数（注意 *.exe~ 不应算进去）
	exact := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "*.exe" {
			exact++
		}
	}
	if exact != 1 {
		t.Fatalf("*.exe 应只出现 1 次，实际 %d", exact)
	}
	if !strings.Contains(string(data), ".idea/") {
		t.Fatal("go 模板内容没写进去")
	}
}
