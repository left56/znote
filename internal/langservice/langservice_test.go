package langservice

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/left56/znote/internal/blockengine"
)

func TestHighlightAllLanguagesValidAndSorted(t *testing.T) {
	cases := map[string]string{
		blockengine.LangGo:         `func main() { fmt.Println("你好") // 注释`,
		blockengine.LangJavaScript: `const greet = (name) => "hi " + name; // JS`,
		blockengine.LangTypeScript: `interface User { id: number; name: string }`,
		blockengine.LangHTML:       `<div class="card">Hello <!-- comment --></div>`,
		blockengine.LangCSS:        `.card { color: #ff00aa; padding: 12px; } /* style */`,
		blockengine.LangJSON:       `{"key": "中文值", "count": 42, "ok": true}`,
		blockengine.LangSQL:        `SELECT id, name FROM users WHERE active = 1 -- 查询`,
		blockengine.LangYAML:       `server: "localhost" # 端口配置`,
		blockengine.LangMarkdown:   `## 标题 **加粗** ` + "`code`",
		blockengine.LangShell:      `export NAME="znote" echo ${NAME} # 运行`,
		blockengine.LangText:       `普通中英文混排文本 🚀`,
	}

	var buf []Token
	for lang, line := range cases {
		buf = HighlightLine(lang, line, buf)
		if lang != blockengine.LangText && len(buf) == 0 {
			t.Errorf("语言 %s 未产生任何高亮 Token", lang)
		}
		prevEnd := 0
		for _, tok := range buf {
			if tok.Start < prevEnd || tok.End <= tok.Start || tok.End > len(line) {
				t.Errorf("语言 %s Token 区间非法/重叠: %+v (prevEnd=%d len=%d)", lang, tok, prevEnd, len(line))
			}
			if !utf8.RuneStart(line[tok.Start]) || (tok.End < len(line) && !utf8.RuneStart(line[tok.End])) {
				t.Errorf("语言 %s Token 切分破坏 UTF-8 边界: %+v", lang, tok)
			}
			prevEnd = tok.End
		}
	}

	// 测试分隔符行高亮
	buf = HighlightLine(blockengine.LangText, "∞∞∞json", buf)
	if len(buf) != 2 || buf[0].Kind != TokenDelimiter || buf[1].Kind != TokenKeyword {
		t.Fatalf("分隔符高亮结果异常: %+v", buf)
	}
}

func TestDetectLanguages(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{"JSON", `{"a": 1, "b": ["x"]}`, blockengine.LangJSON},
		{"Go", "package main\nfunc main() {\n\tx := 1\n\tfmt.Println(x)\n}", blockengine.LangGo},
		{"SQL", "SELECT id, name FROM users WHERE active = true ORDER BY id DESC;", blockengine.LangSQL},
		{"YAML", "name: znote\nversion: 1\nport: 8080\n", blockengine.LangYAML},
		{"Markdown", "# 标题\n\n## 小节\n- [x] 完成", blockengine.LangMarkdown},
		{"Shell", "#!/usr/bin/env bash\nexport FOO=bar\necho $FOO", blockengine.LangShell},
		{"PlainText", "今天天气不错，记录一点想法。", blockengine.LangText},
	}
	for _, tc := range tests {
		if got := Detect(tc.text); got != tc.want {
			t.Errorf("%s: Detect = %q, 期望 %q", tc.name, got, tc.want)
		}
	}
}

func TestFormatAndFold(t *testing.T) {
	gotJSON, err := Format(blockengine.LangJSON, `{"a":1,"b":[2,3]}`)
	if err != nil || !strings.Contains(gotJSON, "\n  \"a\": 1") {
		t.Fatalf("JSON 格式化结果异常: %q err=%v", gotJSON, err)
	}
	gotGo, err := Format(blockengine.LangGo, "package main\nfunc  main(){return}")
	if err != nil || !strings.Contains(gotGo, "func main() { return }") {
		t.Fatalf("Go 格式化结果异常: %q err=%v", gotGo, err)
	}
	gotJS, err := Format(blockengine.LangJavaScript, "function f(){\nreturn 1;\n}")
	if err != nil || !strings.Contains(gotJS, "\n  return 1;\n") {
		t.Fatalf("JS 格式化结果异常: %q err=%v", gotJS, err)
	}
	gotHTML, err := Format(blockengine.LangHTML, "<div><p>hi</p><br></div>")
	if err != nil || !strings.Contains(gotHTML, "\n  <p>hi</p>\n") {
		t.Fatalf("HTML 格式化结果异常: %q err=%v", gotHTML, err)
	}
	gotCSS, err := Format(blockengine.LangCSS, ".btn{color:#fff;padding:4px;}")
	if err != nil || !strings.Contains(gotCSS, "\n  color:#fff;\n") {
		t.Fatalf("CSS 格式化结果异常: %q err=%v", gotCSS, err)
	}
	gotMD, err := Format(blockengine.LangMarkdown, "#标题   \n\n\n正文\n```json\n{\"k\":1}\n```")
	if err != nil || !strings.Contains(gotMD, "# 标题\n\n正文") || !strings.Contains(gotMD, "  \"k\": 1") {
		t.Fatalf("Markdown 格式化结果异常: %q err=%v", gotMD, err)
	}

	folds := ScanCodeFolds(blockengine.LangJSON, "{\n  \"a\": {\n    \"b\": 1\n  }\n}", 10)
	if len(folds) == 0 {
		t.Fatal("期望 JSON 扫描出折叠区间")
	}
}

func TestExtended41LanguagesHighlightDetectFormatAndAliases(t *testing.T) {
	if len(blockengine.SupportedLanguages) < 40 {
		t.Fatalf("SupportedLanguages 数量应至少为 40，实际 %d", len(blockengine.SupportedLanguages))
	}

	samples := map[string]string{
		blockengine.LangPython:     `@decorator def greet(name: str): return "你好"`,
		blockengine.LangRust:       `#[derive(Debug)] pub fn hello() -> String { println!("hi") }`,
		blockengine.LangJava:       `public class App { String s = "中文"; }`,
		blockengine.LangKotlin:     `data class User(val id: Int, val name: String)`,
		blockengine.LangSwift:      `guard let url = URL(string: "https://a.b") else { return }`,
		blockengine.LangDart:       `class Card extends Widget { final String title = "hi"; }`,
		blockengine.LangScala:      `case class Point(x: Int, y: Int) // note`,
		blockengine.LangGroovy:     `def msg = "gradle" // comment`,
		blockengine.LangC:          `#include <stdio.h>`,
		blockengine.LangCPP:        `std::vector<int> nums = {1, 2, 3}; // cpp`,
		blockengine.LangCSharp:     `public record Note(string Title); // cs`,
		blockengine.LangPHP:        `<?php $user = "znote"; echo $user; ?>`,
		blockengine.LangRuby:       `def greet(name); puts :ok; end # rb`,
		blockengine.LangLua:        `local name = "lua" -- comment`,
		blockengine.LangElixir:     `defmodule App do IO.puts(:ok) end`,
		blockengine.LangErlang:     `-module(app). % Var = 1`,
		blockengine.LangClojure:    `(defn greet [x] :ok) ; clj`,
		blockengine.LangJSX:        `const el = <div>Hello</div>; // jsx`,
		blockengine.LangTSX:        `const el: any = <div>Hello</div>; // tsx`,
		blockengine.LangVue:        `<template><div v-if="ok">hi</div></template>`,
		blockengine.LangXML:        `<?xml version="1.0"?><root><item>1</item></root>`,
		blockengine.LangTOML:       `[package]`,
		blockengine.LangINI:        `host = localhost`,
		blockengine.LangCSV:        `id,name,score`,
		blockengine.LangDockerfile: `FROM golang:1.23-alpine`,
		blockengine.LangGraphQL:    `query GetUser($id: ID!) { user { name } }`,
		blockengine.LangMermaid:    `flowchart LR A --> B`,
		blockengine.LangDiff:       `+added line with 中文`,
		blockengine.LangHTTP:       `GET https://api.example.com/v1/users HTTP/1.1`,
		blockengine.LangMath:       `budget = 100 EUR in USD`,
	}

	var buf []Token
	for _, lang := range blockengine.SupportedLanguages {
		line, ok := samples[lang]
		if !ok {
			switch lang {
			case blockengine.LangGo:
				line = `func main() { return }`
			case blockengine.LangJavaScript:
				line = `const a = 1;`
			case blockengine.LangTypeScript:
				line = `const a: number = 1;`
			case blockengine.LangHTML:
				line = `<div>hi</div>`
			case blockengine.LangCSS:
				line = `.a { color: #fff; }`
			case blockengine.LangJSON:
				line = `{"a": 1}`
			case blockengine.LangSQL:
				line = `SELECT 1 FROM t;`
			case blockengine.LangYAML:
				line = `name: znote`
			case blockengine.LangMarkdown:
				line = `# title`
			case blockengine.LangShell:
				line = `export A=1`
			case blockengine.LangAuto, blockengine.LangText, blockengine.LangRichText:
				line = `plain text`
			}
		}
		buf = HighlightLine(lang, line, buf)
		if lang != blockengine.LangAuto && lang != blockengine.LangText && lang != blockengine.LangRichText && len(buf) == 0 {
			t.Errorf("扩展语言 %s 未输出高亮 Token (line=%q)", lang, line)
		}
		prevEnd := 0
		for _, tok := range buf {
			if tok.Start < prevEnd || tok.End <= tok.Start || tok.End > len(line) {
				t.Errorf("扩展语言 %s Token 区间非法: %+v", lang, tok)
			}
			if !utf8.RuneStart(line[tok.Start]) || (tok.End < len(line) && !utf8.RuneStart(line[tok.End])) {
				t.Errorf("扩展语言 %s 破坏 UTF-8 边界: %+v", lang, tok)
			}
			prevEnd = tok.End
		}
	}

	// 检测新增语言识别
	detectCases := []struct {
		name string
		text string
		want string
	}{
		{"Python", "def hello(name):\n    print(name)\n", blockengine.LangPython},
		{"Rust", "#[derive(Debug)]\npub fn run() {\n    println!(\"ok\");\n}\n", blockengine.LangRust},
		{"Java", "public class Main {\n  public static void main(String[] args) {}\n}", blockengine.LangJava},
		{"CPP", "#include <iostream>\nint main() { std::cout << 1; }", blockengine.LangCPP},
		{"CSharp", "using System;\nConsole.WriteLine(\"hi\");", blockengine.LangCSharp},
		{"PHP", "<?php\n$a = 1;\necho $a;", blockengine.LangPHP},
		{"XML", "<?xml version=\"1.0\"?>\n<note><a>1</a></note>", blockengine.LangXML},
		{"Dockerfile", "FROM alpine:3.19\nWORKDIR /app\nCOPY . .\n", blockengine.LangDockerfile},
		{"HTTP", "GET https://example.com/api HTTP/1.1\nAuthorization: Bearer xyz\n", blockengine.LangHTTP},
		{"GraphQL", "query GetUser {\n  user { id name }\n}\n", blockengine.LangGraphQL},
		{"Mermaid", "flowchart LR\n  A --> B\n", blockengine.LangMermaid},
		{"Diff", "diff --git a/a.go b/a.go\n+hello\n-world\n", blockengine.LangDiff},
		{"TOML", "[server]\ntitle = \"znote\"\n", blockengine.LangTOML},
		{"CSV", "id,name,age\n1,Alice,30\n2,Bob,25\n", blockengine.LangCSV},
	}
	for _, tc := range detectCases {
		if got := Detect(tc.text); got != tc.want {
			t.Errorf("%s: Detect = %q, 期望 %q", tc.name, got, tc.want)
		}
	}

	// 别名模糊检索与 JSON 压缩
	if !MatchesQuery(blockengine.LangPython, "py") || !MatchesQuery(blockengine.LangRust, "rs") || !MatchesQuery(blockengine.LangCPP, "c++") || !MatchesQuery(blockengine.LangCSharp, "c#") {
		t.Fatal("MatchesQuery 别名检索失败")
	}
	if !MatchesQuery(blockengine.LangAuto, "auto") || !MatchesQuery(blockengine.LangAuto, "自动") {
		t.Fatal("auto 别名检索失败")
	}
	if spec := Spec(blockengine.LangAuto); spec.ID != blockengine.LangAuto || spec.DisplayName != "Auto" {
		t.Fatalf("Spec(LangAuto) 异常: %+v", spec)
	}
	if blockengine.NormalizeLanguage("auto") != blockengine.LangAuto || blockengine.NormalizeLanguage("自动") != blockengine.LangAuto {
		t.Fatal("NormalizeLanguage(auto) 失败")
	}
	if !MatchesQuery(blockengine.LangRichText, "图文") || !MatchesQuery(blockengine.LangRichText, "img") || !MatchesQuery(blockengine.LangRichText, "richtext") {
		t.Fatal("richtext 别名检索失败")
	}
	if got := HighlightLine(blockengine.LangRichText, "普通文字 [[img:assets/a.png|w=200]]", buf); len(got) != 0 {
		t.Fatalf("richtext 应保持 Plain Text 无代码高亮干扰，实际 %+v", got)
	}
	minified, err := MinifyJSON("{\n  \"a\": 1,\n  \"b\": [2, 3]\n}")
	if err != nil || minified != `{"a":1,"b":[2,3]}` {
		t.Fatalf("MinifyJSON = %q err=%v", minified, err)
	}
}
