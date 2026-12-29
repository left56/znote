// Package bench 负责在真实硬件与真实 Viva 组件上采集 10KB/100KB/1MB/10MB 的性能指标。
// 所有指标均由运行时实际测量得出，禁止任何硬编码或伪造数据。
package bench

import (
	"fmt"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/langservice"
	"github.com/left56/znote/internal/samples"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/text/find"
)

// Environment 记录运行基准测试的真实硬件、系统与构建环境。
type Environment struct {
	OS        string
	Arch      string
	GoVersion string
	CPU       string
	CPUCores  int
	MemoryGB  float64
	BuildMode string
}

// SizeResult 保存单一文档规模下的全部实测指标。
type SizeResult struct {
	Label            string
	TargetBytes      int
	ActualBytes      int
	Lines            int
	Blocks           int
	LoadMs           float64
	FirstRenderMs    float64
	TypingMs         float64
	TypingFoldedMs   float64
	ScrollAvgMs      float64
	ScrollP95Ms      float64
	SearchLiteralMs  float64
	SearchRegexpMs   float64
	SearchMatches    int
	HighlightViewMs  float64
	HighlightFullMs  float64
	MemoryDeltaMB    float64
}

// Report 汇总环境信息与全部规模的基准结果。
type Report struct {
	Env     Environment
	Results []SizeResult
	RanAt   time.Time
}

// DetectEnvironment 读取本机硬件与 Go 运行时环境信息。
func DetectEnvironment() Environment {
	env := Environment{
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		GoVersion: runtime.Version(),
		CPU:       runtime.GOARCH,
		CPUCores:  runtime.NumCPU(),
		BuildMode: "go build / default",
	}
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("sysctl", "-n", "machdep.cpu.brand_string").Output(); err == nil {
			s := strings.TrimSpace(string(out))
			if s != "" {
				env.CPU = s
			}
		}
		if out, err := exec.Command("sysctl", "-n", "hw.memsize").Output(); err == nil {
			if bytesVal, err := strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64); err == nil {
				env.MemoryGB = float64(bytesVal) / (1024 * 1024 * 1024)
			}
		}
	}
	return env
}

// RunAll 执行 10KB、100KB、1MB、10MB 四档规模的完整性能基准测试。
func RunAll() Report {
	cases := []struct {
		label string
		size  int
	}{
		{"Small (10 KB)", 10 * 1024},
		{"Medium (100 KB)", 100 * 1024},
		{"Large (1 MB)", 1024 * 1024},
		{"Very Large (10 MB)", 10 * 1024 * 1024},
	}

	report := Report{
		Env:   DetectEnvironment(),
		RanAt: time.Now(),
	}
	for _, tc := range cases {
		report.Results = append(report.Results, runOne(tc.label, tc.size))
	}
	return report
}

func runOne(label string, targetBytes int) SizeResult {
	content := samples.GenerateSizedDocument(targetBytes)
	res := SizeResult{
		Label:       label,
		TargetBytes: targetBytes,
		ActualBytes: len(content),
	}

	// 1. 内存基线测量与文档加载耗时（text.NewEditor + blockengine.Parse）
	runtime.GC()
	var mBefore, mAfter runtime.MemStats
	runtime.ReadMemStats(&mBefore)

	t0 := time.Now()
	doc := text.NewEditor(content)
	idx := blockengine.Parse(doc.String(), nil)
	res.LoadMs = msSince(t0)

	runtime.ReadMemStats(&mAfter)
	if mAfter.HeapAlloc > mBefore.HeapAlloc {
		res.MemoryDeltaMB = float64(mAfter.HeapAlloc-mBefore.HeapAlloc) / (1024 * 1024)
	}
	res.Lines = len(idx.LineStarts)
	res.Blocks = len(idx.Blocks)

	// 2. 首帧渲染耗时（真实 components.CodeEditor.Paint）
	theme := gfx.DarkTheme()
	canvas := new(gfx.Canvas)
	view := new(components.CodeEditor)
	bounds := gfx.Rect{Width: 1120, Height: 720}
	var tokBuf []langservice.Token
	highlightLine := func(_ string, lineIndex int, line string, dst []components.CodeEditorRun) []components.CodeEditorRun {
		lang := blockengine.LangText
		if b, _ := idx.BlockAtLine(lineIndex); b != nil {
			lang = b.Language
		}
		tokBuf = langservice.HighlightLine(lang, line, tokBuf[:0])
		for _, tok := range tokBuf {
			if tok.Kind != langservice.TokenPlain && tok.End > tok.Start {
				dst = append(dst, components.CodeEditorRun{Start: tok.Start, End: tok.End, Color: theme.Foreground})
			}
		}
		return dst
	}
	snap := components.CodeEditorSnapshot{
		ID:            gfx.Item(1),
		Label:         "BenchEditor",
		Value:         doc.String(),
		LineNumbers:   true,
		CurrentLine:   true,
		MatchBrackets: true,
		FoldGutter:    true,
		Wrap:          false,
		TabWidth:      4,
		HighlightLine: highlightLine,
	}

	canvas.Reset()
	canvas.BeginFrame()
	tRender := time.Now()
	view.Paint(canvas, theme, bounds, snap)
	res.FirstRenderMs = msSince(tRender)
	canvas.EndFrame()

	// 3. 输入延迟测量（无折叠）：插入字符 -> 块重新解析 -> Paint 渲染帧
	doc.SetSelection(text.Range{Start: 0, End: 0})
	typingRuns := 10
	tType := time.Now()
	for i := 0; i < typingRuns; i++ {
		doc.Insert("a")
		val := doc.String()
		idx = blockengine.Parse(val, idx)
		snap.Value = val
		snap.Caret = doc.ByteOffset(doc.Caret())
		canvas.Reset()
		canvas.BeginFrame()
		view.Paint(canvas, theme, bounds, snap)
		canvas.EndFrame()
	}
	res.TypingMs = msSince(tType) / float64(typingRuns)

	// 4. 输入延迟测量（含 1 个折叠块）：验证 Viva refit 退化影响
	if len(idx.Blocks) > 1 && idx.Blocks[1].EndLine > idx.Blocks[1].StartLine {
		snap.FoldedLines = []components.CodeEditorFoldRange{
			{Header: idx.Blocks[1].StartLine, LastLine: idx.Blocks[1].EndLine},
		}
		// 预热一次以进入折叠布局态
		canvas.Reset()
		canvas.BeginFrame()
		view.Paint(canvas, theme, bounds, snap)
		canvas.EndFrame()

		foldRuns := 5
		tFold := time.Now()
		for i := 0; i < foldRuns; i++ {
			doc.Insert("b")
			val := doc.String()
			idx = blockengine.Parse(val, idx)
			snap.Value = val
			snap.Caret = doc.ByteOffset(doc.Caret())
			canvas.Reset()
			canvas.BeginFrame()
			view.Paint(canvas, theme, bounds, snap)
			canvas.EndFrame()
		}
		res.TypingFoldedMs = msSince(tFold) / float64(foldRuns)
		snap.FoldedLines = nil
	}

	// 5. 滚动性能（60 帧垂直滚动平均与 P95）
	maxY := view.MaxScrollY()
	if maxY > 0 {
		scrollSamples := make([]float64, 0, 60)
		step := maxY / 60
		for i := 0; i < 60; i++ {
			view.SetScrollY(float32(i) * step)
			canvas.Reset()
			canvas.BeginFrame()
			ts := time.Now()
			view.Paint(canvas, theme, bounds, snap)
			scrollSamples = append(scrollSamples, msSince(ts))
			canvas.EndFrame()
		}
		sort.Float64s(scrollSamples)
		sum := 0.0
		for _, v := range scrollSamples {
			sum += v
		}
		res.ScrollAvgMs = sum / float64(len(scrollSamples))
		res.ScrollP95Ms = scrollSamples[int(float64(len(scrollSamples)-1)*0.95)]
	}

	// 6. 搜索延迟（字面量与正则）
	var fs find.Session
	fs.Query.Insert("heynote_target_match")
	tSearchLit := time.Now()
	fs.Update(doc.String())
	res.SearchLiteralMs = msSince(tSearchLit)
	res.SearchMatches = len(fs.Matches())

	var fsRe find.Session
	fsRe.Options.Regexp = true
	fsRe.Query.Insert(`item-\d+`)
	tSearchRe := time.Now()
	fsRe.Update(doc.String())
	res.SearchRegexpMs = msSince(tSearchRe)

	// 7. 语法高亮延迟（单视口 40 行 vs 全文）
	val := doc.String()
	lines := strings.Split(val, "\n")
	var hBuf []langservice.Token
	viewLimit := min(40, len(lines))
	tHV := time.Now()
	for i := 0; i < viewLimit; i++ {
		lang := blockengine.LangText
		if b, _ := idx.BlockAtLine(i); b != nil {
			lang = b.Language
		}
		hBuf = langservice.HighlightLine(lang, lines[i], hBuf[:0])
	}
	res.HighlightViewMs = msSince(tHV)

	tHF := time.Now()
	for i, line := range lines {
		lang := blockengine.LangText
		if b, _ := idx.BlockAtLine(i); b != nil {
			lang = b.Language
		}
		hBuf = langservice.HighlightLine(lang, line, hBuf[:0])
	}
	res.HighlightFullMs = msSince(tHF)

	return res
}

func msSince(start time.Time) float64 {
	return float64(time.Since(start).Microseconds()) / 1000.0
}

// FormatMarkdown 将基准结果格式化为中文 Markdown 报告表格。
func (r Report) FormatMarkdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "- 测试时间：%s\n", r.RanAt.Format("2006-01-02 15:04:05 MST"))
	fmt.Fprintf(&b, "- 操作系统 / 架构：%s / %s\n", r.Env.OS, r.Env.Arch)
	fmt.Fprintf(&b, "- CPU：%s（%d 核）\n", r.Env.CPU, r.Env.CPUCores)
	if r.Env.MemoryGB > 0 {
		fmt.Fprintf(&b, "- 内存：%.1f GB\n", r.Env.MemoryGB)
	}
	fmt.Fprintf(&b, "- Go 版本：%s\n\n", r.Env.GoVersion)

	b.WriteString("| 档位 | 实际大小 | 行数 | 块数 | 加载 (ms) | 首帧 (ms) | 输入/无折叠 (ms) | 输入/含折叠 (ms) | 滚动均/P95 (ms) | 字面量搜索 (ms) | 正则搜索 (ms) | 视口40行高亮 (ms) | 全文高亮 (ms) | 堆内存增量 (MB) |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, x := range r.Results {
		fmt.Fprintf(&b, "| %s | %.1f KB | %d | %d | %.2f | %.2f | %.2f | %.2f | %.2f / %.2f | %.2f (%d) | %.2f | %.3f | %.2f | %.2f |\n",
			x.Label, float64(x.ActualBytes)/1024.0, x.Lines, x.Blocks,
			x.LoadMs, x.FirstRenderMs, x.TypingMs, x.TypingFoldedMs,
			x.ScrollAvgMs, x.ScrollP95Ms, x.SearchLiteralMs, x.SearchMatches,
			x.SearchRegexpMs, x.HighlightViewMs, x.HighlightFullMs, x.MemoryDeltaMB)
	}
	return b.String()
}
