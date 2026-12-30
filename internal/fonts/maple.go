// Package fonts 提供随应用程序内置的开源 Maple Mono NF CN（SIL OFL 1.1）等宽字体资源。
// 本包仅依赖标准库，不得依赖 github.com/vivaui/viva。
package fonts

import (
	"bytes"
	"compress/gzip"
	"embed"
	"fmt"
	"io"
)

// DefaultMonoFamily 是内置默认等宽字体家族名（与 TTF 内部 name ID 16/1 保持一致）。
const DefaultMonoFamily = "Maple Mono NF CN"

//go:embed assets/*.ttf.gz
var embeddedAssets embed.FS

var embeddedFaceOrder = []string{
	"assets/MapleMono-NF-CN-Regular.ttf.gz",
	"assets/MapleMono-NF-CN-Italic.ttf.gz",
}

// MapleMonoTTFData 解压并返回内置的 Maple Mono NF CN TrueType 字体字节（Regular、Italic）。
func MapleMonoTTFData() ([][]byte, error) {
	faces := make([][]byte, 0, len(embeddedFaceOrder))
	for _, name := range embeddedFaceOrder {
		compressed, err := embeddedAssets.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("读取内置字体 %s 失败: %w", name, err)
		}
		zr, err := gzip.NewReader(bytes.NewReader(compressed))
		if err != nil {
			return nil, fmt.Errorf("解压内置字体 %s 失败: %w", name, err)
		}
		raw, readErr := io.ReadAll(zr)
		closeErr := zr.Close()
		if readErr != nil {
			return nil, fmt.Errorf("读取解压后的字体 %s 失败: %w", name, readErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("关闭字体解压流 %s 失败: %w", name, closeErr)
		}
		faces = append(faces, raw)
	}
	return faces, nil
}
