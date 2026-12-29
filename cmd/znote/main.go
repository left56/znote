// Package main 是 znote（基于 Viva UI 的 Heynote Editor POC）主程序入口。
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/left56/znote/internal/bench"
	"github.com/left56/znote/internal/vivaadapter"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"
)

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

func main() {
	dataDir := flag.String("data-dir", defaultDataDir(), "持久化文档与状态目录")
	sampleID := flag.String("sample", "", "启动时加载指定内置示例 ID（如 workspace/cjk-ime/go/large-1mb）")
	themeFlag := flag.String("theme", "dark", "初始主题（dark 或 light）")
	benchMode := flag.Bool("bench", false, "以命令行模式运行 10KB~10MB 性能基准并输出 Markdown 报告")
	flag.Parse()

	if *benchMode {
		report := bench.RunAll()
		fmt.Print(report.FormatMarkdown())
		return
	}

	opts := vivaadapter.Options{
		DataDir:         *dataDir,
		InitialSampleID: *sampleID,
		DarkTheme:       *themeFlag != "light",
	}
	a, err := vivaadapter.NewApp(opts)
	if err != nil {
		log.Fatalf("初始化 znote 失败: %v", err)
	}

	cfg := app.Config{
		Title:          "znote",
		WindowMode:     app.WindowCustomTitlebar,
		TitlebarHeight: 36,
		Width:          1120,
		Height:         720,
		MinWidth:       760,
		MinHeight:      480,
		OnKey:      a.OnGlobalKey,
		OnShortcut: a.OnShortcut,
		OnFileDrop: func(event gfx.FileDropEvent) gfx.EventResult {
			if a.OnFileDrop(event) {
				return gfx.EventResult{Handled: true, Repaint: true}
			}
			return gfx.EventResult{}
		},
		OnClosed: func() {
			if err := a.Close(); err != nil {
				log.Printf("退出保存失败: %v", err)
			}
		},
	}
	if err := desktop.Run(cfg, ui.PageConfig{
		View:  a.View,
		Theme: a.Theme(),
	}); err != nil {
		log.Fatal(err)
	}
}
