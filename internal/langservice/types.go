// Package langservice 提供与 UI 渲染器解耦的语言注册、自动检测、词法高亮、代码折叠与格式化服务。
// 本包不得依赖 github.com/vivaui/viva。
package langservice

import "github.com/left56/znote/internal/editorcore"

// TokenKind 表示语法高亮词法单元类别。
type TokenKind uint8

const (
	TokenPlain TokenKind = iota
	TokenKeyword
	TokenType
	TokenString
	TokenNumber
	TokenComment
	TokenOperator
	TokenProperty
	TokenFunction
	TokenDelimiter
	TokenHeading
	TokenVariable
)

// Token 表示单行文本中的一个半开字节区间 [Start, End) 高亮片段。
type Token struct {
	Start int
	End   int
	Kind  TokenKind
}

// FoldRange 表示块内部可折叠代码的零基逻辑行闭区间 [Header, LastLine]。
type FoldRange struct {
	Header   int
	LastLine int
}

// LanguageSpec 定义一种支持语言的元数据与编辑行为。
type LanguageSpec struct {
	ID          string
	DisplayName string
	ShortName   string
	CodeOptions editorcore.CodeOptions
}
