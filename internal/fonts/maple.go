// Package fonts 提供随应用程序内置的开源 Maple Mono NF CN（SIL OFL 1.1）等宽字体资源。
// 本包仅依赖标准库，不得依赖 github.com/vivaui/viva。
package fonts

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/binary"
	"fmt"
	"io"
	"sync"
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
	faces := make([][]byte, len(embeddedFaceOrder))
	errs := make([]error, len(embeddedFaceOrder))
	var wg sync.WaitGroup
	for i, name := range embeddedFaceOrder {
		wg.Go(func() {
			faces[i], errs[i] = loadMapleFace(name)
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return faces, nil
}

func loadMapleFace(name string) ([]byte, error) {
	f, err := embeddedAssets.Open(name)
	if err != nil {
		return nil, fmt.Errorf("读取内置字体 %s 失败: %w", name, err)
	}
	defer f.Close()

	// gzip 尾部的 ISIZE 仅用于预分配，限制损坏的长度字段引起的分配。
	var raw bytes.Buffer
	var trailer [4]byte
	at, ok := f.(io.ReaderAt)
	if info, err := f.Stat(); ok && err == nil && info.Size() >= 4 {
		if _, err := at.ReadAt(trailer[:], info.Size()-4); err == nil {
			raw.Grow(int(min(binary.LittleEndian.Uint32(trailer[:]), 32<<20)) + bytes.MinRead)
		}
	}
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("解压内置字体 %s 失败: %w", name, err)
	}
	// 读到 EOF，让 gzip 校验 CRC 和长度。
	_, readErr := raw.ReadFrom(zr)
	closeErr := zr.Close()
	if readErr != nil {
		return nil, fmt.Errorf("读取解压后的字体 %s 失败: %w", name, readErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("关闭字体解压流 %s 失败: %w", name, closeErr)
	}
	return raw.Bytes(), nil
}
