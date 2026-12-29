package langservice

import (
	"strings"

	"github.com/left56/znote/internal/blockengine"
)

// ScanCodeFolds 扫描单个块正文内部的代码折叠区间（相对 baseLine 生成绝对行号）。
func ScanCodeFolds(language, content string, baseLine int) []FoldRange {
	if content == "" {
		return nil
	}
	norm := blockengine.NormalizeLanguage(language)
	lines := strings.Split(content, "\n")
	if len(lines) < 2 {
		return nil
	}

	switch norm {
	case blockengine.LangGo, blockengine.LangJavaScript, blockengine.LangTypeScript, blockengine.LangJSON:
		return scanBracketFolds(lines, baseLine)
	case blockengine.LangYAML:
		return scanIndentFolds(lines, baseLine)
	case blockengine.LangMarkdown:
		return scanMarkdownHeadingFolds(lines, baseLine)
	default:
		return nil
	}
}

func scanBracketFolds(lines []string, baseLine int) []FoldRange {
	type frame struct {
		line int
		open byte
	}
	var stack []frame
	var out []FoldRange

	for i, line := range lines {
		inStr := byte(0)
		for j := 0; j < len(line); j++ {
			c := line[j]
			if inStr != 0 {
				if c == '\\' && inStr != '`' && j+1 < len(line) {
					j++
					continue
				}
				if c == inStr {
					inStr = 0
				}
				continue
			}
			if c == '"' || c == '\'' || c == '`' {
				inStr = c
				continue
			}
			if c == '/' && j+1 < len(line) && line[j+1] == '/' {
				break
			}
			if c == '{' || c == '[' {
				stack = append(stack, frame{line: i, open: c})
			} else if c == '}' || c == ']' {
				if len(stack) == 0 {
					continue
				}
				top := stack[len(stack)-1]
				if (top.open == '{' && c == '}') || (top.open == '[' && c == ']') {
					stack = stack[:len(stack)-1]
					if i > top.line+1 {
						out = append(out, FoldRange{
							Header:   baseLine + top.line,
							LastLine: baseLine + i,
						})
					}
				}
			}
		}
	}
	return out
}

func scanIndentFolds(lines []string, baseLine int) []FoldRange {
	var out []FoldRange
	n := len(lines)
	for i := 0; i < n; i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || !strings.HasSuffix(trimmed, ":") {
			continue
		}
		curIndent := leadingSpaces(lines[i])
		last := i
		for j := i + 1; j < n; j++ {
			t := strings.TrimSpace(lines[j])
			if t == "" {
				continue
			}
			if leadingSpaces(lines[j]) <= curIndent {
				break
			}
			last = j
		}
		if last > i {
			out = append(out, FoldRange{
				Header:   baseLine + i,
				LastLine: baseLine + last,
			})
		}
	}
	return out
}

func scanMarkdownHeadingFolds(lines []string, baseLine int) []FoldRange {
	var out []FoldRange
	n := len(lines)
	for i := 0; i < n; i++ {
		level := headingLevel(lines[i])
		if level == 0 {
			continue
		}
		last := i
		for j := i + 1; j < n; j++ {
			nextLvl := headingLevel(lines[j])
			if nextLvl > 0 && nextLvl <= level {
				break
			}
			if strings.TrimSpace(lines[j]) != "" {
				last = j
			}
		}
		if last > i {
			out = append(out, FoldRange{
				Header:   baseLine + i,
				LastLine: baseLine + last,
			})
		}
	}
	return out
}

func leadingSpaces(s string) int {
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' {
			count++
		} else if s[i] == '\t' {
			count += 2
		} else {
			break
		}
	}
	return count
}

func headingLevel(line string) int {
	t := strings.TrimLeft(line, " \t")
	if !strings.HasPrefix(t, "#") {
		return 0
	}
	level := 0
	for level < len(t) && t[level] == '#' {
		level++
	}
	if level > 6 || level == len(t) || t[level] != ' ' {
		return 0
	}
	return level
}
