package vivaadapter

import (
	"github.com/left56/znote/internal/langservice"
	"github.com/vivaui/viva/gfx"
)

// makeTheme 构造统一、低饱和、护眼耐看的 Heynote 松绿 / 翠绿色系明暗主题。
// 邻近块采用纯实色交替背景区分，彻底告别冷蓝灰与突兀蓝色强调色。
func makeTheme(dark bool) gfx.Theme {
	if dark {
		t := gfx.DarkTheme()
		t.Background = gfx.RGB(22, 27, 24)
		t.Foreground = gfx.RGB(220, 229, 223)
		t.Card = gfx.RGB(27, 33, 30)
		t.CardForeground = gfx.RGB(220, 229, 223)
		t.CardElevated = gfx.RGB(33, 41, 37)
		t.Popover = gfx.RGB(30, 37, 33)
		t.PopoverForeground = gfx.RGB(220, 229, 223)
		t.Muted = gfx.RGB(37, 46, 41)
		t.MutedForeground = gfx.RGB(135, 152, 143)
		t.Border = gfx.RGB(64, 78, 70)
		t.Hover = gfx.RGB(42, 53, 47)
		t.Input = gfx.RGB(53, 66, 59)
		t.Primary = gfx.RGB(70, 168, 118)
		t.PrimaryForeground = gfx.RGB(255, 255, 255)
		t.Secondary = gfx.RGB(35, 48, 41)
		t.SecondaryForeground = gfx.RGB(220, 229, 223)
		t.Accent = gfx.RGB(70, 168, 118)
		t.AccentForeground = gfx.RGB(255, 255, 255)
		t.Selection = gfx.RGBA(70, 168, 118, 0.28)
		t.Ring = gfx.RGB(82, 184, 131)
		t.Success = gfx.RGB(70, 168, 118)
		t.Info = gfx.RGB(76, 168, 156)
		return t
	}
	t := gfx.LightTheme()
	t.Background = gfx.RGB(255, 255, 255)
	t.Foreground = gfx.RGB(34, 43, 38)
	t.Card = gfx.RGB(243, 246, 244)
	t.CardForeground = gfx.RGB(34, 43, 38)
	t.CardElevated = gfx.RGB(255, 255, 255)
	t.Popover = gfx.RGB(255, 255, 255)
	t.PopoverForeground = gfx.RGB(34, 43, 38)
	t.Muted = gfx.RGB(230, 236, 232)
	t.MutedForeground = gfx.RGB(99, 115, 106)
	t.Border = gfx.RGB(216, 224, 219)
	t.Hover = gfx.RGB(235, 241, 237)
	t.Input = gfx.RGB(203, 213, 207)
	t.Primary = gfx.RGB(61, 158, 108)
	t.PrimaryForeground = gfx.RGB(255, 255, 255)
	t.Secondary = gfx.RGB(228, 237, 232)
	t.SecondaryForeground = gfx.RGB(34, 43, 38)
	t.Accent = gfx.RGB(61, 158, 108)
	t.AccentForeground = gfx.RGB(255, 255, 255)
	t.Selection = gfx.RGBA(61, 158, 108, 0.22)
	t.Ring = gfx.RGB(69, 168, 117)
	t.Success = gfx.RGB(61, 158, 108)
	t.Info = gfx.RGB(54, 146, 134)
	return t
}

// blockSurfaceColor 返回第 blockIdx 个块的纯实色背景（按奇偶交替，温润松纸白 / 静谧深松炭）。
func blockSurfaceColor(dark bool, blockIdx int) gfx.Color {
	odd := blockIdx%2 == 1
	if dark {
		if odd {
			return gfx.RGB(28, 35, 31)
		}
		return gfx.RGB(22, 27, 24)
	}
	if odd {
		return gfx.RGB(245, 248, 246)
	}
	return gfx.RGB(255, 255, 255)
}

// blockEdgeColor 返回第 blockIdx 个块的柔和松绿区分色。
func blockEdgeColor(dark bool, blockIdx int) gfx.Color {
	odd := blockIdx%2 == 1
	if dark {
		if odd {
			return gfx.RGB(70, 150, 112)
		}
		return gfx.RGB(84, 130, 108)
	}
	if odd {
		return gfx.RGB(76, 164, 120)
	}
	return gfx.RGB(118, 166, 140)
}

// blockHairlineColor 返回邻近块之间 1px 分隔线的柔和实色。
func blockHairlineColor(dark bool) gfx.Color {
	if dark {
		return gfx.RGB(46, 57, 51)
	}
	return gfx.RGB(216, 224, 219)
}

// gutterDividerColor 返回块内行号栏右侧 1px 竖分隔线颜色。
func gutterDividerColor(dark bool) gfx.Color {
	if dark {
		return gfx.RGB(40, 50, 44)
	}
	return gfx.RGB(224, 231, 226)
}

// gutterNumberColor 返回块内独立行号文字颜色。
func gutterNumberColor(dark, current bool) gfx.Color {
	if dark {
		if current {
			return gfx.RGB(196, 212, 203)
		}
		return gfx.RGB(99, 117, 108)
	}
	if current {
		return gfx.RGB(60, 82, 70)
	}
	return gfx.RGB(147, 163, 154)
}

// sidebarSurfaceColor 返回左侧文件树栏背景色。
func sidebarSurfaceColor(dark bool) gfx.Color {
	if dark {
		return gfx.RGB(19, 24, 21)
	}
	return gfx.RGB(241, 244, 242)
}

// tabBarSurfaceColor 返回编辑器顶部缓冲区标签条背景色。
func tabBarSurfaceColor(dark bool) gfx.Color {
	if dark {
		return gfx.RGB(16, 20, 18)
	}
	return gfx.RGB(233, 238, 235)
}

// statusBarColors 返回 Heynote 养眼松翠绿底部状态栏的配色方案。
func statusBarColors(dark bool) (bg, fg, mutedFg, hoverBg gfx.Color) {
	if dark {
		return gfx.RGB(36, 95, 67),
			gfx.RGB(240, 247, 243),
			gfx.RGBA(240, 247, 243, 0.82),
			gfx.RGBA(240, 247, 243, 0.14)
	}
	return gfx.RGB(63, 159, 109),
		gfx.RGB(255, 255, 255),
		gfx.RGBA(255, 255, 255, 0.86),
		gfx.RGBA(255, 255, 255, 0.16)
}

// activeSidebarRowColors 返回侧边栏与弹窗当前激活行的淡松绿底与描边配色。
func activeSidebarRowColors(dark bool) (bg, border, fg gfx.Color) {
	if dark {
		return gfx.RGB(30, 56, 43), gfx.RGB(70, 168, 118), gfx.RGB(230, 241, 234)
	}
	return gfx.RGB(225, 240, 232), gfx.RGB(76, 168, 120), gfx.RGB(34, 43, 38)
}

// modalRowHoverColor 返回弹窗列表项与设置导航项鼠标悬停时的中性底色。
func modalRowHoverColor(dark bool) gfx.Color {
	if dark {
		return gfx.RGB(44, 56, 50)
	}
	return gfx.RGB(232, 238, 234)
}

// imagePillColors 返回图片引用行末「复制图片 / 预览」胶囊的统一松绿配色。
func imagePillColors(dark, hovered, pressed, copied, secondary bool) (bg, border, fg gfx.Color) {
	if secondary {
		if dark {
			fg = gfx.RGB(168, 198, 180)
			bg = gfx.RGB(30, 44, 37)
			border = gfx.RGB(58, 92, 74)
			if hovered {
				bg = gfx.RGB(38, 56, 47)
				border = gfx.RGB(74, 148, 110)
			}
			if pressed {
				bg = gfx.RGB(44, 66, 55)
			}
			return bg, border, fg
		}
		fg = gfx.RGB(46, 106, 74)
		bg = gfx.RGB(232, 244, 237)
		border = gfx.RGB(186, 218, 200)
		if hovered {
			bg = gfx.RGB(218, 238, 226)
			border = gfx.RGB(112, 182, 144)
		}
		if pressed {
			bg = gfx.RGB(204, 230, 215)
		}
		return bg, border, fg
	}
	bg, fg = mathPillColors(dark, hovered, pressed, copied)
	return bg, gfx.Color{}, fg
}

// tokenColor 将通用语言词法类别映射到柔和耐看的松炭暗底 / 松纸亮底色板。
func tokenColor(kind langservice.TokenKind, dark bool) (gfx.Color, bool) {
	if dark {
		switch kind {
		case langservice.TokenKeyword:
			return gfx.RGB(194, 148, 214), false
		case langservice.TokenType:
			return gfx.RGB(219, 192, 126), false
		case langservice.TokenString:
			return gfx.RGB(134, 199, 132), false
		case langservice.TokenNumber:
			return gfx.RGB(218, 164, 112), false
		case langservice.TokenComment:
			return gfx.RGB(116, 134, 124), true
		case langservice.TokenProperty:
			return gfx.RGB(114, 190, 174), false
		case langservice.TokenFunction:
			return gfx.RGB(108, 184, 160), false
		case langservice.TokenDelimiter:
			return gfx.RGB(106, 178, 168), false
		case langservice.TokenHeading:
			return gfx.RGB(110, 194, 152), false
		case langservice.TokenVariable:
			return gfx.RGB(224, 132, 132), false
		case langservice.TokenOperator:
			return gfx.RGB(106, 178, 168), false
		default:
			return gfx.RGB(220, 229, 223), false
		}
	}

	switch kind {
	case langservice.TokenKeyword:
		return gfx.RGB(138, 62, 142), false
	case langservice.TokenType:
		return gfx.RGB(142, 98, 24), false
	case langservice.TokenString:
		return gfx.RGB(44, 126, 80), false
	case langservice.TokenNumber:
		return gfx.RGB(168, 86, 26), false
	case langservice.TokenComment:
		return gfx.RGB(118, 134, 125), true
	case langservice.TokenProperty:
		return gfx.RGB(32, 112, 108), false
	case langservice.TokenFunction:
		return gfx.RGB(36, 116, 98), false
	case langservice.TokenDelimiter:
		return gfx.RGB(42, 122, 116), false
	case langservice.TokenHeading:
		return gfx.RGB(34, 118, 78), false
	case langservice.TokenVariable:
		return gfx.RGB(174, 58, 62), false
	case langservice.TokenOperator:
		return gfx.RGB(42, 122, 116), false
	default:
		return gfx.RGB(34, 43, 38), false
	}
}

// mathPillColors 返回 Math Block 行内可点击结果胶囊的统一松翠绿配色。
func mathPillColors(dark, hovered, pressed, copied bool) (bg, fg gfx.Color) {
	fg = gfx.RGB(255, 255, 255)
	switch {
	case copied:
		if dark {
			bg = gfx.RGB(40, 138, 86)
		} else {
			bg = gfx.RGB(41, 117, 77)
		}
	case pressed:
		if dark {
			bg = gfx.RGB(46, 123, 83)
		} else {
			bg = gfx.RGB(49, 131, 88)
		}
	case hovered:
		if dark {
			bg = gfx.RGB(72, 170, 120)
		} else {
			bg = gfx.RGB(73, 175, 122)
		}
	case dark:
		bg = gfx.RGB(58, 149, 102)
	default:
		bg = gfx.RGB(62, 157, 108)
	}
	return bg, fg
}
