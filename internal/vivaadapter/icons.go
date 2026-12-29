package vivaadapter

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func lucideIcon(cmds ...gfx.PathCommand) gfx.Icon {
	return gfx.Icon{
		ViewBox:  24,
		Stroke:   1.9,
		Cap:      gfx.CapRound,
		Join:     gfx.JoinRound,
		Commands: cmds,
	}
}

// 零依赖 Lucide 风格 24x24 矢量图标集（由 Viva 原生绘制，Retina 锐利无锯齿）。
var (
	// 侧边栏开关面板图标
	iconSidebar = lucideIcon(
		gfx.MoveTo(5, 3), gfx.LineTo(19, 3),
		gfx.QuadTo(21, 3, 21, 5), gfx.LineTo(21, 19),
		gfx.QuadTo(21, 21, 19, 21), gfx.LineTo(5, 21),
		gfx.QuadTo(3, 21, 3, 19), gfx.LineTo(3, 5),
		gfx.QuadTo(3, 3, 5, 3), gfx.ClosePath(),
		gfx.MoveTo(9, 3), gfx.LineTo(9, 21),
	)

	// 新建 +
	iconPlus = lucideIcon(
		gfx.MoveTo(12, 5), gfx.LineTo(12, 19),
		gfx.MoveTo(5, 12), gfx.LineTo(19, 12),
	)

	// 关闭 ×
	iconClose = lucideIcon(
		gfx.MoveTo(18, 6), gfx.LineTo(6, 18),
		gfx.MoveTo(6, 6), gfx.LineTo(18, 18),
	)

	// 缓冲区叠层文件图标
	iconBuffers = lucideIcon(
		gfx.MoveTo(15, 2), gfx.LineTo(6, 2),
		gfx.QuadTo(4, 2, 4, 4), gfx.LineTo(4, 16),
		gfx.MoveTo(10, 6), gfx.LineTo(18, 6),
		gfx.QuadTo(20, 6, 20, 8), gfx.LineTo(20, 20),
		gfx.QuadTo(20, 22, 18, 22), gfx.LineTo(10, 22),
		gfx.QuadTo(8, 22, 8, 20), gfx.LineTo(8, 8),
		gfx.QuadTo(8, 6, 10, 6), gfx.ClosePath(),
	)

	// 搜索放大镜
	iconSearch = lucideIcon(
		gfx.MoveTo(11, 3),
		gfx.CubicTo(15.4, 3, 19, 6.6, 19, 11),
		gfx.CubicTo(19, 15.4, 15.4, 19, 11, 19),
		gfx.CubicTo(6.6, 19, 3, 15.4, 3, 11),
		gfx.CubicTo(3, 6.6, 6.6, 3, 11, 3),
		gfx.ClosePath(),
		gfx.MoveTo(21, 21), gfx.LineTo(16.65, 16.65),
	)

	// 文件夹展开/收起箭头
	iconChevronDown = lucideIcon(
		gfx.MoveTo(6, 9), gfx.LineTo(12, 15), gfx.LineTo(18, 9),
	)
	iconChevronRight = lucideIcon(
		gfx.MoveTo(9, 6), gfx.LineTo(15, 12), gfx.LineTo(9, 18),
	)

	// 上/下导航箭头
	iconArrowUp = lucideIcon(
		gfx.MoveTo(12, 19), gfx.LineTo(12, 5),
		gfx.MoveTo(6, 11), gfx.LineTo(12, 5), gfx.LineTo(18, 11),
	)
	iconArrowDown = lucideIcon(
		gfx.MoveTo(12, 5), gfx.LineTo(12, 19),
		gfx.MoveTo(6, 13), gfx.LineTo(12, 19), gfx.LineTo(18, 13),
	)

	// Markdown 渲染预览眼睛图标
	iconEye = lucideIcon(
		gfx.MoveTo(2, 12),
		gfx.CubicTo(5, 6, 9, 5, 12, 5),
		gfx.CubicTo(15, 5, 19, 6, 22, 12),
		gfx.CubicTo(19, 18, 15, 19, 12, 19),
		gfx.CubicTo(9, 19, 5, 18, 2, 12),
		gfx.ClosePath(),
		gfx.MoveTo(12, 9),
		gfx.CubicTo(13.7, 9, 15, 10.3, 15, 12),
		gfx.CubicTo(15, 13.7, 13.7, 15, 12, 15),
		gfx.CubicTo(10.3, 15, 9, 13.7, 9, 12),
		gfx.CubicTo(9, 10.3, 10.3, 9, 12, 9),
		gfx.ClosePath(),
	)

	// Markdown 源码 </> 图标
	iconCode = lucideIcon(
		gfx.MoveTo(16, 18), gfx.LineTo(22, 12), gfx.LineTo(16, 6),
		gfx.MoveTo(8, 6), gfx.LineTo(2, 12), gfx.LineTo(8, 18),
	)

	// 格式化对齐线图标
	iconFormat = lucideIcon(
		gfx.MoveTo(3, 6), gfx.LineTo(21, 6),
		gfx.MoveTo(3, 12), gfx.LineTo(15, 12),
		gfx.MoveTo(3, 18), gfx.LineTo(18, 18),
	)

	// 自动折行图标
	iconWrap = lucideIcon(
		gfx.MoveTo(3, 6), gfx.LineTo(21, 6),
		gfx.MoveTo(3, 12), gfx.LineTo(18, 12),
		gfx.CubicTo(20, 12, 21, 13.3, 21, 15),
		gfx.CubicTo(21, 16.7, 20, 18, 18, 18),
		gfx.LineTo(14, 18),
		gfx.MoveTo(16, 16), gfx.LineTo(13.5, 18), gfx.LineTo(16, 20),
		gfx.MoveTo(3, 18), gfx.LineTo(9, 18),
	)

	// 亮色太阳图标
	iconSun = lucideIcon(
		gfx.MoveTo(12, 8),
		gfx.CubicTo(14.2, 8, 16, 9.8, 16, 12),
		gfx.CubicTo(16, 14.2, 14.2, 16, 12, 16),
		gfx.CubicTo(9.8, 16, 8, 14.2, 8, 12),
		gfx.CubicTo(8, 9.8, 9.8, 8, 12, 8),
		gfx.ClosePath(),
		gfx.MoveTo(12, 2), gfx.LineTo(12, 4),
		gfx.MoveTo(12, 20), gfx.LineTo(12, 22),
		gfx.MoveTo(4.93, 4.93), gfx.LineTo(6.34, 6.34),
		gfx.MoveTo(17.66, 17.66), gfx.LineTo(19.07, 19.07),
		gfx.MoveTo(2, 12), gfx.LineTo(4, 12),
		gfx.MoveTo(20, 12), gfx.LineTo(22, 12),
		gfx.MoveTo(6.34, 17.66), gfx.LineTo(4.93, 19.07),
		gfx.MoveTo(19.07, 4.93), gfx.LineTo(17.66, 6.34),
	)

	// 暗色月亮图标
	iconMoon = lucideIcon(
		gfx.MoveTo(21, 12.79),
		gfx.CubicTo(20.1, 16.9, 16.4, 20, 12, 20),
		gfx.CubicTo(7, 20, 3, 16, 3, 11),
		gfx.CubicTo(3, 6.6, 6.1, 2.9, 10.2, 2),
		gfx.CubicTo(8.9, 4.1, 8.9, 6.8, 10.2, 9),
		gfx.CubicTo(11.9, 11.7, 15.1, 13.1, 18.2, 12.6),
		gfx.LineTo(21, 12.79),
		gfx.ClosePath(),
	)

	// 设置六角齿轮轮廓图标（与太阳图标明显区分）
	iconSettings = lucideIcon(
		gfx.MoveTo(12, 2.5),
		gfx.LineTo(19.8, 7),
		gfx.LineTo(19.8, 17),
		gfx.LineTo(12, 21.5),
		gfx.LineTo(4.2, 17),
		gfx.LineTo(4.2, 7),
		gfx.ClosePath(),
		gfx.MoveTo(12, 8.8),
		gfx.CubicTo(13.8, 8.8, 15.2, 10.2, 15.2, 12),
		gfx.CubicTo(15.2, 13.8, 13.8, 15.2, 12, 15.2),
		gfx.CubicTo(10.2, 15.2, 8.8, 13.8, 8.8, 12),
		gfx.CubicTo(8.8, 10.2, 10.2, 8.8, 12, 8.8),
		gfx.ClosePath(),
	)

	// 当前块查找作用域图标（带上下界的块范围框）
	iconScopeBlock = lucideIcon(
		gfx.MoveTo(4, 4), gfx.LineTo(20, 4),
		gfx.MoveTo(4, 20), gfx.LineTo(20, 20),
		gfx.MoveTo(12, 7.5), gfx.LineTo(12, 16.5),
		gfx.MoveTo(9, 10.5), gfx.LineTo(12, 7.5), gfx.LineTo(15, 10.5),
		gfx.MoveTo(9, 13.5), gfx.LineTo(12, 16.5), gfx.LineTo(15, 13.5),
	)

	// 跨块查找作用域图标（多层横线表示全部块）
	iconScopeAll = lucideIcon(
		gfx.MoveTo(4, 6), gfx.LineTo(20, 6),
		gfx.MoveTo(4, 12), gfx.LineTo(20, 12),
		gfx.MoveTo(4, 18), gfx.LineTo(20, 18),
		gfx.MoveTo(17, 3.5), gfx.LineTo(20, 6), gfx.LineTo(17, 8.5),
	)

	// 粘贴图片图标
	iconImage = lucideIcon(
		gfx.MoveTo(5, 3), gfx.LineTo(19, 3),
		gfx.QuadTo(21, 3, 21, 5), gfx.LineTo(21, 19),
		gfx.QuadTo(21, 21, 19, 21), gfx.LineTo(5, 21),
		gfx.QuadTo(3, 21, 3, 19), gfx.LineTo(3, 5),
		gfx.QuadTo(3, 3, 5, 3), gfx.ClosePath(),
		gfx.MoveTo(8.5, 7),
		gfx.CubicTo(9.3, 7, 10, 7.7, 10, 8.5),
		gfx.CubicTo(10, 9.3, 9.3, 10, 8.5, 10),
		gfx.CubicTo(7.7, 10, 7, 9.3, 7, 8.5),
		gfx.CubicTo(7, 7.7, 7.7, 7, 8.5, 7),
		gfx.ClosePath(),
		gfx.MoveTo(21, 15), gfx.LineTo(16, 10), gfx.LineTo(5, 21),
	)
)

// statusIconButton 在底部状态栏绘制紧凑的纯图标操作按钮，并返回本次是否被点击（同时返回 Box 以供挂载菜单）。
func statusIconButton(icon gfx.Icon, label, tooltip string, active bool, fg, hoverBg gfx.Color) ui.Box {
	btn := ui.Row().Size(24, 20).Radius(4).Items(ui.Center).Justify(ui.Center)
	if active {
		btn = btn.Background(hoverBg)
	}
	btn = btn.Hit(ui.ID(), label).Tooltip(tooltip)
	btn.Children(func() {
		ui.Icon(icon).Size(13, 13).Color(fg)
	})
	return btn
}

// chromeIconButton 在标签条、浮动查找栏与 Markdown 视图栏绘制无文字纯图标按钮。
func chromeIconButton(icon gfx.Icon, label, tooltip string, active bool, fg, activeBg, activeBorder gfx.Color) ui.Box {
	btn := ui.Row().Size(24, 24).Radius(4).Items(ui.Center).Justify(ui.Center)
	if active {
		btn = btn.Background(activeBg).Border(1, activeBorder)
	}
	btn = btn.Hit(ui.ID(), label).Tooltip(tooltip)
	btn.Children(func() {
		ui.Icon(icon).Size(14, 14).Color(fg)
	})
	return btn
}
