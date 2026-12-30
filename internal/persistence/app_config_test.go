package persistence

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAppConfigRoundTripAndDefaults(t *testing.T) {
	dir := t.TempDir()

	cfg, err := LoadAppConfig(dir)
	if err != nil {
		t.Fatalf("LoadAppConfig 默认失败: %v", err)
	}
	if cfg.GlobalHotkey.Key != "H" || !cfg.GlobalHotkey.Meta || !cfg.GlobalHotkey.Shift {
		t.Fatalf("默认全局热键异常: %+v", cfg.GlobalHotkey)
	}
	if cfg.ThemeMode != ThemeModeSystem {
		t.Fatalf("默认主题模式 = %q, 期望 %q", cfg.ThemeMode, ThemeModeSystem)
	}
	if NormalizeThemeMode("") != ThemeModeSystem || NormalizeThemeMode("auto") != ThemeModeSystem ||
		NormalizeThemeMode("DARK") != ThemeModeDark || NormalizeThemeMode(" light ") != ThemeModeLight ||
		NormalizeThemeMode("unknown") != ThemeModeSystem {
		t.Fatal("NormalizeThemeMode 行为异常")
	}

	cfg.Language = "ru"
	cfg.ThemeMode = ThemeModeLight
	cfg.UseCustomPath = true
	cfg.CustomBufferPath = "~/Notes/znote"
	cfg.ICloudSync = true
	cfg.GlobalHotkey.Enabled = true
	cfg.GlobalHotkey.Key = "space"
	cfg.ShowInMenuBar = true
	cfg.AlwaysOnTop = true
	cfg.StartHidden = true
	cfg.KeyBindings["language_picker"] = "Mod+Shift+K"

	if err := SaveAppConfig(dir, cfg); err != nil {
		t.Fatalf("SaveAppConfig 失败: %v", err)
	}
	loaded, err := LoadAppConfig(dir)
	if err != nil {
		t.Fatalf("LoadAppConfig 重载失败: %v", err)
	}
	if loaded.Language != "ru" || loaded.ThemeMode != ThemeModeLight || loaded.CustomBufferPath != "~/Notes/znote" || !loaded.ICloudSync || !loaded.GlobalHotkey.Enabled || loaded.GlobalHotkey.Key != "SPACE" {
		t.Fatalf("配置重载不一致: %+v", loaded)
	}
	if !loaded.ShowInMenuBar || !loaded.AlwaysOnTop || !loaded.StartHidden {
		t.Fatalf("窗口选项重载不一致: %+v", loaded)
	}
	if loaded.KeyBindings["language_picker"] != "Mod+Shift+K" {
		t.Fatalf("快捷键配置重载不一致: %+v", loaded.KeyBindings)
	}
}

func TestResolveBufferDirPriority(t *testing.T) {
	base := filepath.FromSlash("/tmp/default-znote")
	home := filepath.FromSlash("/Users/demo")

	if got := ResolveBufferDir("", DefaultAppConfig(), home, "darwin"); got != "" {
		t.Fatalf("内存模式应返回空字符串，实际 %q", got)
	}

	cfg := DefaultAppConfig()
	if got := ResolveBufferDir(base, cfg, home, "darwin"); got != base {
		t.Fatalf("默认目录 = %q, 期望 %q", got, base)
	}

	cfg.UseCustomPath = true
	cfg.CustomBufferPath = "~/CustomNotes"
	wantCustom := filepath.Join(home, "CustomNotes")
	if got := ResolveBufferDir(base, cfg, home, "darwin"); got != wantCustom {
		t.Fatalf("自定义目录 = %q, 期望 %q", got, wantCustom)
	}

	cfg.ICloudSync = true
	wantICloud := filepath.Join(home, "Library", "Mobile Documents", "com~apple~CloudDocs", "znote")
	if got := ResolveBufferDir(base, cfg, home, "darwin"); got != wantICloud {
		t.Fatalf("macOS iCloud 目录 = %q, 期望 %q", got, wantICloud)
	}

	if got := ResolveBufferDir(base, cfg, home, "linux"); got != wantCustom {
		t.Fatalf("非 darwin 下应忽略 iCloud 并回退自定义目录: got=%q want=%q", got, wantCustom)
	}
}

func TestPrepareWorkspaceDirMigrationAndNoClobber(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	ws, err := NewWorkspaceStore(src, "hello znote", true)
	if err != nil {
		t.Fatalf("初始化源工作区失败: %v", err)
	}
	if _, err := ws.SaveAsset([]byte("pngdata"), "png"); err != nil {
		t.Fatalf("保存源图片附件失败: %v", err)
	}

	migrated, err := PrepareWorkspaceDir(src, dst)
	if err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	if !migrated {
		t.Fatal("目标为空目录时应执行迁移")
	}
	dstWS, err := NewWorkspaceStore(dst, "should not use", false)
	if err != nil {
		t.Fatalf("打开目标工作区失败: %v", err)
	}
	active, _ := dstWS.ActiveBuffer()
	content, err := dstWS.LoadBufferContent(active.ID)
	if err != nil || content != "hello znote" {
		t.Fatalf("迁移后内容 = %q err=%v", content, err)
	}

	// 目标已存在 workspace.json 时再次迁移不得覆盖目标内容
	if err := dstWS.SaveBufferContent(active.ID, "existing synced content"); err != nil {
		t.Fatalf("更新目标内容失败: %v", err)
	}
	migrated, err = PrepareWorkspaceDir(src, dst)
	if err != nil {
		t.Fatalf("二次调用 PrepareWorkspaceDir 失败: %v", err)
	}
	if migrated {
		t.Fatal("目标已存在 workspace.json 时不应覆盖迁移")
	}
	got, _ := os.ReadFile(filepath.Join(dst, buffersDirName, active.FileName))
	if string(got) != "existing synced content" {
		t.Fatalf("目标内容被意外覆盖: %q", string(got))
	}
}
