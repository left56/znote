package langservice

import (
	"strings"
	"unicode"

	"github.com/left56/znote/internal/blockengine"
)

// HighlightLine 对单行代码进行轻量词法高亮，并将结果追加到 dst（按 Start 升序、互不重叠）。
// 若该行是 ∞∞∞ 块分隔符行，则优先按分隔符语义着色。
func HighlightLine(language, line string, dst []Token) []Token {
	dst = dst[:0]
	if line == "" {
		return dst
	}
	if _, ok := blockengine.ParseDelimiterLine(line); ok {
		prefixEnd := len(blockengine.DelimiterPrefix)
		dst = append(dst, Token{Start: 0, End: prefixEnd, Kind: TokenDelimiter})
		if prefixEnd < len(line) {
			dst = append(dst, Token{Start: prefixEnd, End: len(line), Kind: TokenKeyword})
		}
		return dst
	}

	switch blockengine.NormalizeLanguage(language) {
	case blockengine.LangGo:
		return highlightCLike(line, dst, goKeywords, goTypes, "//")
	case blockengine.LangJavaScript, blockengine.LangJSX:
		return highlightCLike(line, dst, jsKeywords, jsTypes, "//")
	case blockengine.LangTypeScript, blockengine.LangTSX:
		return highlightCLike(line, dst, tsKeywords, tsTypes, "//")
	case blockengine.LangHTML, blockengine.LangXML, blockengine.LangVue:
		return highlightHTML(line, dst)
	case blockengine.LangCSS:
		return highlightCSS(line, dst)
	case blockengine.LangJSON:
		return highlightJSON(line, dst)
	case blockengine.LangSQL:
		return highlightSQL(line, dst)
	case blockengine.LangYAML:
		return highlightYAML(line, dst)
	case blockengine.LangTOML:
		return highlightTOML(line, dst)
	case blockengine.LangINI:
		return highlightINI(line, dst)
	case blockengine.LangCSV:
		return highlightCSV(line, dst)
	case blockengine.LangMarkdown:
		return highlightMarkdown(line, dst)
	case blockengine.LangShell:
		return highlightShell(line, dst)
	case blockengine.LangDockerfile:
		return highlightDockerfile(line, dst)
	case blockengine.LangGraphQL:
		return highlightHashLang(line, dst, graphqlKeywords, graphqlTypes, false, false)
	case blockengine.LangMermaid:
		return highlightMermaid(line, dst)
	case blockengine.LangDiff:
		return highlightDiff(line, dst)
	case blockengine.LangHTTP:
		return highlightHTTP(line, dst)
	case blockengine.LangMath:
		return highlightMath(line, dst)
	case blockengine.LangC:
		return highlightPreprocessorOrCLike(line, dst, cKeywords, cTypes, false)
	case blockengine.LangCPP:
		return highlightPreprocessorOrCLike(line, dst, cppKeywords, cppTypes, false)
	case blockengine.LangCSharp:
		return highlightPreprocessorOrCLike(line, dst, csharpKeywords, csharpTypes, false)
	case blockengine.LangRust:
		return highlightPreprocessorOrCLike(line, dst, rustKeywords, rustTypes, false)
	case blockengine.LangJava:
		return highlightCLike(line, dst, javaKeywords, javaTypes, "//")
	case blockengine.LangKotlin:
		return highlightCLike(line, dst, kotlinKeywords, kotlinTypes, "//")
	case blockengine.LangSwift:
		return highlightCLike(line, dst, swiftKeywords, swiftTypes, "//")
	case blockengine.LangDart:
		return highlightCLike(line, dst, dartKeywords, dartTypes, "//")
	case blockengine.LangScala:
		return highlightCLike(line, dst, scalaKeywords, scalaTypes, "//")
	case blockengine.LangGroovy:
		return highlightCLike(line, dst, groovyKeywords, groovyTypes, "//")
	case blockengine.LangPHP:
		return highlightPreprocessorOrCLike(line, dst, phpKeywords, phpTypes, true)
	case blockengine.LangPython:
		return highlightHashLang(line, dst, pythonKeywords, pythonTypes, true, false)
	case blockengine.LangRuby:
		return highlightHashLang(line, dst, rubyKeywords, rubyTypes, true, true)
	case blockengine.LangLua:
		return highlightCLike(line, dst, luaKeywords, nil, "--")
	case blockengine.LangElixir:
		return highlightHashLang(line, dst, elixirKeywords, elixirTypes, true, true)
	case blockengine.LangErlang:
		return highlightErlang(line, dst)
	case blockengine.LangClojure:
		return highlightClojure(line, dst)
	default:
		return dst
	}
}

var goKeywords = map[string]bool{
	"break": true, "case": true, "chan": true, "const": true, "continue": true,
	"default": true, "defer": true, "else": true, "fallthrough": true, "for": true,
	"func": true, "go": true, "goto": true, "if": true, "import": true,
	"interface": true, "map": true, "package": true, "range": true, "return": true,
	"select": true, "struct": true, "switch": true, "type": true, "var": true,
	"true": true, "false": true, "nil": true,
}

var goTypes = map[string]bool{
	"bool": true, "byte": true, "error": true, "float32": true, "float64": true,
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"rune": true, "string": true, "uint": true, "uint8": true, "uint16": true,
	"uint32": true, "uint64": true, "any": true, "comparable": true,
}

var jsKeywords = map[string]bool{
	"async": true, "await": true, "break": true, "case": true, "catch": true,
	"class": true, "const": true, "continue": true, "default": true, "delete": true,
	"else": true, "export": true, "extends": true, "false": true, "finally": true,
	"for": true, "from": true, "function": true, "if": true, "import": true,
	"in": true, "instanceof": true, "let": true, "new": true, "null": true,
	"of": true, "return": true, "static": true, "super": true, "switch": true,
	"this": true, "throw": true, "true": true, "try": true, "typeof": true,
	"undefined": true, "var": true, "void": true, "while": true, "yield": true,
}

var jsTypes = map[string]bool{
	"Array": true, "Boolean": true, "Date": true, "Error": true, "JSON": true,
	"Map": true, "Math": true, "Number": true, "Object": true, "Promise": true,
	"RegExp": true, "Set": true, "String": true, "console": true,
}

var tsKeywords = map[string]bool{
	"abstract": true, "as": true, "async": true, "await": true, "break": true,
	"case": true, "catch": true, "class": true, "const": true, "continue": true,
	"declare": true, "default": true, "else": true, "enum": true, "export": true,
	"extends": true, "false": true, "finally": true, "for": true, "from": true,
	"function": true, "if": true, "implements": true, "import": true, "in": true,
	"interface": true, "is": true, "keyof": true, "let": true, "namespace": true,
	"new": true, "null": true, "of": true, "private": true, "protected": true,
	"public": true, "readonly": true, "return": true, "static": true, "switch": true,
	"this": true, "throw": true, "true": true, "try": true, "type": true,
	"typeof": true, "undefined": true, "while": true,
}

var tsTypes = map[string]bool{
	"any": true, "bigint": true, "boolean": true, "never": true, "number": true,
	"object": true, "string": true, "symbol": true, "unknown": true, "void": true,
	"Array": true, "Promise": true, "Record": true, "Partial": true, "Pick": true,
	"Omit": true, "Map": true, "Set": true, "Readonly": true,
}

var sqlKeywords = map[string]bool{
	"SELECT": true, "FROM": true, "WHERE": true, "JOIN": true, "LEFT": true,
	"RIGHT": true, "INNER": true, "OUTER": true, "ON": true, "AS": true,
	"AND": true, "OR": true, "NOT": true, "IN": true, "IS": true, "NULL": true,
	"ORDER": true, "BY": true, "GROUP": true, "HAVING": true, "LIMIT": true,
	"OFFSET": true, "INSERT": true, "INTO": true, "VALUES": true, "UPDATE": true,
	"SET": true, "DELETE": true, "CREATE": true, "TABLE": true, "INDEX": true,
	"DROP": true, "ALTER": true, "PRIMARY": true, "KEY": true, "DISTINCT": true,
	"UNION": true, "ALL": true, "WITH": true, "CASE": true, "WHEN": true,
	"THEN": true, "ELSE": true, "END": true, "DESC": true, "ASC": true,
	"COUNT": true, "SUM": true, "AVG": true, "MAX": true, "MIN": true,
	"COALESCE": true, "TRUE": true, "FALSE": true, "EXISTS": true, "LIKE": true,
	"BETWEEN": true, "BEGIN": true, "COMMIT": true, "ROLLBACK": true, "RETURNING": true,
}

var shellKeywords = map[string]bool{
	"if": true, "then": true, "else": true, "elif": true, "fi": true,
	"for": true, "do": true, "done": true, "while": true, "until": true,
	"case": true, "esac": true, "in": true, "function": true, "return": true,
	"export": true, "local": true, "readonly": true, "set": true, "unset": true,
	"exit": true, "echo": true, "printf": true, "cd": true, "source": true,
	"true": true, "false": true, "sudo": true, "curl": true, "jq": true,
	"grep": true, "awk": true, "sed": true, "go": true, "git": true, "docker": true,
}

func highlightCLike(line string, dst []Token, keywords, types map[string]bool, lineComment string) []Token {
	n := len(line)
	for i := 0; i < n; {
		if strings.HasPrefix(line[i:], lineComment) {
			return append(dst, Token{Start: i, End: n, Kind: TokenComment})
		}
		if strings.HasPrefix(line[i:], "/*") {
			end := strings.Index(line[i+2:], "*/")
			if end < 0 {
				return append(dst, Token{Start: i, End: n, Kind: TokenComment})
			}
			stop := i + 2 + end + 2
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenComment})
			i = stop
			continue
		}
		c := line[i]
		if c == '"' || c == '\'' || c == '`' {
			stop := scanQuoted(line, i, c, c != '`')
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenString})
			i = stop
			continue
		}
		if isASCIIByteDigit(c) {
			stop := scanNumber(line, i)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenNumber})
			i = stop
			continue
		}
		if isIdentStart(c) {
			stop := i + 1
			for stop < n && isIdentPart(line[stop]) {
				stop++
			}
			word := line[i:stop]
			switch {
			case keywords[word]:
				dst = append(dst, Token{Start: i, End: stop, Kind: TokenKeyword})
			case types[word]:
				dst = append(dst, Token{Start: i, End: stop, Kind: TokenType})
			case stop < n && line[stop] == '(':
				dst = append(dst, Token{Start: i, End: stop, Kind: TokenFunction})
			}
			i = stop
			continue
		}
		i++
	}
	return dst
}

func highlightJSON(line string, dst []Token) []Token {
	n := len(line)
	for i := 0; i < n; {
		c := line[i]
		if c == '"' {
			stop := scanQuoted(line, i, '"', true)
			// 判断冒号后继以区分属性键与字符串值。
			j := stop
			for j < n && (line[j] == ' ' || line[j] == '\t') {
				j++
			}
			kind := TokenString
			if j < n && line[j] == ':' {
				kind = TokenProperty
			}
			dst = append(dst, Token{Start: i, End: stop, Kind: kind})
			i = stop
			continue
		}
		if isASCIIByteDigit(c) || (c == '-' && i+1 < n && isASCIIByteDigit(line[i+1])) {
			stop := i + 1
			if c == '-' {
				stop = scanNumber(line, i+1)
			} else {
				stop = scanNumber(line, i)
			}
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenNumber})
			i = stop
			continue
		}
		if isIdentStart(c) {
			stop := i + 1
			for stop < n && isIdentPart(line[stop]) {
				stop++
			}
			word := line[i:stop]
			if word == "true" || word == "false" || word == "null" {
				dst = append(dst, Token{Start: i, End: stop, Kind: TokenKeyword})
			}
			i = stop
			continue
		}
		i++
	}
	return dst
}

func highlightSQL(line string, dst []Token) []Token {
	n := len(line)
	for i := 0; i < n; {
		if strings.HasPrefix(line[i:], "--") {
			return append(dst, Token{Start: i, End: n, Kind: TokenComment})
		}
		c := line[i]
		if c == '\'' || c == '"' {
			stop := scanQuoted(line, i, c, true)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenString})
			i = stop
			continue
		}
		if isASCIIByteDigit(c) {
			stop := scanNumber(line, i)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenNumber})
			i = stop
			continue
		}
		if isIdentStart(c) {
			stop := i + 1
			for stop < n && isIdentPart(line[stop]) {
				stop++
			}
			upper := strings.ToUpper(line[i:stop])
			if sqlKeywords[upper] {
				dst = append(dst, Token{Start: i, End: stop, Kind: TokenKeyword})
			}
			i = stop
			continue
		}
		i++
	}
	return dst
}

func highlightYAML(line string, dst []Token) []Token {
	n := len(line)
	trimmed := strings.TrimLeft(line, " \t")
	indent := n - len(trimmed)
	if trimmed == "" {
		return dst
	}
	if strings.HasPrefix(trimmed, "#") {
		return append(dst, Token{Start: indent, End: n, Kind: TokenComment})
	}
	if strings.HasPrefix(trimmed, "---") || strings.HasPrefix(trimmed, "...") {
		return append(dst, Token{Start: indent, End: indent + 3, Kind: TokenDelimiter})
	}

	i := indent
	if strings.HasPrefix(line[i:], "- ") {
		dst = append(dst, Token{Start: i, End: i + 1, Kind: TokenOperator})
		i += 2
	}
	// 检查是否存在 YAML key: value 键名。
	if colon := strings.IndexByte(line[i:], ':'); colon > 0 {
		keyEnd := i + colon
		after := keyEnd + 1
		if after == n || line[after] == ' ' || line[after] == '\t' {
			keyText := line[i:keyEnd]
			if !strings.ContainsAny(keyText, "\"'#") {
				dst = append(dst, Token{Start: i, End: keyEnd, Kind: TokenProperty})
				i = after
			}
		}
	}

	for i < n {
		c := line[i]
		if c == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t') {
			return append(dst, Token{Start: i, End: n, Kind: TokenComment})
		}
		if c == '"' || c == '\'' {
			stop := scanQuoted(line, i, c, true)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenString})
			i = stop
			continue
		}
		if c == '$' && i+1 < n {
			stop := i + 1
			for stop < n && (isIdentPart(line[stop]) || line[stop] == '{' || line[stop] == '}') {
				stop++
			}
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenVariable})
			i = stop
			continue
		}
		if isASCIIByteDigit(c) && (i == 0 || !isIdentPart(line[i-1])) {
			stop := scanNumber(line, i)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenNumber})
			i = stop
			continue
		}
		if isIdentStart(c) {
			stop := i + 1
			for stop < n && isIdentPart(line[stop]) {
				stop++
			}
			word := line[i:stop]
			if word == "true" || word == "false" || word == "null" || word == "yes" || word == "no" {
				dst = append(dst, Token{Start: i, End: stop, Kind: TokenKeyword})
			}
			i = stop
			continue
		}
		i++
	}
	return dst
}

func highlightMarkdown(line string, dst []Token) []Token {
	n := len(line)
	trimmed := strings.TrimLeft(line, " \t")
	indent := n - len(trimmed)
	if strings.HasPrefix(trimmed, "#") {
		return append(dst, Token{Start: indent, End: n, Kind: TokenHeading})
	}
	if strings.HasPrefix(trimmed, "```") {
		return append(dst, Token{Start: indent, End: n, Kind: TokenDelimiter})
	}
	if strings.HasPrefix(trimmed, ">") {
		return append(dst, Token{Start: indent, End: n, Kind: TokenComment})
	}
	if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
		dst = append(dst, Token{Start: indent, End: indent + 1, Kind: TokenKeyword})
	}
	for i := indent; i < n; {
		if line[i] == '`' {
			end := strings.IndexByte(line[i+1:], '`')
			if end >= 0 {
				stop := i + 1 + end + 1
				dst = append(dst, Token{Start: i, End: stop, Kind: TokenString})
				i = stop
				continue
			}
		}
		if strings.HasPrefix(line[i:], "**") {
			end := strings.Index(line[i+2:], "**")
			if end > 0 {
				stop := i + 2 + end + 2
				dst = append(dst, Token{Start: i, End: stop, Kind: TokenKeyword})
				i = stop
				continue
			}
		}
		i++
	}
	return dst
}

func highlightShell(line string, dst []Token) []Token {
	n := len(line)
	trimmed := strings.TrimLeft(line, " \t")
	indent := n - len(trimmed)
	if strings.HasPrefix(trimmed, "#") {
		return append(dst, Token{Start: indent, End: n, Kind: TokenComment})
	}
	for i := 0; i < n; {
		c := line[i]
		if c == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t') {
			return append(dst, Token{Start: i, End: n, Kind: TokenComment})
		}
		if c == '"' || c == '\'' {
			stop := scanQuoted(line, i, c, c == '"')
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenString})
			i = stop
			continue
		}
		if c == '$' {
			stop := i + 1
			if stop < n && line[stop] == '{' {
				end := strings.IndexByte(line[stop+1:], '}')
				if end >= 0 {
					stop = stop + 1 + end + 1
				} else {
					stop = n
				}
			} else {
				for stop < n && isIdentPart(line[stop]) {
					stop++
				}
			}
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenVariable})
			i = stop
			continue
		}
		if isASCIIByteDigit(c) && (i == 0 || !isIdentPart(line[i-1])) {
			stop := scanNumber(line, i)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenNumber})
			i = stop
			continue
		}
		if isIdentStart(c) {
			stop := i + 1
			for stop < n && isIdentPart(line[stop]) {
				stop++
			}
			if shellKeywords[line[i:stop]] {
				dst = append(dst, Token{Start: i, End: stop, Kind: TokenKeyword})
			}
			i = stop
			continue
		}
		i++
	}
	return dst
}

var mathKeywords = map[string]bool{
	"sum": true, "total": true, "avg": true, "average": true,
	"prev": true, "ans": true, "of": true, "in": true, "to": true,
	"mod": true, "pi": true, "e": true,
}

var mathFuncs = map[string]bool{
	"sqrt": true, "abs": true, "round": true, "floor": true, "ceil": true,
	"sin": true, "cos": true, "tan": true, "ln": true, "log": true,
	"pow": true, "min": true, "max": true,
}

func highlightMath(line string, dst []Token) []Token {
	n := len(line)
	trimmed := strings.TrimLeft(line, " \t")
	indent := n - len(trimmed)
	if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") {
		return append(dst, Token{Start: indent, End: n, Kind: TokenComment})
	}
	i := 0
	// 变量赋值左值高亮
	if eq := strings.IndexByte(line, '='); eq > 0 && !(eq+1 < n && line[eq+1] == '=') {
		leftTrim := strings.TrimSpace(line[:eq])
		if leftTrim != "" && !strings.ContainsAny(leftTrim, " +-*/^%()") {
			ls := indent
			le := eq
			for le > ls && (line[le-1] == ' ' || line[le-1] == '\t') {
				le--
			}
			if le > ls {
				dst = append(dst, Token{Start: ls, End: le, Kind: TokenVariable})
			}
			dst = append(dst, Token{Start: eq, End: eq + 1, Kind: TokenOperator})
			i = eq + 1
		}
	}
	for i < n {
		if strings.HasPrefix(line[i:], "//") || line[i] == '#' {
			return append(dst, Token{Start: i, End: n, Kind: TokenComment})
		}
		c := line[i]
		if c == '+' || c == '-' || c == '*' || c == '/' || c == '^' || c == '%' {
			dst = append(dst, Token{Start: i, End: i + 1, Kind: TokenOperator})
			i++
			continue
		}
		if isASCIIByteDigit(c) {
			stop := scanNumber(line, i)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenNumber})
			i = stop
			continue
		}
		if isIdentStart(c) {
			stop := i + 1
			for stop < n && isIdentPart(line[stop]) {
				stop++
			}
			word := strings.ToLower(line[i:stop])
			switch {
			case mathFuncs[word]:
				dst = append(dst, Token{Start: i, End: stop, Kind: TokenFunction})
			case mathKeywords[word]:
				dst = append(dst, Token{Start: i, End: stop, Kind: TokenKeyword})
			}
			i = stop
			continue
		}
		i++
	}
	return dst
}

// highlightHTML 对 HTML 行进行轻量着色（注释、标签名、属性名、字符串）。
func highlightHTML(line string, dst []Token) []Token {
	n := len(line)
	for i := 0; i < n; {
		if strings.HasPrefix(line[i:], "<!--") {
			end := strings.Index(line[i+4:], "-->")
			if end < 0 {
				return append(dst, Token{Start: i, End: n, Kind: TokenComment})
			}
			stop := i + 4 + end + 3
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenComment})
			i = stop
			continue
		}
		if line[i] == '<' {
			start := i
			i++
			if i < n && (line[i] == '/' || line[i] == '!') {
				i++
			}
			nameStart := i
			for i < n && (isIdentPart(line[i]) || line[i] == '-' || line[i] == ':') {
				i++
			}
			if i > nameStart {
				dst = append(dst, Token{Start: start, End: i, Kind: TokenKeyword})
			}
			for i < n && line[i] != '>' {
				if line[i] == '"' || line[i] == '\'' {
					stop := scanQuoted(line, i, line[i], true)
					dst = append(dst, Token{Start: i, End: stop, Kind: TokenString})
					i = stop
					continue
				}
				if isIdentStart(line[i]) {
					aStart := i
					for i < n && (isIdentPart(line[i]) || line[i] == '-' || line[i] == ':' || line[i] == '@') {
						i++
					}
					dst = append(dst, Token{Start: aStart, End: i, Kind: TokenProperty})
					continue
				}
				i++
			}
			if i < n && line[i] == '>' {
				dst = append(dst, Token{Start: i, End: i + 1, Kind: TokenKeyword})
				i++
			}
			continue
		}
		i++
	}
	return dst
}

// highlightCSS 对 CSS 行进行轻量着色（注释、选择器、属性、颜色/数值、字符串）。
func highlightCSS(line string, dst []Token) []Token {
	n := len(line)
	colonSeen := false
	for i := 0; i < n; {
		if strings.HasPrefix(line[i:], "/*") {
			end := strings.Index(line[i+2:], "*/")
			if end < 0 {
				return append(dst, Token{Start: i, End: n, Kind: TokenComment})
			}
			stop := i + 2 + end + 2
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenComment})
			i = stop
			continue
		}
		c := line[i]
		if c == '"' || c == '\'' {
			stop := scanQuoted(line, i, c, true)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenString})
			i = stop
			continue
		}
		if c == ':' && !colonSeen {
			colonSeen = true
			i++
			continue
		}
		if c == ';' || c == '{' || c == '}' {
			colonSeen = false
			i++
			continue
		}
		if c == '#' && colonSeen {
			stop := i + 1
			for stop < n && (isASCIIByteDigit(line[stop]) || (line[stop] >= 'a' && line[stop] <= 'f') || (line[stop] >= 'A' && line[stop] <= 'F')) {
				stop++
			}
			if stop > i+1 {
				dst = append(dst, Token{Start: i, End: stop, Kind: TokenNumber})
				i = stop
				continue
			}
		}
		if isASCIIByteDigit(c) && colonSeen {
			stop := scanNumber(line, i)
			for stop < n && (line[stop] == '%' || (line[stop] >= 'a' && line[stop] <= 'z')) {
				stop++
			}
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenNumber})
			i = stop
			continue
		}
		if isIdentStart(c) || c == '-' || (c == '.' && !colonSeen) || (c == '#' && !colonSeen) || (c == '@' && !colonSeen) {
			start := i
			i++
			for i < n && (isIdentPart(line[i]) || line[i] == '-') {
				i++
			}
			if !colonSeen {
				if line[start] == '@' {
					dst = append(dst, Token{Start: start, End: i, Kind: TokenKeyword})
				} else if line[start] == '.' || line[start] == '#' {
					dst = append(dst, Token{Start: start, End: i, Kind: TokenType})
				} else {
					dst = append(dst, Token{Start: start, End: i, Kind: TokenProperty})
				}
			}
			continue
		}
		i++
	}
	return dst
}

func scanQuoted(line string, start int, quote byte, allowEscape bool) int {
	n := len(line)
	for i := start + 1; i < n; i++ {
		if allowEscape && line[i] == '\\' && i+1 < n {
			i++
			continue
		}
		if line[i] == quote {
			return i + 1
		}
	}
	return n
}

func scanNumber(line string, start int) int {
	n := len(line)
	i := start
	for i < n {
		c := line[i]
		if isASCIIByteDigit(c) || c == '.' || c == '_' || c == 'x' || c == 'X' ||
			(c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') {
			i++
			continue
		}
		break
	}
	return i
}

func isASCIIByteDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isIdentStart(b byte) bool {
	return b == '_' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isIdentPart(b byte) bool {
	return isIdentStart(b) || isASCIIByteDigit(b) || (b >= 0x80 && unicode.IsLetter(rune(b)))
}
