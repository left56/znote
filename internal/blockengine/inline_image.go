package blockengine

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	inlineImgPrefix = "[[img:"
	inlineImgSuffix = "]]"
)

// InlineImageToken 描述单行文本中的内联图片令牌（[[img:<path>]] 或 [[img:<path>|w=<width>]]）。
// 仅依赖标准库，随纯 UTF-8 文档持久化并原生支持 Undo / Redo。
type InlineImageToken struct {
	// Start / End 为令牌在所在行中的半开字节偏移区间 [Start, End)。
	Start int
	End   int
	// Path 为相对或绝对图片路径（如 "assets/a1b2c3d4e5f60708.png"）。
	Path string
	// Width 为用户期望的逻辑像素宽度；0 表示使用默认初始宽度。
	Width int
}

// ContainsInlineImage 快速判断字符串是否可能包含内联图片令牌。
func ContainsInlineImage(s string) bool {
	return strings.Contains(s, inlineImgPrefix)
}

// FormatInlineImageToken 生成内联图片令牌字符串。
func FormatInlineImageToken(path string, width int) string {
	p := strings.TrimSpace(path)
	if width > 0 {
		return fmt.Sprintf("%s%s|w=%d%s", inlineImgPrefix, p, width, inlineImgSuffix)
	}
	return inlineImgPrefix + p + inlineImgSuffix
}

// ParseInlineImages 解析单行内所有合法的 [[img:...]] 内联图片令牌，按 Start 升序返回。
func ParseInlineImages(line string) []InlineImageToken {
	if !ContainsInlineImage(line) {
		return nil
	}
	var out []InlineImageToken
	offset := 0
	for offset < len(line) {
		relStart := strings.Index(line[offset:], inlineImgPrefix)
		if relStart < 0 {
			break
		}
		start := offset + relStart
		bodyStart := start + len(inlineImgPrefix)
		relEnd := strings.Index(line[bodyStart:], inlineImgSuffix)
		if relEnd < 0 {
			break
		}
		end := bodyStart + relEnd + len(inlineImgSuffix)
		body := strings.TrimSpace(line[bodyStart : bodyStart+relEnd])
		if body == "" || strings.ContainsAny(body, "\r\n") {
			offset = end
			continue
		}
		pathPart := body
		width := 0
		if sep := strings.IndexByte(body, '|'); sep >= 0 {
			pathPart = strings.TrimSpace(body[:sep])
			params := body[sep+1:]
			for _, part := range strings.Split(params, "|") {
				kv := strings.TrimSpace(part)
				if strings.HasPrefix(kv, "w=") {
					if v, err := strconv.Atoi(strings.TrimSpace(kv[2:])); err == nil && v > 0 {
						width = v
					}
				}
			}
		}
		if pathPart != "" {
			out = append(out, InlineImageToken{
				Start: start,
				End:   end,
				Path:  pathPart,
				Width: width,
			})
		}
		offset = end
	}
	return out
}
