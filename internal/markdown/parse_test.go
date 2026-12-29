package markdown

import (
	"strings"
	"testing"
)

func TestParseMarkdownBlocksAndInline(t *testing.T) {
	doc := `# 主标题

这是包含 **粗体**、*斜体*、` + "`code`" + ` 与 [链接](https://heynote.com) 的段落。

![架构图](assets/demo.png)

前文 ![内联图](assets/inline.png) 后文

- [ ] 待办事项
- [x] 已完成事项
1. 第一步

> 引用说明

---

| 键 | 值 |
| --- | --- |
| lang | markdown |

` + "```go\npackage main\n```"

	nodes := Parse(doc)
	countKind := func(k NodeKind) int {
		n := 0
		for _, nd := range nodes {
			if nd.Kind == k {
				n++
			}
		}
		return n
	}
	if countKind(NodeHeading) != 1 || countKind(NodeImage) != 1 || countKind(NodeListItem) != 3 ||
		countKind(NodeBlockquote) != 1 || countKind(NodeDivider) != 1 || countKind(NodeTable) != 1 ||
		countKind(NodeCodeBlock) != 1 {
		t.Fatalf("节点分类统计异常: %+v", nodes)
	}

	// 检查段落内混排图片解析
	foundInlineImg := false
	for _, nd := range nodes {
		if nd.Kind == NodeParagraph {
			for _, sp := range nd.Spans {
				if sp.Kind == SpanImage && sp.URL == "assets/inline.png" {
					foundInlineImg = true
				}
			}
		}
	}
	if !foundInlineImg {
		t.Fatal("未解析出段落内的混排图片 SpanImage")
	}

	// 检查复选框切换
	var todoLine int
	for _, nd := range nodes {
		if nd.Kind == NodeListItem && nd.HasCheck && !nd.Checked {
			todoLine = nd.LineIndex
			break
		}
	}
	toggled, ok := ToggleCheckbox(doc, todoLine)
	if !ok || !strings.Contains(toggled, "- [x] 待办事项") {
		t.Fatalf("ToggleCheckbox 失败: ok=%v doc=%q", ok, toggled)
	}
	back, ok := ToggleCheckbox(toggled, todoLine)
	if !ok || !strings.Contains(back, "- [ ] 待办事项") {
		t.Fatalf("ToggleCheckbox 反向切换失败: ok=%v", ok)
	}
}
