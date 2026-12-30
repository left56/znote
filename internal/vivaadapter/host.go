package vivaadapter

import (
	"github.com/left56/znote/internal/persistence"
	vivaapp "github.com/vivaui/viva/app"
)

// HostController 将原生桌面窗口与系统级能力（全局热键、置顶、菜单栏图标、目录选择弹窗）
// 解耦为接口，便于 cmd/znote 接入真实 macOS 运行时，同时保持 headless 测试纯内存可测。
type HostController interface {
	ApplyGlobalHotkey(cfg persistence.GlobalHotkeyConfig) error
	SetAlwaysOnTop(enabled bool) error
	SetShowInMenuBar(enabled bool) error
	PickDirectory(initialDir string) (string, error)
	OpenDirectoryInFileManager(dir string) error
}

// SetHost 绑定原生宿主控制器，并立即应用持久化中的全局热键、窗口置顶与菜单栏图标配置。
func (a *App) SetHost(host HostController) {
	a.host = host
	if host == nil {
		return
	}
	if err := host.SetAlwaysOnTop(a.appConfig.AlwaysOnTop); err != nil {
		a.statusNotice = "设置窗口置顶失败: " + err.Error()
	}
	if err := host.SetShowInMenuBar(a.appConfig.ShowInMenuBar); err != nil {
		a.statusNotice = "设置菜单栏图标失败: " + err.Error()
	}
	if err := host.ApplyGlobalHotkey(a.appConfig.GlobalHotkey); err != nil {
		a.hotkeyErr = err.Error()
	} else {
		a.hotkeyErr = ""
	}
}

func (a *App) pickDirectory(initialDir string) (string, error) {
	if a.host != nil {
		return a.host.PickDirectory(initialDir)
	}
	return vivaapp.OpenDirectory(vivaapp.OpenDirectoryOptions{
		Title:            "选择笔记存储目录",
		InitialDirectory: initialDir,
		ShowHiddenFiles:  true,
	})
}

func (a *App) openDirectoryInFileManager(dir string) error {
	if a.host != nil {
		return a.host.OpenDirectoryInFileManager(dir)
	}
	return vivaapp.OpenPath(dir)
}
