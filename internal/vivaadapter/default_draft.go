package vivaadapter

// DefaultScratchpadContent 是首次启动或空工作区时创建的默认多语言草稿内容。
const DefaultScratchpadContent = `# znote 工作区草稿（Heynote 完整版）

欢迎使用 **Viva UI** 原生渲染的多语言块草稿本！默认块类型为 **Markdown**，并支持图片粘贴与图文混排。

- [x] ⌘ + Enter 在当前块下方添加新块，⌥ + Enter 在上方添加
- [x] ⌘ + Shift + P 打开命令面板，⌘ + P 打开笔记选择器
- [ ] ⌘ + V 粘贴图片自动切换为「图文」块，框内直接渲染并支持拖拽缩放
- [ ] 选中图片后可用 ⌘+= / ⌘+- / 1:1 调整大小，点「复制」或 ⌘+C 复制原图
∞∞∞go
package main

import "fmt"

// greet 输出问候语并展示 Go 语法高亮
func greet(names []string) {
	for i, name := range names {
		if name == "" {
			continue
		}
		fmt.Printf("%d: 你好, %s!\n", i+1, name)
	}
}

func main() {
	greet([]string{"Viva", "Heynote", "中文"})
}
∞∞∞json
{
  "service": "znote",
  "version": "0.1.0",
  "status": "ok",
  "features": ["blocks", "syntax", "ime", "search"],
  "metrics": {
    "blocks": 6,
    "utf8": true,
    "latencyMs": 1.4
  }
}
∞∞∞sql
-- 查询最近 7 天活跃用户及其笔记块数量
SELECT u.id, u.name, COUNT(b.id) AS block_count
FROM users u
LEFT JOIN note_blocks b ON b.user_id = u.id
WHERE u.active = TRUE
GROUP BY u.id, u.name
ORDER BY block_count DESC
LIMIT 20;
∞∞∞yaml
app:
  name: znote
  theme: dark
  autosave_ms: 800
editor:
  font_size: 14
  tab_width: 4
  wrap: true
  show_line_numbers: true
∞∞∞shell
#!/usr/bin/env bash
export ZNOTE_ENV="dev"
# 构建并运行主应用
make build && make run
∞∞∞math
// 云端月度成本估算（支持变量、百分比、分段汇总与单位换算）
servers = 3
unit_price = 128
subtotal = servers * unit_price
discount = 15% of subtotal
monthly = subtotal - discount
sum

2.5 km in m
2048 mb in gb
100 c in f
`
