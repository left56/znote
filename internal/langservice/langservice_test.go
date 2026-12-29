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
