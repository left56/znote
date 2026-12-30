package vivaadapter

import (
	"github.com/left56/znote/internal/icons"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// 直接复用由 Viva 官方图标编译器从 Lucide 原始 SVG 生成的矢量图标（见 assets/icons/lucide/ 与 internal/icons/）。
var (
	iconSidebar      = icons.PanelLeft
	iconPlus         = icons.Plus
	iconClose        = icons.X
	iconBuffers      = icons.Files
	iconSearch       = icons.Search
	iconChevronDown  = icons.ChevronDown
	iconChevronRight = icons.ChevronRight
	iconArrowUp      = icons.ArrowUp
	iconArrowDown    = icons.ArrowDown
	iconPin          = icons.Pin
	iconSun          = icons.Sun
	iconMoon         = icons.Moon
	iconSettings     = icons.Settings
	iconScopeBlock   = icons.ScanText
	iconWholeWord    = icons.WholeWord
	iconRegexp       = icons.Regex
	iconReplaceOne   = icons.Replace
	iconReplaceAll   = icons.ReplaceAll
)

// statusIconButton 在底部状态栏绘制紧凑的纯图标操作按钮，并返回本次是否被点击（同时返回 Box 以供挂载菜单）。
func statusIconButton(icon gfx.Icon, label, tooltip string, active bool, fg, hoverBg gfx.Color) ui.Box {
	btn := ui.Row().Size(24, 20).Radius(4).Items(ui.Center).Justify(ui.Center)
	if active {
		btn = btn.Background(hoverBg)
	} else {
		btn = btn.Hover(ui.Look{}.Background(hoverBg))
	}
	btn = btn.Hit(ui.ID(), label).Tooltip(tooltip)
	btn.Children(func() {
		ui.Icon(icon).Size(13, 13).Color(fg)
	})
	return btn
}
