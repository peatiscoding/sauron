package todo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMultiLineTodos(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		content  string
		wantN    int
		wantText string
		wantLine int
	}{
		{
			name:     "Go single line",
			filename: "main.go",
			content:  "package main\n// TODO: fix this\nfunc main() {}\n",
			wantN:    1,
			wantText: "fix this",
			wantLine: 2,
		},
		{
			name:     "Go multi line",
			filename: "main.go",
			content:  "package main\n// TODO: implement auth\n// need refresh tokens\n// handle session expiry\nfunc main() {}\n",
			wantN:    1,
			wantText: "implement auth\nneed refresh tokens\nhandle session expiry",
			wantLine: 2,
		},
		{
			name:     "Go stops at blank comment",
			filename: "main.go",
			content:  "// TODO: first thing\n// continuation\n//\n// not part of todo\n",
			wantN:    1,
			wantText: "first thing\ncontinuation",
			wantLine: 1,
		},
		{
			name:     "Go two separate TODOs",
			filename: "main.go",
			content:  "// TODO: first\n// detail\n// TODO: second\n",
			wantN:    2,
			wantText: "first\ndetail",
			wantLine: 1,
		},
		{
			name:     "TypeScript single line",
			filename: "app.ts",
			content:  "const x = 1;\n// TODO: add validation\nconst y = 2;\n",
			wantN:    1,
			wantText: "add validation",
			wantLine: 2,
		},
		{
			name:     "TypeScript multi line",
			filename: "app.ts",
			content:  "// TODO: refactor this module\n// split into separate files\n// add proper error handling\nconst x = 1;\n",
			wantN:    1,
			wantText: "refactor this module\nsplit into separate files\nadd proper error handling",
			wantLine: 1,
		},
		{
			name:     "Swift single line",
			filename: "main.swift",
			content:  "import Foundation\n// TODO: implement caching\nclass Foo {}\n",
			wantN:    1,
			wantText: "implement caching",
			wantLine: 2,
		},
		{
			name:     "Swift multi line",
			filename: "main.swift",
			content:  "// TODO: add error handling\n// for network failures\n// and timeout cases\nlet x = 1\n",
			wantN:    1,
			wantText: "add error handling\nfor network failures\nand timeout cases",
			wantLine: 1,
		},
		{
			name:     "Kotlin single line",
			filename: "Main.kt",
			content:  "fun main() {\n    // TODO: parse args\n}\n",
			wantN:    1,
			wantText: "parse args",
			wantLine: 2,
		},
		{
			name:     "Kotlin multi line",
			filename: "Main.kt",
			content:  "fun main() {\n    // TODO: implement retry logic\n    // with exponential backoff\n    // max 3 attempts\n}\n",
			wantN:    1,
			wantText: "implement retry logic\nwith exponential backoff\nmax 3 attempts",
			wantLine: 2,
		},
		{
			name:     "HTML comment single line",
			filename: "index.html",
			content:  "<html>\n<!-- TODO: add meta tags -->\n<body></body>\n</html>\n",
			wantN:    1,
			wantText: "add meta tags -->",
			wantLine: 2,
		},
		{
			name:     "FIXME multi line Go",
			filename: "bug.go",
			content:  "// FIXME: race condition here\n// mutex needed for map access\n// see issue #42\nvar m map[string]int\n",
			wantN:    1,
			wantText: "race condition here\nmutex needed for map access\nsee issue #42",
			wantLine: 1,
		},
		{
			name:     "Python hash comment multi line",
			filename: "app.py",
			content:  "# TODO: migrate database\n# add new columns\n# run backfill\nx = 1\n",
			wantN:    1,
			wantText: "migrate database\nadd new columns\nrun backfill",
			wantLine: 1,
		},
		{
			name:     "stops at different prefix",
			filename: "main.go",
			content:  "// TODO: fix this\n// next line\nfunc foo() {} // unrelated\n",
			wantN:    1,
			wantText: "fix this\nnext line",
			wantLine: 1,
		},
		{
			name:     "ignore TODO in string literal",
			filename: "main.go",
			content:  "var s = \"TODO: not a real todo\"\n// TODO: real one\n",
			wantN:    1,
			wantText: "real one",
			wantLine: 2,
		},
		{
			name:     "ignore TODO in code",
			filename: "main.go",
			content:  "fmt.Println(\"TODO: buy milk\")\nmap[string]bool{\"TODO:\": true}\n",
			wantN:    0,
			wantText: "",
			wantLine: 0,
		},
		{
			name:     "ignore inline TODO after code",
			filename: "main.go",
			content:  "x := 1 // TODO: this should not match because code before comment\n",
			wantN:    0,
			wantText: "",
			wantLine: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, tt.filename)
			if err := os.WriteFile(path, []byte(tt.content), 0644); err != nil {
				t.Fatal(err)
			}

			items, err := scanFileForTodos(path, dir)
			if err != nil {
				t.Fatal(err)
			}

			if len(items) != tt.wantN {
				t.Fatalf("got %d items, want %d", len(items), tt.wantN)
			}

			if len(items) > 0 {
				if items[0].Text != tt.wantText {
					t.Errorf("text:\ngot:  %q\nwant: %q", items[0].Text, tt.wantText)
				}
				if items[0].Line != tt.wantLine {
					t.Errorf("line: got %d, want %d", items[0].Line, tt.wantLine)
				}
			}
		})
	}
}

func TestMultiLineTwoSeparateTodosText(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.go")
	content := "// TODO: first\n// detail\n// TODO: second\n// more detail\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	items, err := scanFileForTodos(path, dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}

	if items[0].Text != "first\ndetail" {
		t.Errorf("item[0] text: got %q, want %q", items[0].Text, "first\ndetail")
	}
	if items[0].Line != 1 {
		t.Errorf("item[0] line: got %d, want 1", items[0].Line)
	}

	if items[1].Text != "second\nmore detail" {
		t.Errorf("item[1] text: got %q, want %q", items[1].Text, "second\nmore detail")
	}
	if items[1].Line != 3 {
		t.Errorf("item[1] line: got %d, want 3", items[1].Line)
	}
}
