package vivaadapter

import (
	"github.com/left56/znote/internal/langservice"
	"github.com/vivaui/viva/gfx"
)

// makeTheme 构造克制的 Heynote 开发者风格暗色/亮色主题。
func makeTheme(dark bool) gfx.Theme {
	if dark {
		t := gfx.DarkTheme()
		t.Background = gfx.RGB(20, 22, 26)
		t.Card = gfx.RGB(25, 28, 33)
		t.Popover = gfx.RGB(30, 34, 40)
		t.Border = gfx.RGB(44, 49, 58)
		t.Foreground = gfx.RGB(220, 225, 232)
		t.Muted = gfx.RGB(35, 39, 46)
		t.MutedForeground = gfx.RGB(132, 141, 155)
		t.Accent = gfx.RGB(56, 139, 253)
		t.AccentForeground = gfx.RGB(255, 255, 255)
		t.Selection = gfx.RGBA(56, 139, 253, 0.28)
		t.Ring = gfx.RGB(88, 166, 255)
		return t
	}
	t := gfx.LightTheme()
	t.Background = gfx.RGB(250, 250, 252)
	t.Card = gfx.RGB(242, 243, 246)
	t.Popover = gfx.RGB(255, 255, 255)
	t.Border = gfx.RGB(218, 222, 229)
	t.Foreground = gfx.RGB(34, 39, 46)
	t.Muted = gfx.RGB(233, 236, 242)
	t.MutedForeground = gfx.RGB(108, 117, 129)
	t.Accent = gfx.RGB(9, 105, 218)
	t.AccentForeground = gfx.RGB(255, 255, 255)
	t.Selection = gfx.RGBA(9, 105, 218, 0.18)
	t.Ring = gfx.RGB(9, 105, 218)
	return t
}

// tokenColor 将通用语言词法类别映射到暗/亮主题下的前景色与是否斜体。
func tokenColor(kind langservice.TokenKind, dark bool) (gfx.Color, bool) {
	if dark {
		switch kind {
		case langservice.TokenKeyword:
			return gfx.RGB(198, 120, 221), false
		case langservice.TokenType:
			return gfx.RGB(229, 192, 123), false
		case langservice.TokenString:
			return gfx.RGB(152, 195, 121), false
		case langservice.TokenNumber:
			return gfx.RGB(209, 154, 102), false
		case langservice.TokenComment:
			return gfx.RGB(115, 124, 138), true
		case langservice.TokenProperty:
			return gfx.RGB(121, 192, 255), false
		case langservice.TokenFunction:
			return gfx.RGB(97, 175, 239), false
		case langservice.TokenDelimiter:
			return gfx.RGB(86, 182, 194), false
		case langservice.TokenHeading:
			return gfx.RGB(121, 192, 255), false
		case langservice.TokenVariable:
			return gfx.RGB(224, 108, 117), false
		case langservice.TokenOperator:
			return gfx.RGB(86, 182, 194), false
		default:
			return gfx.RGB(220, 225, 232), false
		}
	}

	switch kind {
	case langservice.TokenKeyword:
		return gfx.RGB(166, 38, 164), false
	case langservice.TokenType:
		return gfx.RGB(152, 104, 1), false
	case langservice.TokenString:
		return gfx.RGB(40, 122, 68), false
	case langservice.TokenNumber:
		return gfx.RGB(178, 86, 10), false
	case langservice.TokenComment:
		return gfx.RGB(130, 138, 150), true
	case langservice.TokenProperty:
		return gfx.RGB(5, 80, 174), false
	case langservice.TokenFunction:
		return gfx.RGB(29, 98, 180), false
	case langservice.TokenDelimiter:
		return gfx.RGB(15, 118, 138), false
	case langservice.TokenHeading:
		return gfx.RGB(5, 80, 174), false
	case langservice.TokenVariable:
		return gfx.RGB(190, 44, 52), false
	case langservice.TokenOperator:
		return gfx.RGB(15, 118, 138), false
	default:
		return gfx.RGB(34, 39, 46), false
	}
}

func activeBlockBarColor(dark bool) gfx.Color {
	if dark {
		return gfx.RGB(88, 166, 255)
	}
	return gfx.RGB(9, 105, 218)
}

func inactiveBlockBarColor(dark bool) gfx.Color {
	if dark {
		return gfx.RGBA(132, 141, 155, 0.14)
	}
	return gfx.RGBA(108, 117, 129, 0.14)
}

func inactiveBlockDimOverlay(dark bool) gfx.Color {
	if dark {
		return gfx.RGBA(10, 12, 16, 0.42)
	}
	return gfx.RGBA(100, 112, 130, 0.12)
}

func blockDividerColor(dark bool, activeEdge bool) gfx.Color {
	if activeEdge {
		if dark {
			return gfx.RGBA(88, 166, 255, 0.72)
		}
		return gfx.RGBA(9, 105, 218, 0.65)
	}
	if dark {
		return gfx.RGBA(132, 141, 155, 0.24)
	}
	return gfx.RGBA(108, 117, 129, 0.24)
}

// mathPillColors 返回 Math Block 行内可点击结果胶囊的背景色与前景色（参考 Heynote 翠绿按钮风格）。
func mathPillColors(dark, active, hovered, pressed, copied bool) (bg, fg gfx.Color) {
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
	if !active && !hovered && !pressed && !copied {
		bg.Alpha *= 0.55
		fg.Alpha *= 0.85
	}
	return bg, fg
}
