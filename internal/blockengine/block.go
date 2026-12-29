// Package blockengine 实现 Heynote 风格的单文档多语言块解析、索引与操作引擎。
// 本包仅依赖标准库与 internal/editorcore，不得依赖 github.com/vivaui/viva。
package blockengine

import "strings"

// DelimiterPrefix 是块分隔符行的固定前缀（与 Heynote 的 ∞∞∞ 保持一致）。
const DelimiterPrefix = "∞∞∞"

// 支持的 12 种规范化语言标识符（默认使用 Markdown 作为隐式首块语言）。
const (
	LangMarkdown   = "markdown"
	LangText       = "text"
	LangGo         = "go"
	LangJavaScript = "javascript"
	LangTypeScript = "typescript"
	LangHTML       = "html"
	LangCSS        = "css"
	LangJSON       = "json"
	LangSQL        = "sql"
	LangYAML       = "yaml"
	LangShell      = "shell"
	LangMath       = "math"
	// DefaultLanguage 是无显式分隔符或新建块时的默认语言。
	DefaultLanguage = LangMarkdown
)

// SupportedLanguages 返回按界面展示顺序排列的支持语言列表。
var SupportedLanguages = []string{
	LangMarkdown,
	LangText,
	LangGo,
	LangJavaScript,
	LangTypeScript,
	LangHTML,
	LangCSS,
	LangJSON,
	LangSQL,
	LangYAML,
	LangShell,
	LangMath,
}

// Block 表示单文档中的一个逻辑内容块。
type Block struct {
	// ID 是块在会话与持久化期间尽量保持稳定的唯一标识。
	ID string
	// Index 是块在当前文档中的零基顺序索引。
	Index int
	// Language 是规范化后的语言标识符。
	Language string
	// HasDelimiter 表示本块是否由显式的 ∞∞∞<lang> 分隔符行起始。
	HasDelimiter bool
	// DelimiterStart / DelimiterEnd 是分隔符行字节区间（不含末尾 '\n'）。
	DelimiterStart int
	DelimiterEnd   int
	// ContentStart / ContentEnd 是块正文字节区间（不含与下一块分隔的末尾 '\n'）。
	ContentStart int
	ContentEnd   int
	// StartLine 是块起始行号（有分隔符时即分隔符行号；隐式首块为 0）。
	StartLine int
	// ContentStartLine 是正文第一行的零基行号。
	ContentStartLine int
	// EndLine 是块包含的最后一行零基行号（闭区间）。
	EndLine int
	// Collapsed 表示块当前是否处于折叠状态。
	Collapsed bool
	// Preview 是左侧导航栏展示的单行摘要文本。
	Preview string
}

// NormalizeLanguage 将用户输入或分隔符中的语言别名规范化为标准标识符。
func NormalizeLanguage(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "", "plain", "plaintext", "txt", "text":
		return LangText
	case "go", "golang":
		return LangGo
	case "js", "javascript", "node", "mjs", "cjs":
		return LangJavaScript
	case "ts", "typescript", "mts", "cts":
		return LangTypeScript
	case "html", "htm":
		return LangHTML
	case "css", "scss", "less":
		return LangCSS
	case "json", "jsonc":
		return LangJSON
	case "sql", "sqlite", "postgres", "mysql":
		return LangSQL
	case "yml", "yaml":
		return LangYAML
	case "md", "markdown":
		return LangMarkdown
	case "sh", "bash", "zsh", "shell":
		return LangShell
	case "math", "calc", "calculator":
		return LangMath
	default:
		return LangText
	}
}

// ParseDelimiterLine 判断某一行（不含换行符）是否为块分隔符行，若是则返回规范化语言标识与 true。
func ParseDelimiterLine(line string) (string, bool) {
	trimmedRight := strings.TrimRight(line, "\r")
	if !strings.HasPrefix(trimmedRight, DelimiterPrefix) {
		return "", false
	}
	langPart := strings.TrimSpace(trimmedRight[len(DelimiterPrefix):])
	// 防止正文行恰好以 ∞∞∞ 开头但紧跟中文句子等明显非语言标记的情况误判。
	if langPart != "" && strings.ContainsAny(langPart, " \t") {
		return "", false
	}
	return NormalizeLanguage(langPart), true
}

// FormatDelimiterLine 生成标准分隔符行文本（不含末尾换行符）。
func FormatDelimiterLine(lang string) string {
	return DelimiterPrefix + NormalizeLanguage(lang)
}
