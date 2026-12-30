package langservice

import (
	"strings"
	"unicode"
)

// 扩展语言词法表（对齐 Heynote 官方文档全部主流语言与数据/图表格式）。
var (
	cKeywords = map[string]bool{
		"auto": true, "break": true, "case": true, "const": true, "continue": true,
		"default": true, "do": true, "else": true, "enum": true, "extern": true,
		"for": true, "goto": true, "if": true, "inline": true, "register": true,
		"restrict": true, "return": true, "sizeof": true, "static": true, "struct": true,
		"switch": true, "typedef": true, "union": true, "volatile": true, "while": true,
		"NULL": true, "true": true, "false": true,
	}
	cTypes = map[string]bool{
		"char": true, "double": true, "float": true, "int": true, "long": true,
		"short": true, "signed": true, "unsigned": true, "void": true, "bool": true,
		"size_t": true, "ssize_t": true, "int8_t": true, "int16_t": true, "int32_t": true,
		"int64_t": true, "uint8_t": true, "uint16_t": true, "uint32_t": true, "uint64_t": true,
		"FILE": true,
	}
	cppKeywords = map[string]bool{
		"alignas": true, "alignof": true, "auto": true, "break": true, "case": true,
		"catch": true, "class": true, "concept": true, "const": true, "constexpr": true,
		"consteval": true, "continue": true, "co_await": true, "co_return": true, "default": true,
		"delete": true, "do": true, "else": true, "enum": true, "explicit": true,
		"extern": true, "false": true, "final": true, "for": true, "friend": true,
		"goto": true, "if": true, "inline": true, "mutable": true, "namespace": true,
		"new": true, "noexcept": true, "nullptr": true, "operator": true, "override": true,
		"private": true, "protected": true, "public": true, "return": true, "requires": true,
		"sizeof": true, "static": true, "struct": true, "switch": true, "template": true,
		"this": true, "throw": true, "true": true, "try": true, "typedef": true,
		"typename": true, "union": true, "using": true, "virtual": true, "volatile": true, "while": true,
	}
	cppTypes = map[string]bool{
		"bool": true, "char": true, "double": true, "float": true, "int": true,
		"long": true, "short": true, "signed": true, "unsigned": true, "void": true,
		"size_t": true, "string": true, "vector": true, "map": true, "unordered_map": true,
		"set": true, "optional": true, "variant": true, "shared_ptr": true, "unique_ptr": true,
		"std": true, "pair": true, "array": true, "tuple": true,
	}
	csharpKeywords = map[string]bool{
		"abstract": true, "as": true, "async": true, "await": true, "base": true,
		"break": true, "case": true, "catch": true, "class": true, "const": true,
		"continue": true, "default": true, "delegate": true, "do": true, "else": true,
		"enum": true, "event": true, "explicit": true, "extern": true, "false": true,
		"finally": true, "for": true, "foreach": true, "get": true, "if": true,
		"in": true, "interface": true, "internal": true, "is": true, "lock": true,
		"namespace": true, "new": true, "null": true, "out": true, "override": true,
		"private": true, "protected": true, "public": true, "readonly": true, "record": true,
		"ref": true, "return": true, "sealed": true, "set": true, "static": true,
		"struct": true, "switch": true, "this": true, "throw": true, "true": true,
		"try": true, "typeof": true, "using": true, "var": true, "virtual": true,
		"void": true, "while": true, "yield": true,
	}
	csharpTypes = map[string]bool{
		"bool": true, "byte": true, "char": true, "decimal": true, "double": true,
		"dynamic": true, "float": true, "int": true, "long": true, "object": true,
		"sbyte": true, "short": true, "string": true, "uint": true, "ulong": true,
		"ushort": true, "Task": true, "List": true, "Dictionary": true, "IEnumerable": true,
		"Console": true, "Guid": true, "DateTime": true, "Span": true,
	}
	rustKeywords = map[string]bool{
		"as": true, "async": true, "await": true, "break": true, "const": true,
		"continue": true, "crate": true, "dyn": true, "else": true, "enum": true,
		"extern": true, "false": true, "fn": true, "for": true, "if": true,
		"impl": true, "in": true, "let": true, "loop": true, "match": true,
		"mod": true, "move": true, "mut": true, "pub": true, "ref": true,
		"return": true, "self": true, "Self": true, "static": true, "struct": true,
		"super": true, "trait": true, "true": true, "type": true, "unsafe": true,
		"use": true, "where": true, "while": true,
	}
	rustTypes = map[string]bool{
		"bool": true, "char": true, "f32": true, "f64": true, "i8": true, "i16": true,
		"i32": true, "i64": true, "i128": true, "isize": true, "str": true, "u8": true,
		"u16": true, "u32": true, "u64": true, "u128": true, "usize": true,
		"String": true, "Vec": true, "Option": true, "Result": true, "Some": true,
		"None": true, "Ok": true, "Err": true, "Box": true, "Arc": true, "Rc": true,
		"HashMap": true, "HashSet": true, "Mutex": true,
	}
	javaKeywords = map[string]bool{
		"abstract": true, "boolean": true, "break": true, "case": true, "catch": true,
		"class": true, "continue": true, "default": true, "do": true, "else": true,
		"enum": true, "extends": true, "false": true, "final": true, "finally": true,
		"for": true, "if": true, "implements": true, "import": true, "instanceof": true,
		"interface": true, "new": true, "null": true, "package": true, "private": true,
		"protected": true, "public": true, "record": true, "return": true, "sealed": true,
		"static": true, "super": true, "switch": true, "synchronized": true, "this": true,
		"throw": true, "throws": true, "true": true, "try": true, "var": true, "void": true, "while": true,
	}
	javaTypes = map[string]bool{
		"byte": true, "char": true, "double": true, "float": true, "int": true, "long": true,
		"short": true, "Object": true, "String": true, "Integer": true, "Long": true,
		"Boolean": true, "Double": true, "List": true, "ArrayList": true, "Map": true,
		"HashMap": true, "Set": true, "Optional": true, "Stream": true, "System": true,
	}
	kotlinKeywords = map[string]bool{
		"as": true, "break": true, "class": true, "companion": true, "const": true,
		"continue": true, "data": true, "do": true, "else": true, "enum": true,
		"false": true, "for": true, "fun": true, "if": true, "import": true,
		"in": true, "interface": true, "internal": true, "is": true, "lateinit": true,
		"null": true, "object": true, "open": true, "override": true, "package": true,
		"private": true, "protected": true, "public": true, "return": true, "sealed": true,
		"super": true, "suspend": true, "this": true, "throw": true, "true": true,
		"try": true, "val": true, "var": true, "when": true, "while": true,
	}
	kotlinTypes = map[string]bool{
		"Any": true, "Boolean": true, "Byte": true, "Char": true, "Double": true,
		"Float": true, "Int": true, "Long": true, "Nothing": true, "Short": true,
		"String": true, "Unit": true, "List": true, "MutableList": true, "Map": true,
		"MutableMap": true, "Set": true, "Flow": true, "Result": true,
	}
	swiftKeywords = map[string]bool{
		"actor": true, "as": true, "async": true, "await": true, "break": true,
		"case": true, "catch": true, "class": true, "continue": true, "default": true,
		"defer": true, "do": true, "else": true, "enum": true, "extension": true,
		"false": true, "for": true, "func": true, "guard": true, "if": true,
		"import": true, "in": true, "init": true, "internal": true, "is": true,
		"let": true, "nil": true, "override": true, "private": true, "protocol": true,
		"public": true, "return": true, "self": true, "Self": true, "static": true,
		"struct": true, "switch": true, "throw": true, "throws": true, "true": true,
		"try": true, "typealias": true, "var": true, "where": true, "while": true,
	}
	swiftTypes = map[string]bool{
		"Any": true, "Bool": true, "Character": true, "Double": true, "Float": true,
		"Int": true, "Int64": true, "String": true, "UInt": true, "Void": true,
		"Array": true, "Dictionary": true, "Optional": true, "Result": true, "Set": true,
		"Data": true, "URL": true, "Date": true, "Task": true, "View": true,
	}
	dartKeywords = map[string]bool{
		"abstract": true, "as": true, "async": true, "await": true, "break": true,
		"case": true, "catch": true, "class": true, "const": true, "continue": true,
		"default": true, "do": true, "else": true, "enum": true, "extends": true,
		"factory": true, "false": true, "final": true, "finally": true, "for": true,
		"if": true, "implements": true, "import": true, "in": true, "is": true,
		"late": true, "mixin": true, "new": true, "null": true, "override": true,
		"required": true, "return": true, "sealed": true, "static": true, "super": true,
		"switch": true, "this": true, "throw": true, "true": true, "try": true,
		"var": true, "void": true, "while": true, "with": true, "yield": true,
	}
	dartTypes = map[string]bool{
		"bool": true, "double": true, "dynamic": true, "int": true, "num": true,
		"Object": true, "String": true, "List": true, "Map": true, "Set": true,
		"Future": true, "Stream": true, "Widget": true, "BuildContext": true,
	}
	scalaKeywords = map[string]bool{
		"abstract": true, "case": true, "catch": true, "class": true, "def": true,
		"do": true, "else": true, "enum": true, "extends": true, "false": true,
		"final": true, "finally": true, "for": true, "given": true, "if": true,
		"implicit": true, "import": true, "lazy": true, "match": true, "new": true,
		"null": true, "object": true, "override": true, "package": true, "private": true,
		"protected": true, "return": true, "sealed": true, "super": true, "this": true,
		"throw": true, "trait": true, "true": true, "try": true, "type": true,
		"using": true, "val": true, "var": true, "while": true, "with": true, "yield": true,
	}
	scalaTypes = map[string]bool{
		"Any": true, "Boolean": true, "Byte": true, "Char": true, "Double": true,
		"Float": true, "Int": true, "Long": true, "Nothing": true, "String": true,
		"Unit": true, "List": true, "Seq": true, "Map": true, "Set": true,
		"Option": true, "Some": true, "None": true, "Either": true, "Future": true,
	}
	groovyKeywords = map[string]bool{
		"as": true, "assert": true, "break": true, "case": true, "catch": true,
		"class": true, "def": true, "default": true, "do": true, "else": true,
		"enum": true, "extends": true, "false": true, "final": true, "finally": true,
		"for": true, "if": true, "implements": true, "import": true, "in": true,
		"instanceof": true, "interface": true, "new": true, "null": true, "package": true,
		"private": true, "protected": true, "public": true, "return": true, "static": true,
		"super": true, "switch": true, "this": true, "throw": true, "trait": true,
		"true": true, "try": true, "var": true, "void": true, "while": true,
	}
	groovyTypes = map[string]bool{
		"String": true, "Integer": true, "Long": true, "Boolean": true, "List": true,
		"Map": true, "Set": true, "Closure": true, "Object": true, "File": true,
	}
	phpKeywords = map[string]bool{
		"abstract": true, "array": true, "as": true, "break": true, "case": true,
		"catch": true, "class": true, "const": true, "continue": true, "default": true,
		"do": true, "echo": true, "else": true, "elseif": true, "enum": true,
		"extends": true, "false": true, "final": true, "finally": true, "fn": true,
		"for": true, "foreach": true, "function": true, "global": true, "if": true,
		"implements": true, "include": true, "interface": true, "match": true, "namespace": true,
		"new": true, "null": true, "private": true, "protected": true, "public": true,
		"readonly": true, "require": true, "return": true, "static": true, "switch": true,
		"throw": true, "trait": true, "true": true, "try": true, "use": true, "while": true,
	}
	phpTypes = map[string]bool{
		"int": true, "float": true, "string": true, "bool": true, "mixed": true,
		"void": true, "never": true, "object": true, "iterable": true, "callable": true,
		"self": true, "parent": true,
	}
	pythonKeywords = map[string]bool{
		"and": true, "as": true, "assert": true, "async": true, "await": true,
		"break": true, "case": true, "class": true, "continue": true, "def": true,
		"del": true, "elif": true, "else": true, "except": true, "False": true,
		"finally": true, "for": true, "from": true, "global": true, "if": true,
		"import": true, "in": true, "is": true, "lambda": true, "match": true,
		"None": true, "nonlocal": true, "not": true, "or": true, "pass": true,
		"raise": true, "return": true, "True": true, "try": true, "while": true,
		"with": true, "yield": true,
	}
	pythonTypes = map[string]bool{
		"int": true, "float": true, "str": true, "bool": true, "list": true,
		"dict": true, "set": true, "tuple": true, "bytes": true, "object": true,
		"Any": true, "Optional": true, "List": true, "Dict": true, "Tuple": true,
		"print": true, "len": true, "range": true, "enumerate": true, "zip": true, "self": true,
	}
	rubyKeywords = map[string]bool{
		"alias": true, "and": true, "begin": true, "break": true, "case": true,
		"class": true, "def": true, "do": true, "else": true, "elsif": true,
		"end": true, "ensure": true, "false": true, "for": true, "if": true,
		"in": true, "module": true, "next": true, "nil": true, "not": true,
		"or": true, "raise": true, "redo": true, "require": true, "rescue": true,
		"return": true, "self": true, "super": true, "then": true, "true": true,
		"unless": true, "until": true, "when": true, "while": true, "yield": true,
	}
	rubyTypes = map[string]bool{
		"puts": true, "print": true, "attr_reader": true, "attr_writer": true,
		"attr_accessor": true, "Array": true, "Hash": true, "String": true, "Integer": true,
	}
	elixirKeywords = map[string]bool{
		"after": true, "and": true, "case": true, "cond": true, "def": true,
		"defmodule": true, "defp": true, "defstruct": true, "do": true, "else": true,
		"end": true, "false": true, "fn": true, "for": true, "if": true,
		"import": true, "in": true, "nil": true, "not": true, "or": true,
		"raise": true, "receive": true, "require": true, "rescue": true, "true": true,
		"try": true, "unless": true, "use": true, "when": true, "with": true, "alias": true,
	}
	elixirTypes = map[string]bool{
		"IO": true, "Enum": true, "Map": true, "List": true, "String": true,
		"GenServer": true, "Task": true, "Supervisor": true, "Keyword": true,
	}
	erlangKeywords = map[string]bool{
		"after": true, "and": true, "andalso": true, "begin": true, "case": true,
		"catch": true, "end": true, "false": true, "fun": true, "if": true,
		"not": true, "of": true, "or": true, "orelse": true, "receive": true,
		"true": true, "try": true, "when": true, "module": true, "export": true, "record": true,
	}
	luaKeywords = map[string]bool{
		"and": true, "break": true, "do": true, "else": true, "elseif": true,
		"end": true, "false": true, "for": true, "function": true, "goto": true,
		"if": true, "in": true, "local": true, "nil": true, "not": true,
		"or": true, "repeat": true, "return": true, "then": true, "true": true,
		"until": true, "while": true,
	}
	clojureKeywords = map[string]bool{
		"def": true, "defn": true, "defn-": true, "defmacro": true, "defprotocol": true,
		"defrecord": true, "defstruct": true, "do": true, "fn": true, "if": true,
		"let": true, "loop": true, "ns": true, "recur": true, "require": true,
		"import": true, "use": true, "cond": true, "when": true, "nil": true,
		"true": true, "false": true, "try": true, "catch": true, "finally": true,
	}
	graphqlKeywords = map[string]bool{
		"query": true, "mutation": true, "subscription": true, "fragment": true,
		"on": true, "type": true, "input": true, "interface": true, "union": true,
		"enum": true, "scalar": true, "schema": true, "extend": true, "implements": true,
		"directive": true, "true": true, "false": true, "null": true,
	}
	graphqlTypes = map[string]bool{
		"Int": true, "Float": true, "String": true, "Boolean": true, "ID": true,
	}
	dockerInstructions = map[string]bool{
		"FROM": true, "AS": true, "RUN": true, "CMD": true, "LABEL": true,
		"EXPOSE": true, "ENV": true, "ADD": true, "COPY": true, "ENTRYPOINT": true,
		"VOLUME": true, "USER": true, "WORKDIR": true, "ARG": true, "ONBUILD": true,
		"STOPSIGNAL": true, "HEALTHCHECK": true, "SHELL": true,
	}
	mermaidKeywords = map[string]bool{
		"flowchart": true, "graph": true, "sequenceDiagram": true, "classDiagram": true,
		"stateDiagram": true, "stateDiagram-v2": true, "erDiagram": true, "gantt": true,
		"pie": true, "gitGraph": true, "mindmap": true, "subgraph": true, "end": true,
		"participant": true, "actor": true, "activate": true, "deactivate": true,
		"Note": true, "loop": true, "alt": true, "else": true, "opt": true,
		"TD": true, "TB": true, "LR": true, "RL": true, "BT": true, "class": true,
	}
	httpMethods = map[string]bool{
		"GET": true, "POST": true, "PUT": true, "PATCH": true,
		"DELETE": true, "HEAD": true, "OPTIONS": true, "TRACE": true,
	}
)

// highlightHashLang 高亮以 '#' 作为行注释、支持字符串/数字/装饰器/符号的通用脚本语言。
func highlightHashLang(line string, dst []Token, keywords, types map[string]bool, supportDecorator, supportSymbol bool) []Token {
	n := len(line)
	for i := 0; i < n; {
		c := line[i]
		if c == '#' {
			return append(dst, Token{Start: i, End: n, Kind: TokenComment})
		}
		if c == '"' || c == '\'' {
			if strings.HasPrefix(line[i:], `"""`) || strings.HasPrefix(line[i:], `'''`) {
				delim := line[i : i+3]
				if end := strings.Index(line[i+3:], delim); end >= 0 {
					stop := i + 3 + end + 3
					dst = append(dst, Token{Start: i, End: stop, Kind: TokenString})
					i = stop
					continue
				}
				return append(dst, Token{Start: i, End: n, Kind: TokenString})
			}
			stop := scanQuoted(line, i, c, true)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenString})
			i = stop
			continue
		}
		if supportDecorator && c == '@' {
			j := i + 1
			for j < n && (isIdentPart(line[j]) || line[j] == '.') {
				j++
			}
			if j > i+1 {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenVariable})
				i = j
				continue
			}
		}
		if supportSymbol && c == ':' && i+1 < n && isIdentStart(line[i+1]) {
			j := i + 1
			for j < n && isIdentPart(line[j]) {
				j++
			}
			dst = append(dst, Token{Start: i, End: j, Kind: TokenProperty})
			i = j
			continue
		}
		if isASCIIByteDigit(c) {
			stop := scanNumber(line, i)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenNumber})
			i = stop
			continue
		}
		if isIdentStart(c) {
			j := i + 1
			for j < n && isIdentPart(line[j]) {
				j++
			}
			word := line[i:j]
			if keywords[word] {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenKeyword})
			} else if types[word] {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenType})
			} else if j < n && line[j] == '(' {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenFunction})
			}
			i = j
			continue
		}
		i++
	}
	return dst
}

// highlightPreprocessorOrCLike 处理 C/C++/Rust/Java/PHP 中常见的预处理/注解/变量前缀后再走类 C 高亮。
func highlightPreprocessorOrCLike(line string, dst []Token, keywords, types map[string]bool, hashComment bool) []Token {
	trimmed := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trimmed)
	if !hashComment && strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(trimmed, "#[") {
		dst = append(dst, Token{Start: lead, End: len(line), Kind: TokenVariable})
		return dst
	}
	if strings.HasPrefix(trimmed, "#[") {
		if end := strings.IndexByte(trimmed, ']'); end >= 0 {
			dst = append(dst, Token{Start: lead, End: lead + end + 1, Kind: TokenVariable})
			rest := line[lead+end+1:]
			if len(rest) > 0 {
				var sub []Token
				sub = highlightCLike(rest, sub, keywords, types, "//")
				for _, t := range sub {
					t.Start += lead + end + 1
					t.End += lead + end + 1
					dst = append(dst, t)
				}
			}
			return dst
		}
	}
	if hashComment {
		return highlightPHPLike(line, dst, keywords, types)
	}
	return highlightCLike(line, dst, keywords, types, "//")
}

func highlightPHPLike(line string, dst []Token, keywords, types map[string]bool) []Token {
	n := len(line)
	for i := 0; i < n; {
		if strings.HasPrefix(line[i:], "//") || line[i] == '#' {
			return append(dst, Token{Start: i, End: n, Kind: TokenComment})
		}
		if strings.HasPrefix(line[i:], "<?php") {
			dst = append(dst, Token{Start: i, End: i + 5, Kind: TokenVariable})
			i += 5
			continue
		}
		if strings.HasPrefix(line[i:], "?>") {
			dst = append(dst, Token{Start: i, End: i + 2, Kind: TokenVariable})
			i += 2
			continue
		}
		c := line[i]
		if c == '$' {
			j := i + 1
			for j < n && isIdentPart(line[j]) {
				j++
			}
			if j > i+1 {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenProperty})
				i = j
				continue
			}
		}
		if c == '"' || c == '\'' {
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
			j := i + 1
			for j < n && isIdentPart(line[j]) {
				j++
			}
			word := line[i:j]
			if keywords[word] {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenKeyword})
			} else if types[word] {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenType})
			} else if j < n && line[j] == '(' {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenFunction})
			}
			i = j
			continue
		}
		i++
	}
	return dst
}

func highlightTOML(line string, dst []Token) []Token {
	trimmed := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trimmed)
	if trimmed == "" {
		return dst
	}
	if strings.HasPrefix(trimmed, "#") {
		return append(dst, Token{Start: lead, End: len(line), Kind: TokenComment})
	}
	if strings.HasPrefix(trimmed, "[") {
		if end := strings.IndexByte(trimmed, ']'); end >= 0 {
			closeEnd := end + 1
			if closeEnd < len(trimmed) && trimmed[closeEnd] == ']' {
				closeEnd++
			}
			dst = append(dst, Token{Start: lead, End: lead + closeEnd, Kind: TokenHeading})
			if com := strings.IndexByte(trimmed[closeEnd:], '#'); com >= 0 {
				dst = append(dst, Token{Start: lead + closeEnd + com, End: len(line), Kind: TokenComment})
			}
			return dst
		}
	}
	if eq := strings.IndexByte(trimmed, '='); eq > 0 {
		keyEnd := lead + len(strings.TrimRight(trimmed[:eq], " \t"))
		if keyEnd > lead {
			dst = append(dst, Token{Start: lead, End: keyEnd, Kind: TokenProperty})
		}
		valStart := lead + eq + 1
		var sub []Token
		sub = highlightHashLang(line[valStart:], sub, map[string]bool{"true": true, "false": true}, nil, false, false)
		for _, t := range sub {
			t.Start += valStart
			t.End += valStart
			dst = append(dst, t)
		}
		return dst
	}
	return highlightHashLang(line, dst, map[string]bool{"true": true, "false": true}, nil, false, false)
}

func highlightINI(line string, dst []Token) []Token {
	trimmed := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trimmed)
	if trimmed == "" {
		return dst
	}
	if strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "#") {
		return append(dst, Token{Start: lead, End: len(line), Kind: TokenComment})
	}
	if strings.HasPrefix(trimmed, "[") {
		if end := strings.IndexByte(trimmed, ']'); end >= 0 {
			return append(dst, Token{Start: lead, End: lead + end + 1, Kind: TokenHeading})
		}
	}
	if eq := strings.IndexByte(trimmed, '='); eq > 0 {
		keyEnd := lead + len(strings.TrimRight(trimmed[:eq], " \t"))
		if keyEnd > lead {
			dst = append(dst, Token{Start: lead, End: keyEnd, Kind: TokenProperty})
		}
		valStart := lead + eq + 1
		for valStart < len(line) && (line[valStart] == ' ' || line[valStart] == '\t') {
			valStart++
		}
		if valStart < len(line) {
			dst = append(dst, Token{Start: valStart, End: len(line), Kind: TokenString})
		}
	}
	return dst
}

func highlightDockerfile(line string, dst []Token) []Token {
	trimmed := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trimmed)
	if trimmed == "" {
		return dst
	}
	if strings.HasPrefix(trimmed, "#") {
		return append(dst, Token{Start: lead, End: len(line), Kind: TokenComment})
	}
	sp := strings.IndexAny(trimmed, " \t")
	firstEnd := len(trimmed)
	if sp >= 0 {
		firstEnd = sp
	}
	word := strings.ToUpper(trimmed[:firstEnd])
	if dockerInstructions[word] {
		dst = append(dst, Token{Start: lead, End: lead + firstEnd, Kind: TokenKeyword})
		restStart := lead + firstEnd
		if restStart < len(line) {
			var sub []Token
			sub = highlightShell(line[restStart:], sub)
			for _, t := range sub {
				t.Start += restStart
				t.End += restStart
				dst = append(dst, t)
			}
		}
		return dst
	}
	return highlightShell(line, dst)
}

func highlightErlang(line string, dst []Token) []Token {
	n := len(line)
	for i := 0; i < n; {
		c := line[i]
		if c == '%' {
			return append(dst, Token{Start: i, End: n, Kind: TokenComment})
		}
		if c == '"' || c == '\'' {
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
			j := i + 1
			for j < n && isIdentPart(line[j]) {
				j++
			}
			word := line[i:j]
			if erlangKeywords[word] {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenKeyword})
			} else if unicode.IsUpper(rune(word[0])) {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenType})
			} else if j < n && line[j] == '(' {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenFunction})
			}
			i = j
			continue
		}
		i++
	}
	return dst
}

func highlightClojure(line string, dst []Token) []Token {
	n := len(line)
	for i := 0; i < n; {
		c := line[i]
		if c == ';' {
			return append(dst, Token{Start: i, End: n, Kind: TokenComment})
		}
		if c == '"' {
			stop := scanQuoted(line, i, '"', true)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenString})
			i = stop
			continue
		}
		if c == ':' && i+1 < n && isIdentStart(line[i+1]) {
			j := i + 1
			for j < n && (isIdentPart(line[j]) || line[j] == '-' || line[j] == '/' || line[j] == '?') {
				j++
			}
			dst = append(dst, Token{Start: i, End: j, Kind: TokenProperty})
			i = j
			continue
		}
		if isASCIIByteDigit(c) {
			stop := scanNumber(line, i)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenNumber})
			i = stop
			continue
		}
		if isIdentStart(c) {
			j := i + 1
			for j < n && (isIdentPart(line[j]) || line[j] == '-' || line[j] == '?' || line[j] == '!') {
				j++
			}
			if clojureKeywords[line[i:j]] {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenKeyword})
			}
			i = j
			continue
		}
		i++
	}
	return dst
}

func highlightMermaid(line string, dst []Token) []Token {
	trimmed := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trimmed)
	if trimmed == "" {
		return dst
	}
	if strings.HasPrefix(trimmed, "%%") {
		return append(dst, Token{Start: lead, End: len(line), Kind: TokenComment})
	}
	n := len(line)
	for i := lead; i < n; {
		for _, arrow := range []string{"-.->", "==>", "->>", "-->>", "-->", "---", "->"} {
			if strings.HasPrefix(line[i:], arrow) {
				dst = append(dst, Token{Start: i, End: i + len(arrow), Kind: TokenKeyword})
				i += len(arrow)
				goto nextChar
			}
		}
		if line[i] == '"' {
			stop := scanQuoted(line, i, '"', true)
			dst = append(dst, Token{Start: i, End: stop, Kind: TokenString})
			i = stop
			continue
		}
		if isIdentStart(line[i]) {
			j := i + 1
			for j < n && (isIdentPart(line[j]) || line[j] == '-') {
				j++
			}
			if mermaidKeywords[line[i:j]] {
				dst = append(dst, Token{Start: i, End: j, Kind: TokenKeyword})
			}
			i = j
			continue
		}
		i++
	nextChar:
	}
	return dst
}

func highlightDiff(line string, dst []Token) []Token {
	switch {
	case strings.HasPrefix(line, "diff --git"), strings.HasPrefix(line, "index "),
		strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"):
		return append(dst, Token{Start: 0, End: len(line), Kind: TokenHeading})
	case strings.HasPrefix(line, "@@"):
		return append(dst, Token{Start: 0, End: len(line), Kind: TokenKeyword})
	case strings.HasPrefix(line, "+"):
		return append(dst, Token{Start: 0, End: len(line), Kind: TokenString})
	case strings.HasPrefix(line, "-"):
		return append(dst, Token{Start: 0, End: len(line), Kind: TokenVariable})
	}
	return dst
}

func highlightCSV(line string, dst []Token) []Token {
	n := len(line)
	col := 0
	for i := 0; i < n; {
		if line[i] == ',' {
			i++
			col++
			continue
		}
		start := i
		inQuote := false
		for i < n {
			c := line[i]
			if c == '"' {
				if inQuote && i+1 < n && line[i+1] == '"' {
					i += 2
					continue
				}
				inQuote = !inQuote
				i++
				continue
			}
			if c == ',' && !inQuote {
				break
			}
			i++
		}
		if i > start {
			kind := TokenString
			switch col % 3 {
			case 0:
				kind = TokenProperty
			case 1:
				kind = TokenString
			case 2:
				kind = TokenNumber
			}
			dst = append(dst, Token{Start: start, End: i, Kind: kind})
		}
	}
	return dst
}

func highlightHTTP(line string, dst []Token) []Token {
	trimmed := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trimmed)
	if trimmed == "" {
		return dst
	}
	if strings.HasPrefix(trimmed, "###") {
		return append(dst, Token{Start: lead, End: len(line), Kind: TokenHeading})
	}
	if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
		return append(dst, Token{Start: lead, End: len(line), Kind: TokenComment})
	}
	// 请求行：GET https://example.com/api HTTP/1.1
	if sp := strings.IndexByte(trimmed, ' '); sp > 0 && httpMethods[strings.ToUpper(trimmed[:sp])] {
		dst = append(dst, Token{Start: lead, End: lead + sp, Kind: TokenKeyword})
		urlStart := lead + sp + 1
		for urlStart < len(line) && line[urlStart] == ' ' {
			urlStart++
		}
		if urlStart < len(line) {
			dst = append(dst, Token{Start: urlStart, End: len(line), Kind: TokenString})
		}
		return dst
	}
	// JSON 请求体片段
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "}") || strings.HasPrefix(trimmed, `"`) {
		return highlightJSON(line, dst)
	}
	// Header: Value
	if colon := strings.IndexByte(trimmed, ':'); colon > 0 && !strings.ContainsAny(trimmed[:colon], " \t") {
		dst = append(dst, Token{Start: lead, End: lead + colon, Kind: TokenProperty})
		valStart := lead + colon + 1
		for valStart < len(line) && (line[valStart] == ' ' || line[valStart] == '\t') {
			valStart++
		}
		if valStart < len(line) {
			dst = append(dst, Token{Start: valStart, End: len(line), Kind: TokenString})
		}
		return dst
	}
	return dst
}
