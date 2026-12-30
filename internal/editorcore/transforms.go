package editorcore

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"unicode"
)

// CaseMode 指定大小写转换模式。
type CaseMode uint8

const (
	// CaseUpper 全部转换为大写。
	CaseUpper CaseMode = iota
	// CaseLower 全部转换为小写。
	CaseLower
	// CaseTitle 每个词首字母大写。
	CaseTitle
)

// ToggleMarkdownCheckbox 逐行切换 Markdown 待办复选框状态（- [ ] ↔ - [x]）。
// 普通列表项（- / *）会转换为 - [ ]；非空普通行会前置 - [ ]，同时保留前导缩进。
func ToggleMarkdownCheckbox(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, raw := range lines {
		trimmedLeft := strings.TrimLeft(raw, " \t")
		indent := raw[:len(raw)-len(trimmedLeft)]
		switch {
		case strings.HasPrefix(trimmedLeft, "- [ ] "):
			lines[i] = indent + "- [x] " + trimmedLeft[6:]
		case strings.HasPrefix(trimmedLeft, "- [x] "), strings.HasPrefix(trimmedLeft, "- [X] "):
			lines[i] = indent + "- [ ] " + trimmedLeft[6:]
		case strings.HasPrefix(trimmedLeft, "* [ ] "):
			lines[i] = indent + "* [x] " + trimmedLeft[6:]
		case strings.HasPrefix(trimmedLeft, "* [x] "), strings.HasPrefix(trimmedLeft, "* [X] "):
			lines[i] = indent + "* [ ] " + trimmedLeft[6:]
		case strings.HasPrefix(trimmedLeft, "- "):
			lines[i] = indent + "- [ ] " + trimmedLeft[2:]
		case strings.HasPrefix(trimmedLeft, "* "):
			lines[i] = indent + "* [ ] " + trimmedLeft[2:]
		case strings.TrimSpace(trimmedLeft) != "":
			lines[i] = indent + "- [ ] " + trimmedLeft
		}
	}
	return strings.Join(lines, "\n")
}

// SortLines 按字典序（忽略大小写优先）对文本行升序或降序排列。
func SortLines(text string, descending bool) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	sort.SliceStable(lines, func(i, j int) bool {
		li := strings.ToLower(lines[i])
		lj := strings.ToLower(lines[j])
		if li == lj {
			if descending {
				return lines[i] > lines[j]
			}
			return lines[i] < lines[j]
		}
		if descending {
			return li > lj
		}
		return li < lj
	})
	return strings.Join(lines, "\n")
}

// DeduplicateLines 保留首次出现顺序去除重复行。
func DeduplicateLines(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	seen := make(map[string]bool, len(lines))
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if seen[line] {
			continue
		}
		seen[line] = true
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// ReverseLines 反转文本行顺序。
func ReverseLines(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, j := 0, len(lines)-1; i < j; i, j = i+1, j-1 {
		lines[i], lines[j] = lines[j], lines[i]
	}
	return strings.Join(lines, "\n")
}

// RemoveEmptyLines 删除纯空白行。
func RemoveEmptyLines(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// TrimLines 去除每行首尾空白字符。
func TrimLines(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.Join(lines, "\n")
}

// JoinLines 去除每行首尾空白后以 sep 合并为单行（跳过空白行）。
func JoinLines(text, sep string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	parts := make([]string, 0, len(lines))
	for _, line := range lines {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return strings.Join(parts, sep)
}

// TransformCase 执行大写、小写或词首大写转换。
func TransformCase(text string, mode CaseMode) string {
	switch mode {
	case CaseUpper:
		return strings.ToUpper(text)
	case CaseLower:
		return strings.ToLower(text)
	case CaseTitle:
		var b strings.Builder
		b.Grow(len(text))
		inWord := false
		for _, r := range text {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				if !inWord {
					b.WriteRune(unicode.ToUpper(r))
					inWord = true
				} else {
					b.WriteRune(unicode.ToLower(r))
				}
			} else {
				b.WriteRune(r)
				inWord = false
			}
		}
		return b.String()
	default:
		return text
	}
}

// Base64Encode 将文本按标准 UTF-8 Base64 编码。
func Base64Encode(text string) string {
	return base64.StdEncoding.EncodeToString([]byte(text))
}

// Base64Decode 解码标准或 URL-safe/无填充 Base64 字符串。
func Base64Decode(text string) (string, error) {
	cleaned := strings.TrimSpace(text)
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	} {
		if raw, err := enc.DecodeString(cleaned); err == nil {
			return string(raw), nil
		}
	}
	return "", fmt.Errorf("Base64 解码失败：输入格式非法")
}

// URLEncode 对文本进行 URL 查询参数编码。
func URLEncode(text string) string {
	return url.QueryEscape(text)
}

// URLDecode 解码 URL 编码文本。
func URLDecode(text string) (string, error) {
	decoded, err := url.QueryUnescape(text)
	if err != nil {
		return "", fmt.Errorf("URL 解码失败: %w", err)
	}
	return decoded, nil
}
