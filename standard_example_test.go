package SherryServer

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 防止 README 與實際可編譯的標準範例再次分歧。
func TestStandardExampleDocumentation(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(strings.ReplaceAll(string(data), "\r\n", "\n"))
	}
	readme := read("README.md")
	for _, tc := range []struct{ name, language string }{
		{"server.go", "go"}, {"router.go", "go"}, {"envfile.example", "dotenv"},
	} {
		source := read(filepath.Join("examples", "basic", tc.name))
		if !strings.Contains(readme, "```"+tc.language+"\n"+source+"\n```") {
			t.Errorf("README 與 examples/basic/%s 不一致", tc.name)
		}
	}
	for _, dir := range []string{".", "examples/basic"} {
		if read(filepath.Join(dir, "CLAUDE.md")) != "@AGENTS.md" {
			t.Errorf("%s/CLAUDE.md 必須共用 AGENTS.md", dir)
		}
		read(filepath.Join(dir, "AGENTS.md"))
	}
	files, err := filepath.Glob("examples/basic/*.go")
	if err != nil {
		t.Fatal(err)
	}
	entries := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		if file.Name.Name != "main" {
			t.Errorf("%s 必須使用 package main", name)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Recv == nil && fn.Name.Name == "main" {
				entries++
				if filepath.Base(name) != "server.go" {
					t.Errorf("入口不在 server.go: %s", name)
				}
			}
			if ok && fn.Recv == nil && fn.Name.Name == "NewRouter" && filepath.Base(name) != "router.go" {
				t.Errorf("NewRouter 不在 router.go: %s", name)
			}
		}
	}
	if entries != 1 {
		t.Errorf("入口數量 = %d，應為 1", entries)
	}
}
