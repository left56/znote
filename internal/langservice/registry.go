package langservice

import (
	"strings"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/editorcore"
)

func codeOpts(tabWidth int, hardTabs bool, indentAfter, lineComment string) editorcore.CodeOptions {
	return editorcore.CodeOptions{
		TabWidth:    tabWidth,
		HardTabs:    hardTabs,
		AutoIndent:  true,
		AutoClose:   true,
		IndentAfter: indentAfter,
		LineComment: lineComment,
	}
}

var specs = map[string]LanguageSpec{
	blockengine.LangAuto: {
		ID:          blockengine.LangAuto,
		DisplayName: "Auto",
		ShortName:   "AUTO",
		CodeOptions: editorcore.CodeOptions{TabWidth: 4, AutoIndent: true, AutoClose: true},
	},
	blockengine.LangText: {
		ID:          blockengine.LangText,
		DisplayName: "Plain Text",
		ShortName:   "TXT",
		CodeOptions: editorcore.CodeOptions{TabWidth: 4, AutoIndent: true},
	},
	blockengine.LangRichText: {
		ID:          blockengine.LangRichText,
		DisplayName: "图文",
		ShortName:   "IMG",
		CodeOptions: editorcore.CodeOptions{TabWidth: 4, AutoIndent: true},
	},
	blockengine.LangMarkdown: {
		ID:          blockengine.LangMarkdown,
		DisplayName: "Markdown",
		ShortName:   "MD",
		CodeOptions: editorcore.CodeOptions{TabWidth: 2, AutoIndent: true, AutoClose: true},
	},
	blockengine.LangMath: {
		ID:          blockengine.LangMath,
		DisplayName: "Math",
		ShortName:   "MATH",
		CodeOptions: codeOpts(2, false, "", "//"),
	},
	blockengine.LangGo: {
		ID:          blockengine.LangGo,
		DisplayName: "Go",
		ShortName:   "GO",
		CodeOptions: codeOpts(4, true, "{[(", "//"),
	},
	blockengine.LangJavaScript: {
		ID:          blockengine.LangJavaScript,
		DisplayName: "JavaScript",
		ShortName:   "JS",
		CodeOptions: codeOpts(2, false, "{[(", "//"),
	},
	blockengine.LangTypeScript: {
		ID:          blockengine.LangTypeScript,
		DisplayName: "TypeScript",
		ShortName:   "TS",
		CodeOptions: codeOpts(2, false, "{[(", "//"),
	},
	blockengine.LangJSX: {
		ID:          blockengine.LangJSX,
		DisplayName: "JSX",
		ShortName:   "JSX",
		CodeOptions: codeOpts(2, false, "{[(>", "//"),
	},
	blockengine.LangTSX: {
		ID:          blockengine.LangTSX,
		DisplayName: "TSX",
		ShortName:   "TSX",
		CodeOptions: codeOpts(2, false, "{[(>", "//"),
	},
	blockengine.LangVue: {
		ID:          blockengine.LangVue,
		DisplayName: "Vue",
		ShortName:   "VUE",
		CodeOptions: codeOpts(2, false, "{[(>", ""),
	},
	blockengine.LangHTML: {
		ID:          blockengine.LangHTML,
		DisplayName: "HTML",
		ShortName:   "HTML",
		CodeOptions: codeOpts(2, false, ">", ""),
	},
	blockengine.LangCSS: {
		ID:          blockengine.LangCSS,
		DisplayName: "CSS",
		ShortName:   "CSS",
		CodeOptions: codeOpts(2, false, "{", ""),
	},
	blockengine.LangXML: {
		ID:          blockengine.LangXML,
		DisplayName: "XML",
		ShortName:   "XML",
		CodeOptions: codeOpts(2, false, ">", ""),
	},
	blockengine.LangJSON: {
		ID:          blockengine.LangJSON,
		DisplayName: "JSON",
		ShortName:   "JSON",
		CodeOptions: codeOpts(2, false, "{[", ""),
	},
	blockengine.LangSQL: {
		ID:          blockengine.LangSQL,
		DisplayName: "SQL",
		ShortName:   "SQL",
		CodeOptions: codeOpts(2, false, "(", "--"),
	},
	blockengine.LangYAML: {
		ID:          blockengine.LangYAML,
		DisplayName: "YAML",
		ShortName:   "YAML",
		CodeOptions: codeOpts(2, false, ":", "#"),
	},
	blockengine.LangTOML: {
		ID:          blockengine.LangTOML,
		DisplayName: "TOML",
		ShortName:   "TOML",
		CodeOptions: codeOpts(2, false, "{[", "#"),
	},
	blockengine.LangINI: {
		ID:          blockengine.LangINI,
		DisplayName: "INI",
		ShortName:   "INI",
		CodeOptions: codeOpts(2, false, "", "#"),
	},
	blockengine.LangCSV: {
		ID:          blockengine.LangCSV,
		DisplayName: "CSV",
		ShortName:   "CSV",
		CodeOptions: editorcore.CodeOptions{TabWidth: 2, AutoIndent: false},
	},
	blockengine.LangShell: {
		ID:          blockengine.LangShell,
		DisplayName: "Shell",
		ShortName:   "SH",
		CodeOptions: codeOpts(2, false, "{[(", "#"),
	},
	blockengine.LangDockerfile: {
		ID:          blockengine.LangDockerfile,
		DisplayName: "Dockerfile",
		ShortName:   "DOCKER",
		CodeOptions: codeOpts(2, false, "", "#"),
	},
	blockengine.LangGraphQL: {
		ID:          blockengine.LangGraphQL,
		DisplayName: "GraphQL",
		ShortName:   "GQL",
		CodeOptions: codeOpts(2, false, "{(", "#"),
	},
	blockengine.LangMermaid: {
		ID:          blockengine.LangMermaid,
		DisplayName: "Mermaid",
		ShortName:   "MMD",
		CodeOptions: codeOpts(2, false, "", "%%"),
	},
	blockengine.LangDiff: {
		ID:          blockengine.LangDiff,
		DisplayName: "Diff",
		ShortName:   "DIFF",
		CodeOptions: editorcore.CodeOptions{TabWidth: 2, AutoIndent: false},
	},
	blockengine.LangHTTP: {
		ID:          blockengine.LangHTTP,
		DisplayName: "HTTP",
		ShortName:   "HTTP",
		CodeOptions: codeOpts(2, false, "{[", "#"),
	},
	blockengine.LangPython: {
		ID:          blockengine.LangPython,
		DisplayName: "Python",
		ShortName:   "PY",
		CodeOptions: codeOpts(4, false, ":([", "#"),
	},
	blockengine.LangRust: {
		ID:          blockengine.LangRust,
		DisplayName: "Rust",
		ShortName:   "RS",
		CodeOptions: codeOpts(4, false, "{[(", "//"),
	},
	blockengine.LangJava: {
		ID:          blockengine.LangJava,
		DisplayName: "Java",
		ShortName:   "JAVA",
		CodeOptions: codeOpts(4, false, "{[(", "//"),
	},
	blockengine.LangKotlin: {
		ID:          blockengine.LangKotlin,
		DisplayName: "Kotlin",
		ShortName:   "KT",
		CodeOptions: codeOpts(4, false, "{[(", "//"),
	},
	blockengine.LangSwift: {
		ID:          blockengine.LangSwift,
		DisplayName: "Swift",
		ShortName:   "SWIFT",
		CodeOptions: codeOpts(4, false, "{[(", "//"),
	},
	blockengine.LangDart: {
		ID:          blockengine.LangDart,
		DisplayName: "Dart",
		ShortName:   "DART",
		CodeOptions: codeOpts(2, false, "{[(", "//"),
	},
	blockengine.LangScala: {
		ID:          blockengine.LangScala,
		DisplayName: "Scala",
		ShortName:   "SCALA",
		CodeOptions: codeOpts(2, false, "{[(", "//"),
	},
	blockengine.LangGroovy: {
		ID:          blockengine.LangGroovy,
		DisplayName: "Groovy",
		ShortName:   "GROOVY",
		CodeOptions: codeOpts(4, false, "{[(", "//"),
	},
	blockengine.LangC: {
		ID:          blockengine.LangC,
		DisplayName: "C",
		ShortName:   "C",
		CodeOptions: codeOpts(4, false, "{[(", "//"),
	},
	blockengine.LangCPP: {
		ID:          blockengine.LangCPP,
		DisplayName: "C++",
		ShortName:   "CPP",
		CodeOptions: codeOpts(4, false, "{[(", "//"),
	},
	blockengine.LangCSharp: {
		ID:          blockengine.LangCSharp,
		DisplayName: "C#",
		ShortName:   "CS",
		CodeOptions: codeOpts(4, false, "{[(", "//"),
	},
	blockengine.LangPHP: {
		ID:          blockengine.LangPHP,
		DisplayName: "PHP",
		ShortName:   "PHP",
		CodeOptions: codeOpts(4, false, "{[(", "//"),
	},
	blockengine.LangRuby: {
		ID:          blockengine.LangRuby,
		DisplayName: "Ruby",
		ShortName:   "RB",
		CodeOptions: codeOpts(2, false, "{[(", "#"),
	},
	blockengine.LangLua: {
		ID:          blockengine.LangLua,
		DisplayName: "Lua",
		ShortName:   "LUA",
		CodeOptions: codeOpts(2, false, "{[(", "--"),
	},
	blockengine.LangElixir: {
		ID:          blockengine.LangElixir,
		DisplayName: "Elixir",
		ShortName:   "EX",
		CodeOptions: codeOpts(2, false, "{[(", "#"),
	},
	blockengine.LangErlang: {
		ID:          blockengine.LangErlang,
		DisplayName: "Erlang",
		ShortName:   "ERL",
		CodeOptions: codeOpts(4, false, "{[(", "%"),
	},
	blockengine.LangClojure: {
		ID:          blockengine.LangClojure,
		DisplayName: "Clojure",
		ShortName:   "CLJ",
		CodeOptions: codeOpts(2, false, "([{", ";"),
	},
}

var langAliases = map[string][]string{
	blockengine.LangAuto:       {"auto", "detect", "自动", "自動", "авто"},
	blockengine.LangText:       {"plain", "plaintext", "txt"},
	blockengine.LangRichText:   {"richtext", "text", "image", "images", "img", "plain", "图文"},
	blockengine.LangMarkdown:   {"md"},
	blockengine.LangMath:       {"calc", "calculator"},
	blockengine.LangGo:         {"golang"},
	blockengine.LangJavaScript: {"js", "node", "mjs", "cjs"},
	blockengine.LangTypeScript: {"ts", "mts", "cts"},
	blockengine.LangJSX:        {"react"},
	blockengine.LangVue:        {"sfc"},
	blockengine.LangCSS:        {"scss", "sass", "less"},
	blockengine.LangXML:        {"svg", "plist", "xhtml"},
	blockengine.LangJSON:       {"jsonc", "json5"},
	blockengine.LangSQL:        {"sqlite", "postgres", "postgresql", "mysql"},
	blockengine.LangYAML:       {"yml"},
	blockengine.LangINI:        {"conf", "cfg", "properties", "env", "dotenv"},
	blockengine.LangCSV:        {"tsv"},
	blockengine.LangShell:      {"sh", "bash", "zsh", "fish"},
	blockengine.LangDockerfile: {"docker"},
	blockengine.LangGraphQL:    {"gql"},
	blockengine.LangMermaid:    {"mmd"},
	blockengine.LangDiff:       {"patch"},
	blockengine.LangHTTP:       {"rest", "curl"},
	blockengine.LangPython:     {"py", "python3", "py3"},
	blockengine.LangRust:       {"rs"},
	blockengine.LangKotlin:     {"kt", "kts"},
	blockengine.LangScala:      {"sc"},
	blockengine.LangGroovy:     {"gradle"},
	blockengine.LangCPP:        {"c++", "cc", "cxx", "h", "hpp"},
	blockengine.LangCSharp:     {"c#", "cs", "dotnet"},
	blockengine.LangRuby:       {"rb"},
	blockengine.LangElixir:     {"ex", "exs"},
	blockengine.LangErlang:     {"erl", "hrl"},
	blockengine.LangClojure:    {"clj", "cljs", "edn"},
}

// Spec 返回指定语言的元信息，未知语言自动回退到 Plain Text。
func Spec(lang string) LanguageSpec {
	norm := blockengine.NormalizeLanguage(lang)
	if s, ok := specs[norm]; ok {
		return s
	}
	return specs[blockengine.LangText]
}

// DisplayName 返回语言的友好显示名称。
func DisplayName(lang string) string {
	return Spec(lang).DisplayName
}

// ShortName 返回用于徽标的短名称。
func ShortName(lang string) string {
	return Spec(lang).ShortName
}

// MatchesQuery 判断指定语言是否匹配用户在语言选择器（⌘+L）中输入的名称、ID 或别名。
func MatchesQuery(lang, query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	spec := Spec(lang)
	if strings.Contains(strings.ToLower(spec.ID), q) ||
		strings.Contains(strings.ToLower(spec.DisplayName), q) ||
		strings.Contains(strings.ToLower(spec.ShortName), q) {
		return true
	}
	for _, alias := range langAliases[spec.ID] {
		if strings.Contains(alias, q) {
			return true
		}
	}
	return false
}
