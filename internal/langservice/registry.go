package langservice

import (
	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/editorcore"
)

var specs = map[string]LanguageSpec{
	blockengine.LangText: {
		ID:          blockengine.LangText,
		DisplayName: "Plain Text",
		ShortName:   "TXT",
		CodeOptions: editorcore.CodeOptions{
			TabWidth:   4,
			AutoIndent: true,
		},
	},
	blockengine.LangGo: {
		ID:          blockengine.LangGo,
		DisplayName: "Go",
		ShortName:   "GO",
		CodeOptions: editorcore.CodeOptions{
			TabWidth:    4,
			HardTabs:    true,
			AutoIndent:  true,
			AutoClose:   true,
			IndentAfter: "{[(",
			LineComment: "//",
		},
	},
	blockengine.LangJavaScript: {
		ID:          blockengine.LangJavaScript,
		DisplayName: "JavaScript",
		ShortName:   "JS",
		CodeOptions: editorcore.CodeOptions{
			TabWidth:    2,
			AutoIndent:  true,
			AutoClose:   true,
			IndentAfter: "{[(",
			LineComment: "//",
		},
	},
	blockengine.LangTypeScript: {
		ID:          blockengine.LangTypeScript,
		DisplayName: "TypeScript",
		ShortName:   "TS",
		CodeOptions: editorcore.CodeOptions{
			TabWidth:    2,
			AutoIndent:  true,
			AutoClose:   true,
			IndentAfter: "{[(",
			LineComment: "//",
		},
	},
	blockengine.LangHTML: {
		ID:          blockengine.LangHTML,
		DisplayName: "HTML",
		ShortName:   "HTML",
		CodeOptions: editorcore.CodeOptions{
			TabWidth:    2,
			AutoIndent:  true,
			AutoClose:   true,
			IndentAfter: ">",
		},
	},
	blockengine.LangCSS: {
		ID:          blockengine.LangCSS,
		DisplayName: "CSS",
		ShortName:   "CSS",
		CodeOptions: editorcore.CodeOptions{
			TabWidth:    2,
			AutoIndent:  true,
			AutoClose:   true,
			IndentAfter: "{",
		},
	},
	blockengine.LangJSON: {
		ID:          blockengine.LangJSON,
		DisplayName: "JSON",
		ShortName:   "JSON",
		CodeOptions: editorcore.CodeOptions{
			TabWidth:    2,
			AutoIndent:  true,
			AutoClose:   true,
			IndentAfter: "{[",
		},
	},
	blockengine.LangSQL: {
		ID:          blockengine.LangSQL,
		DisplayName: "SQL",
		ShortName:   "SQL",
		CodeOptions: editorcore.CodeOptions{
			TabWidth:    2,
			AutoIndent:  true,
			AutoClose:   true,
			IndentAfter: "(",
			LineComment: "--",
		},
	},
	blockengine.LangYAML: {
		ID:          blockengine.LangYAML,
		DisplayName: "YAML",
		ShortName:   "YAML",
		CodeOptions: editorcore.CodeOptions{
			TabWidth:    2,
			AutoIndent:  true,
			AutoClose:   true,
			IndentAfter: ":",
			LineComment: "#",
		},
	},
	blockengine.LangMarkdown: {
		ID:          blockengine.LangMarkdown,
		DisplayName: "Markdown",
		ShortName:   "MD",
		CodeOptions: editorcore.CodeOptions{
			TabWidth:   2,
			AutoIndent: true,
			AutoClose:  true,
		},
	},
	blockengine.LangShell: {
		ID:          blockengine.LangShell,
		DisplayName: "Shell",
		ShortName:   "SH",
		CodeOptions: editorcore.CodeOptions{
			TabWidth:    2,
			AutoIndent:  true,
			AutoClose:   true,
			IndentAfter: "{[(",
			LineComment: "#",
		},
	},
	blockengine.LangMath: {
		ID:          blockengine.LangMath,
		DisplayName: "Math",
		ShortName:   "MATH",
		CodeOptions: editorcore.CodeOptions{
			TabWidth:    2,
			AutoIndent:  true,
			AutoClose:   true,
			LineComment: "//",
		},
	},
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

// ShortName 返回用于侧边栏徽标的短名称。
func ShortName(lang string) string {
	return Spec(lang).ShortName
}
