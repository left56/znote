// Package samples 提供用于功能验证、IME 测试与大文档性能基准的内置示例集合。
// 本包不得依赖 github.com/vivaui/viva。
package samples

import (
	"fmt"
	"strings"
)

// Sample 描述一个可一键载入的测试文档。
type Sample struct {
	ID          string
	Title       string
	Description string
	Content     string
}

const sampleMixedWorkspace = `# znote 工作区草稿（Heynote 完整版）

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
  "service": "znote-poc",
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
export ZNOTE_ENV="poc"
# 构建并运行性能基准测试
go build -o bin/znote ./cmd/znote
./bin/znote --bench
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

const sampleGo = `∞∞∞go
package cache

import "sync"

// Store 是一个简单的并发安全键值缓存示例。
type Store[K comparable, V any] struct {
	mu   sync.RWMutex
	data map[K]V
}

func New[K comparable, V any]() *Store[K, V] {
	return &Store[K, V]{data: make(map[K]V)}
}

func (s *Store[K, V]) Get(key K) (V, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.data[key]
	return val, ok
}

func (s *Store[K, V]) Set(key K, val V) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = val
}
`

const sampleJS = `∞∞∞javascript
// 轻量防抖工具函数
export function debounce(fn, wait = 300) {
  let timer = null;
  return (...args) => {
    if (timer) clearTimeout(timer);
    timer = setTimeout(() => {
      timer = null;
      fn(...args);
    }, wait);
  };
}

const search = debounce((query) => {
  console.log("searching:", query);
}, 150);

search("heynote viva");
`

const sampleJSON = `∞∞∞json
{
  "requestId": "req_20261229_abc123",
  "code": 0,
  "message": "成功",
  "data": {
    "items": [
      {
        "id": 101,
        "title": "评估 Viva UI 文本编辑器",
        "tags": ["go", "gui", "ime"],
        "score": 9.2
      },
      {
        "id": 102,
        "title": "验证 macOS 中文输入法候选框定位",
        "tags": ["macos", "cjk"],
        "score": 8.7
      }
    ],
    "total": 2,
    "hasMore": false
  }
}
`

const sampleSQL = `∞∞∞sql
-- 统计各语言块的使用分布与平均字符数
WITH block_stats AS (
  SELECT
    language,
    COUNT(*) AS total_blocks,
    AVG(char_length) AS avg_length
  FROM scratchpad_blocks
  WHERE deleted_at IS NULL
  GROUP BY language
)
SELECT language, total_blocks, avg_length
FROM block_stats
WHERE total_blocks >= 5
ORDER BY total_blocks DESC, avg_length DESC
LIMIT 50;
`

const sampleYAML = `∞∞∞yaml
server:
  host: "127.0.0.1"
  port: 8080
  tls: false
storage:
  dir: "~/.znote"
  autosave_interval_ms: 800
  recovery_enabled: true
languages:
  - text
  - go
  - javascript
  - typescript
  - json
  - sql
  - yaml
  - markdown
  - shell
`

const sampleMarkdown = `# 产品设计笔记：原生草稿本

## 核心原则
1. **单文档多块**：使用 ` + "`∞∞∞<lang>`" + ` 分隔，避免为每个块创建独立编辑器实例。
2. **极简界面**：编辑器区域占据窗口绝大部分面积，不堆砌传统 IDE 面板。
3. **输入法优先**：保证中文、Emoji、代理对与光标定位准确无误。

> 备注：所有配置与文档均以纯 UTF-8 文本落盘，方便检视与备份。
`

const sampleCJKIME = `∞∞∞text
# 中文输入法与 Unicode 补充平面测试样本

1. 中英混排：在 Go 与 Viva UI 中编辑中文字符串，观察等宽双格对齐是否整齐。
2. 候选词与组合态：请在此行末尾切换 macOS 拼音输入法输入“nihao”并确认候选窗位置。
3. Emoji 与 ZWJ 序列：🚀 🔥 ✅ 👨‍👩‍👧‍👦 🇨🇳 （按 Backspace 应整簇删除）
4. 补充平面汉字（UTF-16 代理对）：𠮷 𠀀 𪚥 （光标左右移动与选中应保持边界准确）
5. 标点混排：“中文引号”与 "ASCII引号"，全角括号（示例）与半角括号(sample)。
∞∞∞go
package ime

// 混排注释：验证高亮偏移不会因中文多字节 UTF-8 而错位 🚀
func hello() string {
	return "你好，世界 𠮷"
}
`

const sampleMath = `∞∞∞math
// 实时数学计算块（点击绿色结果按钮可快速复制）
radius = 5
area = radius^2 * PI
sqrt(9)

// 单位换算与变量单位延续：
13 inches in cm
time = 3900 seconds to minutes
time * 2

// 中文变量、百分比与分段汇总：
单价 = 199
数量 = 4
折后 = 单价 * 数量 - 15%
sum
`

const sampleHTMLCSS = `∞∞∞html
<section class="card">
  <h1>Heynote Native</h1>
  <p>支持 HTML 与 CSS 高亮与格式化</p>
</section>
∞∞∞css
.card {
  padding: 16px;
  color: #1f2328;
  background: #f5f7fa;
}
`

const samplePolyglot = `∞∞∞python
# Python 示例：支持 @decorator、"""docstring""" 与别名 py 检索
@dataclass
class NoteItem:
    title: str
    done: bool = False

def summarize(items: list[NoteItem]) -> str:
    return f"已完成 {sum(1 for i in items if i.done)} 项"
∞∞∞rust
#[derive(Debug, Clone)]
pub struct Scratch {
    pub title: String,
    pub lines: usize,
}

pub fn render_status(s: &Scratch) -> String {
    format!("{}: {} lines", s.title, s.lines)
}
∞∞∞css
.heynote-theme {
  accent: #3f9f6d;
  surface: rgb(245, 248, 246);
  highlight: hsl(149, 44%, 44%);
  muted: rgba(34, 43, 38, 0.72);
}
∞∞∞http
### 查询工作区状态
GET https://api.heynote.local/v1/buffers HTTP/1.1
Authorization: Bearer demo-token
Content-Type: application/json
∞∞∞math
// 离线参考汇率换算（支持 USD / EUR / CNY / JPY / GBP / HKD 等）
budget = 100 EUR in USD
budget * 2
100 USD to CNY
120 kmh in mph
5 m2 in ft2
`

// All 返回内置示例列表（不含动态生成的 1MB 大文档以外的高开销项；1MB 文档按需缓存）。
func All() []Sample {
	return []Sample{
		{ID: "workspace", Title: "多语言工作区", Description: "包含 Markdown/Go/JSON/SQL/YAML/Shell/Math 的综合示例", Content: sampleMixedWorkspace},
		{ID: "polyglot", Title: "多语言与高级特性", Description: "Python/Rust/CSS 行内颜色预览/HTTP/汇率 Math Block", Content: samplePolyglot},
		{ID: "math", Title: "Math 计算块", Description: "实时表达式、中文变量、百分比、分段汇总与单位换算", Content: sampleMath},
		{ID: "html-css", Title: "HTML / CSS", Description: "前端标签与样式语法高亮与格式化", Content: sampleHTMLCSS},
		{ID: "cjk-ime", Title: "中英混排 / IME", Description: "中文、Emoji、ZWJ 簇与 UTF-16 代理对专项样本", Content: sampleCJKIME},
		{ID: "go", Title: "Go 代码", Description: "泛型并发安全缓存示例", Content: sampleGo},
		{ID: "javascript", Title: "JavaScript", Description: "防抖函数与箭头函数", Content: sampleJS},
		{ID: "json", Title: "JSON 响应", Description: "包含中文字段的 API 响应", Content: sampleJSON},
		{ID: "sql", Title: "SQL 查询", Description: "CTE 聚合查询示例", Content: sampleSQL},
		{ID: "yaml", Title: "YAML 配置", Description: "分层配置与语言列表", Content: sampleYAML},
		{ID: "markdown", Title: "Markdown 笔记", Description: "标题、列表与引用", Content: sampleMarkdown},
		{ID: "large-1mb", Title: "大文档 (1 MB)", Description: "超过 1 MB 的多语言混合文档，用于滚动与搜索验证", Content: GenerateSizedDocument(1024*1024 + 4096)},
	}
}

// ByID 根据 ID 查找内置示例。
func ByID(id string) (Sample, bool) {
	for _, s := range All() {
		if s.ID == id {
			return s, true
		}
	}
	return Sample{}, false
}

// GenerateSizedDocument 生成至少 targetBytes 字节的确定性多语言块文档，用于基准测试。
func GenerateSizedDocument(targetBytes int) string {
	if targetBytes <= 0 {
		return ""
	}
	chunks := []string{
		"∞∞∞go\npackage bench\n\nimport \"fmt\"\n\nfunc compute(id int) string {\n\treturn fmt.Sprintf(\"item-%d\", id)\n}\n",
		"∞∞∞json\n{\n  \"id\": 1024,\n  \"name\": \"znote-bench\",\n  \"ok\": true,\n  \"note\": \"中文性能测试样本\"\n}\n",
		"∞∞∞sql\nSELECT id, name, updated_at FROM notes WHERE active = TRUE ORDER BY updated_at DESC LIMIT 20;\n",
		"∞∞∞markdown\n## 性能测试记录\n- 支持多语言块与语法高亮\n- 验证大文档下的搜索、滚动与输入延迟\n",
	}
	var b strings.Builder
	b.Grow(targetBytes + 256)
	i := 0
	for b.Len() < targetBytes {
		b.WriteString(chunks[i%len(chunks)])
		if i%4 == 0 {
			fmt.Fprintf(&b, "// segment=%d token=heynote_target_match\n", i)
		}
		i++
	}
	return b.String()
}
