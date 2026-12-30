package vivaadapter

import (
	"slices"
	"strings"
	"testing"

	"github.com/vivaui/viva/gfx"
)

// 从已绘制的正文取行中心，避免用分块投影重复计算预期位置。
func blockRowCenter(t *testing.T, c *gfx.Canvas, value string) float32 {
	t.Helper()
	for _, label := range c.Texts() {
		if label.Value == value {
			return label.Bounds.Y + label.Bounds.Height/2
		}
	}
	t.Fatalf("画布缺少正文 %q", value)
	return 0
}

func checkBlockPaint(t *testing.T, a *App, c *gfx.Canvas, top, bottom float32, separators ...float32) {
	t.Helper()
	pane, dark := a.editorPaneRect, a.DarkTheme()
	var markers []gfx.Rect
	var lines []float32
	surface := blockSurfaceColor(dark)
	painted := false
	for _, r := range c.Rectangles() {
		b := r.Bounds
		if b.Y >= pane.Bottom() || b.Bottom() <= pane.Y || b.Right() <= pane.X {
			continue
		}
		if b == pane && r.Color == surface {
			painted = true
		}
		// Viva 另绘半透明光标行高亮，只检查宽幅实色背景。
		if painted && b.Width > pane.Width/2 && b.Height > 1 && r.Color.Alpha == 1 && r.Color != surface {
			t.Errorf("统一底色被覆盖: %+v", r)
		}
		switch r.Color {
		case activeBlockMarkerColor(dark):
			markers = append(markers, b)
		case blockSeparatorColor(dark):
			if b.X != pane.X || b.Width < pane.Width/2 || b.Height != 1 {
				t.Errorf("分隔线尺寸或起点错误: %+v", b)
			}
			lines = append(lines, b.Y)
		}
	}
	if !painted {
		t.Errorf("缺少覆盖编辑区的统一底色 %+v", surface)
	}
	want := gfx.Rect{X: pane.X, Y: top, Width: 3, Height: bottom - top}
	if len(markers) != 1 || markers[0] != want {
		t.Errorf("活动块标记 = %+v，期望 %+v", markers, want)
	}
	if !slices.Equal(lines, separators) {
		t.Errorf("分隔线 Y = %v，期望 %v", lines, separators)
	}
}

func TestBlockVisualFirstFrameAndEdits(t *testing.T) {
	for _, theme := range []string{"light", "dark"} {
		t.Run(theme, func(t *testing.T) {
			var c gfx.Canvas
			a, sess := openTestSessionWithCanvas(t, Options{
				InitialContent:  "∞∞∞text\nalpha\nbeta\n∞∞∞text\nomega",
				DarkTheme:       theme == "dark",
				DisableAutosave: true,
			}, &c)
			a.SetShowLineNumbers(theme == "light")
			frame := func() {
				t.Helper()
				if err := sess.Frame(); err != nil {
					t.Fatal(err)
				}
			}
			frame()
			first := blockRowCenter(t, &c, "alpha")
			h := blockRowCenter(t, &c, "beta") - first
			top := first - h/2
			boundary := top + 2*h
			if blockRowCenter(t, &c, "omega") != boundary+h/2 {
				t.Fatal("相邻块正文之间不应有空行")
			}
			checkBlockPaint(t, a, &c, top, boundary, boundary)

			a.CreateBlockAfterActive("text")
			frame()
			checkBlockPaint(t, a, &c, boundary, boundary+h, boundary, boundary+h)
			a.DeleteActiveBlock()
			frame()
			checkBlockPaint(t, a, &c, top, boundary, boundary)
			a.JumpToBlock(1)
			frame()
			checkBlockPaint(t, a, &c, boundary, boundary+h, boundary)

			a.doc.MoveTo(a.doc.RuneIndex(a.index.Blocks[1].ContentStart+2), false)
			a.SplitActiveBlockAtCaret()
			frame()
			checkBlockPaint(t, a, &c, boundary+h, boundary+2*h, boundary, boundary+h)
		})
	}
}

func TestBlockVisualAppendFollowsCaret(t *testing.T) {
	var c gfx.Canvas
	a, sess := openTestSessionWithCanvas(t, Options{
		InitialContent:  "∞∞∞text\nalpha\nbeta\n" + strings.Repeat("line\n", 60) + "omega",
		DisableAutosave: true,
	}, &c)
	a.SetWrap(false)
	a.SetCursorBlinkMs(0)
	if err := sess.Frame(); err != nil {
		t.Fatal(err)
	}
	h := blockRowCenter(t, &c, "beta") - blockRowCenter(t, &c, "alpha")
	// 连续在文末创建空块，检查跟随光标滚动后的首帧，不依赖光标闪烁触发重绘。
	for n := 1; n <= 2; n++ {
		a.CreateBlockAtEnd("text")
		if err := sess.Frame(); err != nil {
			t.Fatal(err)
		}
		first := blockRowCenter(t, &c, "omega") + h/2
		lines := []float32{first}
		if n == 2 {
			lines = append(lines, first+h)
		}
		top := lines[len(lines)-1]
		checkBlockPaint(t, a, &c, top, top+h, lines...)
	}
}

func TestBlockVisualWrappedScroll(t *testing.T) {
	var c gfx.Canvas
	a, sess := openTestSessionWithCanvas(t, Options{
		InitialContent:  "∞∞∞text\nalpha\nbeta\n" + strings.Repeat("word ", 150) + "\n∞∞∞text\nomega\n" + strings.Repeat("tail\n", 60),
		DisableAutosave: true,
	}, &c)
	a.SetWrap(true)
	if err := sess.Frame(); err != nil {
		t.Fatal(err)
	}
	first := blockRowCenter(t, &c, "alpha")
	h := blockRowCenter(t, &c, "beta") - first
	top := first - h/2
	boundary := blockRowCenter(t, &c, "omega") - h/2
	if boundary <= top+3*h {
		t.Fatal("长行未折行")
	}
	checkBlockPaint(t, a, &c, top, boundary, boundary)
	a.Code().SetScrollY(3 * h)
	if err := sess.Frame(); err != nil {
		t.Fatal(err)
	}
	boundary -= 3 * h
	if blockRowCenter(t, &c, "omega") != boundary+h/2 {
		t.Fatal("滚动后正文位置错误")
	}
	checkBlockPaint(t, a, &c, top, boundary, boundary)
}
