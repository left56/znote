package vivaadapter

const testFixtureMath = `∞∞∞math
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

const testFixtureCJKIME = `∞∞∞text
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

const testFixturePolyglot = `∞∞∞python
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
