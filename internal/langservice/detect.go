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

	// 其次识别 Shell shebang。
	if strings.HasPrefix(trimmed, "#!/") {
		firstLine := trimmed
		if nl := strings.IndexByte(trimmed, '\n'); nl >= 0 {
			firstLine = trimmed[:nl]
		}
		if strings.Contains(firstLine, "sh") || strings.Contains(firstLine, "bash") || strings.Contains(firstLine, "zsh") {
			return blockengine.LangShell
		}
	}

	scores := map[string]int{
		blockengine.LangGo:         0,
		blockengine.LangTypeScript: 0,
		blockengine.LangJavaScript: 0,
		blockengine.LangHTML:       0,
		blockengine.LangCSS:        0,
		blockengine.LangSQL:        0,
		blockengine.LangYAML:       0,
		blockengine.LangMarkdown:   0,
		blockengine.LangShell:      0,
		blockengine.LangMath:       0,
	}

	lines := strings.Split(trimmed, "\n")
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		upper := strings.ToUpper(line)

		// Go 特征
		if strings.HasPrefix(line, "package ") || strings.HasPrefix(line, "func ") || strings.Contains(line, ":=") ||
			strings.HasPrefix(line, "type ") && strings.Contains(line, "struct") {
			scores[blockengine.LangGo] += 3
		}
		if strings.Contains(line, "fmt.") || strings.Contains(line, "err != nil") {
			scores[blockengine.LangGo] += 2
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

		// HTML 特征
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "<!doctype html") || strings.HasPrefix(lower, "<html") ||
			strings.HasPrefix(lower, "<div") || strings.HasPrefix(lower, "<span") ||
			strings.HasPrefix(lower, "<section") || strings.HasPrefix(lower, "<head") ||
			strings.HasPrefix(lower, "<body") || strings.Contains(line, "</") {
			scores[blockengine.LangHTML] += 3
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

		// Math 特征
		if lower == "sum" || lower == "total" || lower == "avg" ||
			strings.Contains(lower, "% of ") ||
			strings.Contains(lower, " in km") || strings.Contains(lower, " in m") ||
			strings.Contains(lower, " in gb") || strings.Contains(lower, " in mb") ||
			strings.Contains(lower, " in f") || strings.Contains(lower, " in c") {
			scores[blockengine.LangMath] += 3
		}
		if strings.ContainsAny(line, "+-*/^") && strings.ContainsAny(line, "0123456789") &&
			!strings.ContainsAny(line, ";{}[]") && !strings.HasPrefix(line, "//") && !strings.HasPrefix(line, "#") {
			scores[blockengine.LangMath] += 1
		}
	}

	bestLang := blockengine.LangText
	bestScore := 2 // 至少达到阈值 3 才切换语言
	for _, lang := range []string{
		blockengine.LangGo,
		blockengine.LangTypeScript,
		blockengine.LangJavaScript,
		blockengine.LangHTML,
		blockengine.LangCSS,
		blockengine.LangSQL,
		blockengine.LangYAML,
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
