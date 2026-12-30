package vivaadapter

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/left56/znote/internal/blockengine"
	"github.com/vivaui/viva/gfx"
)

// ColorSwatchInfo 描述最近一帧渲染出的行内颜色预览色块（供测试与交互断言）。
type ColorSwatchInfo struct {
	DocLine int
	Text    string
	Color   gfx.Color
	Rect    gfx.Rect
}

type colorSwatchHit struct {
	id      gfx.ID
	docLine int
	text    string
	color   gfx.Color
	rect    gfx.Rect
}

type lineColorMatch struct {
	raw   string
	color gfx.Color
}

// supportsColorPreview 判断指定块语言是否启用 Heynote 风格的行内颜色预览色块。
func supportsColorPreview(lang string) bool {
	switch blockengine.NormalizeLanguage(lang) {
	case blockengine.LangMath, blockengine.LangDiff, blockengine.LangCSV:
		return false
	default:
		return true
	}
}

// extractLineColors 从单行文本中扫描最多 4 个合法 CSS/Hex/RGB/HSL 颜色字面量。
func extractLineColors(line string) []lineColorMatch {
	if !strings.ContainsAny(line, "#rRhH") {
		return nil
	}
	var out []lineColorMatch
	n := len(line)
	for i := 0; i < n && len(out) < 4; i++ {
		c := line[i]
		// 1. Hex 颜色：#RGB / #RGBA / #RRGGBB / #RRGGBBAA
		if c == '#' {
			if i > 0 && isColorIdentPrev(line[i-1]) {
				continue
			}
			j := i + 1
			for j < n && isHexDigit(line[j]) {
				j++
			}
			digits := j - (i + 1)
			if (digits == 3 || digits == 4 || digits == 6 || digits == 8) && (j == n || !isColorIdentNext(line[j])) {
				if col, ok := parseHexColor(line[i+1 : j]); ok {
					out = append(out, lineColorMatch{raw: line[i:j], color: col})
					i = j - 1
					continue
				}
			}
		}
		// 2. 函数颜色：rgb() / rgba() / hsl() / hsla()
		if (c == 'r' || c == 'R' || c == 'h' || c == 'H') && (i == 0 || !isColorIdentPrev(line[i-1])) {
			lowerRest := strings.ToLower(line[i:])
			var fn string
			switch {
			case strings.HasPrefix(lowerRest, "rgba("):
				fn = "rgba"
			case strings.HasPrefix(lowerRest, "rgb("):
				fn = "rgb"
			case strings.HasPrefix(lowerRest, "hsla("):
				fn = "hsla"
			case strings.HasPrefix(lowerRest, "hsl("):
				fn = "hsl"
			}
			if fn != "" {
				startArgs := i + len(fn) + 1
				endRel := strings.IndexByte(line[startArgs:], ')')
				if endRel > 0 {
					end := startArgs + endRel
					args := line[startArgs:end]
					var col gfx.Color
					var ok bool
					if fn == "rgb" || fn == "rgba" {
						col, ok = parseRGBColor(args)
					} else {
						col, ok = parseHSLColor(args)
					}
					if ok {
						out = append(out, lineColorMatch{raw: line[i : end+1], color: col})
						i = end
						continue
					}
				}
			}
		}
	}
	return out
}

func isColorIdentPrev(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_' || b == '/'
}

func isColorIdentNext(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func hexVal(b byte) uint8 {
	switch {
	case b >= '0' && b <= '9':
		return b - '0'
	case b >= 'a' && b <= 'f':
		return 10 + (b - 'a')
	case b >= 'A' && b <= 'F':
		return 10 + (b - 'A')
	default:
		return 0
	}
}

func parseHexColor(hex string) (gfx.Color, bool) {
	switch len(hex) {
	case 3:
		r := hexVal(hex[0]) * 17
		g := hexVal(hex[1]) * 17
		b := hexVal(hex[2]) * 17
		return gfx.RGB(r, g, b), true
	case 4:
		r := hexVal(hex[0]) * 17
		g := hexVal(hex[1]) * 17
		b := hexVal(hex[2]) * 17
		a := float32(hexVal(hex[3])*17) / 255.0
		return gfx.RGBA(r, g, b, a), true
	case 6:
		r := hexVal(hex[0])*16 + hexVal(hex[1])
		g := hexVal(hex[2])*16 + hexVal(hex[3])
		b := hexVal(hex[4])*16 + hexVal(hex[5])
		return gfx.RGB(r, g, b), true
	case 8:
		r := hexVal(hex[0])*16 + hexVal(hex[1])
		g := hexVal(hex[2])*16 + hexVal(hex[3])
		b := hexVal(hex[4])*16 + hexVal(hex[5])
		a := float32(hexVal(hex[6])*16+hexVal(hex[7])) / 255.0
		return gfx.RGBA(r, g, b, a), true
	default:
		return gfx.Color{}, false
	}
}

func parseRGBColor(args string) (gfx.Color, bool) {
	parts := strings.Split(args, ",")
	if len(parts) != 3 && len(parts) != 4 {
		return gfx.Color{}, false
	}
	r, ok1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	g, ok2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	b, ok3 := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	if ok1 != nil || ok2 != nil || ok3 != nil {
		return gfx.Color{}, false
	}
	if r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 {
		return gfx.Color{}, false
	}
	a := 1.0
	if len(parts) == 4 {
		av, err := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
		if err != nil || av < 0 || av > 1 {
			return gfx.Color{}, false
		}
		a = av
	}
	return gfx.RGBA(uint8(math.Round(r)), uint8(math.Round(g)), uint8(math.Round(b)), float32(a)), true
}

func parseHSLColor(args string) (gfx.Color, bool) {
	parts := strings.Split(args, ",")
	if len(parts) != 3 && len(parts) != 4 {
		return gfx.Color{}, false
	}
	hStr := strings.TrimSuffix(strings.TrimSpace(parts[0]), "deg")
	sStr := strings.TrimSpace(parts[1])
	lStr := strings.TrimSpace(parts[2])
	if !strings.HasSuffix(sStr, "%") || !strings.HasSuffix(lStr, "%") {
		return gfx.Color{}, false
	}
	h, err1 := strconv.ParseFloat(hStr, 64)
	s, err2 := strconv.ParseFloat(strings.TrimSuffix(sStr, "%"), 64)
	l, err3 := strconv.ParseFloat(strings.TrimSuffix(lStr, "%"), 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return gfx.Color{}, false
	}
	if s < 0 || s > 100 || l < 0 || l > 100 {
		return gfx.Color{}, false
	}
	a := 1.0
	if len(parts) == 4 {
		av, err := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
		if err != nil || av < 0 || av > 1 {
			return gfx.Color{}, false
		}
		a = av
	}
	r, g, b := hslToRGB(h, s/100.0, l/100.0)
	return gfx.RGBA(r, g, b, float32(a)), true
}

func hslToRGB(h, s, l float64) (uint8, uint8, uint8) {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60.0, 2)-1))
	m := l - c/2
	var r1, g1, b1 float64
	switch {
	case h < 60:
		r1, g1, b1 = c, x, 0
	case h < 120:
		r1, g1, b1 = x, c, 0
	case h < 180:
		r1, g1, b1 = 0, c, x
	case h < 240:
		r1, g1, b1 = 0, x, c
	case h < 300:
		r1, g1, b1 = x, 0, c
	default:
		r1, g1, b1 = c, 0, x
	}
	return uint8(math.Round((r1 + m) * 255)), uint8(math.Round((g1 + m) * 255)), uint8(math.Round((b1 + m) * 255))
}

// ColorSwatches 返回最近一帧渲染出的行内颜色预览色块列表。
func (a *App) ColorSwatches() []ColorSwatchInfo {
	out := make([]ColorSwatchInfo, len(a.colorSwatches))
	for i, s := range a.colorSwatches {
		out[i] = ColorSwatchInfo{
			DocLine: s.docLine,
			Text:    s.text,
			Color:   s.color,
			Rect:    s.rect,
		}
	}
	return out
}

func (a *App) copyColorSwatch(sw colorSwatchHit) {
	if a.clipboardWrite != nil {
		if err := a.clipboardWrite(sw.text); err != nil {
			a.statusNotice = "复制颜色失败: " + err.Error()
			return
		}
	}
	a.copiedColorText = sw.text
	a.copiedColorAt = time.Now()
	a.statusNotice = "已复制颜色值: " + sw.text
}

func (a *App) drawLineColorSwatches(
	canvas *gfx.Canvas,
	parts gfx.Scope,
	docLine int,
	matches []lineColorMatch,
	lineEndX, yRow, contentX, rightEdge, lineHeight float32,
	now time.Time,
) {
	const swSize = float32(12)
	const swGap = float32(6)
	x := lineEndX + 10
	y := yRow + (lineHeight-swSize)/2
	borderCol := blockHairlineColor(a.darkTheme)
	for mi, m := range matches {
		if x+swSize > rightEdge {
			break
		}
		rect := gfx.Rect{X: x, Y: y, Width: swSize, Height: swSize}
		var id gfx.ID
		if !parts.IsZero() {
			id = parts.At(3_000_000 + docLine*8 + mi)
		}
		copied := a.copiedColorText == m.raw && now.Sub(a.copiedColorAt) < 1200*time.Millisecond
		stroke := borderCol
		if copied {
			stroke = a.theme.Accent
		} else if canvas.StateOf(id).Hovered {
			stroke = a.theme.Foreground
		}
		canvas.RoundedBorder(rect, 3, 1, stroke, m.color)
		if !id.IsZero() {
			canvas.HitWithOptions(id, rect, "复制颜色 "+m.raw, gfx.HitOptions{
				Role:      gfx.RoleButton,
				Cursor:    gfx.PointerCursorHand,
				SkipFocus: true,
			})
		}
		hit := colorSwatchHit{id: id, docLine: docLine, text: m.raw, color: m.color, rect: rect}
		a.colorSwatches = append(a.colorSwatches, hit)
		if !id.IsZero() {
			a.colorSwatchByID[id] = hit
		}
		x += swSize + swGap
	}
}
