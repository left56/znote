// Package main 是 znote（基于 Viva UI 的 Heynote Editor）主程序入口。
package main

import (
	_ "embed"
	"flag"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/left56/znote/internal/persistence"
	"github.com/left56/znote/internal/vivaadapter"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/app/iconpng"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"
)

//go:embed appicon.png
var appIconPNG []byte

func init() {
	// macOS AppKit 要求 GUI 事件循环与窗口操作固定在主线程。
	runtime.LockOSThread()
}

func defaultDataDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".znote-data"
	}
	return filepath.Join(home, ".znote")
}

// desktopHost 实现 vivaadapter.HostController，接入 Viva 原生全局热键、置顶、菜单栏图标与目录选择弹窗。
type desktopHost struct {
	application *app.Application
	window      *app.Window
	znoteApp    *vivaadapter.App
	active      *atomic.Bool

	mu             sync.Mutex
	stopHotkey     func()
	stopAppearance func()
	statusItem     *app.StatusItem
}

func (h *desktopHost) toggleWindow() {
	if h.window == nil || h.window.Closed() {
		return
	}
	if h.window.Hidden() || h.window.Minimized() || !h.active.Load() {
		h.window.Show()
	} else {
		h.window.Hide()
	}
}

func (h *desktopHost) ApplyGlobalHotkey(cfg persistence.GlobalHotkeyConfig) error {
	h.mu.Lock()
	if h.stopHotkey != nil {
		h.stopHotkey()
		h.stopHotkey = nil
	}
	h.mu.Unlock()

	if !cfg.Enabled {
		return nil
	}
	var mods gfx.Modifiers
	if cfg.Meta {
		mods |= gfx.ModifierMeta
	}
	if cfg.Shift {
		mods |= gfx.ModifierShift
	}
	if cfg.Ctrl {
		mods |= gfx.ModifierControl
	}
	if cfg.Alt {
		mods |= gfx.ModifierAlt
	}
	if mods == 0 {
		mods = gfx.ModifierMeta | gfx.ModifierShift
	}
	stop, err := app.RegisterGlobalShortcut(app.GlobalShortcut{
		Modifiers: mods,
		Key:       cfg.Key,
	}, h.toggleWindow)
	if err != nil {
		return err
	}
	h.mu.Lock()
	h.stopHotkey = stop
	h.mu.Unlock()
	return nil
}

func (h *desktopHost) SetAlwaysOnTop(enabled bool) error {
	if h.window == nil || h.window.Closed() {
		return nil
	}
	return h.window.SetAlwaysOnTop(enabled)
}

func (h *desktopHost) SetShowInMenuBar(enabled bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !enabled {
		if h.statusItem != nil {
			h.statusItem.Remove()
			h.statusItem = nil
		}
		return nil
	}
	if h.statusItem != nil || h.application == nil {
		return nil
	}
	item, err := h.application.AddStatusItem(app.StatusItemConfig{
		Tooltip: h.znoteApp.T("tray.tooltip"),
		Icon:    znoteStatusIcon(),
		OnClick: func(_ app.StatusClick) {
			h.toggleWindow()
		},
		Menu: func() []app.MenuItem {
			return []app.MenuItem{
				{
					Title:    h.znoteApp.T("tray.toggle"),
					OnSelect: h.toggleWindow,
				},
				{
					Title: h.znoteApp.T("tray.settings"),
					OnSelect: func() {
						if h.window != nil {
							h.window.Show()
						}
						h.znoteApp.OpenModal(vivaadapter.ModalSettings)
					},
				},
				{Separator: true},
				{
					Title: h.znoteApp.T("tray.quit"),
					OnSelect: func() {
						if h.application != nil {
							h.application.Quit()
						}
					},
				},
			}
		},
	})
	if err != nil {
		return err
	}
	h.statusItem = item
	return nil
}

func (h *desktopHost) PickDirectory(initialDir string) (string, error) {
	return app.OpenDirectory(app.OpenDirectoryOptions{
		Title:            h.znoteApp.T("dialog.pick_folder"),
		InitialDirectory: initialDir,
		ShowHiddenFiles:  true,
	})
}

func (h *desktopHost) OpenDirectoryInFileManager(dir string) error {
	return app.OpenPath(dir)
}

func (h *desktopHost) close() {
	h.mu.Lock()
	if h.stopAppearance != nil {
		h.stopAppearance()
		h.stopAppearance = nil
	}
	if h.stopHotkey != nil {
		h.stopHotkey()
		h.stopHotkey = nil
	}
	if h.statusItem != nil {
		h.statusItem.Remove()
		h.statusItem = nil
	}
	h.mu.Unlock()
}

// znoteStatusIcon 绘制 32x32 简洁单色模板菜单栏图标（Z 字笔记框）。
func znoteStatusIcon() app.StatusIcon {
	const size = 32
	rgba := make([]byte, size*size*4)
	set := func(x, y int, alpha byte) {
		if x < 0 || x >= size || y < 0 || y >= size {
			return
		}
		i := (y*size + x) * 4
		if alpha > rgba[i+3] {
			rgba[i+3] = alpha
		}
	}
	// 圆角边框
	for y := 4; y <= 27; y++ {
		for x := 4; x <= 27; x++ {
			edge := x <= 6 || x >= 25 || y <= 6 || y >= 25
			if !edge {
				continue
			}
			// 切掉四个最外角
			if (x == 4 || x == 27) && (y == 4 || y == 27) {
				continue
			}
			set(x, y, 240)
		}
	}
	// 居中 Z 形笔划
	for x := 10; x <= 21; x++ {
		set(x, 11, 255)
		set(x, 12, 255)
		set(x, 20, 255)
		set(x, 21, 255)
	}
	for t := 0; t <= 9; t++ {
		x := 21 - t
		y := 12 + t
		set(x, y, 255)
		set(x-1, y, 255)
	}
	return app.StatusIcon{
		Size:     size,
		RGBA:     rgba,
		Template: true,
	}
}

func main() {
	dataDir := flag.String("data-dir", defaultDataDir(), "持久化文档与状态目录")
	themeFlag := flag.String("theme", "", "覆盖主题模式（system、dark 或 light；留空则使用配置，出厂默认 system）")
	flag.Parse()

	if _, err := vivaadapter.EnsureEmbeddedFontsRegistered(); err != nil {
		log.Printf("注册内置字体失败（将回退系统默认等宽）: %v", err)
	}

	opts := vivaadapter.Options{
		DataDir:   *dataDir,
		ConfigDir: *dataDir,
		ThemeMode: *themeFlag,
	}
	a, err := vivaadapter.NewApp(opts)
	if err != nil {
		log.Fatalf("初始化 znote 失败: %v", err)
	}

	var windowActive atomic.Bool
	var host *desktopHost
	invalidator := new(app.Invalidator)
	winIcon, iconErr := iconpng.DecodeFit(appIconPNG, 512)
	if iconErr != nil {
		log.Printf("解码应用图标失败: %v", iconErr)
	}

	err = app.RunApplication(func(application *app.Application) error {
		// 此时已在 macOS 主线程上，先同步系统真实外观再创建窗口，避免首帧闪烁。
		a.SyncSystemAppearance()
		a.ApplyNativeAppearance()
		cfg := app.Config{
			Title:             "znote",
			Class:             "znote",
			Icon:              winIcon,
			WindowMode:        app.WindowCustomTitlebar,
			TitlebarHeight:    36,
			WindowBorderColor: func() app.Color { return app.Color{} },
			Width:             1120,
			Height:            720,
			MinWidth:          760,
			MinHeight:         480,
			Invalidator:       invalidator,
			OnKey:             a.OnGlobalKey,
			OnShortcut:        a.OnShortcut,
			OnActivate:        func() { windowActive.Store(true) },
			OnDeactivate:      func() gfx.EventResult { windowActive.Store(false); return gfx.EventResult{} },
			OnFileDrop: func(event gfx.FileDropEvent) gfx.EventResult {
				if a.OnFileDrop(event) {
					return gfx.EventResult{Handled: true, Repaint: true}
				}
				return gfx.EventResult{}
			},
			OnClosed: func() {
				if host != nil {
					host.close()
				}
				if err := a.Close(); err != nil {
					log.Printf("退出保存失败: %v", err)
				}
			},
		}
		win, err := desktop.OpenWindow(application, cfg, ui.PageConfig{
			View:  a.View,
			Theme: a.Theme(),
		})
		if err != nil {
			return err
		}
		application.OnReopen(func() {
			if !win.Closed() {
				win.Show()
			}
		})
		host = &desktopHost{
			application: application,
			window:      win,
			znoteApp:    a,
			active:      &windowActive,
		}
		a.ApplyNativeAppearance()
		host.stopAppearance = app.WatchSystemAppearance(func() {
			if a.SyncSystemAppearance() {
				invalidator.Invalidate()
			}
		})
		a.SetHost(host)
		appCfg := a.AppConfig()
		if appCfg.StartHidden && (appCfg.GlobalHotkey.Enabled || appCfg.ShowInMenuBar) {
			win.Hide()
		} else {
			windowActive.Store(true)
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
}
