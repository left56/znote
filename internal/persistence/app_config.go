package persistence

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	// AppConfigFileName 是保存于配置目录（如 ~/.znote）下的引导配置文件名。
	// 该文件独立于笔记目录，确保切换自定义路径或开启 iCloud 同步后启动仍能定位目标目录。
	AppConfigFileName = "config.json"
	// ICloudAppFolderName 是 macOS iCloud Drive 下用于同步笔记的应用目录名。
	ICloudAppFolderName = "znote"

	// ThemeModeSystem 表示主题颜色跟随操作系统亮/暗模式。
	ThemeModeSystem = "system"
	// ThemeModeDark 表示固定使用暗色主题。
	ThemeModeDark = "dark"
	// ThemeModeLight 表示固定使用亮色主题。
	ThemeModeLight = "light"
)

// GlobalHotkeyConfig 描述系统级全局呼出/隐藏热键配置。
type GlobalHotkeyConfig struct {
	Enabled bool   `json:"enabled"`
	Meta    bool   `json:"meta"`
	Shift   bool   `json:"shift"`
	Ctrl    bool   `json:"ctrl"`
	Alt     bool   `json:"alt"`
	Key     string `json:"key"`
}

// AppConfig 存储不随笔记仓库迁移的全局应用配置（路径、iCloud、热键、窗口行为与快捷键重绑）。
type AppConfig struct {
	Version          int                `json:"version"`
	Language         string             `json:"language,omitempty"`
	ThemeMode        string             `json:"theme_mode,omitempty"`
	UseCustomPath    bool               `json:"use_custom_path"`
	CustomBufferPath string             `json:"custom_buffer_path,omitempty"`
	ICloudSync       bool               `json:"icloud_sync"`
	GlobalHotkey     GlobalHotkeyConfig `json:"global_hotkey"`
	ShowInMenuBar    bool               `json:"show_in_menu_bar"`
	AlwaysOnTop      bool               `json:"always_on_top"`
	StartHidden      bool               `json:"start_hidden"`
	KeyBindings      map[string]string  `json:"key_bindings,omitempty"`
}

// NormalizeThemeMode 将主题模式字符串规范化为 system / dark / light（默认 system）。
func NormalizeThemeMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case ThemeModeDark:
		return ThemeModeDark
	case ThemeModeLight:
		return ThemeModeLight
	case "", ThemeModeSystem, "auto":
		return ThemeModeSystem
	default:
		return ThemeModeSystem
	}
}

// DefaultAppConfig 返回默认全局应用配置。
func DefaultAppConfig() AppConfig {
	return AppConfig{
		Version:   1,
		Language:  "zh-CN",
		ThemeMode: ThemeModeSystem,
		GlobalHotkey: GlobalHotkeyConfig{
			Enabled: false,
			Meta:    true,
			Shift:   true,
			Key:     "H",
		},
		KeyBindings: make(map[string]string),
	}
}

func normalizeAppConfig(cfg *AppConfig) {
	if cfg.Version <= 0 {
		cfg.Version = 1
	}
	cfg.Language = strings.TrimSpace(cfg.Language)
	if cfg.Language == "" {
		cfg.Language = "zh-CN"
	}
	cfg.ThemeMode = NormalizeThemeMode(cfg.ThemeMode)
	cfg.GlobalHotkey.Key = strings.ToUpper(strings.TrimSpace(cfg.GlobalHotkey.Key))
	if cfg.GlobalHotkey.Key == "" {
		cfg.GlobalHotkey.Key = "H"
	}
	if !cfg.GlobalHotkey.Meta && !cfg.GlobalHotkey.Shift && !cfg.GlobalHotkey.Ctrl && !cfg.GlobalHotkey.Alt {
		cfg.GlobalHotkey.Meta = true
		cfg.GlobalHotkey.Shift = true
	}
	cfg.CustomBufferPath = strings.TrimSpace(cfg.CustomBufferPath)
	if cfg.ICloudSync && cfg.UseCustomPath {
		cfg.UseCustomPath = false
	}
	if cfg.KeyBindings == nil {
		cfg.KeyBindings = make(map[string]string)
	}
}

// LoadAppConfig 从 configDir/config.json 读取全局配置；文件不存在或为空目录时返回默认配置。
func LoadAppConfig(configDir string) (AppConfig, error) {
	cfg := DefaultAppConfig()
	if strings.TrimSpace(configDir) == "" {
		return cfg, nil
	}
	path := filepath.Join(configDir, AppConfigFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("读取应用配置失败: %w", err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultAppConfig(), fmt.Errorf("解析应用配置失败: %w", err)
	}
	normalizeAppConfig(&cfg)
	return cfg, nil
}

// SaveAppConfig 原子写入 configDir/config.json。configDir 为空时为内存模式直接跳过。
func SaveAppConfig(configDir string, cfg AppConfig) error {
	if strings.TrimSpace(configDir) == "" {
		return nil
	}
	normalizeAppConfig(&cfg)
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}
	encoded, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化应用配置失败: %w", err)
	}
	return atomicWriteFile(filepath.Join(configDir, AppConfigFileName), encoded, 0o644)
}

// ICloudDriveRoot 返回 macOS iCloud Drive 根目录路径。
func ICloudDriveRoot(homeDir string) string {
	return filepath.Join(homeDir, "Library", "Mobile Documents", "com~apple~CloudDocs")
}

// ICloudBufferDir 返回 macOS iCloud Drive 下以应用名命名的笔记存储目录。
func ICloudBufferDir(homeDir, appName string) string {
	appName = strings.TrimSpace(appName)
	if appName == "" {
		appName = ICloudAppFolderName
	}
	return filepath.Join(ICloudDriveRoot(homeDir), appName)
}

// ICloudDriveAvailable 检查本机是否已存在可访问的 iCloud Drive 根目录。
func ICloudDriveAvailable(homeDir string) bool {
	if strings.TrimSpace(homeDir) == "" {
		return false
	}
	info, err := os.Stat(ICloudDriveRoot(homeDir))
	return err == nil && info.IsDir()
}

// ExpandHome 将以 ~ 或 ~/ 开头的路径展开为基于 homeDir 的绝对路径。
func ExpandHome(path, homeDir string) string {
	path = strings.TrimSpace(path)
	if path == "" || homeDir == "" {
		return path
	}
	if path == "~" {
		return homeDir
	}
	if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		return filepath.Join(homeDir, path[2:])
	}
	return path
}

// ResolveBufferDir 按优先级解析实际生效的笔记缓冲区存储目录：
// macOS iCloud 同步 > 自定义路径 > 默认 baseDir。baseDir 为空时保持内存模式返回 ""。
func ResolveBufferDir(baseDir string, cfg AppConfig, homeDir, goos string) string {
	if strings.TrimSpace(baseDir) == "" {
		return ""
	}
	if goos == "darwin" && cfg.ICloudSync && strings.TrimSpace(homeDir) != "" {
		return filepath.Clean(ICloudBufferDir(homeDir, ICloudAppFolderName))
	}
	if cfg.UseCustomPath && strings.TrimSpace(cfg.CustomBufferPath) != "" {
		return filepath.Clean(ExpandHome(cfg.CustomBufferPath, homeDir))
	}
	return filepath.Clean(baseDir)
}

// PrepareWorkspaceDir 确保目标工作区目录就绪；若目标尚无 workspace.json 且源目录存在有效工作区，
// 则将 workspace.json、buffers/ 与 assets/ 非破坏性复制到目标目录。
// 目标已存在 workspace.json 时绝不覆盖（避免冲掉 iCloud 或其他目录中已同步的笔记）。
func PrepareWorkspaceDir(srcDir, dstDir string) (migrated bool, err error) {
	if strings.TrimSpace(dstDir) == "" {
		return false, nil
	}
	for _, sub := range []string{dstDir, filepath.Join(dstDir, buffersDirName), filepath.Join(dstDir, assetsDirName)} {
		if err := os.MkdirAll(sub, 0o755); err != nil {
			return false, fmt.Errorf("创建目标工作区目录失败: %w", err)
		}
	}
	dstIndex := filepath.Join(dstDir, workspaceFileName)
	if _, err := os.Stat(dstIndex); err == nil {
		return false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("检查目标工作区索引失败: %w", err)
	}

	if strings.TrimSpace(srcDir) == "" || filepath.Clean(srcDir) == filepath.Clean(dstDir) {
		return false, nil
	}
	srcIndex := filepath.Join(srcDir, workspaceFileName)
	indexData, err := os.ReadFile(srcIndex)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("读取源工作区索引失败: %w", err)
	}

	for _, sub := range []string{buffersDirName, assetsDirName} {
		srcSub := filepath.Join(srcDir, sub)
		dstSub := filepath.Join(dstDir, sub)
		if err := copyDirFiles(srcSub, dstSub); err != nil {
			return false, err
		}
	}
	if err := atomicWriteFile(dstIndex, indexData, 0o644); err != nil {
		return false, fmt.Errorf("迁移工作区索引失败: %w", err)
	}
	return true, nil
}

func copyDirFiles(srcDir, dstDir string) error {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("读取目录 %s 失败: %w", srcDir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		srcPath := filepath.Join(srcDir, entry.Name())
		dstPath := filepath.Join(dstDir, entry.Name())
		data, err := os.ReadFile(srcPath)
		if err != nil {
			return fmt.Errorf("读取文件 %s 失败: %w", srcPath, err)
		}
		if err := atomicWriteFile(dstPath, data, 0o644); err != nil {
			return fmt.Errorf("复制文件到 %s 失败: %w", dstPath, err)
		}
	}
	return nil
}
