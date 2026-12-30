package langservice

import (
	"encoding/json"
	"strings"

	"github.com/left56/znote/internal/blockengine"
)

// Detect 根据文本内容特征自动识别最匹配的语言标识符。
// 若无足够置信度则返回 Plain Text。
func Detect(content string) string {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return blockengine.LangText
	}

	// 优先验证严格 JSON。
	if (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
		(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]")) {
		if json.Valid([]byte(trimmed)) {
			return blockengine.LangJSON
		}
	}

	// 其次识别 Shell / Python / Ruby shebang。
	if strings.HasPrefix(trimmed, "#!/") {
		firstLine := trimmed
		if nl := strings.IndexByte(trimmed, '\n'); nl >= 0 {
			firstLine = trimmed[:nl]
		}
		if strings.Contains(firstLine, "python") {
			return blockengine.LangPython
		}
		if strings.Contains(firstLine, "ruby") {
			return blockengine.LangRuby
		}
		if strings.Contains(firstLine, "sh") || strings.Contains(firstLine, "bash") || strings.Contains(firstLine, "zsh") {
			return blockengine.LangShell
		}
	}

	// 强特征快捷判定
	if strings.HasPrefix(trimmed, "<?php") {
		return blockengine.LangPHP
	}
	if strings.HasPrefix(trimmed, "<?xml") {
		return blockengine.LangXML
	}
	if strings.HasPrefix(trimmed, "diff --git ") {
		return blockengine.LangDiff
	}

	scores := map[string]int{
		blockengine.LangGo:         0,
		blockengine.LangTypeScript: 0,
		blockengine.LangJavaScript: 0,
		blockengine.LangHTML:       0,
		blockengine.LangXML:        0,
		blockengine.LangCSS:        0,
		blockengine.LangSQL:        0,
		blockengine.LangYAML:       0,
		blockengine.LangTOML:       0,
		blockengine.LangMarkdown:   0,
		blockengine.LangShell:      0,
		blockengine.LangDockerfile: 0,
		blockengine.LangGraphQL:    0,
		blockengine.LangMermaid:    0,
		blockengine.LangDiff:       0,
		blockengine.LangHTTP:       0,
		blockengine.LangCSV:        0,
		blockengine.LangMath:       0,
		blockengine.LangPython:     0,
		blockengine.LangRust:       0,
		blockengine.LangJava:       0,
		blockengine.LangCPP:        0,
		blockengine.LangCSharp:     0,
		blockengine.LangPHP:        0,
		blockengine.LangRuby:       0,
		blockengine.LangSwift:      0,
		blockengine.LangKotlin:     0,
	}

	lines := strings.Split(trimmed, "\n")
	csvCommaCount := -1
	csvConsistentRows := 0
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		upper := strings.ToUpper(line)
		lower := strings.ToLower(line)

		// Go 特征
		if strings.HasPrefix(line, "package ") || strings.HasPrefix(line, "func ") || strings.Contains(line, ":=") ||
			strings.HasPrefix(line, "type ") && strings.Contains(line, "struct") {
			scores[blockengine.LangGo] += 3
		}
		if strings.Contains(line, "fmt.") || strings.Contains(line, "err != nil") {
			scores[blockengine.LangGo] += 2
		}

		// Python 特征
		if strings.HasPrefix(line, "def ") && strings.HasSuffix(line, ":") ||
			strings.HasPrefix(line, "elif ") && strings.HasSuffix(line, ":") ||
			strings.HasPrefix(line, "from ") && strings.Contains(line, " import ") ||
			strings.Contains(line, `if __name__ == "__main__"`) {
			scores[blockengine.LangPython] += 4
		}
		if strings.HasPrefix(line, "print(") || strings.HasPrefix(line, "import ") && !strings.Contains(line, `"`) {
			scores[blockengine.LangPython] += 2
		}

		// Rust 特征
		if strings.HasPrefix(line, "fn ") || strings.HasPrefix(line, "pub fn ") ||
			strings.HasPrefix(line, "impl ") || strings.HasPrefix(line, "let mut ") ||
			strings.Contains(line, "println!(") || strings.HasPrefix(line, "#[derive(") {
			scores[blockengine.LangRust] += 3
		}

		// Java / Kotlin / Swift 特征
		if strings.Contains(line, "public class ") || strings.Contains(line, "public static void main") ||
			strings.Contains(line, "System.out.println") {
			scores[blockengine.LangJava] += 4
		}
		if strings.HasPrefix(line, "fun ") || strings.HasPrefix(line, "val ") || strings.HasPrefix(line, "data class ") {
			scores[blockengine.LangKotlin] += 3
		}
		if strings.HasPrefix(line, "guard let ") || strings.HasPrefix(line, "import SwiftUI") ||
			strings.HasPrefix(line, "protocol ") && strings.Contains(line, "{") {
			scores[blockengine.LangSwift] += 4
		}

		// C++ / C# 特征
		if strings.HasPrefix(line, "#include <") || strings.Contains(line, "std::") || strings.Contains(line, "cout <<") {
			scores[blockengine.LangCPP] += 4
		}
		if strings.HasPrefix(line, "namespace ") && !strings.Contains(line, "{") ||
			strings.Contains(line, "Console.WriteLine") || strings.HasPrefix(line, "using System") {
			scores[blockengine.LangCSharp] += 4
		}

		// PHP / Ruby 特征
		if strings.Contains(line, "<?php") || (strings.HasPrefix(line, "$") && strings.Contains(line, "->")) {
			scores[blockengine.LangPHP] += 3
		}
		if strings.HasPrefix(line, "require '") || strings.HasPrefix(line, "puts ") ||
			(strings.HasPrefix(line, "def ") && !strings.HasSuffix(line, ":")) || line == "end" {
			scores[blockengine.LangRuby] += 2
		}

		// TypeScript / JavaScript 特征
		if strings.HasPrefix(line, "interface ") || strings.Contains(line, ": string") ||
			strings.Contains(line, ": number") || strings.Contains(line, "type ") && strings.Contains(line, "=") {
			scores[blockengine.LangTypeScript] += 3
		}
		if strings.HasPrefix(line, "const ") || strings.HasPrefix(line, "let ") ||
			strings.HasPrefix(line, "function ") || strings.HasPrefix(line, "export ") ||
			strings.Contains(line, "=>") || strings.Contains(line, "console.log(") {
			scores[blockengine.LangJavaScript] += 2
			scores[blockengine.LangTypeScript] += 1
		}

		// SQL 特征
		for _, kw := range []string{"SELECT ", "INSERT INTO ", "UPDATE ", "DELETE FROM ", "CREATE TABLE ", "WHERE ", "GROUP BY ", "ORDER BY ", "LEFT JOIN ", "INNER JOIN "} {
			if strings.HasPrefix(upper, kw) || strings.Contains(upper, " "+kw) {
				scores[blockengine.LangSQL] += 2
			}
		}

		// Dockerfile 特征
		for _, inst := range []string{"FROM ", "RUN ", "COPY ", "WORKDIR ", "ENTRYPOINT ", "CMD ["} {
			if strings.HasPrefix(upper, inst) {
				scores[blockengine.LangDockerfile] += 3
			}
		}

		// HTTP 请求特征
		for _, m := range []string{"GET http", "POST http", "PUT http", "DELETE http", "PATCH http", "GET /", "POST /"} {
			if strings.HasPrefix(line, m) {
				scores[blockengine.LangHTTP] += 4
			}
		}
		if strings.HasPrefix(line, "Content-Type:") || strings.HasPrefix(line, "Authorization:") {
			scores[blockengine.LangHTTP] += 3
		}

		// GraphQL 特征
		if strings.HasPrefix(line, "query ") && strings.Contains(line, "{") ||
			strings.HasPrefix(line, "mutation ") && strings.Contains(line, "{") ||
			strings.HasPrefix(line, "fragment ") && strings.Contains(line, " on ") {
			scores[blockengine.LangGraphQL] += 4
		}

		// Mermaid 特征
		if strings.HasPrefix(line, "flowchart ") || strings.HasPrefix(line, "graph TD") ||
			strings.HasPrefix(line, "graph LR") || strings.HasPrefix(line, "sequenceDiagram") ||
			strings.HasPrefix(line, "classDiagram") || strings.HasPrefix(line, "erDiagram") {
			scores[blockengine.LangMermaid] += 5
		}
		if strings.Contains(line, "-->") || strings.Contains(line, "->>") {
			scores[blockengine.LangMermaid] += 2
		}

		// Diff 特征
		if strings.HasPrefix(line, "@@ -") || strings.HasPrefix(line, "+++ b/") || strings.HasPrefix(line, "--- a/") {
			scores[blockengine.LangDiff] += 4
		}

		// TOML 特征
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") && !strings.Contains(line, " ") {
			scores[blockengine.LangTOML] += 2
		}
		if strings.Contains(line, " = ") && !strings.Contains(line, ";") && !strings.Contains(line, "{") {
			if strings.HasPrefix(line, "title =") || strings.HasPrefix(line, "version =") || strings.Contains(line, `"`) {
				scores[blockengine.LangTOML] += 2
			}
		}

		// YAML 特征
		if !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "http") && strings.Contains(line, ": ") &&
			!strings.Contains(line, "{") && !strings.HasSuffix(line, ";") {
			colon := strings.Index(line, ": ")
			if colon > 0 && !strings.ContainsAny(line[:colon], " \t()") {
				scores[blockengine.LangYAML] += 2
			}
		}
		if line == "---" {
			scores[blockengine.LangYAML] += 2
		}

		// Markdown 特征
		if strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### ") ||
			strings.HasPrefix(line, "- [ ] ") || strings.HasPrefix(line, "- [x] ") ||
			strings.HasPrefix(line, "> ") || strings.HasPrefix(line, "```") {
			scores[blockengine.LangMarkdown] += 3
		} else if strings.HasPrefix(line, "- ") && strings.Contains(line, "**") {
			scores[blockengine.LangMarkdown] += 2
		}

		// Shell 特征
		if strings.HasPrefix(line, "export ") && strings.Contains(line, "=") ||
			strings.HasPrefix(line, "curl ") || strings.HasPrefix(line, "echo ") ||
			strings.HasPrefix(line, "set -") || strings.Contains(line, "$(") {
			scores[blockengine.LangShell] += 3
		}

		// HTML / XML 特征
		if strings.HasPrefix(lower, "<!doctype html") || strings.HasPrefix(lower, "<html") ||
			strings.HasPrefix(lower, "<div") || strings.HasPrefix(lower, "<span") ||
			strings.HasPrefix(lower, "<section") || strings.HasPrefix(lower, "<head") ||
			strings.HasPrefix(lower, "<body") {
			scores[blockengine.LangHTML] += 3
		} else if strings.HasPrefix(line, "<") && strings.HasSuffix(line, ">") && strings.Contains(line, "</") {
			scores[blockengine.LangXML] += 2
		}

		// CSS 特征
		if !strings.Contains(line, "=>") && strings.Contains(line, ":") && strings.HasSuffix(line, ";") &&
			!strings.HasPrefix(line, "const ") && !strings.HasPrefix(line, "let ") && !strings.HasPrefix(line, "var ") &&
			!strings.HasPrefix(line, "return ") {
			scores[blockengine.LangCSS] += 2
		}
		if (strings.HasPrefix(line, ".") || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "@media")) &&
			strings.HasSuffix(line, "{") {
			scores[blockengine.LangCSS] += 3
		}

		// CSV 特征（连续多行逗号数一致且 >= 2）
		commas := strings.Count(line, ",")
		if commas >= 2 && !strings.ContainsAny(line, ";{}") {
			if csvCommaCount < 0 {
				csvCommaCount = commas
				csvConsistentRows = 1
			} else if commas == csvCommaCount {
				csvConsistentRows++
			}
		}

		// Math 特征
		if lower == "sum" || lower == "total" || lower == "avg" || lower == "median" ||
			strings.Contains(lower, "% of ") ||
			strings.Contains(lower, " in km") || strings.Contains(lower, " in m") ||
			strings.Contains(lower, " in gb") || strings.Contains(lower, " in mb") ||
			strings.Contains(lower, " in usd") || strings.Contains(lower, " in eur") ||
			strings.Contains(lower, " in cny") ||
			strings.Contains(lower, " in f") || strings.Contains(lower, " in c") {
			scores[blockengine.LangMath] += 3
		}
		if strings.ContainsAny(line, "+-*/^") && strings.ContainsAny(line, "0123456789") &&
			!strings.ContainsAny(line, ";{}[]") && !strings.HasPrefix(line, "//") && !strings.HasPrefix(line, "#") {
			scores[blockengine.LangMath] += 1
		}
	}
	if csvConsistentRows >= 2 {
		scores[blockengine.LangCSV] += 4
	}

	bestLang := blockengine.LangText
	bestScore := 2 // 至少达到阈值 3 才切换语言
	for _, lang := range []string{
		blockengine.LangGo,
		blockengine.LangPython,
		blockengine.LangRust,
		blockengine.LangJava,
		blockengine.LangKotlin,
		blockengine.LangSwift,
		blockengine.LangCPP,
		blockengine.LangCSharp,
		blockengine.LangPHP,
		blockengine.LangRuby,
		blockengine.LangTypeScript,
		blockengine.LangJavaScript,
		blockengine.LangHTML,
		blockengine.LangXML,
		blockengine.LangCSS,
		blockengine.LangSQL,
		blockengine.LangDockerfile,
		blockengine.LangHTTP,
		blockengine.LangGraphQL,
		blockengine.LangMermaid,
		blockengine.LangDiff,
		blockengine.LangTOML,
		blockengine.LangYAML,
		blockengine.LangCSV,
		blockengine.LangMarkdown,
		blockengine.LangShell,
		blockengine.LangMath,
	} {
		if scores[lang] > bestScore {
			bestScore = scores[lang]
			bestLang = lang
		}
	}
	return bestLang
}
