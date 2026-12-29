package vivaadapter

import (
	"github.com/left56/znote/internal/langservice"
	"github.com/vivaui/viva/gfx"
)

// makeTheme 构造干净、通透、无贴膜感的 Heynote 开发者风格暗色/亮色主题。
// 邻近块采用纯实色交替背景区分，不对非激活块施加任何半透明遮罩膜。
func makeTheme(dark bool) gfx.Theme {
	if dark {
		t := gfx.DarkTheme()
		t.Background = gfx.RGB(22, 24, 29)
		t.Card = gfx.RGB(27, 30, 36)
		t.Popover = gfx.RGB(32, 36, 44)
		t.Border = gfx.RGB(42, 47, 58)
		t.Input = gfx.RGB(52, 58, 70)
		t.Foreground = gfx.RGB(230, 234, 240)
		t.Muted = gfx.RGB(38, 43, 52)
		t.MutedForeground = gfx.RGB(142, 152, 168)
		t.Accent = gfx.RGB(56, 139, 253)
		t.AccentForeground = gfx.RGB(255, 255, 255)
		t.Selection = gfx.RGBA(56, 139, 253, 0.30)
		t.Ring = gfx.RGB(88, 166, 255)
		return t
	}
	t := gfx.LightTheme()
	t.Background = gfx.RGB(255, 255, 255)
	t.Card = gfx.RGB(246, 248, 251)
	t.Popover = gfx.RGB(255, 255, 255)
	t.Border = gfx.RGB(226, 230, 238)
	t.Input = gfx.RGB(210, 216, 226)
	t.Foreground = gfx.RGB(31, 35, 40)
	t.Muted = gfx.RGB(238, 241, 246)
	t.MutedForeground = gfx.RGB(101, 109, 118)
	t.Accent = gfx.RGB(9, 105, 218)
	t.AccentForeground = gfx.RGB(255, 255, 255)
	t.Selection = gfx.RGBA(9, 105, 218, 0.18)
	t.Ring = gfx.RGB(9, 105, 218)
	return t
}

// blockSurfaceColor 返回第 blockIdx 个块的纯实色背景（按奇偶交替，区分邻近块，无激活/非激活遮罩）。
func blockSurfaceColor(dark bool, blockIdx int) gfx.Color {
	odd := blockIdx%2 == 1
	if dark {
		if odd {
			return gfx.RGB(29, 32, 40)
		}
		return gfx.RGB(22, 24, 29)
	}
	if odd {
		return gfx.RGB(245, 247, 250)
	}
	return gfx.RGB(255, 255, 255)
}

// blockEdgeColor 返回第 blockIdx 个块左侧 4px 装饰色条颜色（按邻近块交替）。
func blockEdgeColor(dark bool, blockIdx int) gfx.Color {
	odd := blockIdx%2 == 1
	if dark {
		if odd {
			return gfx.RGB(63, 125, 112)
		}
		return gfx.RGB(77, 107, 138)
	}
	if odd {
		return gfx.RGB(100, 166, 150)
	}
	return gfx.RGB(124, 152, 182)
}

// blockHairlineColor 返回邻近块之间 1px 分隔线的柔和实色。
func blockHairlineColor(dark bool) gfx.Color {
	if dark {
		return gfx.RGB(48, 54, 66)
	}
	return gfx.RGB(218, 222, 228)
}

// gutterDividerColor 返回块内行号栏右侧 1px 竖分隔线颜色。
func gutterDividerColor(dark bool) gfx.Color {
	if dark {
		return gfx.RGB(44, 49, 60)
	}
	return gfx.RGB(224, 228, 234)
}

// gutterNumberColor 返回块内独立行号文字颜色。
func gutterNumberColor(dark, current bool) gfx.Color {
	if dark {
		if current {
			return gfx.RGB(200, 208, 222)
		}
		return gfx.RGB(108, 118, 134)
	}
	if current {
		return gfx.RGB(60, 68, 78)
	}
	return gfx.RGB(154, 162, 172)
}

// sidebarSurfaceColor 返回左侧文件树栏背景色。
func sidebarSurfaceColor(dark bool) gfx.Color {
	if dark {
		return gfx.RGB(24, 27, 33)
	}
	return gfx.RGB(241, 242, 244)
}

// tabBarSurfaceColor 返回编辑器顶部缓冲区标签条背景色。
func tabBarSurfaceColor(dark bool) gfx.Color {
	if dark {
		return gfx.RGB(20, 22, 27)
	}
	return gfx.RGB(236, 238, 241)
}

// statusBarColors 返回 Heynote 标志性翠绿底部状态栏的配色方案。
func statusBarColors(dark bool) (bg, fg, mutedFg, hoverBg gfx.Color) {
	fg = gfx.RGB(255, 255, 255)
	mutedFg = gfx.RGBA(255, 255, 255, 0.85)
	hoverBg = gfx.RGBA(255, 255, 255, 0.16)
	if dark {
		bg = gfx.RGB(30, 107, 71)
	} else {
		bg = gfx.RGB(56, 178, 115)
	}
	return bg, fg, mutedFg, hoverBg
}

// activeSidebarRowColors 返回侧边栏当前激活缓冲区行的淡绿底与翠绿描边配色。
func activeSidebarRowColors(dark bool) (bg, border, fg gfx.Color) {
	if dark {
		return gfx.RGB(28, 56, 43), gfx.RGB(56, 178, 115), gfx.RGB(236, 242, 248)
	}
	return gfx.RGB(224, 240, 231), gfx.RGB(56, 178, 115), gfx.RGB(31, 35, 40)
}

// tokenColor 将通用语言词法类别映射到暗/亮主题下的前景色与是否斜体。
func tokenColor(kind langservice.TokenKind, dark bool) (gfx.Color, bool) {
	if dark {
		switch kind {
		case langservice.TokenKeyword:
			return gfx.RGB(205, 130, 228), false
		case langservice.TokenType:
			return gfx.RGB(232, 196, 128), false
		case langservice.TokenString:
			return gfx.RGB(156, 204, 124), false
		case langservice.TokenNumber:
			return gfx.RGB(218, 162, 104), false
		case langservice.TokenComment:
			return gfx.RGB(122, 132, 148), true
		case langservice.TokenProperty:
			return gfx.RGB(125, 196, 255), false
		case langservice.TokenFunction:
			return gfx.RGB(104, 182, 248), false
		case langservice.TokenDelimiter:
			return gfx.RGB(88, 188, 200), false
		case langservice.TokenHeading:
			return gfx.RGB(125, 196, 255), false
		case langservice.TokenVariable:
			return gfx.RGB(232, 114, 122), false
		case langservice.TokenOperator:
			return gfx.RGB(88, 188, 200), false
		default:
			return gfx.RGB(230, 234, 240), false
		}
	}

	switch kind {
	case langservice.TokenKeyword:
		return gfx.RGB(162, 34, 160), false
	case langservice.TokenType:
		return gfx.RGB(148, 98, 0), false
	case langservice.TokenString:
		return gfx.RGB(32, 118, 62), false
	case langservice.TokenNumber:
		return gfx.RGB(174, 82, 8), false
	case langservice.TokenComment:
		return gfx.RGB(120, 128, 140), true
	case langservice.TokenProperty:
		return gfx.RGB(5, 80, 174), false
	case langservice.TokenFunction:
		return gfx.RGB(24, 94, 176), false
	case langservice.TokenDelimiter:
		return gfx.RGB(14, 116, 136), false
	case langservice.TokenHeading:
		return gfx.RGB(5, 80, 174), false
	case langservice.TokenVariable:
		return gfx.RGB(186, 40, 48), false
	case langservice.TokenOperator:
		return gfx.RGB(14, 116, 136), false
	default:
		return gfx.RGB(31, 35, 40), false
	}
}

// mathPillColors 返回 Math Block 行内可点击结果胶囊的背景色与前景色（参考 Heynote 翠绿按钮风格）。
func mathPillColors(dark, hovered, pressed, copied bool) (bg, fg gfx.Color) {
	fg = gfx.RGB(255, 255, 255)
	switch {
	case copied:
		bg = gfx.RGB(22, 163, 74)
	case pressed:
		bg = gfx.RGB(36, 134, 80)
	case hovered:
		bg = gfx.RGB(66, 196, 124)
	case dark:
		bg = gfx.RGB(53, 181, 110)
	default:
		bg = gfx.RGB(45, 164, 99)
	}
	return bg, fg
}
