package langservice

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"strings"

	"github.com/left56/znote/internal/blockengine"
)

// Format 对指定语言的块正文进行格式化。
// 覆盖 Heynote 支持的 JSON、JavaScript/TypeScript、HTML、CSS、Markdown，以及 Go/SQL/YAML。
func Format(language, content string) (string, error) {
	norm := blockengine.NormalizeLanguage(language)
	switch norm {
	case blockengine.LangGo:
		out, err := format.Source([]byte(content))
		if err != nil {
			return "", fmt.Errorf("Go 格式化失败: %w", err)
		}
		return strings.TrimSuffix(string(out), "\n"), nil

	case blockengine.LangJSON:
		var buf bytes.Buffer
		if err := json.Indent(&buf, []byte(strings.TrimSpace(content)), "", "  "); err != nil {
			return "", fmt.Errorf("JSON 格式化失败: %w", err)
		}
		return buf.String(), nil

	case blockengine.LangJavaScript, blockengine.LangTypeScript,
		blockengine.LangJSX, blockengine.LangTSX,
		blockengine.LangC, blockengine.LangCPP, blockengine.LangCSharp,
		blockengine.LangRust, blockengine.LangJava, blockengine.LangKotlin,
		blockengine.LangSwift, blockengine.LangDart, blockengine.LangScala,
		blockengine.LangGroovy, blockengine.LangPHP, blockengine.LangGraphQL:
		return formatBraceIndent(content, "  "), nil

	case blockengine.LangCSS:
		return formatCSS(content), nil

	case blockengine.LangHTML, blockengine.LangXML, blockengine.LangVue:
		return formatHTML(content), nil

	case blockengine.LangMarkdown:
		return formatMarkdown(content), nil

	case blockengine.LangSQL:
		return formatSQLBasic(content), nil

	case blockengine.LangYAML:
		return trimTrailingSpacesPerLine(content), nil

	default:
		return trimTrailingSpacesPerLine(content), nil
	}
}

// formatBraceIndent 按花括号层级重新缩进 JS/TS/CSS 类代码，并保护字符串与注释内容。
func formatBraceIndent(content, indentUnit string) string {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	level := 0
	inBlockComment := false

	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			out = append(out, "")
			continue
		}
		leadingClose := 0
		for _, ch := range line {
			if ch == '}' || ch == ']' {
				leadingClose++
			} else {
				break
			}
		}
		curLevel := max(0, level-leadingClose)
		out = append(out, strings.Repeat(indentUnit, curLevel)+line)

		// 更新括号层级（跳过字符串、模板字符串与注释）
		delta := 0
		inQuote := byte(0)
		for i := 0; i < len(line); i++ {
			c := line[i]
			if inBlockComment {
				if c == '*' && i+1 < len(line) && line[i+1] == '/' {
					inBlockComment = false
					i++
				}
				continue
			}
			if inQuote != 0 {
				if c == '\\' && i+1 < len(line) {
					i++
					continue
				}
				if c == inQuote {
					inQuote = 0
				}
				continue
			}
			if c == '/' && i+1 < len(line) {
				if line[i+1] == '/' {
					break
				}
				if line[i+1] == '*' {
					inBlockComment = true
					i++
					continue
				}
			}
			if c == '"' || c == '\'' || c == '`' {
				inQuote = c
				continue
			}
			switch c {
			case '{', '[':
				delta++
			case '}', ']':
				delta--
			}
		}
		level = max(0, level+delta)
	}
	return strings.Join(out, "\n")
}

// formatCSS 将单行或多行 CSS 规范展开为标准 2 空格缩进格式。
func formatCSS(content string) string {
	s := strings.ReplaceAll(content, "\r\n", "\n")
	if !strings.Contains(s, "\n") && strings.Contains(s, "{") {
		s = strings.ReplaceAll(s, "{", "{\n")
		s = strings.ReplaceAll(s, ";", ";\n")
		s = strings.ReplaceAll(s, "}", "\n}\n")
	}
	formatted := formatBraceIndent(s, "  ")
	return strings.TrimRight(formatted, "\n")
}

var htmlVoidTags = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true,
	"hr": true, "img": true, "input": true, "link": true, "meta": true,
	"param": true, "source": true, "track": true, "wbr": true,
}

// formatHTML 对 HTML 标签按层级进行 2 空格缩进整理，识别自闭合与空标签。
func formatHTML(content string) string {
	s := strings.ReplaceAll(content, "\r\n", "\n")
	// 若是紧凑单行 HTML（如 <div><p>hi</p></div>），先按标签边界分行。
	if !strings.Contains(s, "\n") && strings.Contains(s, "><") {
		s = strings.ReplaceAll(s, "><", ">\n<")
	}
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	level := 0
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			out = append(out, "")
			continue
		}
		if strings.HasPrefix(line, "</") {
			level = max(0, level-1)
		}
		out = append(out, strings.Repeat("  ", level)+line)
		delta := htmlLineDepthDelta(line)
		if strings.HasPrefix(line, "</") {
			// 已前置减 1，仅补偿后续净增量
			delta++
		}
		level = max(0, level+delta)
	}
	return strings.Join(out, "\n")
}

func htmlLineDepthDelta(line string) int {
	delta := 0
	n := len(line)
	for i := 0; i < n; i++ {
		if line[i] != '<' {
			continue
		}
		end := strings.IndexByte(line[i+1:], '>')
		if end < 0 {
			break
		}
		tag := strings.TrimSpace(line[i+1 : i+1+end])
		i = i + 1 + end
		if tag == "" || strings.HasPrefix(tag, "!") || strings.HasPrefix(tag, "?") {
			continue
		}
		if strings.HasPrefix(tag, "/") {
			delta--
			continue
		}
		if strings.HasSuffix(tag, "/") {
			continue
		}
		name := tag
		if sp := strings.IndexAny(tag, " \t\n/"); sp >= 0 {
			name = tag[:sp]
		}
		if htmlVoidTags[strings.ToLower(name)] {
			continue
		}
		delta++
	}
	return delta
}

// formatMarkdown 清理行尾空格、压缩多余连续空行，并自动格式化 json 围栏代码块。
func formatMarkdown(content string) string {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	inFence := false
	fenceLang := ""
	var fenceBuf []string
	blankRun := 0

	for _, raw := range lines {
		trimmedRight := strings.TrimRight(raw, " \t")
		trimmed := strings.TrimSpace(trimmedRight)
		if strings.HasPrefix(trimmed, "```") {
			if !inFence {
				inFence = true
				fenceLang = strings.ToLower(strings.TrimSpace(trimmed[3:]))
				fenceBuf = fenceBuf[:0]
				blankRun = 0
				out = append(out, trimmedRight)
			} else {
				inFence = false
				if fenceLang == "json" {
					var buf bytes.Buffer
					if err := json.Indent(&buf, []byte(strings.TrimSpace(strings.Join(fenceBuf, "\n"))), "", "  "); err == nil {
						out = append(out, strings.Split(buf.String(), "\n")...)
					} else {
						out = append(out, fenceBuf...)
					}
				} else {
					out = append(out, fenceBuf...)
				}
				out = append(out, trimmedRight)
				fenceLang = ""
			}
			continue
		}
		if inFence {
			fenceBuf = append(fenceBuf, raw)
			continue
		}
		if trimmed == "" {
			blankRun++
			if blankRun <= 1 {
				out = append(out, "")
			}
			continue
		}
		blankRun = 0
		// 规范标题井号后空格：如 "##标题" -> "## 标题"
		if strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(trimmed, "# ") {
			hashes := 0
			for hashes < len(trimmed) && hashes < 6 && trimmed[hashes] == '#' {
				hashes++
			}
			if hashes > 0 && hashes < len(trimmed) && trimmed[hashes] != ' ' && trimmed[hashes] != '#' {
				trimmedRight = trimmed[:hashes] + " " + trimmed[hashes:]
			}
		}
		out = append(out, trimmedRight)
	}
	if inFence {
		out = append(out, fenceBuf...)
	}
	return strings.Join(out, "\n")
}

func formatSQLBasic(content string) string {
	keywords := []string{"FROM", "WHERE", "LEFT JOIN", "INNER JOIN", "RIGHT JOIN", "GROUP BY", "ORDER BY", "HAVING", "LIMIT"}
	s := trimTrailingSpacesPerLine(content)
	for _, kw := range keywords {
		target := " " + kw + " "
		if strings.Contains(s, target) {
			s = strings.ReplaceAll(s, target, "\n"+kw+" ")
		}
	}
	return s
}

func trimTrailingSpacesPerLine(content string) string {
	lines := strings.Split(content, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return strings.Join(lines, "\n")
}

// MinifyJSON 将合法 JSON 文本压缩为单行紧凑格式。
func MinifyJSON(content string) (string, error) {
	var buf bytes.Buffer
	if err := json.Compact(&buf, []byte(strings.TrimSpace(content))); err != nil {
		return "", fmt.Errorf("JSON 压缩失败: %w", err)
	}
	return buf.String(), nil
}
