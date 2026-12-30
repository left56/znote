// Package mathblock 实现类似 Heynote 的纯 Go Math Block 逐行求值引擎。
// 支持四则运算、乘方、取模、变量（含中文）、百分比、分段 sum/avg、常用函数与单位换算。
// 本包不得依赖 github.com/vivaui/viva。
package mathblock

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// LineResult 表示 Math Block 中单行的求值结果。
type LineResult struct {
	// LineIndex 是相对于块正文的零基行号。
	LineIndex int
	// HasValue 表示该行是否产生了可展示的计算结果。
	HasValue bool
	// Value 是计算结果的浮点值（HasValue 为 true 时有效）。
	Value float64
	// Unit 是单位换算后的目标单位后缀（可能为空）。
	Unit string
	// Formatted 是用于编辑器右侧展示的格式化字符串（如 "1,280" 或 "2.5 km"）。
	Formatted string
}

// EvaluateBlock 按行解析并求值整个 Math Block 正文。
// 空行会开启新的分段汇总（sum/total/avg 只统计当前分段内的结果）；注释与普通说明文字静默跳过。
func EvaluateBlock(content string) []LineResult {
	lines := strings.Split(content, "\n")
	results := make([]LineResult, len(lines))
	vars := map[string]float64{
		"pi": math.Pi,
		"e":  math.E,
	}
	varUnits := make(map[string]string)
	var segment []float64
	hasPrev := false
	prevVal := 0.0

	for i, raw := range lines {
		results[i].LineIndex = i
		line := strings.TrimSpace(raw)
		if line == "" {
			segment = segment[:0]
			continue
		}
		if strings.HasPrefix(line, "//") || strings.HasPrefix(line, "#") {
			continue
		}
		// 去除行尾注释
		line = stripInlineComment(line)
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 检查是否为变量赋值：<ident> = <expr>
		varName := ""
		expr := line
		if name, rhs, ok := splitAssignment(line); ok {
			varName = name
			expr = rhs
		}

		val, unit, ok := evalLine(expr, vars, varUnits, segment, prevVal, hasPrev)
		if !ok || math.IsNaN(val) || math.IsInf(val, 0) {
			continue
		}

		if varName != "" {
			vars[varName] = val
			if unit != "" {
				varUnits[varName] = unit
			} else {
				delete(varUnits, varName)
			}
		}
		hasPrev = true
		prevVal = val
		segment = append(segment, val)

		results[i].HasValue = true
		results[i].Value = val
		results[i].Unit = unit
		results[i].Formatted = formatResult(val, unit)
	}
	return results
}

func stripInlineComment(line string) string {
	if idx := strings.Index(line, "//"); idx >= 0 {
		return line[:idx]
	}
	if idx := strings.IndexByte(line, '#'); idx >= 0 {
		return line[:idx]
	}
	return line
}

func splitAssignment(line string) (name, rhs string, ok bool) {
	eq := strings.IndexByte(line, '=')
	if eq <= 0 {
		return "", "", false
	}
	// 排除 ==、<=、>=、!=
	if eq+1 < len(line) && line[eq+1] == '=' {
		return "", "", false
	}
	if line[eq-1] == '<' || line[eq-1] == '>' || line[eq-1] == '!' {
		return "", "", false
	}
	left := strings.TrimSpace(line[:eq])
	right := strings.TrimSpace(line[eq+1:])
	if left == "" || right == "" || !isValidIdent(left) {
		return "", "", false
	}
	return left, right, true
}

func isValidIdent(s string) bool {
	for i, r := range s {
		if i == 0 {
			if !(r == '_' || unicode.IsLetter(r)) {
				return false
			}
		} else {
			if !(r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)) {
				return false
			}
		}
	}
	return true
}

func evalLine(expr string, vars map[string]float64, varUnits map[string]string, segment []float64, prev float64, hasPrev bool) (float64, string, bool) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return 0, "", false
	}

	lower := strings.ToLower(expr)
	switch lower {
	case "sum", "total":
		if len(segment) == 0 {
			return 0, "", false
		}
		sum := 0.0
		for _, v := range segment {
			sum += v
		}
		return sum, "", true
	case "avg", "average":
		if len(segment) == 0 {
			return 0, "", false
		}
		sum := 0.0
		for _, v := range segment {
			sum += v
		}
		return sum / float64(len(segment)), "", true
	case "median":
		if len(segment) == 0 {
			return 0, "", false
		}
		sorted := make([]float64, len(segment))
		copy(sorted, segment)
		for i := 1; i < len(sorted); i++ {
			k := sorted[i]
			j := i - 1
			for j >= 0 && sorted[j] > k {
				sorted[j+1] = sorted[j]
				j--
			}
			sorted[j+1] = k
		}
		mid := len(sorted) / 2
		if len(sorted)%2 == 1 {
			return sorted[mid], "", true
		}
		return (sorted[mid-1] + sorted[mid]) / 2, "", true
	}

	// 支持 "20% of 150"
	if pct, base, ok := parsePercentOf(expr, vars, prev, hasPrev); ok {
		return base * (pct / 100.0), "", true
	}

	// 支持单位换算："<expr> <srcUnit> in <dstUnit>" 或 "<expr> <srcUnit> to <dstUnit>"
	if lhs, srcUnit, dstUnit, ok := splitUnitConversion(expr); ok {
		val, _, okEval := evalExpr(lhs, vars, nil, prev, hasPrev)
		if !okEval {
			return 0, "", false
		}
		converted, normUnit, okConv := convertUnit(val, srcUnit, dstUnit)
		if !okConv {
			return 0, "", false
		}
		return converted, normUnit, true
	}

	// 普通数学表达式（内建支持 "150 + 20%" / "150 - 15%"，以及带单位变量的标量乘除延续）
	return evalExpr(expr, vars, varUnits, prev, hasPrev)
}

func parsePercentOf(expr string, vars map[string]float64, prev float64, hasPrev bool) (pct, base float64, ok bool) {
	lower := strings.ToLower(expr)
	idx := strings.Index(lower, "% of ")
	if idx <= 0 {
		return 0, 0, false
	}
	lhs := strings.TrimSpace(expr[:idx])
	rhs := strings.TrimSpace(expr[idx+5:])
	p, _, ok1 := evalExpr(lhs, vars, nil, prev, hasPrev)
	b, _, ok2 := evalExpr(rhs, vars, nil, prev, hasPrev)
	if !ok1 || !ok2 {
		return 0, 0, false
	}
	return p, b, true
}

func splitUnitConversion(expr string) (lhs, srcUnit, dstUnit string, ok bool) {
	lower := strings.ToLower(expr)
	sepIdx := -1
	sepLen := 0
	for _, sep := range []string{" in ", " to "} {
		if idx := strings.LastIndex(lower, sep); idx > 0 {
			sepIdx = idx
			sepLen = len(sep)
			break
		}
	}
	if sepIdx < 0 {
		return "", "", "", false
	}
	before := strings.TrimSpace(expr[:sepIdx])
	dstUnit = strings.TrimSpace(expr[sepIdx+sepLen:])
	if before == "" || dstUnit == "" || strings.ContainsAny(dstUnit, " \t") {
		return "", "", "", false
	}
	// 从 before 末尾切出源单位（如 "2.5 km" -> "2.5", "km"；"100m2" -> "100", "m2"）
	unitStart := len(before)
	for unitStart > 0 {
		r, size := utf8.DecodeLastRuneInString(before[:unitStart])
		if unicode.IsLetter(r) || r == '°' {
			unitStart -= size
		} else if (r == '2' || r == '3') && unitStart-size > 0 {
			prev, _ := utf8.DecodeLastRuneInString(before[:unitStart-size])
			if unicode.IsLetter(prev) {
				unitStart -= size
			} else {
				break
			}
		} else {
			break
		}
	}
	if unitStart == len(before) || unitStart == 0 {
		return "", "", "", false
	}
	srcUnit = strings.TrimSpace(before[unitStart:])
	lhs = strings.TrimSpace(before[:unitStart])
	if lhs == "" || srcUnit == "" {
		return "", "", "", false
	}
	return lhs, srcUnit, dstUnit, true
}

type unitGroup struct {
	factors map[string]float64 // 相对于组内基准单位的倍率
}

var unitGroups = []unitGroup{
	// 长度（基准: m）
	{factors: map[string]float64{
		"mm": 0.001, "cm": 0.01, "m": 1, "meter": 1, "meters": 1, "km": 1000,
		"in": 0.0254, "inch": 0.0254, "inches": 0.0254,
		"ft": 0.3048, "foot": 0.3048, "feet": 0.3048,
		"yd": 0.9144, "mi": 1609.344, "mile": 1609.344, "miles": 1609.344,
	}},
	// 重量（基准: g）
	{factors: map[string]float64{
		"mg": 0.001, "g": 1, "kg": 1000, "t": 1e6,
		"oz": 28.349523125, "lb": 453.59237,
	}},
	// 数据存储（二进制 1024，基准: b）
	{factors: map[string]float64{
		"b": 1, "byte": 1, "bytes": 1,
		"kb": 1024, "mb": 1024 * 1024, "gb": 1024 * 1024 * 1024, "tb": 1024 * 1024 * 1024 * 1024,
	}},
	// 时间（基准: s）
	{factors: map[string]float64{
		"ms": 0.001, "s": 1, "sec": 1, "second": 1, "seconds": 1,
		"min": 60, "minute": 60, "minutes": 60,
		"h": 3600, "hr": 3600, "hour": 3600, "hours": 3600,
		"d": 86400, "day": 86400, "days": 86400,
		"week": 604800, "weeks": 604800,
	}},
	// 体积（基准: l）
	{factors: map[string]float64{
		"ml": 0.001, "l": 1, "liter": 1, "liters": 1,
		"floz": 0.0295735296, "cup": 0.2365882365, "cups": 0.2365882365,
		"pt": 0.473176473, "pint": 0.473176473, "pints": 0.473176473,
		"qt": 0.946352946, "quart": 0.946352946, "quarts": 0.946352946,
		"gal": 3.785411784, "gallon": 3.785411784, "gallons": 3.785411784,
	}},
	// 面积（基准: m2）
	{factors: map[string]float64{
		"mm2": 1e-6, "cm2": 1e-4, "m2": 1, "km2": 1e6,
		"ft2": 0.09290304, "yd2": 0.83612736,
		"acre": 4046.8564224, "acres": 4046.8564224,
		"ha": 10000, "hectare": 10000, "hectares": 10000,
	}},
	// 速度（基准: mps）
	{factors: map[string]float64{
		"mps": 1, "kmh": 1.0 / 3.6, "kph": 1.0 / 3.6,
		"mph": 0.44704, "knot": 0.5144444444, "knots": 0.5144444444,
	}},
}

// currencyToUSD 是离线内置参考汇率表（相对于 USD 的近似汇率，无网络依赖）。
// 如需实时汇率，用户可后续在应用设置中接入外部数据源。
var currencyToUSD = map[string]float64{
	"usd": 1.0,
	"eur": 1.08,
	"cny": 1.0 / 7.25,
	"rmb": 1.0 / 7.25,
	"jpy": 1.0 / 155.0,
	"gbp": 1.27,
	"hkd": 1.0 / 7.80,
	"twd": 1.0 / 32.5,
	"krw": 1.0 / 1380.0,
	"aud": 0.66,
	"cad": 0.72,
	"chf": 1.13,
	"sgd": 0.74,
	"inr": 1.0 / 84.0,
	"sek": 1.0 / 10.6,
	"nok": 1.0 / 10.9,
	"btc": 95000.0,
	"eth": 3400.0,
}

func normalizeCurrencyCode(code string) string {
	lower := strings.ToLower(code)
	if lower == "rmb" {
		return "CNY"
	}
	return strings.ToUpper(lower)
}

func convertUnit(val float64, src, dst string) (float64, string, bool) {
	s := strings.ToLower(strings.TrimPrefix(src, "°"))
	d := strings.ToLower(strings.TrimPrefix(dst, "°"))
	if sf, ok1 := currencyToUSD[s]; ok1 {
		if df, ok2 := currencyToUSD[d]; ok2 {
			return val * sf / df, normalizeCurrencyCode(d), true
		}
	}
	if s == d {
		return val, d, true
	}
	// 温度换算单独处理
	if (s == "c" || s == "f" || s == "k") && (d == "c" || d == "f" || d == "k") {
		var c float64
		switch s {
		case "c":
			c = val
		case "f":
			c = (val - 32) * 5 / 9
		case "k":
			c = val - 273.15
		}
		var out float64
		switch d {
		case "c":
			out = c
		case "f":
			out = c*9/5 + 32
		case "k":
			out = c + 273.15
		}
		return out, "°" + strings.ToUpper(d), true
	}
	for _, g := range unitGroups {
		sf, ok1 := g.factors[s]
		df, ok2 := g.factors[d]
		if ok1 && ok2 {
			return val * sf / df, dst, true
		}
	}
	return 0, "", false
}

// 词法单元类型
type tokKind uint8

const (
	tokEOF tokKind = iota
	tokNum
	tokIdent
	tokPlus
	tokMinus
	tokMul
	tokDiv
	tokMod
	tokPow
	tokPercent
	tokLParen
	tokRParen
	tokComma
)

type token struct {
	kind tokKind
	num  float64
	text string
}

type parser struct {
	tokens   []token
	pos      int
	vars     map[string]float64
	varUnits map[string]string
	prev     float64
	hasPrev  bool
	ok       bool
}

func evalExpr(src string, vars map[string]float64, varUnits map[string]string, prev float64, hasPrev bool) (float64, string, bool) {
	toks, ok := tokenize(src)
	if !ok || len(toks) == 0 {
		return 0, "", false
	}
	p := &parser{
		tokens:   toks,
		vars:     vars,
		varUnits: varUnits,
		prev:     prev,
		hasPrev:  hasPrev,
		ok:       true,
	}
	val, _ := p.parseAddSub()
	if !p.ok || p.peek().kind != tokEOF {
		return 0, "", false
	}
	unit := inferScalarUnit(toks, varUnits)
	return val, unit, true
}

// inferScalarUnit 仅在单变量引用或「带单位变量与纯标量乘除」（如 time * 2 / 2 * time）时延续单位。
func inferScalarUnit(toks []token, varUnits map[string]string) string {
	if len(varUnits) == 0 || len(toks) == 0 {
		return ""
	}
	lookup := func(name string) string {
		if u, ok := varUnits[name]; ok {
			return u
		}
		if u, ok := varUnits[strings.ToLower(name)]; ok {
			return u
		}
		return ""
	}
	if len(toks) == 1 && toks[0].kind == tokIdent {
		return lookup(toks[0].text)
	}
	if len(toks) == 3 && (toks[1].kind == tokMul || toks[1].kind == tokDiv) {
		if toks[0].kind == tokIdent && toks[2].kind == tokNum {
			return lookup(toks[0].text)
		}
		if toks[1].kind == tokMul && toks[0].kind == tokNum && toks[2].kind == tokIdent {
			return lookup(toks[2].text)
		}
	}
	return ""
}

func tokenize(src string) ([]token, bool) {
	var out []token
	for i := 0; i < len(src); {
		r, size := utf8.DecodeRuneInString(src[i:])
		if unicode.IsSpace(r) {
			i += size
			continue
		}
		switch r {
		case '+':
			out = append(out, token{kind: tokPlus})
			i += size
		case '-':
			out = append(out, token{kind: tokMinus})
			i += size
		case '*', '×':
			out = append(out, token{kind: tokMul})
			i += size
		case '/', '÷':
			out = append(out, token{kind: tokDiv})
			i += size
		case '%':
			out = append(out, token{kind: tokPercent})
			i += size
		case '^':
			out = append(out, token{kind: tokPow})
			i += size
		case '(':
			out = append(out, token{kind: tokLParen})
			i += size
		case ')':
			out = append(out, token{kind: tokRParen})
			i += size
		case ',':
			out = append(out, token{kind: tokComma})
			i += size
		case '$', '¥', '€', '£':
			// 容忍货币前缀符号
			i += size
		default:
			if unicode.IsDigit(r) || (r == '.' && i+1 < len(src) && src[i+1] >= '0' && src[i+1] <= '9') {
				start := i
				for i < len(src) {
					c := src[i]
					if (c >= '0' && c <= '9') || c == '.' || c == '_' {
						i++
						continue
					}
					break
				}
				cleaned := strings.ReplaceAll(src[start:i], "_", "")
				v, err := strconv.ParseFloat(cleaned, 64)
				if err != nil {
					return nil, false
				}
				out = append(out, token{kind: tokNum, num: v})
			} else if r == '_' || unicode.IsLetter(r) {
				start := i
				for i < len(src) {
					rr, sz := utf8.DecodeRuneInString(src[i:])
					if rr == '_' || unicode.IsLetter(rr) || unicode.IsDigit(rr) {
						i += sz
					} else {
						break
					}
				}
				word := src[start:i]
				if strings.ToLower(word) == "mod" {
					out = append(out, token{kind: tokMod})
				} else {
					out = append(out, token{kind: tokIdent, text: word})
				}
			} else {
				return nil, false
			}
		}
	}
	return out, true
}

func (p *parser) peek() token {
	if p.pos >= len(p.tokens) {
		return token{kind: tokEOF}
	}
	return p.tokens[p.pos]
}

func (p *parser) next() token {
	t := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return t
}

func (p *parser) parseAddSub() (float64, bool) {
	left, _ := p.parseMulDiv()
	for p.ok {
		op := p.peek().kind
		if op != tokPlus && op != tokMinus {
			break
		}
		p.next()
		right, isPercent := p.parseMulDiv()
		if isPercent {
			// 支持 "150 + 20%" 与 "150 - 15%"
			right = left * right
		}
		if op == tokPlus {
			left += right
		} else {
			left -= right
		}
	}
	return left, false
}

func (p *parser) parseMulDiv() (float64, bool) {
	left, leftPct := p.parsePower()
	for p.ok {
		op := p.peek().kind
		if op != tokMul && op != tokDiv && op != tokMod {
			break
		}
		p.next()
		right, _ := p.parsePower()
		switch op {
		case tokMul:
			left *= right
		case tokDiv:
			if right == 0 {
				p.ok = false
				return 0, false
			}
			left /= right
		case tokMod:
			if right == 0 {
				p.ok = false
				return 0, false
			}
			left = math.Mod(left, right)
		}
		leftPct = false
	}
	return left, leftPct
}

func (p *parser) parsePower() (float64, bool) {
	base, isPct := p.parseUnary()
	if p.ok && p.peek().kind == tokPow {
		p.next()
		exp, _ := p.parsePower()
		return math.Pow(base, exp), false
	}
	return base, isPct
}

func (p *parser) parseUnary() (float64, bool) {
	switch p.peek().kind {
	case tokPlus:
		p.next()
		return p.parseUnary()
	case tokMinus:
		p.next()
		v, isPct := p.parseUnary()
		return -v, isPct
	}
	val := p.parsePrimary()
	isPct := false
	if p.ok && p.peek().kind == tokPercent {
		p.next()
		val /= 100.0
		isPct = true
	}
	return val, isPct
}

func (p *parser) parsePrimary() float64 {
	t := p.next()
	switch t.kind {
	case tokNum:
		return t.num
	case tokLParen:
		v, _ := p.parseAddSub()
		if p.next().kind != tokRParen {
			p.ok = false
		}
		return v
	case tokIdent:
		lower := strings.ToLower(t.text)
		// 函数调用
		if p.peek().kind == tokLParen {
			p.next()
			var args []float64
			if p.peek().kind != tokRParen {
				for p.ok {
					v, _ := p.parseAddSub()
					args = append(args, v)
					if p.peek().kind == tokComma {
						p.next()
						continue
					}
					break
				}
			}
			if p.next().kind != tokRParen {
				p.ok = false
				return 0
			}
			res, ok := callBuiltin(lower, args)
			if !ok {
				p.ok = false
				return 0
			}
			return res
		}
		if (lower == "prev" || lower == "ans") && p.hasPrev {
			return p.prev
		}
		if v, ok := p.vars[t.text]; ok {
			return v
		}
		if v, ok := p.vars[lower]; ok {
			return v
		}
		p.ok = false
		return 0
	default:
		p.ok = false
		return 0
	}
}

func callBuiltin(name string, args []float64) (float64, bool) {
	switch name {
	case "sqrt":
		if len(args) != 1 || args[0] < 0 {
			return 0, false
		}
		return math.Sqrt(args[0]), true
	case "abs":
		if len(args) != 1 {
			return 0, false
		}
		return math.Abs(args[0]), true
	case "round":
		if len(args) != 1 {
			return 0, false
		}
		return math.Round(args[0]), true
	case "floor":
		if len(args) != 1 {
			return 0, false
		}
		return math.Floor(args[0]), true
	case "ceil":
		if len(args) != 1 {
			return 0, false
		}
		return math.Ceil(args[0]), true
	case "sin":
		if len(args) != 1 {
			return 0, false
		}
		return math.Sin(args[0]), true
	case "cos":
		if len(args) != 1 {
			return 0, false
		}
		return math.Cos(args[0]), true
	case "tan":
		if len(args) != 1 {
			return 0, false
		}
		return math.Tan(args[0]), true
	case "ln":
		if len(args) != 1 || args[0] <= 0 {
			return 0, false
		}
		return math.Log(args[0]), true
	case "log", "log10":
		if len(args) != 1 || args[0] <= 0 {
			return 0, false
		}
		return math.Log10(args[0]), true
	case "log2":
		if len(args) != 1 || args[0] <= 0 {
			return 0, false
		}
		return math.Log2(args[0]), true
	case "exp":
		if len(args) != 1 {
			return 0, false
		}
		return math.Exp(args[0]), true
	case "sign":
		if len(args) != 1 {
			return 0, false
		}
		switch {
		case args[0] > 0:
			return 1, true
		case args[0] < 0:
			return -1, true
		default:
			return 0, true
		}
	case "trunc":
		if len(args) != 1 {
			return 0, false
		}
		return math.Trunc(args[0]), true
	case "deg":
		if len(args) != 1 {
			return 0, false
		}
		return args[0] * 180 / math.Pi, true
	case "rad":
		if len(args) != 1 {
			return 0, false
		}
		return args[0] * math.Pi / 180, true
	case "pow":
		if len(args) != 2 {
			return 0, false
		}
		return math.Pow(args[0], args[1]), true
	case "min":
		if len(args) == 0 {
			return 0, false
		}
		m := args[0]
		for _, v := range args[1:] {
			if v < m {
				m = v
			}
		}
		return m, true
	case "max":
		if len(args) == 0 {
			return 0, false
		}
		m := args[0]
		for _, v := range args[1:] {
			if v > m {
				m = v
			}
		}
		return m, true
	default:
		return 0, false
	}
}

func formatResult(val float64, unit string) string {
	// 消除极小浮点尾差
	rounded := math.Round(val*1e6) / 1e6
	if math.Abs(rounded) < 1e-9 {
		rounded = 0
	}
	var numStr string
	if rounded == math.Trunc(rounded) && math.Abs(rounded) < 1e15 {
		numStr = formatWithCommas(strconv.FormatInt(int64(rounded), 10))
	} else {
		raw := strconv.FormatFloat(rounded, 'f', 4, 64)
		raw = strings.TrimRight(raw, "0")
		raw = strings.TrimRight(raw, ".")
		parts := strings.SplitN(raw, ".", 2)
		numStr = formatWithCommas(parts[0])
		if len(parts) == 2 {
			numStr += "." + parts[1]
		}
	}
	if unit != "" {
		return numStr + " " + unit
	}
	return numStr
}

func formatWithCommas(intStr string) string {
	neg := strings.HasPrefix(intStr, "-")
	if neg {
		intStr = intStr[1:]
	}
	n := len(intStr)
	if n <= 3 {
		if neg {
			return "-" + intStr
		}
		return intStr
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	rem := n % 3
	if rem > 0 {
		b.WriteString(intStr[:rem])
	}
	for i := rem; i < n; i += 3 {
		if b.Len() > 0 && !(neg && b.Len() == 1) {
			b.WriteByte(',')
		}
		b.WriteString(intStr[i : i+3])
	}
	return b.String()
}

// Unused helper guard for formatting error diagnostics if needed later.
var _ = fmt.Sprintf
