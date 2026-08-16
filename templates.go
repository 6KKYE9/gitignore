package main

// templates 是常见语言的 .gitignore 规则片段。只放最常用的，不追求全。
var templates = map[string][]string{
	"go": {
		"# 编译产物",
		"*.exe",
		"*.exe~",
		"*.dll",
		"*.so",
		"*.dylib",
		"# 测试与覆盖",
		"*.test",
		"*.out",
		"coverage.txt",
		"# 编辑器",
		".idea/",
		".vscode/",
	},
	"node": {
		"node_modules/",
		"npm-debug.log*",
		"yarn-debug.log*",
		"yarn-error.log*",
		".next/",
		"dist/",
		"build/",
	},
	"python": {
		"__pycache__/",
		"*.py[cod]",
		".venv/",
		"venv/",
		"*.egg-info/",
		".pytest_cache/",
	},
	"rust": {
		"/target/",
		"**/*.rs.bk",
		"Cargo.lock",
	},
	"c": {
		"*.o",
		"*.a",
		"*.so",
		"*.exe",
	},
	"java": {
		"*.class",
		"*.jar",
		"target/",
		".gradle/",
		"build/",
	},
	"general": {
		".DS_Store",
		"Thumbs.db",
		"*.log",
		".env",
	},
}

// knownLanguages 列出支持的语言名。
func knownLanguages() []string {
	out := make([]string, 0, len(templates))
	for k := range templates {
		out = append(out, k)
	}
	return out
}
