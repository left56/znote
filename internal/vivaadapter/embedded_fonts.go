package vivaadapter

import (
	"errors"
	"sync"

	"github.com/left56/znote/internal/fonts"
	vivaapp "github.com/vivaui/viva/app"
)

var (
	embeddedFontsOnce   sync.Once
	embeddedFontsFamily = fonts.DefaultMonoFamily
	embeddedFontsErr    error
)

// EnsureEmbeddedFontsRegistered 在当前进程中一次性解压并注册内置 Maple Mono NF CN 字体（Regular + Italic）。
// 注册句柄保留至进程退出，避免用户未在系统安装该字体时回退到其他字体。
func EnsureEmbeddedFontsRegistered() (string, error) {
	embeddedFontsOnce.Do(func() {
		faces, err := fonts.MapleMonoTTFData()
		if err != nil {
			embeddedFontsErr = err
			return
		}
		var firstFamily string
		var regErrs []error
		for _, raw := range faces {
			family, _, err := vivaapp.RegisterFont(raw)
			if err != nil {
				if errors.Is(err, vivaapp.ErrUnsupported) {
					return
				}
				regErrs = append(regErrs, err)
				continue
			}
			if firstFamily == "" && family != "" {
				firstFamily = family
			}
		}
		if firstFamily != "" {
			embeddedFontsFamily = firstFamily
		}
		if firstFamily == "" && len(regErrs) > 0 {
			embeddedFontsErr = errors.Join(regErrs...)
		}
	})
	return embeddedFontsFamily, embeddedFontsErr
}

// EmbeddedDefaultFontFamily 返回内置默认等宽字体家族名。
func EmbeddedDefaultFontFamily() string {
	family, _ := EnsureEmbeddedFontsRegistered()
	if family == "" {
		return fonts.DefaultMonoFamily
	}
	return family
}
