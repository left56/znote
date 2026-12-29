package langservice

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"strings"

	"github.com/left56/znote/internal/blockengine"
)

// Format 对指定语言的块正文进行格式化。
// Go 使用标准库 go/format，JSON 使用 encoding/json，其他语言提供基础空白规范化或原样返回提示。
func Format(language, content string) (string, error) {
	norm := blockengine.NormalizeLanguage(language)
	switch norm {
	case blockengine.LangGo:
		out, err := format.Source([]byte(content))
		if err != nil {
			return "", fmt.Errorf("Go 格式化失败: %w", err)
		}
		return strings.TrimSuffix(string(out), "\n"), nil

	case blockengine.LangJSON:
		var buf bytes.Buffer
		if err := json.Indent(&buf, []byte(strings.TrimSpace(content)), "", "  "); err != nil {
			return "", fmt.Errorf("JSON 格式化失败: %w", err)
		}
		return buf.String(), nil

	case blockengine.LangSQL:
		return formatSQLBasic(content), nil

	case blockengine.LangYAML:
		return trimTrailingSpacesPerLine(content), nil

	default:
		return trimTrailingSpacesPerLine(content), nil
	}
}

func formatSQLBasic(content string) string {
	keywords := []string{"FROM", "WHERE", "LEFT JOIN", "INNER JOIN", "RIGHT JOIN", "GROUP BY", "ORDER BY", "HAVING", "LIMIT"}
	s := trimTrailingSpacesPerLine(content)
	for _, kw := range keywords {
		target := " " + kw + " "
		if strings.Contains(s, target) {
			s = strings.ReplaceAll(s, target, "\n"+kw+" ")
		}
	}
	return s
}

func trimTrailingSpacesPerLine(content string) string {
	lines := strings.Split(content, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return strings.Join(lines, "\n")
}
