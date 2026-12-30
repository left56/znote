// Package blockengine 实现 Heynote 风格的单文档多语言块解析、索引与操作引擎。
// 本包仅依赖标准库与 internal/editorcore，不得依赖 github.com/vivaui/viva。
package blockengine

import "strings"

// DelimiterPrefix 是块分隔符行的固定前缀（与 Heynote 的 ∞∞∞ 保持一致）。
const DelimiterPrefix = "∞∞∞"

// 支持的 43 种规范化语言标识符（含独立 auto 自动识别模式，新增块默认使用 auto）。
const (
	LangAuto       = "auto"
	LangMarkdown   = "markdown"
	LangText       = "text"
	LangRichText   = "richtext"
	LangGo         = "go"
	LangJavaScript = "javascript"
	LangTypeScript = "typescript"
	LangJSX        = "jsx"
	LangTSX        = "tsx"
	LangVue        = "vue"
	LangHTML       = "html"
	LangCSS        = "css"
	LangXML        = "xml"
	LangJSON       = "json"
	LangSQL        = "sql"
	LangYAML       = "yaml"
	LangTOML       = "toml"
	LangINI        = "ini"
	LangCSV        = "csv"
	LangShell      = "shell"
	LangDockerfile = "dockerfile"
	LangGraphQL    = "graphql"
	LangMermaid    = "mermaid"
	LangDiff       = "diff"
	LangHTTP       = "http"
	LangMath       = "math"
	LangPython     = "python"
	LangRust       = "rust"
	LangJava       = "java"
	LangKotlin     = "kotlin"
	LangSwift      = "swift"
	LangDart       = "dart"
	LangScala      = "scala"
	LangGroovy     = "groovy"
	LangC          = "c"
	LangCPP        = "cpp"
	LangCSharp     = "csharp"
	LangPHP        = "php"
	LangRuby       = "ruby"
	LangLua        = "lua"
	LangElixir     = "elixir"
	LangErlang     = "erlang"
	LangClojure    = "clojure"
	// DefaultLanguage 是无显式分隔符的遗留隐式首块的回退语言。
	DefaultLanguage = LangMarkdown
	// DefaultNewBlockLanguage 是软件出厂默认的新增块语言。
	DefaultNewBlockLanguage = LangAuto
)

// SupportedLanguages 返回按界面展示顺序排列的支持语言列表（首项为独立的 auto 自动识别）。
var SupportedLanguages = []string{
	LangAuto,
	LangMarkdown,
	LangText,
	LangRichText,
	LangMath,
	LangJSON,
	LangJavaScript,
	LangTypeScript,
	LangJSX,
	LangTSX,
	LangHTML,
	LangCSS,
	LangVue,
	LangXML,
	LangGo,
	LangPython,
	LangRust,
	LangSQL,
	LangYAML,
	LangTOML,
	LangINI,
	LangCSV,
	LangShell,
	LangDockerfile,
	LangHTTP,
	LangGraphQL,
	LangMermaid,
	LangDiff,
	LangC,
	LangCPP,
	LangCSharp,
	LangJava,
	LangKotlin,
	LangSwift,
	LangDart,
	LangScala,
	LangGroovy,
	LangPHP,
	LangRuby,
	LangLua,
	LangElixir,
	LangErlang,
	LangClojure,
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
	case "auto", "自动", "自動", "авто":
		return LangAuto
	case "", "plain", "plaintext", "txt", "text":
		return LangText
	case "richtext", "text+image", "text+images", "image", "images", "img", "图文":
		return LangRichText
	case "go", "golang":
		return LangGo
	case "js", "javascript", "node", "mjs", "cjs":
		return LangJavaScript
	case "ts", "typescript", "mts", "cts":
		return LangTypeScript
	case "jsx", "react":
		return LangJSX
	case "tsx":
		return LangTSX
	case "vue", "sfc":
		return LangVue
	case "html", "htm":
		return LangHTML
	case "css", "scss", "sass", "less":
		return LangCSS
	case "xml", "svg", "plist", "xhtml":
		return LangXML
	case "json", "jsonc", "json5":
		return LangJSON
	case "sql", "sqlite", "postgres", "postgresql", "mysql", "mariadb":
		return LangSQL
	case "yml", "yaml":
		return LangYAML
	case "toml":
		return LangTOML
	case "ini", "conf", "cfg", "properties", "env", "dotenv":
		return LangINI
	case "csv", "tsv":
		return LangCSV
	case "md", "markdown":
		return LangMarkdown
	case "sh", "bash", "zsh", "shell", "fish", "console":
		return LangShell
	case "docker", "dockerfile":
		return LangDockerfile
	case "gql", "graphql":
		return LangGraphQL
	case "mermaid", "mmd":
		return LangMermaid
	case "diff", "patch":
		return LangDiff
	case "http", "rest", "curl":
		return LangHTTP
	case "math", "calc", "calculator":
		return LangMath
	case "py", "python", "python3", "py3":
		return LangPython
	case "rs", "rust":
		return LangRust
	case "java":
		return LangJava
	case "kt", "kts", "kotlin":
		return LangKotlin
	case "swift":
		return LangSwift
	case "dart":
		return LangDart
	case "scala", "sc":
		return LangScala
	case "groovy", "gradle":
		return LangGroovy
	case "c":
		return LangC
	case "cpp", "c++", "cc", "cxx", "h", "hpp", "hh":
		return LangCPP
	case "cs", "c#", "csharp", "dotnet":
		return LangCSharp
	case "php":
		return LangPHP
	case "rb", "ruby":
		return LangRuby
	case "lua":
		return LangLua
	case "ex", "exs", "elixir":
		return LangElixir
	case "erl", "hrl", "erlang":
		return LangErlang
	case "clj", "cljs", "cljc", "edn", "clojure":
		return LangClojure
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
