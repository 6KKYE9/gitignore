package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法:")
		fmt.Println("  gitignore go node          # 打印合并后的规则")
		fmt.Println("  gitignore -w go node       # 写入/追加到 .gitignore")
		fmt.Println("  gitignore -l               # 列出支持的语言")
		os.Exit(2)
	}

	write := false
	var langs []string
	for _, a := range os.Args[1:] {
		switch a {
		case "-w":
			write = true
		case "-l":
			ls := knownLanguages()
			sort.Strings(ls)
			fmt.Println(strings.Join(ls, ", "))
			return
		default:
			langs = append(langs, a)
		}
	}
	if len(langs) == 0 {
		fmt.Println("至少指定一个语言，或 -l 查看列表")
		os.Exit(2)
	}

	var lines []string
	for _, lang := range langs {
		t, ok := templates[lang]
		if !ok {
			fmt.Fprintf(os.Stderr, "不支持的语言 %q，用 -l 看列表\n", lang)
			os.Exit(2)
		}
		lines = append(lines, fmt.Sprintf("# ---- %s ----", lang))
		lines = append(lines, t...)
	}

	out := strings.Join(lines, "\n") + "\n"
	if write {
		if err := appendToFile(".gitignore", out); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("已写入 .gitignore")
	} else {
		fmt.Print(out)
	}
}

// appendToFile 把内容追加到文件，已存在相同行则跳过（去重）。
func appendToFile(path, content string) error {
	existing := make(map[string]bool)
	if f, err := os.Open(path); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			existing[strings.TrimSpace(sc.Text())] = true
		}
		f.Close()
	}
	var add []string
	for _, l := range strings.Split(content, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		if existing[strings.TrimSpace(l)] {
			continue
		}
		add = append(add, l)
	}
	if len(add) == 0 {
		return nil
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString("\n" + strings.Join(add, "\n") + "\n"); err != nil {
		return err
	}
	return nil
}
