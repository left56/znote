// Package markdown 提供零 Viva 依赖的轻量 Markdown 块级与行内解析器，
// 支持标题、段落、图文混排图片、列表与任务复选框、引用、代码围栏、分割线与表格。
package markdown

import (
	"strings"
)

// NodeKind 描述 Markdown 块级节点类型。
type NodeKind uint8

const (
	NodeHeading NodeKind = iota + 1
	NodeParagraph
	NodeImage
	NodeListItem
	NodeBlockquote
	NodeCodeBlock
	NodeDivider
	NodeTable
)

// SpanKind 描述行内片段类型。
type SpanKind uint8

const (
	SpanText SpanKind = iota + 1
	SpanBold
	SpanItalic
	SpanCode
	SpanLink
	SpanImage
)

// InlineSpan 表示段落、标题、列表或引用中的单个行内渲染片段。
type InlineSpan struct {
	Kind SpanKind
	Text string
	URL  string
}

// Node 表示解析后的单个 Markdown 块级节点。
type Node struct {
	Kind      NodeKind
	Level     int // 标题级别 1~6；列表缩进层级
	Ordered   bool
	OrderNum  int
	HasCheck  bool
	Checked   bool
	LineIndex int // 相对于 Markdown 块正文的零基起始行号（用于点击复选框与原地编辑精准定位）
	EndLine   int // 相对于 Markdown 块正文的零基闭区间末行号
	Language  string
	Raw       string
	Alt       string
	URL       string
	Spans     []InlineSpan
	Headers   []string
	Rows      [][]string
}

// Parse 将 Markdown 文本解析为有序的块级节点切片。
func Parse(content string) []Node {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	var nodes []Node
	n := len(lines)

	for i := 0; i < n; {
		raw := lines[i]
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			i++
			continue
		}

		// 1. 围栏代码块
		if strings.HasPrefix(trimmed, "```") {
			startLine := i
			lang := strings.TrimSpace(trimmed[3:])
			var body []string
			i++
			for i < n {
				if strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
					i++
					break
				}
				body = append(body, lines[i])
				i++
			}
			nodes = append(nodes, Node{
				Kind:      NodeCodeBlock,
				Language:  lang,
				Raw:       strings.Join(body, "\n"),
				LineIndex: startLine,
				EndLine:   max(startLine, i-1),
			})
			continue
		}

		// 2. 分割线
		if isDividerLine(trimmed) {
			nodes = append(nodes, Node{Kind: NodeDivider, LineIndex: i, EndLine: i})
			i++
			continue
		}

		// 3. 标题 (# ~ ######)
		if level, text, ok := parseHeading(trimmed); ok {
			nodes = append(nodes, Node{
				Kind:      NodeHeading,
				Level:     level,
				Raw:       text,
				Spans:     ParseInline(text),
				LineIndex: i,
				EndLine:   i,
			})
			i++
			continue
		}

		// 4. 独立图片行 ![alt](url)
		if alt, url, ok := parseStandaloneImage(trimmed); ok {
			nodes = append(nodes, Node{
				Kind:      NodeImage,
				Alt:       alt,
				URL:       url,
				LineIndex: i,
				EndLine:   i,
			})
			i++
			continue
		}

		// 5. 表格（至少两行，且第二行为 | --- | 分隔行）
		if i+1 < n && strings.Contains(trimmed, "|") && isTableSeparator(strings.TrimSpace(lines[i+1])) {
			startLine := i
			headers := splitTableRow(trimmed)
			i += 2
			var rows [][]string
			for i < n {
				rt := strings.TrimSpace(lines[i])
				if rt == "" || !strings.Contains(rt, "|") {
					break
				}
				rows = append(rows, splitTableRow(rt))
				i++
			}
			nodes = append(nodes, Node{
				Kind:      NodeTable,
				Headers:   headers,
				Rows:      rows,
				LineIndex: startLine,
				EndLine:   max(startLine, i-1),
			})
			continue
		}

		// 6. 引用块 (> ...)
		if strings.HasPrefix(trimmed, ">") {
			startLine := i
			var quoted []string
			for i < n {
				qt := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(qt, ">") {
					break
				}
				quoted = append(quoted, strings.TrimSpace(qt[1:]))
				i++
			}
			joined := strings.Join(quoted, "\n")
			nodes = append(nodes, Node{
				Kind:      NodeBlockquote,
				Raw:       joined,
				Spans:     ParseInline(joined),
				LineIndex: startLine,
				EndLine:   max(startLine, i-1),
			})
			continue
		}

		// 7. 列表项与任务复选框
		if item, ok := parseListItem(raw, i); ok {
			nodes = append(nodes, item)
			i++
			continue
		}

		// 8. 普通段落（合并连续普通行，遇空行或其它块语法停止）
		startLine := i
		var para []string
		for i < n {
			pt := strings.TrimSpace(lines[i])
			if pt == "" || strings.HasPrefix(pt, "```") || isDividerLine(pt) || strings.HasPrefix(pt, ">") {
				break
			}
			if _, _, ok := parseHeading(pt); ok {
				break
			}
			if _, _, ok := parseStandaloneImage(pt); ok {
				break
			}
			if _, ok := parseListItem(lines[i], i); ok {
				break
			}
			if i+1 < n && strings.Contains(pt, "|") && isTableSeparator(strings.TrimSpace(lines[i+1])) {
				break
			}
			para = append(para, pt)
			i++
		}
		text := strings.Join(para, " ")
		nodes = append(nodes, Node{
			Kind:      NodeParagraph,
			Raw:       text,
			Spans:     ParseInline(text),
			LineIndex: startLine,
			EndLine:   max(startLine, i-1),
		})
	}

	return nodes
}

// ToggleCheckbox 切换指定零基行号的 Markdown 任务列表复选框（- [ ] ↔ - [x]）。
func ToggleCheckbox(content string, lineIndex int) (string, bool) {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	if lineIndex < 0 || lineIndex >= len(lines) {
		return content, false
	}
	line := lines[lineIndex]
	idxUnchecked := strings.Index(line, "[ ]")
	idxCheckedLower := strings.Index(line, "[x]")
	idxCheckedUpper := strings.Index(line, "[X]")

	switch {
	case idxUnchecked >= 0 && isCheckboxPrefix(line[:idxUnchecked]):
		lines[lineIndex] = line[:idxUnchecked] + "[x]" + line[idxUnchecked+3:]
		return strings.Join(lines, "\n"), true
	case idxCheckedLower >= 0 && isCheckboxPrefix(line[:idxCheckedLower]):
		lines[lineIndex] = line[:idxCheckedLower] + "[ ]" + line[idxCheckedLower+3:]
		return strings.Join(lines, "\n"), true
	case idxCheckedUpper >= 0 && isCheckboxPrefix(line[:idxCheckedUpper]):
		lines[lineIndex] = line[:idxCheckedUpper] + "[ ]" + line[idxCheckedUpper+3:]
		return strings.Join(lines, "\n"), true
	default:
		return content, false
	}
}

func isCheckboxPrefix(prefix string) bool {
	p := strings.TrimSpace(prefix)
	return p == "-" || p == "*" || p == "+"
}

func isDividerLine(s string) bool {
	if len(s) < 3 {
		return false
	}
	c := s[0]
	if c != '-' && c != '*' && c != '_' {
		return false
	}
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			count++
		} else if s[i] != ' ' {
			return false
		}
	}
	return count >= 3
}

func parseHeading(s string) (level int, text string, ok bool) {
	i := 0
	for i < len(s) && i < 6 && s[i] == '#' {
		i++
	}
	if i == 0 || i >= len(s) || s[i] != ' ' {
		return 0, "", false
	}
	return i, strings.TrimSpace(s[i+1:]), true
}

func parseStandaloneImage(s string) (alt, url string, ok bool) {
	if !strings.HasPrefix(s, "![") || !strings.HasSuffix(s, ")") {
		return "", "", false
	}
	mid := strings.Index(s, "](")
	if mid < 2 {
		return "", "", false
	}
	url = strings.TrimSpace(s[mid+2 : len(s)-1])
	if url == "" || strings.Contains(url, ") ") {
		return "", "", false
	}
	return s[2:mid], url, true
}

func parseListItem(raw string, lineIndex int) (Node, bool) {
	indent := 0
	for indent < len(raw) && (raw[indent] == ' ' || raw[indent] == '\t') {
		indent++
	}
	s := raw[indent:]
	level := indent / 2

	// 无序列表 / 复选框
	if len(s) >= 2 && (s[0] == '-' || s[0] == '*' || s[0] == '+') && s[1] == ' ' {
		rest := strings.TrimSpace(s[2:])
		node := Node{Kind: NodeListItem, Level: level, LineIndex: lineIndex, EndLine: lineIndex}
		switch {
		case strings.HasPrefix(rest, "[ ] "):
			node.HasCheck = true
			node.Checked = false
			rest = strings.TrimSpace(rest[4:])
		case strings.HasPrefix(rest, "[x] "), strings.HasPrefix(rest, "[X] "):
			node.HasCheck = true
			node.Checked = true
			rest = strings.TrimSpace(rest[4:])
		case rest == "[ ]":
			node.HasCheck = true
			node.Checked = false
			rest = ""
		case rest == "[x]" || rest == "[X]":
			node.HasCheck = true
			node.Checked = true
			rest = ""
		}
		node.Raw = rest
		node.Spans = ParseInline(rest)
		return node, true
	}

	// 有序列表：1. xxx
	digits := 0
	for digits < len(s) && s[digits] >= '0' && s[digits] <= '9' {
		digits++
	}
	if digits > 0 && digits+1 < len(s) && s[digits] == '.' && s[digits+1] == ' ' {
		num := 0
		for i := 0; i < digits; i++ {
			num = num*10 + int(s[i]-'0')
		}
		rest := strings.TrimSpace(s[digits+2:])
		return Node{
			Kind:      NodeListItem,
			Level:     level,
			Ordered:   true,
			OrderNum:  num,
			Raw:       rest,
			Spans:     ParseInline(rest),
			LineIndex: lineIndex,
			EndLine:   lineIndex,
		}, true
	}
	return Node{}, false
}

func isTableSeparator(s string) bool {
	if !strings.Contains(s, "-") || !strings.Contains(s, "|") {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '|' && c != '-' && c != ':' && c != ' ' && c != '\t' {
			return false
		}
	}
	return true
}

func splitTableRow(s string) []string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	parts := strings.Split(s, "|")
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = strings.TrimSpace(p)
	}
	return out
}

// ParseInline 解析行内粗体、斜体、行内代码、链接与图片混排片段。
func ParseInline(s string) []InlineSpan {
	var spans []InlineSpan
	var buf strings.Builder
	flushText := func() {
		if buf.Len() > 0 {
			spans = append(spans, InlineSpan{Kind: SpanText, Text: buf.String()})
			buf.Reset()
		}
	}

	for i := 0; i < len(s); {
		// 行内图片 ![alt](url)
		if strings.HasPrefix(s[i:], "![") {
			if closeBracket := strings.Index(s[i+2:], "]("); closeBracket >= 0 {
				urlStart := i + 2 + closeBracket + 2
				if closeParen := strings.IndexByte(s[urlStart:], ')'); closeParen >= 0 {
					flushText()
					spans = append(spans, InlineSpan{
						Kind: SpanImage,
						Text: s[i+2 : i+2+closeBracket],
						URL:  strings.TrimSpace(s[urlStart : urlStart+closeParen]),
					})
					i = urlStart + closeParen + 1
					continue
				}
			}
		}

		// 行内链接 [label](url)
		if s[i] == '[' {
			if closeBracket := strings.Index(s[i+1:], "]("); closeBracket >= 0 {
				urlStart := i + 1 + closeBracket + 2
				if closeParen := strings.IndexByte(s[urlStart:], ')'); closeParen >= 0 {
					flushText()
					spans = append(spans, InlineSpan{
						Kind: SpanLink,
						Text: s[i+1 : i+1+closeBracket],
						URL:  strings.TrimSpace(s[urlStart : urlStart+closeParen]),
					})
					i = urlStart + closeParen + 1
					continue
				}
			}
		}

		// 行内代码 `code`
		if s[i] == '`' {
			if end := strings.IndexByte(s[i+1:], '`'); end >= 0 {
				flushText()
				spans = append(spans, InlineSpan{Kind: SpanCode, Text: s[i+1 : i+1+end]})
				i = i + 1 + end + 1
				continue
			}
		}

		// 粗体 **bold**
		if strings.HasPrefix(s[i:], "**") {
			if end := strings.Index(s[i+2:], "**"); end > 0 {
				flushText()
				spans = append(spans, InlineSpan{Kind: SpanBold, Text: s[i+2 : i+2+end]})
				i = i + 2 + end + 2
				continue
			}
		}

		// 斜体 *italic*
		if s[i] == '*' && (i+1 < len(s) && s[i+1] != ' ' && s[i+1] != '*') {
			if end := strings.IndexByte(s[i+1:], '*'); end > 0 {
				flushText()
				spans = append(spans, InlineSpan{Kind: SpanItalic, Text: s[i+1 : i+1+end]})
				i = i + 1 + end + 1
				continue
			}
		}

		buf.WriteByte(s[i])
		i++
	}
	flushText()
	return spans
}
