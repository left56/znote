package vivaadapter

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/left56/znote/internal/bench"
	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/editorcore"
	"github.com/left56/znote/internal/langservice"
	"github.com/left56/znote/internal/mathblock"
	"github.com/left56/znote/internal/persistence"
	"github.com/left56/znote/internal/samples"
	vivaapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/text/find"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/codeeditor"
)

// Options 配置 znote 主工作区启动参数。
type Options struct {
	DataDir         string
	InitialSampleID string
	DarkTheme       bool
	DisableAutosave bool
}

// FindScope 表示查找与替换的作用范围。
type FindScope uint8

const (
	// FindScopeCurrentBlock 仅在当前激活块正文内查询（默认模式）。
	FindScopeCurrentBlock FindScope = iota
	// FindScopeAllBlocks 跨全部块查询（自动跳过隐藏的分隔符行）。
	FindScopeAllBlocks
)

// mathCacheEntry 缓存单个 Math Block 的逐行计算结果。
type mathCacheEntry struct {
	content string
	results []mathblock.LineResult
}

// MathPillInfo 描述单个已渲染的 Math Block 行内可点击结果胶囊（供测试与交互检查）。
type MathPillInfo struct {
	DocLine  int
	Rect     gfx.Rect
	CopyText string
}

type mathPillHit struct {
	id       gfx.ID
	docLine  int
	rect     gfx.Rect
	copyText string
}

// SidebarTab 表示左侧边栏底部的切换页签。
type SidebarTab uint8

const (
	// SidebarTabBuffers 展示文件夹与缓冲区树（默认）。
	SidebarTabBuffers SidebarTab = iota
	// SidebarTabSearch 展示跨缓冲区搜索面板。
	SidebarTabSearch
)

// BufferSearchHit 描述跨缓冲区搜索命中的单行结果摘要。
type BufferSearchHit struct {
	BufferID   string
	Title      string
	ByteOffset int
	RelLine    int // 块内从 1 开始的行号
	Preview    string
}

// App 持有 znote 编辑器的完整应用状态与 Viva UI 适配器。
type App struct {
	theme     gfx.Theme
	darkTheme bool

	doc          *text.Editor
	backend      *VivaTextBackend
	code         components.CodeEditor
	snapshot     components.CodeEditorSnapshot
	editorCanvas codeeditor.Canvas

	index        *blockengine.DocumentIndex
	proj         *displayProjection
	activeBlock  int
	cursorMem    *blockengine.BlockCursorMemory
	selectedLang string
	lastText     string

	// 查找与替换（1:1 复刻 VS Code / 截图样式，默认当前块查询、默认忽略大小写）
	findCanvas       codeeditor.Canvas
	focusFindPending bool
	lastFindRect     gfx.Rect
	lastReplaceRect  gfx.Rect
	findSession      find.Session
	findScope        FindScope
	findMatches      []text.Span
	findTruncated    bool
	findErr          error
	findCompiled  *find.Query
	showFind      bool
	findReplacing bool

	// Math Block 求值缓存与行内可点击结果按钮热区
	mathCache      map[string]mathCacheEntry
	mathPills      []mathPillHit
	mathPillByID   map[gfx.ID]mathPillHit
	copiedMathLine int
	copiedMathAt   time.Time
	clipboardWrite func(string) error
	clipboardRead  ClipboardProvider

	// 内联图片缓存、剪贴板读写、选中态与拖拽缩放状态（仅在 richtext 块内生效）
	imgCache            *imageBitmapCache
	clipboardWriteImage func([]byte) error
	copiedImagePath     string
	copiedImageAt       time.Time
	renderedImages      []renderedImageHit
	renderedImageByID   map[gfx.ID]renderedImageHit
	imageHandleByID     map[gfx.ID]renderedImageHit
	imageActions        []imageActionHit
	imageActionByID     map[gfx.ID]imageActionHit
	selectedImgStart    int
	selectedImgEnd      int
	imgResizeActive     bool
	imgResizeDocStart   int
	imgResizeStartX     float32
	imgResizeStartWidth int
	imgResizeWidth      int
	lastCellWidth       float32
	lastLineHeight      float32
	lastContentWidth    float32

	// 行内颜色预览色块（Heynote 特色：点击快速复制颜色字面量）
	colorSwatches   []colorSwatchHit
	colorSwatchByID map[gfx.ID]colorSwatchHit
	copiedColorText string
	copiedColorAt   time.Time

	// 用户偏好设置（持久化在 workspace.json）
	defaultLanguage   string
	fontSize          float32
	autoCloseBrackets bool
	autoDetectOnPaste bool

	// 全局弹窗状态（命令面板 / 笔记选择器 / 语言选择器 / 移动块 / 文件夹 / 重命名）
	activeModal   ModalKind
	modalOpen     bool
	modalQuery    string
	modalTargetID string
	modalSelected int

	// 侧边栏切换、全局搜索与右下角设置菜单状态
	sidebarTab         SidebarTab
	sidebarSearchQuery string
	settingsMenuOpen   bool
	editorPaneRect     gfx.Rect

	// 焦点与空块两阶段全选状态
	editorFocused         bool
	focusEditorPending    bool
	emptyBlockSelectArmed string

	// 装饰（已按需求彻底关闭块折叠与代码折叠）
	decorations components.CodeEditorDecorations

	// 多选区复用缓冲（避开每帧热路径分配）
	selBuf          []text.Range
	selSpanBuf      []text.Span
	extraCarets     []components.CodeEditorCaret
	dispSelSpans    []text.Span
	dispExtraCarets []components.CodeEditorCaret
	dispMarks       []text.Span
	tokenScratch    []langservice.Token

	// 选区内拖拽与 Alt+Shift 列选状态
	dragTextActive   bool
	dragTextMoved    bool
	dragStartPoint   gfx.Point
	columnDragActive bool
	columnDragAnchor editorcore.Position

	// UI 面板开关
	showSidebar     bool
	showDiagnostics bool
	wrap            bool
	sampleList      []samples.Sample
	selectedSample  string
	lastSample      string

	// 持久化（多缓冲区 + 文件夹 + 图片 assets/）
	workspace *persistence.WorkspaceStore
	store     *persistence.Store
	autosaver *persistence.Autosaver
	saveState string

	// 实时状态与诊断指标
	statusNotice   string
	lastFrameMs    float64
	lastEditMs     float64
	benchRunning   bool
	benchResults   []bench.SizeResult
	benchEnvSummary string
}

// NewApp 初始化主编辑器工作区，自动从多缓冲区工作区恢复内容或加载默认示例。
func NewApp(opts Options) (*App, error) {
	allSamples := samples.All()
	defaultContent := allSamples[0].Content
	darkTheme := opts.DarkTheme
	wrap := true
	showSidebar := true

	ws, err := persistence.NewWorkspaceStore(opts.DataDir, defaultContent, darkTheme)
	if err != nil {
		return nil, err
	}
	idxState := ws.Index()
	if opts.DataDir != "" && opts.InitialSampleID == "" {
		darkTheme = idxState.DarkTheme
		wrap = idxState.Wrap
		showSidebar = idxState.ShowSidebar
	}
	defaultLang := blockengine.DefaultLanguage
	if idxState.DefaultLanguage != "" {
		defaultLang = blockengine.NormalizeLanguage(idxState.DefaultLanguage)
	}
	fontSize := idxState.FontSize
	if fontSize < 11 || fontSize > 24 {
		fontSize = 14
	}
	autoCloseBrackets := true
	if idxState.AutoCloseBrackets != nil {
		autoCloseBrackets = *idxState.AutoCloseBrackets
	}
	autoDetectOnPaste := true
	if idxState.AutoDetectOnPaste != nil {
		autoDetectOnPaste = *idxState.AutoDetectOnPaste
	}

	activeMeta, _ := ws.ActiveBuffer()
	initialText, err := ws.LoadBufferContent(activeMeta.ID)
	if err != nil {
		return nil, err
	}
	if initialText == "" {
		initialText = defaultContent
	}
	cursorOffset := activeMeta.CursorByteOffset
	blockCursors := activeMeta.BlockCursors

	// 若命令行显式指定了示例，则优先载入示例。
	selectedSample := allSamples[0].ID
	if opts.InitialSampleID != "" {
		if s, ok := samples.ByID(opts.InitialSampleID); ok {
			initialText = s.Content
			selectedSample = s.ID
			cursorOffset = 0
			blockCursors = nil
		}
	}

	var store *persistence.Store
	if opts.DataDir != "" {
		store, _ = persistence.NewStore(opts.DataDir)
	}

	doc := text.NewEditor(initialText)
	doc.SetSavePoint()
	backend := NewVivaTextBackend(doc)

	a := &App{
		theme:          makeTheme(darkTheme),
		darkTheme:      darkTheme,
		doc:            doc,
		backend:        backend,
		cursorMem:      blockengine.NewBlockCursorMemory(),
		findScope:      FindScopeCurrentBlock,
		mathCache:      make(map[string]mathCacheEntry),
		mathPillByID:   make(map[gfx.ID]mathPillHit),
		copiedMathLine: -1,
		clipboardWrite: vivaapp.SetClipboardText,
		clipboardRead:  nativeClipboardProvider{},
		imgCache:            newImageBitmapCache(),
		clipboardWriteImage: vivaapp.SetClipboardImage,
		renderedImageByID:   make(map[gfx.ID]renderedImageHit),
		imageHandleByID:     make(map[gfx.ID]renderedImageHit),
		imageActionByID:     make(map[gfx.ID]imageActionHit),
		colorSwatchByID:     make(map[gfx.ID]colorSwatchHit),
		defaultLanguage:     defaultLang,
		fontSize:            fontSize,
		autoCloseBrackets:   autoCloseBrackets,
		autoDetectOnPaste:   autoDetectOnPaste,
		showSidebar:    showSidebar,
		wrap:           wrap,
		sampleList:     allSamples,
		selectedSample: selectedSample,
		lastSample:     selectedSample,
		workspace:      ws,
		store:          store,
		saveState:      "已保存",
		snapshot: components.CodeEditorSnapshot{
			LineNumbers:           false,
			CurrentLine:           true,
			MatchBrackets:         true,
			FoldGutter:            false,
			ShowCaret:             true,
			ScrollbarID:           codeeditor.Shown,
			HorizontalScrollbarID: codeeditor.Shown,
			Wrap:                  wrap,
			FontSize:              fontSize,
			TabWidth:              4,
		},
	}

	// 绕过 Viva ui/codeeditor.View 命中顺序缺陷：
	// 外层 Canvas Role 保持 RoleGroup，使 interaction.TextInputHit 跳过外层 Slot 命中，
	// 精确命中 components.CodeEditor.Paint 内部发出的带 Placement、Multiline 与透明 TextColor 的 Hit。
	a.editorCanvas.Role = gfx.RoleGroup
	a.editorCanvas.Draw = a.drawEditor
	a.editorCanvas.Key = a.onEditorKey
	a.editorCanvas.Pointer = a.routeEditorPointer
	a.editorCanvas.Scroll = a.routeEditorScroll
	a.editorCanvas.Text = a.onEditorText
	a.snapshot.HighlightLine = a.highlightDisplayLine
	a.snapshot.Decorations = &a.decorations

	a.initFindCanvas()

	// 构建初始块索引并恢复光标记忆
	a.index = blockengine.Parse(initialText, nil)
	if len(blockCursors) > 0 {
		a.cursorMem.Import(blockCursors)
	}
	if cursorOffset >= 0 && cursorOffset <= len(initialText) {
		r := doc.RuneIndex(cursorOffset)
		doc.SetSelection(text.Range{Start: r, End: r})
	} else {
		doc.SetSelection(text.Range{Start: 0, End: 0})
	}
	a.lastText = initialText

	if store != nil && !opts.DisableAutosave {
		a.autosaver = persistence.NewAutosaver(store, 800*time.Millisecond, func(_ time.Time, saveErr error) {
			if saveErr != nil {
				a.saveState = "保存失败"
			} else {
				a.saveState = "已自动保存"
			}
		})
	}

	a.syncDocumentState()
	return a, nil
}

// Theme 返回当前页面主题指针（供 ui.PageConfig.Theme 绑定）。
func (a *App) Theme() *gfx.Theme { return &a.theme }

// Doc 返回底层 *text.Editor（供测试与探针读取状态）。
func (a *App) Doc() *text.Editor { return a.doc }

// Code 返回底层 components.CodeEditor 视图组件（供测试与滚动控制）。
func (a *App) Code() *components.CodeEditor { return &a.code }

// Snapshot 返回当前编辑器展示快照指针（供测试核查同步状态）。
func (a *App) Snapshot() *components.CodeEditorSnapshot { return &a.snapshot }

// drawEditor 将 text.Editor 的最新状态映射为无空行显示投影（含 richtext 原子内联图片）后交由 components.CodeEditor 绘制。
func (a *App) drawEditor(d *ui.DrawContext) {
	snapshot := a.snapshot
	size := snapshot.FontSize
	if size <= 0 {
		size = d.Theme.Metrics.FontSizeM
	}
	if d.Canvas != nil {
		cw, ch := d.Canvas.MonoCellSize(size, snapshot.MonoFace)
		if cw > 0 && ch > 0 {
			a.lastCellWidth = cw
			a.lastLineHeight = max(ch, float32(int(size*1.5+0.5)))
		}
	}
	barW := float32(0)
	if !snapshot.ScrollbarID.IsZero() {
		barW = 12
	}
	inset := d.Theme.Metrics.TextInsetX()
	if avail := d.Rect.Width - a.decorations.GutterWidth - inset - barW - 12; avail > 80 {
		a.lastContentWidth = avail
	}
	proj := a.ensureProjection()
	snapshot.Value = proj.Text
	snapshot.Representations = proj.Representations
	snapshot.Caret = proj.DocByteToDisp(a.doc.ByteOffset(a.doc.Caret()))
	selection := a.doc.Selection()
	snapshot.SelectionStart = proj.DocByteToDisp(a.doc.ByteOffset(selection.Start))
	snapshot.SelectionEnd = proj.DocByteToDisp(a.doc.ByteOffset(selection.End))
	snapshot.CompositionStart, snapshot.CompositionEnd = 0, 0
	if composition, ok := a.doc.Composition(); ok {
		snapshot.CompositionStart = proj.DocByteToDisp(a.doc.ByteOffset(composition.Start))
		snapshot.CompositionEnd = proj.DocByteToDisp(a.doc.ByteOffset(composition.End))
	}
	if len(snapshot.SelectionRanges) > 0 {
		a.dispSelSpans = a.dispSelSpans[:0]
		for _, sp := range snapshot.SelectionRanges {
			a.dispSelSpans = append(a.dispSelSpans, text.Span{
				Start: proj.DocByteToDisp(sp.Start),
				End:   proj.DocByteToDisp(sp.End),
			})
		}
		snapshot.SelectionRanges = a.dispSelSpans
	}
	if len(snapshot.ExtraCarets) > 0 {
		a.dispExtraCarets = a.dispExtraCarets[:0]
		for _, c := range snapshot.ExtraCarets {
			c.Offset = proj.DocByteToDisp(c.Offset)
			a.dispExtraCarets = append(a.dispExtraCarets, c)
		}
		snapshot.ExtraCarets = a.dispExtraCarets
	}
	if len(snapshot.Marks) > 0 {
		a.dispMarks = a.dispMarks[:0]
		for _, m := range snapshot.Marks {
			a.dispMarks = append(a.dispMarks, text.Span{
				Start: proj.DocByteToDisp(m.Start),
				End:   proj.DocByteToDisp(m.End),
			})
		}
		snapshot.Marks = a.dispMarks
	}
	if snapshot.CurrentMark.End > snapshot.CurrentMark.Start {
		snapshot.CurrentMark = text.Span{
			Start: proj.DocByteToDisp(snapshot.CurrentMark.Start),
			End:   proj.DocByteToDisp(snapshot.CurrentMark.End),
		}
	}
	snapshot.ID = d.Node.ID
	snapshot.Label = d.Label
	parts := a.editorCanvas.Parts()
	if !snapshot.ScrollbarID.IsZero() {
		snapshot.ScrollbarID = parts.At(0)
	}
	if !snapshot.HorizontalScrollbarID.IsZero() {
		snapshot.HorizontalScrollbarID = parts.At(1)
	}
	a.editorFocused = d.Canvas != nil && d.Canvas.Focused() == d.Node.ID
	if d.Rect.Width > 0 && d.Rect.Height > 0 {
		a.editorPaneRect = d.Rect
	}

	// 先绘制纯实色交替邻近块背景，消除 Viva textEntryTokens 在暗色模式下自动叠加的灰白“贴膜”与外边框。
	a.paintBlockBackgrounds(d, snapshot)
	editorTheme := *d.Theme
	editorTheme.Background.Alpha = 0
	editorTheme.Input = gfx.Color{}
	editorTheme.Ring = gfx.Color{}
	a.code.Paint(d.Canvas, editorTheme, d.Rect, snapshot)
	a.paintBlockOverlays(d, snapshot, parts)
	if a.focusEditorPending && d.Canvas != nil && !d.Node.ID.IsZero() {
		a.focusEditorPending = false
		d.Canvas.RequestFocusOnce(d.Node.ID)
	}
}

func countDecimalDigits(n int) int {
	if n < 10 {
		return 1
	}
	d := 0
	for n > 0 {
		n /= 10
		d++
	}
	return d
}

// lineDisplayCells 使用与 Viva CodeEditor 一致的 text.CellWidth 计算字符串占用的等宽格数。
func lineDisplayCells(s string, tabWidth int) int {
	if tabWidth <= 0 {
		tabWidth = 4
	}
	col := 0
	for _, r := range s {
		if r == '\t' {
			col += tabWidth - (col % tabWidth)
			continue
		}
		col += text.CellWidth(r)
	}
	return col
}

// SetClipboardWriter 注入自定义剪贴板写入回调（供单元测试断言复制结果）。
func (a *App) SetClipboardWriter(fn func(string) error) {
	a.clipboardWrite = fn
}

// MathPills 返回最近一帧渲染出的 Math Block 可点击结果胶囊列表。
func (a *App) MathPills() []MathPillInfo {
	out := make([]MathPillInfo, len(a.mathPills))
	for i, p := range a.mathPills {
		out[i] = MathPillInfo{
			DocLine:  p.docLine,
			Rect:     p.rect,
			CopyText: p.copyText,
		}
	}
	return out
}

func (a *App) copyMathPill(pill mathPillHit) {
	if a.clipboardWrite != nil {
		if err := a.clipboardWrite(pill.copyText); err != nil {
			a.statusNotice = "复制失败: " + err.Error()
			return
		}
	}
	a.copiedMathLine = pill.docLine
	a.copiedMathAt = time.Now()
	a.statusNotice = "已复制计算结果: " + pill.copyText
}

func (a *App) evalMathBlock(b blockengine.Block) []mathblock.LineResult {
	content := a.index.BlockContent(b)
	if entry, ok := a.mathCache[b.ID]; ok && entry.content == content {
		return entry.results
	}
	res := mathblock.EvaluateBlock(content)
	if a.mathCache == nil {
		a.mathCache = make(map[string]mathCacheEntry)
	}
	a.mathCache[b.ID] = mathCacheEntry{content: content, results: res}
	return res
}

func (a *App) routeEditorPointer(event gfx.PointerEvent) gfx.EventResult {
	if a.imgResizeActive {
		return a.onEditorPointer(event)
	}
	if event.Kind == gfx.PointerDown && event.Button == gfx.PointerButtonPrimary {
		if res := a.handleOverlayButtonHit(event); res.Handled {
			return res
		}
	}
	if result := a.code.Pointer(event); result.Handled {
		if event.Kind == gfx.PointerDown && event.Button == gfx.PointerButtonPrimary {
			a.ClearSelectedImage()
		}
		return result
	}
	return a.onEditorPointer(event)
}

func (a *App) routeEditorScroll(event gfx.ScrollEvent) gfx.EventResult {
	return a.code.Scroll(event)
}

// Index 返回当前文档的块索引。
func (a *App) Index() *blockengine.DocumentIndex { return a.index }

// SetDarkTheme 切换暗色/亮色主题。
func (a *App) SetDarkTheme(dark bool) {
	a.darkTheme = dark
	a.theme = makeTheme(dark)
	a.scheduleAutosave()
}

// SetShowSidebar 设置是否显示左侧块导航栏。
func (a *App) SetShowSidebar(show bool) {
	a.showSidebar = show
	a.scheduleAutosave()
}

// SetShowDiagnostics 设置是否显示性能诊断面板。
func (a *App) SetShowDiagnostics(show bool) {
	a.showDiagnostics = show
}

// SetWrap 设置是否启用自动折行。
func (a *App) SetWrap(wrap bool) {
	a.wrap = wrap
	a.snapshot.Wrap = wrap
	a.scheduleAutosave()
}

// OpenFindBar 打开查找栏。
func (a *App) OpenFindBar(replacing bool) { a.openFindBar(replacing) }

// FindScope 返回当前查询作用范围（默认当前块）。
func (a *App) FindScope() FindScope { return a.findScope }

// SetFindScope 切换当前块查询 / 跨块查询模式并立即刷新匹配结果。
func (a *App) SetFindScope(scope FindScope) {
	a.findScope = scope
	a.syncFindState()
}

// FindMatches 返回当前作用域下的全部有效匹配字节区间（已排除隐藏分隔符行）。
func (a *App) FindMatches() []text.Span { return a.findMatches }

// SetFindQuery 设置查找词与替换词并刷新匹配高亮。
func (a *App) SetFindQuery(query, replacement string) {
	a.findSession.Query.SetSelection(text.Range{Start: 0, End: a.findSession.Query.RuneCount()})
	a.findSession.Query.Insert(query)
	a.findSession.Replacement.SetSelection(text.Range{Start: 0, End: a.findSession.Replacement.RuneCount()})
	a.findSession.Replacement.Insert(replacement)
	a.syncFindState()
	a.findSeek()
	a.syncFindState()
}

func (a *App) findSeek() bool {
	if len(a.findMatches) == 0 {
		return false
	}
	curStart := a.doc.ByteOffset(a.doc.Selection().Start)
	idx := find.Next(a.findMatches, curStart)
	if idx < 0 {
		return false
	}
	m := a.findMatches[idx]
	a.doc.SetSelection(text.Range{Start: a.doc.RuneIndex(m.Start), End: a.doc.RuneIndex(m.End)})
	return true
}

func (a *App) openFindBar(replacing bool) {
	a.showFind = true
	a.findReplacing = replacing
	a.focusFindPending = true
	sel := a.doc.Selection()
	if sel.Start != sel.End {
		val := a.doc.String()
		sb, eb := a.doc.ByteOffset(sel.Start), a.doc.ByteOffset(sel.End)
		selected := val[sb:eb]
		if !strings.Contains(selected, "\n") {
			a.findSession.Query.SetSelection(text.Range{Start: 0, End: a.findSession.Query.RuneCount()})
			a.findSession.Query.Insert(selected)
		}
	}
	a.syncFindState()
}

func (a *App) findStep(forward bool) {
	a.syncFindState()
	if len(a.findMatches) == 0 {
		return
	}
	sel := a.doc.Selection()
	var idx int
	if forward {
		idx = find.Next(a.findMatches, a.doc.ByteOffset(sel.End))
	} else {
		idx = find.Previous(a.findMatches, a.doc.ByteOffset(sel.Start))
	}
	if idx >= 0 {
		m := a.findMatches[idx]
		a.doc.SetSelection(text.Range{Start: a.doc.RuneIndex(m.Start), End: a.doc.RuneIndex(m.End)})
		a.syncDocumentState()
	}
}

func (a *App) findReplaceCurrent() bool {
	a.syncFindState()
	if a.findCompiled == nil || len(a.findMatches) == 0 {
		return false
	}
	sel := a.doc.Selection()
	sb, eb := a.doc.ByteOffset(sel.Start), a.doc.ByteOffset(sel.End)
	idx := find.Index(a.findMatches, sb, eb)
	if idx < 0 {
		a.findStep(true)
		return false
	}
	val := a.doc.String()
	repl := a.findCompiled.Replacement(val, a.findMatches[idx], a.findSession.Replacement.String())
	a.doc.ReplaceRange(sel, repl)
	a.markDocumentChanged()
	a.syncFindState()
	if next := find.Next(a.findMatches, a.doc.ByteOffset(a.doc.Caret())); next >= 0 {
		m := a.findMatches[next]
		a.doc.SetSelection(text.Range{Start: a.doc.RuneIndex(m.Start), End: a.doc.RuneIndex(m.End)})
	}
	a.syncFindState()
	return true
}

func (a *App) findReplaceAll() int {
	a.syncFindState()
	if a.findCompiled == nil || len(a.findMatches) == 0 {
		return 0
	}
	val := a.doc.String()
	tmpl := a.findSession.Replacement.String()
	repls := make([]text.Replacement, 0, len(a.findMatches))
	for _, m := range a.findMatches {
		rText := a.findCompiled.Replacement(val, m, tmpl)
		repls = append(repls, text.Replacement{
			Range: text.Range{Start: a.doc.RuneIndex(m.Start), End: a.doc.RuneIndex(m.End)},
			Text:  rText,
		})
	}
	if err := a.doc.ReplaceRangesWith(repls, text.ReplaceRangesOptions{}); err != nil {
		for i := len(repls) - 1; i >= 0; i-- {
			a.doc.ReplaceRange(repls[i].Range, repls[i].Text)
		}
	}
	a.markDocumentChanged()
	a.syncFindState()
	return len(repls)
}

// LoadSample 加载指定 ID 的内置示例。
func (a *App) LoadSample(id string) bool {
	s, ok := samples.ByID(id)
	if !ok {
		return false
	}
	a.doc.ReplaceRange(text.Range{Start: 0, End: a.doc.RuneCount()}, s.Content)
	a.doc.SetSelection(text.Range{Start: 0, End: 0})
	a.doc.SetSavePoint()
	a.index = blockengine.Parse(s.Content, nil)
	a.lastText = s.Content
	a.selectedSample = id
	a.lastSample = id
	a.statusNotice = "已加载示例: " + s.Title
	a.syncDocumentState()
	a.scheduleAutosave()
	return true
}

// DefaultLanguage 返回新建块的默认语言标识符。
func (a *App) DefaultLanguage() string {
	if a.defaultLanguage == "" {
		return blockengine.DefaultLanguage
	}
	return a.defaultLanguage
}

// SetDefaultLanguage 设置新建块的默认语言标识符并持久化。
func (a *App) SetDefaultLanguage(lang string) {
	norm := blockengine.NormalizeLanguage(lang)
	a.defaultLanguage = norm
	a.savePrefs()
	a.statusNotice = "默认新块语言: " + langservice.DisplayName(norm)
}

// FontSize 返回当前编辑器字号（px）。
func (a *App) FontSize() float32 {
	if a.fontSize <= 0 {
		return 14
	}
	return a.fontSize
}

// SetFontSize 设置编辑器字号（夹紧在 11..24px）并持久化。
func (a *App) SetFontSize(sz float32) {
	if sz < 11 {
		sz = 11
	} else if sz > 24 {
		sz = 24
	}
	a.fontSize = sz
	a.snapshot.FontSize = sz
	a.savePrefs()
	a.statusNotice = fmt.Sprintf("字号已调整为 %.0fpx", sz)
}

// ZoomFont 相对增减编辑器字号。
func (a *App) ZoomFont(delta float32) {
	a.SetFontSize(a.FontSize() + delta)
}

// ResetFontSize 重置编辑器字号为默认 14px。
func (a *App) ResetFontSize() {
	a.SetFontSize(14)
}

// AutoCloseBrackets 返回是否启用自动闭合括号与引号。
func (a *App) AutoCloseBrackets() bool { return a.autoCloseBrackets }

// SetAutoCloseBrackets 设置是否启用自动闭合括号并持久化。
func (a *App) SetAutoCloseBrackets(on bool) {
	a.autoCloseBrackets = on
	a.syncDocumentState()
	a.savePrefs()
}

// AutoDetectOnPaste 返回是否启用空默认块粘贴时自动识别语言。
func (a *App) AutoDetectOnPaste() bool { return a.autoDetectOnPaste }

// SetAutoDetectOnPaste 设置是否启用空默认块粘贴时自动识别语言并持久化。
func (a *App) SetAutoDetectOnPaste(on bool) {
	a.autoDetectOnPaste = on
	a.savePrefs()
}

func (a *App) savePrefs() {
	if a.workspace == nil {
		return
	}
	idx := a.workspace.Index()
	idx.DefaultLanguage = a.defaultLanguage
	idx.FontSize = a.fontSize
	ac := a.autoCloseBrackets
	ad := a.autoDetectOnPaste
	idx.AutoCloseBrackets = &ac
	idx.AutoDetectOnPaste = &ad
	_ = a.workspace.SaveIndex()
}

// DuplicateActiveBlock 在当前活动块下方复制一份相同语言与内容的块。
func (a *App) DuplicateActiveBlock() {
	if a.index == nil || len(a.index.Blocks) == 0 {
		return
	}
	a.index = blockengine.DuplicateBlock(a.backend, a.index, a.activeBlock, a.cursorMem)
	a.markDocumentChanged()
	a.revealDocByte(a.doc.ByteOffset(a.doc.Caret()))
	a.focusEditorPending = true
	a.statusNotice = "已复制当前块"
}

// MoveActiveBlock 将当前块上移（delta=-1）或下移（delta=+1）一整块。
func (a *App) MoveActiveBlock(delta int) bool {
	if a.index == nil || len(a.index.Blocks) < 2 {
		return false
	}
	next, ok := blockengine.MoveBlock(a.backend, a.index, a.activeBlock, delta, a.cursorMem)
	if !ok {
		return false
	}
	a.index = next
	a.markDocumentChanged()
	a.revealDocByte(a.doc.ByteOffset(a.doc.Caret()))
	a.focusEditorPending = true
	if delta < 0 {
		a.statusNotice = "已上移当前块"
	} else {
		a.statusNotice = "已下移当前块"
	}
	return true
}

// ClearActiveBlock 清空当前活动块正文（保留块与语言标记）。
func (a *App) ClearActiveBlock() {
	if a.index == nil || a.activeBlock < 0 || a.activeBlock >= len(a.index.Blocks) {
		return
	}
	b := a.index.Blocks[a.activeBlock]
	if b.ContentStart == b.ContentEnd {
		return
	}
	sr, er := a.doc.RuneIndex(b.ContentStart), a.doc.RuneIndex(b.ContentEnd)
	a.doc.ReplaceRange(text.Range{Start: sr, End: er}, "")
	a.doc.SetSelection(text.Range{Start: sr, End: sr})
	a.markDocumentChanged()
	a.statusNotice = "已清空当前块"
}

// CopyActiveBlockContent 复制当前活动块的纯正文（不含分隔符行）到剪贴板。
func (a *App) CopyActiveBlockContent() bool {
	if a.index == nil || a.activeBlock < 0 || a.activeBlock >= len(a.index.Blocks) {
		return false
	}
	content := a.index.BlockContent(a.index.Blocks[a.activeBlock])
	if a.clipboardWrite != nil {
		if err := a.clipboardWrite(content); err != nil {
			a.statusNotice = "复制失败: " + err.Error()
			return false
		}
	}
	a.statusNotice = "已复制当前块内容"
	return true
}

// ApplyTextTransform 对当前选区（若有）或当前激活块正文（若无选区）应用纯文本转换（单步可撤销）。
func (a *App) ApplyTextTransform(label string, fn func(string) (string, error)) bool {
	if a.index == nil || len(a.index.Blocks) == 0 || a.activeBlock < 0 || a.activeBlock >= len(a.index.Blocks) {
		return false
	}
	b := a.index.Blocks[a.activeBlock]
	sel := a.doc.Selection()
	val := a.doc.String()
	var sr, er text.Range
	hasSelection := a.doc.SelectionCount() == 1 && sel.Start != sel.End
	var sb, eb int
	if hasSelection {
		sb = a.doc.ByteOffset(sel.Start)
		eb = a.doc.ByteOffset(sel.End)
		if eb < sb {
			sb, eb = eb, sb
		}
		sb = max(sb, b.ContentStart)
		eb = min(eb, b.ContentEnd)
		sr.Start = a.doc.RuneIndex(sb)
		sr.End = a.doc.RuneIndex(eb)
	} else {
		sb, eb = b.ContentStart, b.ContentEnd
		sr.Start = a.doc.RuneIndex(sb)
		sr.End = a.doc.RuneIndex(eb)
	}
	_ = er
	if eb <= sb || eb > len(val) {
		a.statusNotice = "当前没有可转换的文本"
		return false
	}
	out, err := fn(val[sb:eb])
	if err != nil {
		a.statusNotice = err.Error()
		return false
	}
	if out == val[sb:eb] {
		a.statusNotice = label + "：内容无变化"
		return true
	}
	a.doc.ReplaceRange(sr, out)
	if hasSelection {
		newEnd := a.doc.RuneIndex(sb + len(out))
		a.doc.SetSelection(text.Range{Start: sr.Start, End: newEnd})
	} else {
		a.doc.SetSelection(text.Range{Start: sr.Start, End: sr.Start})
	}
	a.markDocumentChanged()
	a.statusNotice = "已执行：" + label
	return true
}

// ToggleMarkdownCheckboxActive 切换当前行（或选区所在行）的 Markdown 复选框（- [ ] ↔ - [x]）。
func (a *App) ToggleMarkdownCheckboxActive() bool {
	if a.index == nil || a.activeBlock < 0 || a.activeBlock >= len(a.index.Blocks) {
		return false
	}
	b := a.index.Blocks[a.activeBlock]
	val := a.doc.String()
	sel := a.doc.Selection()
	sb, eb := a.doc.ByteOffset(sel.Start), a.doc.ByteOffset(sel.End)
	if eb < sb {
		sb, eb = eb, sb
	}
	startLine := max(b.ContentStartLine, editorcore.PositionAt(val, sb).Line)
	endCheck := eb
	if eb > sb && eb <= len(val) && val[eb-1] == '\n' {
		endCheck = eb - 1
	}
	endLine := min(b.EndLine, editorcore.PositionAt(val, endCheck).Line)
	ls, _ := editorcore.LineByteRange(val, startLine)
	_, le := editorcore.LineByteRange(val, endLine)
	ls = max(ls, b.ContentStart)
	le = min(le, b.ContentEnd)
	if le < ls || le > len(val) {
		return false
	}
	orig := val[ls:le]
	next := editorcore.ToggleMarkdownCheckbox(orig)
	if next == orig {
		return false
	}
	sr, er := a.doc.RuneIndex(ls), a.doc.RuneIndex(le)
	a.doc.ReplaceRange(text.Range{Start: sr, End: er}, next)
	if sel.Start == sel.End {
		newEnd := a.doc.RuneIndex(ls + len(next))
		a.doc.SetSelection(text.Range{Start: newEnd, End: newEnd})
	} else {
		a.doc.SetSelection(text.Range{Start: sr, End: a.doc.RuneIndex(ls + len(next))})
	}
	a.markDocumentChanged()
	a.statusNotice = "已切换复选框状态"
	return true
}

// CreateBlockAfterActive 在当前活动块下方创建新块（⌘+Enter）。
func (a *App) CreateBlockAfterActive(lang string) {
	if lang == "" {
		lang = a.DefaultLanguage()
	}
	a.index = blockengine.CreateBlockAfter(a.backend, a.index, a.activeBlock, lang, a.cursorMem)
	a.markDocumentChanged()
	a.revealDocByte(a.doc.ByteOffset(a.doc.Caret()))
	a.focusEditorPending = true
	a.statusNotice = "已在下方创建新块"
}

// CreateBlockBeforeActive 在当前活动块上方创建新块（⌥+Enter）。
func (a *App) CreateBlockBeforeActive(lang string) {
	if lang == "" {
		lang = a.DefaultLanguage()
	}
	a.index = blockengine.CreateBlockBefore(a.backend, a.index, a.activeBlock, lang, a.cursorMem)
	a.markDocumentChanged()
	a.revealDocByte(a.doc.ByteOffset(a.doc.Caret()))
	a.focusEditorPending = true
	a.statusNotice = "已在上方创建新块"
}

// CreateBlockAtEnd 在缓冲区末尾添加新块（⌘+Shift+Enter）。
func (a *App) CreateBlockAtEnd(lang string) {
	if lang == "" {
		lang = a.DefaultLanguage()
	}
	a.index = blockengine.CreateBlockAtEnd(a.backend, a.index, lang, a.cursorMem)
	a.markDocumentChanged()
	a.revealDocByte(a.doc.ByteOffset(a.doc.Caret()))
	a.focusEditorPending = true
	a.statusNotice = "已在末尾创建新块"
}

// CreateBlockAtStart 在缓冲区开头添加新块（⌥+Shift+Enter）。
func (a *App) CreateBlockAtStart(lang string) {
	if lang == "" {
		lang = a.DefaultLanguage()
	}
	a.index = blockengine.CreateBlockAtStart(a.backend, a.index, lang, a.cursorMem)
	a.markDocumentChanged()
	a.revealDocByte(a.doc.ByteOffset(a.doc.Caret()))
	a.focusEditorPending = true
	a.statusNotice = "已在开头创建新块"
}

// SplitActiveBlockAtCaret 在光标位置拆分当前块（⌘+⌥+Enter）。
func (a *App) SplitActiveBlockAtCaret() {
	a.index = blockengine.SplitBlockAtCaret(a.backend, a.index, a.activeBlock, a.cursorMem)
	a.markDocumentChanged()
	a.revealDocByte(a.doc.ByteOffset(a.doc.Caret()))
	a.focusEditorPending = true
	a.statusNotice = "已拆分当前块"
}

// AddCursorVertical 在上方或下方添加额外光标（⌘+⌥+↑/↓）。
func (a *App) AddCursorVertical(up bool) bool {
	if editorcore.AddCursorVertical(a.backend, up) {
		a.syncDocumentState()
		return true
	}
	return false
}

// Workspace 返回多缓冲区工作区存储指针。
func (a *App) Workspace() *persistence.WorkspaceStore { return a.workspace }

// CreateFolder 新建文件夹。
func (a *App) CreateFolder(name string) {
	if a.workspace == nil {
		return
	}
	if _, err := a.workspace.CreateFolder(name, ""); err != nil {
		a.statusNotice = err.Error()
		return
	}
	a.statusNotice = "已新建文件夹: " + name
}

// DeleteFolder 删除文件夹（其内缓冲区移至根目录）。
func (a *App) DeleteFolder(id string) {
	if a.workspace == nil {
		return
	}
	if err := a.workspace.DeleteFolder(id); err != nil {
		a.statusNotice = err.Error()
		return
	}
	a.statusNotice = "已删除文件夹"
}

// ToggleFolderExpanded 切换文件夹展开状态。
func (a *App) ToggleFolderExpanded(id string) {
	if a.workspace == nil {
		return
	}
	_ = a.workspace.ToggleFolderExpanded(id)
}

// SidebarTab 返回左侧边栏当前激活页签。
func (a *App) SidebarTab() SidebarTab { return a.sidebarTab }

// SetSidebarTab 切换左侧边栏底部页签（Buffers / Search）。
func (a *App) SetSidebarTab(tab SidebarTab) { a.sidebarTab = tab }

// ActiveBlockRelativePosition 返回当前光标在活动块内的 1-based 行号与列号。
func (a *App) ActiveBlockRelativePosition() (line, col int) {
	val := a.doc.String()
	caretB := a.doc.ByteOffset(a.doc.Caret())
	pos := editorcore.PositionAt(val, caretB)
	relLine := pos.Line + 1
	if a.index != nil && a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
		b := a.index.Blocks[a.activeBlock]
		relLine = max(1, pos.Line-b.ContentStartLine+1)
	}
	return relLine, pos.Column + 1
}

// RenameFolderByID 重命名指定文件夹。
func (a *App) RenameFolderByID(id, newName string) {
	if a.workspace == nil {
		return
	}
	if err := a.workspace.RenameFolder(id, newName); err != nil {
		a.statusNotice = err.Error()
		return
	}
	a.statusNotice = "已重命名文件夹: " + newName
}

// RenameBufferByID 重命名指定缓冲区。
func (a *App) RenameBufferByID(id, newTitle string) {
	if a.workspace == nil {
		return
	}
	if err := a.workspace.RenameBuffer(id, newTitle); err != nil {
		a.statusNotice = err.Error()
		return
	}
	a.statusNotice = "已重命名为: " + newTitle
}

// MoveBufferToFolder 将指定缓冲区移动到目标文件夹（folderID 为空表示根目录）。
func (a *App) MoveBufferToFolder(bufferID, folderID string) {
	if a.workspace == nil {
		return
	}
	if err := a.workspace.MoveBufferToFolder(bufferID, folderID); err != nil {
		a.statusNotice = err.Error()
		return
	}
	a.statusNotice = "已移动缓冲区"
}

// SearchAcrossBuffers 在全部缓冲区中执行大小写不敏感子串搜索（自动跳过隐藏分隔符行）。
func (a *App) SearchAcrossBuffers(query string) []BufferSearchHit {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" || a.workspace == nil {
		return nil
	}
	wsIdx := a.workspace.Index()
	const maxHits = 100
	var hits []BufferSearchHit
	for _, buf := range wsIdx.Buffers {
		if len(hits) >= maxHits {
			break
		}
		var content string
		if buf.ID == wsIdx.ActiveBufferID {
			content = a.doc.String()
		} else {
			var err error
			content, err = a.workspace.LoadBufferContent(buf.ID)
			if err != nil {
				continue
			}
		}
		idx := blockengine.Parse(content, nil)
		for _, b := range idx.Blocks {
			if len(hits) >= maxHits {
				break
			}
			blockText := idx.BlockContent(b)
			if blockText == "" {
				continue
			}
			lines := strings.Split(blockText, "\n")
			for li, line := range lines {
				if len(hits) >= maxHits {
					break
				}
				lower := strings.ToLower(line)
				col := strings.Index(lower, q)
				if col < 0 {
					continue
				}
				preview := strings.TrimSpace(line)
				runes := []rune(preview)
				if len(runes) > 34 {
					preview = string(runes[:33]) + "…"
				}
				lineStartB := b.ContentStart
				if b.ContentStartLine+li < len(idx.LineStarts) {
					lineStartB = idx.LineStarts[b.ContentStartLine+li]
				}
				hits = append(hits, BufferSearchHit{
					BufferID:   buf.ID,
					Title:      buf.Title,
					ByteOffset: lineStartB + col,
					RelLine:    li + 1,
					Preview:    preview,
				})
			}
		}
	}
	return hits
}

// CreateBuffer 新建笔记缓冲区并立即切换（⌘+N）。
func (a *App) CreateBuffer(title string) string {
	folderID := ""
	if a.workspace != nil {
		if cur, ok := a.workspace.ActiveBuffer(); ok {
			folderID = cur.FolderID
		}
	}
	return a.CreateBufferInFolder(title, folderID)
}

// CreateBufferInFolder 在指定文件夹（为空表示根目录）新建空 Markdown 缓冲区并立即切换。
func (a *App) CreateBufferInFolder(title, folderID string) string {
	if a.workspace == nil {
		return ""
	}
	_ = a.SaveNow()
	meta, err := a.workspace.CreateBuffer(title, folderID, "")
	if err != nil {
		a.statusNotice = err.Error()
		return ""
	}
	a.SwitchBuffer(meta.ID)
	a.revealDocByte(a.doc.ByteOffset(a.doc.Caret()))
	a.focusEditorPending = true
	a.statusNotice = "已创建新缓冲区: " + meta.Title
	return meta.ID
}

// OpenTabs 按当前打开顺序返回标签栏显示的缓冲区元数据列表。
func (a *App) OpenTabs() []persistence.BufferMeta {
	if a.workspace == nil {
		return nil
	}
	wsIdx := a.workspace.Index()
	if len(wsIdx.OpenTabs) == 0 {
		out := make([]persistence.BufferMeta, len(wsIdx.Buffers))
		copy(out, wsIdx.Buffers)
		return out
	}
	out := make([]persistence.BufferMeta, 0, len(wsIdx.OpenTabs))
	for _, id := range wsIdx.OpenTabs {
		if m := a.workspace.BufferByID(id); m != nil {
			out = append(out, *m)
		}
	}
	return out
}

// CloseTab 仅从顶部标签栏关闭指定标签（不删除缓冲区与磁盘文件）。
func (a *App) CloseTab(targetID string) bool {
	if a.workspace == nil {
		return false
	}
	wasActive := a.workspace.Index().ActiveBufferID == targetID
	if wasActive {
		_ = a.SaveNow()
	}
	nextID, err := a.workspace.CloseTab(targetID)
	if err != nil {
		a.statusNotice = err.Error()
		return false
	}
	if wasActive && nextID != targetID {
		if !a.loadBufferIntoEditor(nextID) {
			return false
		}
	}
	a.statusNotice = "已关闭标签"
	return true
}

func (a *App) loadBufferIntoEditor(targetID string) bool {
	if a.workspace == nil {
		return false
	}
	content, err := a.workspace.LoadBufferContent(targetID)
	if err != nil {
		a.statusNotice = err.Error()
		return false
	}
	meta := a.workspace.BufferByID(targetID)
	if meta == nil {
		return false
	}
	a.doc.ReplaceRange(text.Range{Start: 0, End: a.doc.RuneCount()}, content)
	a.doc.SetSavePoint()
	a.index = blockengine.Parse(content, nil)
	a.proj = nil
	a.lastText = content
	if len(meta.BlockCursors) > 0 {
		a.cursorMem.Import(meta.BlockCursors)
	} else {
		a.cursorMem = blockengine.NewBlockCursorMemory()
	}
	if meta.CursorByteOffset >= 0 && meta.CursorByteOffset <= len(content) {
		r := a.doc.RuneIndex(meta.CursorByteOffset)
		a.doc.SetSelection(text.Range{Start: r, End: r})
	} else {
		a.doc.SetSelection(text.Range{Start: 0, End: 0})
	}
	a.syncDocumentState()
	return true
}

// SwitchBuffer 保存当前缓冲区、确保目标标签已打开，并切换到目标缓冲区。
func (a *App) SwitchBuffer(targetID string) bool {
	if a.workspace == nil {
		return false
	}
	meta := a.workspace.BufferByID(targetID)
	if meta == nil {
		return false
	}
	_ = a.SaveNow()
	_ = a.workspace.OpenTab(targetID)
	a.workspace.Index().ActiveBufferID = targetID
	_ = a.workspace.SaveIndex()

	if !a.loadBufferIntoEditor(targetID) {
		return false
	}
	a.statusNotice = "已切换至: " + meta.Title
	return true
}

// RenameActiveBuffer 重命名当前激活缓冲区。
func (a *App) RenameActiveBuffer(newTitle string) {
	if a.workspace == nil {
		return
	}
	if cur, ok := a.workspace.ActiveBuffer(); ok {
		if err := a.workspace.RenameBuffer(cur.ID, newTitle); err != nil {
			a.statusNotice = err.Error()
			return
		}
		a.statusNotice = "已重命名为: " + newTitle
	}
}

// DeleteBuffer 删除指定缓冲区（至少保留 1 个）。
func (a *App) DeleteBuffer(id string) {
	if a.workspace == nil {
		return
	}
	wasActive := a.workspace.Index().ActiveBufferID == id
	if err := a.workspace.DeleteBuffer(id); err != nil {
		a.statusNotice = err.Error()
		return
	}
	if wasActive {
		if next, ok := a.workspace.ActiveBuffer(); ok {
			content, _ := a.workspace.LoadBufferContent(next.ID)
			a.doc.ReplaceRange(text.Range{Start: 0, End: a.doc.RuneCount()}, content)
			a.doc.SetSelection(text.Range{Start: 0, End: 0})
			a.doc.SetSavePoint()
			a.index = blockengine.Parse(content, nil)
			a.lastText = content
			a.syncDocumentState()
		}
	}
	a.statusNotice = "已删除缓冲区"
}

// MoveActiveBlockToBuffer 将当前块提取并追加到目标缓冲区（⌘+S）。
func (a *App) MoveActiveBlockToBuffer(targetBufferID string) bool {
	if a.workspace == nil || a.index == nil || len(a.index.Blocks) == 0 {
		return false
	}
	if a.workspace.BufferByID(targetBufferID) == nil {
		return false
	}
	raw, _, nextIdx := blockengine.ExtractAndRemoveBlock(a.backend, a.index, a.activeBlock)
	if err := a.workspace.AppendBlockToBuffer(targetBufferID, raw); err != nil {
		a.statusNotice = err.Error()
		return false
	}
	a.index = nextIdx
	a.markDocumentChanged()
	_ = a.SaveNow()
	target := a.workspace.BufferByID(targetBufferID)
	a.statusNotice = "已将当前块移动至: " + target.Title
	return true
}

// MoveActiveBlockToNewBuffer 创建新缓冲区并将当前块移入其中（⌘+S）。
func (a *App) MoveActiveBlockToNewBuffer(title string) string {
	if a.workspace == nil || a.index == nil || len(a.index.Blocks) == 0 {
		return ""
	}
	raw, _, nextIdx := blockengine.ExtractAndRemoveBlock(a.backend, a.index, a.activeBlock)
	folderID := ""
	if cur, ok := a.workspace.ActiveBuffer(); ok {
		folderID = cur.FolderID
	}
	meta, err := a.workspace.CreateBuffer(title, folderID, raw)
	if err != nil {
		a.statusNotice = err.Error()
		return ""
	}
	a.index = nextIdx
	a.markDocumentChanged()
	_ = a.SaveNow()
	a.statusNotice = "已将当前块移动至新缓冲区: " + meta.Title
	return meta.ID
}

// DeleteActiveBlock 删除当前活动块。
func (a *App) DeleteActiveBlock() {
	a.index = blockengine.DeleteBlock(a.backend, a.index, a.activeBlock)
	a.markDocumentChanged()
	a.statusNotice = "已删除当前块"
}

// ChangeActiveBlockLanguage 修改当前活动块语言，保持块内相对光标位置。
func (a *App) ChangeActiveBlockLanguage(lang string) {
	a.index = blockengine.ChangeBlockLanguage(a.backend, a.index, a.activeBlock, lang)
	a.markDocumentChanged()
	a.statusNotice = "已切换语言为 " + langservice.DisplayName(lang)
}

// DetectActiveBlockLanguage 自动检测当前块语言并切换。
func (a *App) DetectActiveBlockLanguage() string {
	if a.index == nil || a.activeBlock < 0 || a.activeBlock >= len(a.index.Blocks) {
		return blockengine.LangText
	}
	b := a.index.Blocks[a.activeBlock]
	content := a.index.BlockContent(b)
	detected := langservice.Detect(content)
	if detected != b.Language {
		a.ChangeActiveBlockLanguage(detected)
	} else {
		a.statusNotice = "当前语言已是 " + langservice.DisplayName(detected)
	}
	return detected
}

// SelectAll 执行两阶段全选：
// 首次全选仅选中当前激活块正文；若当前块已全选（或空块连按两次），再次全选则选中全文。
func (a *App) SelectAll() bool {
	fullEndR := a.doc.RuneCount()
	if a.index == nil || len(a.index.Blocks) == 0 || a.activeBlock < 0 || a.activeBlock >= len(a.index.Blocks) {
		a.doc.SetSelection(text.Range{Start: 0, End: fullEndR})
		a.emptyBlockSelectArmed = ""
		a.syncDocumentState()
		return true
	}

	b := a.index.Blocks[a.activeBlock]
	blockStartR := a.doc.RuneIndex(b.ContentStart)
	blockEndR := a.doc.RuneIndex(b.ContentEnd)
	sel := a.doc.Selection()
	single := a.doc.SelectionCount() == 1

	// 已全文选中则保持全文选中。
	if single && sel.Start == 0 && sel.End == fullEndR && fullEndR > 0 {
		a.emptyBlockSelectArmed = ""
		return true
	}

	// 非空块已全选当前块 -> 第二次升级为全文选中。
	if single && blockStartR < blockEndR && sel.Start == blockStartR && sel.End == blockEndR {
		a.doc.SetSelection(text.Range{Start: 0, End: fullEndR})
		a.emptyBlockSelectArmed = ""
		a.statusNotice = "已全选全文"
		a.syncDocumentState()
		return true
	}

	// 空块第一次全选记录 armed 状态，第二次再升级为全文选中。
	if single && blockStartR == blockEndR {
		if a.emptyBlockSelectArmed == b.ID && sel.Start == blockStartR && sel.End == blockEndR {
			a.doc.SetSelection(text.Range{Start: 0, End: fullEndR})
			a.emptyBlockSelectArmed = ""
			a.statusNotice = "已全选全文"
		} else {
			a.doc.SetSelection(text.Range{Start: blockStartR, End: blockEndR})
			a.emptyBlockSelectArmed = b.ID
			a.statusNotice = "当前块为空（再按一次全选全文）"
		}
		a.syncDocumentState()
		return true
	}

	// 首次全选：仅选中当前激活块正文。
	a.doc.SetSelection(text.Range{Start: blockStartR, End: blockEndR})
	a.emptyBlockSelectArmed = ""
	a.statusNotice = "已全选当前块（再按一次全选全文）"
	a.syncDocumentState()
	return true
}

// FormatActiveBlock 格式化当前活动块正文（仅影响当前块，绝不改动其他块或分隔符）。
func (a *App) FormatActiveBlock() {
	if a.index == nil || a.activeBlock < 0 || a.activeBlock >= len(a.index.Blocks) {
		return
	}
	b := a.index.Blocks[a.activeBlock]
	content := a.index.BlockContent(b)
	formatted, err := langservice.Format(b.Language, content)
	if err != nil {
		a.statusNotice = err.Error()
		return
	}
	if formatted == content {
		a.statusNotice = "无需格式化"
		return
	}
	relCaret := a.doc.ByteOffset(a.doc.Caret()) - b.ContentStart
	if relCaret < 0 {
		relCaret = 0
	}
	a.doc.ClearSecondarySelections()
	sr := a.doc.RuneIndex(b.ContentStart)
	er := a.doc.RuneIndex(b.ContentEnd)
	a.doc.ReplaceRange(text.Range{Start: sr, End: er}, formatted)
	newCaretB := b.ContentStart + min(relCaret, len(formatted))
	newCaretR := a.doc.RuneIndex(newCaretB)
	a.doc.SetSelection(text.Range{Start: newCaretR, End: newCaretR})
	a.markDocumentChanged()
	a.statusNotice = "已格式化当前块"
}

// NavigateBlock 跳转到相邻块（delta=-1 上一块，+1 下一块）。
func (a *App) NavigateBlock(delta int) {
	if target, ok := blockengine.NavigateBlock(a.backend, a.index, a.activeBlock, delta, a.cursorMem); ok {
		a.activeBlock = target
		a.syncDocumentState()
		a.revealDocByte(a.doc.ByteOffset(a.doc.Caret()))
		a.focusEditorPending = true
	}
}

// JumpToBlock 跳转到指定下标的块。
func (a *App) JumpToBlock(targetIdx int) {
	if blockengine.JumpToBlock(a.backend, a.index, a.activeBlock, targetIdx, a.cursorMem) {
		a.activeBlock = targetIdx
		a.syncDocumentState()
		a.revealDocByte(a.doc.ByteOffset(a.doc.Caret()))
		a.focusEditorPending = true
	}
}

// SaveNow 立即同步落盘当前缓冲区与工作区索引。
func (a *App) SaveNow() error {
	val := a.doc.String()
	if a.workspace != nil {
		if cur, ok := a.workspace.ActiveBuffer(); ok {
			if meta := a.workspace.BufferByID(cur.ID); meta != nil {
				meta.CursorByteOffset = a.doc.ByteOffset(a.doc.Caret())
				meta.ScrollY = a.code.ScrollY()
				meta.BlockCursors = a.cursorMem.Export()
			}
			if err := a.workspace.SaveBufferContent(cur.ID, val); err != nil {
				a.saveState = "保存失败"
				return err
			}
		}
		idx := a.workspace.Index()
		idx.DarkTheme = a.darkTheme
		idx.Wrap = a.wrap
		idx.ShowSidebar = a.showSidebar
		idx.DefaultLanguage = a.defaultLanguage
		idx.FontSize = a.fontSize
		ac := a.autoCloseBrackets
		ad := a.autoDetectOnPaste
		idx.AutoCloseBrackets = &ac
		idx.AutoDetectOnPaste = &ad
		if err := a.workspace.SaveIndex(); err != nil {
			a.saveState = "保存失败"
			return err
		}
	}
	if a.store == nil {
		a.doc.SetSavePoint()
		a.saveState = "内存模式"
		return nil
	}
	state := a.exportViewState()
	var err error
	if a.autosaver != nil {
		err = a.autosaver.FlushNow(val, state, false)
	} else {
		err = a.store.Save(val, state)
	}
	if err != nil {
		a.saveState = "保存失败"
		return err
	}
	a.doc.SetSavePoint()
	a.saveState = "已保存"
	return nil
}

// Close 在窗口关闭前刷写最终状态并标记干净退出。
func (a *App) Close() error {
	if a.workspace != nil {
		a.workspace.Index().CleanExit = true
		_ = a.SaveNow()
	}
	if a.store == nil {
		return nil
	}
	state := a.exportViewState()
	state.CleanExit = true
	if a.autosaver != nil {
		return a.autosaver.Close(a.doc.String(), state)
	}
	return a.store.Save(a.doc.String(), state)
}

func (a *App) exportViewState() persistence.ViewState {
	return persistence.ViewState{
		CursorByteOffset: a.doc.ByteOffset(a.doc.Caret()),
		ScrollY:          a.code.ScrollY(),
		BlockCursors:     a.cursorMem.Export(),
		DarkTheme:        a.darkTheme,
		Wrap:             a.wrap,
		ShowSidebar:      a.showSidebar,
	}
}

func (a *App) scheduleAutosave() {
	if a.autosaver == nil {
		return
	}
	a.autosaver.Schedule(a.doc.String(), a.exportViewState())
}

func (a *App) markDocumentChanged() {
	start := time.Now()
	a.saveState = "未保存"
	a.emptyBlockSelectArmed = ""
	a.syncDocumentState()
	a.lastEditMs = float64(time.Since(start).Microseconds()) / 1000.0
	a.scheduleAutosave()
}

// syncDocumentState 同步块索引、当前块语言配置、多光标快照、折叠信息与查找标记。
func (a *App) syncDocumentState() {
	val := a.doc.String()
	if val != a.lastText || a.index == nil {
		a.index = blockengine.Parse(val, a.index)
		a.proj = nil
		a.lastText = val
		a.saveState = "未保存"
		a.scheduleAutosave()
	}
	a.ensureProjection()

	caretByte := a.doc.ByteOffset(a.doc.Caret())
	if b, idx := a.index.BlockAtOffset(caretByte); b != nil {
		if a.emptyBlockSelectArmed != "" && a.emptyBlockSelectArmed != b.ID {
			a.emptyBlockSelectArmed = ""
		}
		a.activeBlock = idx
		a.selectedLang = b.Language
		a.cursorMem.Save(b, caretByte)
		spec := langservice.Spec(b.Language)
		opts := spec.CodeOptions
		if !a.autoCloseBrackets {
			opts.AutoClose = false
		}
		a.backend.SetCode(opts)
	}

	// 陷阱 2 修复：ui/codeeditor.Editor 不会自动复制 SelectionRanges 和 ExtraCarets，必须手动同步。
	if a.doc.SelectionCount() > 1 {
		a.selSpanBuf = a.doc.SelectionSpansInto(a.selSpanBuf[:0])
		a.selBuf = a.doc.SelectionsInto(a.selBuf[:0])
		primary := a.doc.Selection()
		a.extraCarets = a.extraCarets[:0]
		for _, sel := range a.selBuf {
			if sel == primary {
				continue
			}
			a.extraCarets = append(a.extraCarets, components.CodeEditorCaret{
				Offset: a.doc.ByteOffset(sel.End),
			})
		}
		a.snapshot.SelectionRanges = a.selSpanBuf
		a.snapshot.ExtraCarets = a.extraCarets
	} else {
		a.snapshot.SelectionRanges = nil
		a.snapshot.ExtraCarets = nil
	}

	// 已关闭块折叠与代码折叠
	a.snapshot.FoldGutter = false
	a.snapshot.FoldedLines = nil
	a.snapshot.FoldMarkers = nil
	a.syncDecorations()
	a.syncFindState()
	a.snapshot.Wrap = a.wrap
	if a.fontSize > 0 {
		a.snapshot.FontSize = a.fontSize
	}
}

// syncDecorations 为自绘的块内独立行号槽固定预留 44px 宽度（无彩色左条，保持干净极简边框）。
func (a *App) syncDecorations() {
	if a.index == nil || len(a.index.LineStarts) == 0 {
		a.decorations.GutterWidth = 0
		a.decorations.GutterBars = nil
		return
	}
	a.decorations.GutterWidth = 44
	a.decorations.GutterBackground = gfx.Color{}
	a.decorations.GutterBars = nil
}

func (a *App) syncFindState() {
	if !a.showFind {
		a.snapshot.Marks = nil
		a.snapshot.CurrentMark = text.Span{}
		a.findMatches = nil
		a.findTruncated = false
		a.findErr = nil
		return
	}
	pattern := a.findSession.Query.String()
	compiled, err := find.Compile(pattern, a.findSession.Options)
	a.findCompiled = compiled
	a.findErr = err
	a.findMatches = a.findMatches[:0]
	a.findTruncated = false

	val := a.doc.String()
	if err == nil && compiled != nil && !compiled.Empty() {
		if a.findScope == FindScopeCurrentBlock && a.index != nil && a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
			b := a.index.Blocks[a.activeBlock]
			if b.ContentStart < b.ContentEnd && b.ContentEnd <= len(val) {
				sub := val[b.ContentStart:b.ContentEnd]
				raw, trunc := compiled.Matches(nil, sub, 0)
				a.findTruncated = trunc
				for _, m := range raw {
					a.findMatches = append(a.findMatches, text.Span{
						Start: m.Start + b.ContentStart,
						End:   m.End + b.ContentStart,
					})
				}
			}
		} else {
			raw, trunc := compiled.Matches(nil, val, 0)
			a.findTruncated = trunc
			for _, m := range raw {
				if a.overlapsDelimiterLine(m.Start, m.End) {
					continue
				}
				a.findMatches = append(a.findMatches, m)
			}
		}
	}

	a.snapshot.Marks = a.findMatches
	sel := a.doc.Selection()
	cur := find.Index(a.findMatches, a.doc.ByteOffset(sel.Start), a.doc.ByteOffset(sel.End)) + 1
	total := len(a.findMatches)
	if cur > 0 && cur <= len(a.findMatches) {
		a.snapshot.CurrentMark = a.findMatches[cur-1]
	} else {
		a.snapshot.CurrentMark = text.Span{}
	}
	_ = total
}

func (a *App) overlapsDelimiterLine(startB, endB int) bool {
	if a.index == nil {
		return false
	}
	for _, b := range a.index.Blocks {
		if !b.HasDelimiter {
			continue
		}
		if startB < b.DelimiterEnd && endB > b.DelimiterStart {
			return true
		}
		if b.DelimiterStart > endB {
			break
		}
	}
	return false
}

// RunInlineBenchmark 执行一次同步性能基准测试并将结果展示在诊断面板中。
func (a *App) RunInlineBenchmark() {
	if a.benchRunning {
		return
	}
	a.benchRunning = true
	env := bench.DetectEnvironment()
	a.benchEnvSummary = fmt.Sprintf("%s/%s · %s · %s", env.OS, env.Arch, env.GoVersion, env.CPU)
	report := bench.RunAll()
	a.benchResults = report.Results
	a.benchRunning = false
	a.statusNotice = "已完成 10KB~10MB 基准测试"
}

// View 声明 znote 的完整原生界面布局：
// 主体从 Y=0 开始采用纯粹左右分栏（左侧通高文件树 + macOS 交通灯留白 | 1px 贯通竖线 | 右侧标题栏 Tab + 编辑区），
// 仅在右侧 Tab 条下方绘制 1px 横分隔线，视觉与 Heynote 保持一致。
func (a *App) View() {
	frameStart := time.Now()
	a.syncDocumentState()
	a.editorFocused = false
	a.mathPills = a.mathPills[:0]
	clear(a.mathPillByID)
	a.renderedImages = a.renderedImages[:0]
	clear(a.renderedImageByID)
	clear(a.imageHandleByID)
	a.imageActions = a.imageActions[:0]
	clear(a.imageActionByID)
	a.colorSwatches = a.colorSwatches[:0]
	clear(a.colorSwatchByID)

	var editorArea ui.Box
	ui.Column().Fill().Background(a.theme.Background).Children(func() {
		ui.Row().Fill().Children(func() {
			if a.showSidebar {
				a.renderSidebar()
				ui.Row().Width(1).FillHeight().Background(blockHairlineColor(a.darkTheme))
			}

			// 右侧主编辑列：顶部 36px 标题栏直接承载带关闭按钮的 Tab 条，编辑区紧接其下
			ui.Column().Fill().Children(func() {
				a.renderTitleTabBar()
				editorArea = ui.Column().Fill()
				editorArea.Children(func() {
					a.snapshot.ShowCaret = true
					codeeditor.CanvasView("MainEditor", &a.editorCanvas).Fill()
				})
			})

			if a.showDiagnostics {
				ui.Divider()
				a.renderDiagnosticsPanel()
			}
		})

		a.renderStatusBar()
	})

	if r := editorArea.Rect(); r.Width > 0 && r.Height > 0 {
		a.editorPaneRect = r
	}

	if a.showFind {
		a.renderFloatingFindOverlay()
	}
	a.renderActiveModal()
	a.lastFrameMs = float64(time.Since(frameStart).Microseconds()) / 1000.0
}

// renderTitleTabBar 将右侧主编辑区顶部 36px 窗口标题栏与缓冲区 Tab 条合一。
// - 侧栏展开时：macOS 红黄绿交通灯位于左侧通高侧栏内，右侧 Tab 紧贴竖分隔线起始；
// - 侧栏收起时：左侧自动预留 ui.TitlebarInsets() 宽度的拖动占位，避免遮挡交通灯。
// - 激活 Tab 顶部带 2px 翠绿指示条、底部无横线，与下方编辑区无缝衔接；每个 Tab 附独立 × 关闭按钮。
func (a *App) renderTitleTabBar() {
	const barH = float32(36)
	const tabH = float32(32)
	tabBarBg := tabBarSurfaceColor(a.darkTheme)
	activeTabBg := blockSurfaceColor(a.darkTheme, 0)
	borderCol := blockHairlineColor(a.darkTheme)
	leading, trailing := ui.TitlebarInsets()

	ui.Row().FillWidth().Height(barH).Items(ui.End).Background(tabBarBg).MovesWindow().Children(func() {
		// 左侧留白（收起侧栏时为 macOS 红黄绿交通灯预留宽度）
		leftPad := float32(6)
		if !a.showSidebar {
			if leading > 0 {
				leftPad = leading
			} else {
				leftPad = 8
			}
		}
		ui.Column().Width(leftPad).FillHeight().Background(tabBarBg).MovesWindow().Children(func() {
			ui.Spacer()
			ui.Row().FillWidth().Height(1).Background(borderCol)
		})

		if a.workspace != nil {
			wsIdx := a.workspace.Index()
			openTabs := a.OpenTabs()
			canClose := len(openTabs) > 1
			canDelete := len(wsIdx.Buffers) > 1

			for ti, buf := range openTabs {
				b := buf
				active := b.ID == wsIdx.ActiveBufferID
				fg := a.theme.MutedForeground
				weight := gfx.WeightRegular
				bg := tabBarBg
				if active {
					fg = a.theme.Foreground
					weight = gfx.WeightMedium
					bg = activeTabBg
				}

				ui.KeyInt(ti)
				// Tab 整体容器：顶部 4px 呼吸留白，主体 32px；激活态底部无横线融入编辑器
				ui.Column().Height(barH).Justify(ui.End).Background(tabBarBg).Children(func() {
					ui.Row().Height(tabH).Background(bg).Children(func() {
						// 激活态左 1px 竖边框
						if active {
							ui.Row().Width(1).FillHeight().Background(borderCol)
						}

						ui.Column().FillHeight().Children(func() {
							// 顶线（激活态 2px 翠绿指示条）
							if active {
								ui.Row().FillWidth().Height(2).Background(a.theme.Accent)
							} else {
								ui.Row().FillWidth().Height(1).Background(gfx.Color{})
							}

							// 标题与 × 关闭按钮拆分为并列兄弟节点，防止点击 × 冒泡触发切换标签
							ui.Row().FillHeight().Items(ui.Center).Children(func() {
								rightPad := float32(12)
								if canClose {
									rightPad = 4
								}
								titleHit := ui.Row().FillHeight().PadLeft(12).PadRight(rightPad).Items(ui.Center).
									Hit(ui.ID(), "标签 "+b.Title)
								if titleHit.Clicked() && !active {
									a.SwitchBuffer(b.ID)
								}
								ui.ContextMenu(titleHit, func(menu *ui.MenuItems) {
									if menu.Item("关闭标签").Disabled(!canClose).Clicked() {
										a.CloseTab(b.ID)
									}
									if menu.Item("重命名缓冲区...").Clicked() {
										a.OpenRenameBufferModal(b.ID)
									}
									if menu.Item("删除缓冲区").Disabled(!canDelete).Destructive().Clicked() {
										a.DeleteBuffer(b.ID)
									}
									menu.Separator()
									if menu.Item("新建缓冲区...").Clicked() {
										a.CreateBuffer("")
									}
								})
								titleHit.Children(func() {
									ui.Text(b.Title).FontSize(12).Weight(weight).Color(fg)
								})

								if canClose {
									ui.Row().FillHeight().PadRight(6).Items(ui.Center).Children(func() {
										closeID := ui.ID()
										closeBtn := ui.Row().Size(18, 18).Radius(4).Items(ui.Center).Justify(ui.Center)
										if ui.Canvas() != nil && ui.Canvas().StateOf(closeID).Hovered {
											closeBtn = closeBtn.Background(a.theme.Muted)
										}
										closeBtn = closeBtn.Hit(closeID, "关闭标签 "+b.Title).Tooltip("关闭标签 (⌘W)")
										if closeBtn.Clicked() {
											a.CloseTab(b.ID)
										}
										closeBtn.Children(func() {
											ui.Icon(iconClose).Size(10, 10).Color(fg)
										})
									})
								}
							})

							// 非激活态底部 1px 横分隔线；激活态无缝融入下方编辑区
							if !active {
								ui.Row().FillWidth().Height(1).Background(borderCol)
							}
						})

						// 激活态右 1px 竖边框
						if active {
							ui.Row().Width(1).FillHeight().Background(borderCol)
						} else {
							ui.Row().Width(1).FillHeight().Background(tabBarBg)
						}
					})
				})
			}
		}

		// 末尾 + 新建按钮与可拖动空白区（底部延续 1px 横分隔线）
		ui.Column().Fill().Background(tabBarBg).MovesWindow().Children(func() {
			ui.Row().Fill().PadLeft(4).Items(ui.End).MovesWindow().Children(func() {
				plusID := ui.ID()
				plusBtn := ui.Row().Size(28, tabH-1).Items(ui.Center).Justify(ui.Center).Radius(4)
				if ui.Canvas() != nil && ui.Canvas().StateOf(plusID).Hovered {
					plusBtn = plusBtn.Background(a.theme.Muted)
				}
				plusBtn = plusBtn.Hit(plusID, "新建缓冲区").Tooltip("新建缓冲区 (⌘N)")
				if plusBtn.Clicked() {
					a.CreateBuffer("")
				}
				plusBtn.Children(func() {
					ui.Icon(iconPlus).Size(14, 14).Color(a.theme.MutedForeground)
				})
				ui.Spacer()
				if trailing > 0 {
					ui.Row().Width(trailing).FillHeight()
				}
			})
			ui.Row().FillWidth().Height(1).Background(borderCol)
		})
	})
}

func (a *App) renderSidebar() {
	sidebarBg := sidebarSurfaceColor(a.darkTheme)
	activeBg, activeBorder, activeFg := activeSidebarRowColors(a.darkTheme)
	borderCol := blockHairlineColor(a.darkTheme)

	ui.Column().Width(216).FillHeight().Background(sidebarBg).Children(func() {
		// 顶部 36px 为 macOS 红黄绿交通灯预留连续空白区（支持拖动窗口，下方无横分隔线）
		ui.Row().FillWidth().Height(36).Background(sidebarBg).MovesWindow()

		// 主内容区（已移除“快速定位块 / 当前块”列表，仅保留干净文件树或全局搜索）
		ui.Column().Fill().PadX(6).PadBottom(6).Gap(4).Children(func() {
			if a.sidebarTab == SidebarTabBuffers {
				a.renderSidebarFileTree(sidebarBg, activeBg, activeBorder, activeFg, borderCol)
			} else {
				a.renderSidebarSearch(sidebarBg)
			}
		})

		ui.Divider()

		// 底部 2-Tab 切换栏：Buffers | Search（对齐 Heynote 布局）
		ui.Row().FillWidth().Height(30).Items(ui.Center).Background(sidebarBg).Children(func() {
			renderBottomTab := func(tab SidebarTab, icon gfx.Icon, label string) {
				active := a.sidebarTab == tab
				fg := a.theme.MutedForeground
				weight := gfx.WeightRegular
				if active {
					fg = a.theme.Foreground
					weight = gfx.WeightMedium
				}
				col := ui.Column().Fill().Items(ui.Center).Justify(ui.Center).Hit(ui.ID(), label)
				if col.Clicked() {
					a.SetSidebarTab(tab)
				}
				col.Children(func() {
					if active {
						ui.Row().FillWidth().Height(2).Background(activeBorder)
					} else {
						ui.Row().FillWidth().Height(2)
					}
					ui.Row().Fill().Gap(5).Items(ui.Center).Justify(ui.Center).Children(func() {
						ui.Icon(icon).Size(13, 13).Color(fg)
						ui.Text(label).FontSize(11).Weight(weight).Color(fg)
					})
				})
			}

			renderBottomTab(SidebarTabBuffers, iconBuffers, "Buffers")
			renderBottomTab(SidebarTabSearch, iconSearch, "Search")
		})
	})
}

func (a *App) renderSidebarFileTree(sidebarBg, activeBg, activeBorder, activeFg, guideCol gfx.Color) {
	if a.workspace == nil {
		return
	}
	wsIdx := a.workspace.Index()
	canDeleteBuf := len(wsIdx.Buffers) > 1

	attachBufferContextMenu := func(target ui.Box, b persistence.BufferMeta) {
		ui.ContextMenu(target, func(menu *ui.MenuItems) {
			if menu.Item("重命名缓冲区...").Clicked() {
				a.OpenRenameBufferModal(b.ID)
			}
			menu.Sub("移动到文件夹", func(sub *ui.MenuItems) {
				if sub.Item("根目录").Checked(b.FolderID == "").Clicked() {
					a.MoveBufferToFolder(b.ID, "")
				}
				for _, f := range wsIdx.Folders {
					folder := f
					if sub.Item(folder.Name).Checked(b.FolderID == folder.ID).Clicked() {
						a.MoveBufferToFolder(b.ID, folder.ID)
					}
				}
			})
			if menu.Item("删除缓冲区").Disabled(!canDeleteBuf).Destructive().Clicked() {
				a.DeleteBuffer(b.ID)
			}
			menu.Separator()
			if menu.Item("新建缓冲区...").Clicked() {
				a.CreateBufferInFolder("", b.FolderID)
			}
			if menu.Item("新建文件夹...").Clicked() {
				a.OpenModal(ModalNewFolder)
			}
		})
	}

	renderBuf := func(buf persistence.BufferMeta, inFolder bool) {
		b := buf
		active := b.ID == wsIdx.ActiveBufferID
		fg := a.theme.Foreground
		if !active {
			fg = a.theme.MutedForeground
		}
		row := ui.Row().FillWidth().Height(26).PadX(8).Gap(6).Radius(4).Items(ui.Center).Clip()
		if active {
			row = row.Background(activeBg).Border(1, activeBorder)
			fg = activeFg
		} else {
			row = row.Background(sidebarBg)
		}
		if inFolder {
			row = row.PadLeft(18)
		}
		row = row.Hit(ui.ID(), "缓冲区 "+b.Title)
		if row.Clicked() {
			a.SwitchBuffer(b.ID)
		}
		attachBufferContextMenu(row, b)
		row.Children(func() {
			if inFolder {
				ui.Row().Width(1).Height(16).Background(guideCol)
			}
			ui.Text(b.Title).FontSize(12).Color(fg)
		})
	}

	ui.Scroll().Fill().Children(func() {
		ui.Column().Fill().Gap(2).Children(func() {
			for fi, f := range wsIdx.Folders {
				folder := f
				chevIcon := iconChevronDown
				if !folder.Expanded {
					chevIcon = iconChevronRight
				}
				ui.KeyInt(fi)
				frow := ui.Row().FillWidth().Height(26).PadX(6).Gap(5).Radius(4).Items(ui.Center).
					Hit(ui.ID(), "文件夹 "+folder.Name)
				if frow.Clicked() {
					a.ToggleFolderExpanded(folder.ID)
				}
				ui.ContextMenu(frow, func(menu *ui.MenuItems) {
					if menu.Item("重命名文件夹...").Clicked() {
						a.OpenRenameFolderModal(folder.ID)
					}
					if menu.Item("在此新建缓冲区...").Clicked() {
						a.CreateBufferInFolder("", folder.ID)
					}
					if menu.Item("删除文件夹").Destructive().Clicked() {
						a.DeleteFolder(folder.ID)
					}
					menu.Separator()
					if menu.Item("新建文件夹...").Clicked() {
						a.OpenModal(ModalNewFolder)
					}
				})
				frow.Children(func() {
					ui.Icon(chevIcon).Size(12, 12).Color(a.theme.MutedForeground)
					ui.Text(folder.Name).FontSize(12).Weight(gfx.WeightMedium).Color(a.theme.Foreground)
				})
				if folder.Expanded {
					for bi, buf := range wsIdx.Buffers {
						if buf.FolderID == folder.ID {
							ui.KeyInt(1000 + fi*100 + bi)
							renderBuf(buf, true)
						}
					}
				}
			}

			for bi, buf := range wsIdx.Buffers {
				if buf.FolderID == "" {
					ui.KeyInt(5000 + bi)
					renderBuf(buf, false)
				}
			}

			// 空白区域右键可直接新建缓冲区或文件夹
			emptyArea := ui.Column().Fill().Hit(ui.ID(), "侧边栏空白区")
			ui.ContextMenu(emptyArea, func(menu *ui.MenuItems) {
				if menu.Item("新建缓冲区...").Clicked() {
					a.CreateBufferInFolder("", "")
				}
				if menu.Item("新建文件夹...").Clicked() {
					a.OpenModal(ModalNewFolder)
				}
			})
		})
	})
}

func (a *App) renderSidebarSearch(sidebarBg gfx.Color) {
	ui.TextField(&a.sidebarSearchQuery, "全局搜索", "搜索所有缓冲区…").FillWidth()
	hits := a.SearchAcrossBuffers(a.sidebarSearchQuery)
	if strings.TrimSpace(a.sidebarSearchQuery) == "" {
		ui.Column().Fill().Pad(8).Children(func() {
			ui.Text("输入关键词跨缓冲区检索，点击结果即可跳转。").FontSize(11).Muted()
		})
		return
	}
	if len(hits) == 0 {
		ui.Column().Fill().Pad(8).Children(func() {
			ui.Text("未找到匹配项").FontSize(11).Muted()
		})
		return
	}
	ui.Scroll().Fill().Children(func() {
		ui.Column().FillWidth().Gap(3).Children(func() {
			for i, hit := range hits {
				h := hit
				ui.KeyInt(i)
				item := ui.Column().FillWidth().PadX(8).PadY(5).Gap(2).Radius(4).
					Background(sidebarBg).Hit(ui.ID(), fmt.Sprintf("搜索结果 %s %d", h.Title, h.RelLine))
				if item.Clicked() {
					if a.workspace != nil && a.workspace.Index().ActiveBufferID != h.BufferID {
						a.SwitchBuffer(h.BufferID)
					}
					if h.ByteOffset >= 0 && h.ByteOffset <= len(a.doc.String()) {
						r := a.doc.RuneIndex(h.ByteOffset)
						a.doc.SetSelection(text.Range{Start: r, End: r})
						a.syncDocumentState()
						a.revealDocByte(h.ByteOffset)
					}
				}
				item.Children(func() {
					ui.Row().FillWidth().Items(ui.Center).Children(func() {
						ui.Text(h.Title).FontSize(11).Weight(gfx.WeightMedium).Color(a.theme.Foreground)
						ui.Spacer()
						ui.Textf("Ln %d", h.RelLine).FontSize(10).Mono().Muted()
					})
					ui.Text(h.Preview).FontSize(11).Muted()
				})
			}
		})
	})
}

func (a *App) renderDiagnosticsPanel() {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	docBytes := len(a.doc.String())

	ui.Column().Width(280).FillHeight().Pad(10).Gap(8).Background(a.theme.Card).Children(func() {
		ui.Row().FillWidth().Items(ui.Center).Children(func() {
			ui.Text("性能诊断").FontSize(13).Weight(gfx.WeightSemibold)
			ui.Spacer()
			if ui.Button("运行基准").XSmall().Outline().Clicked() {
				a.RunInlineBenchmark()
			}
		})
		ui.Divider()
		ui.Textf("文档大小: %.2f KB (%d 行)", float64(docBytes)/1024.0, len(a.index.LineStarts)).FontSize(11).Mono()
		ui.Textf("块数量: %d", len(a.index.Blocks)).FontSize(11).Mono()
		ui.Textf("视图构建耗时: %.2f ms", a.lastFrameMs).FontSize(11).Mono()
		ui.Textf("最近编辑同步: %.2f ms", a.lastEditMs).FontSize(11).Mono()
		ui.Textf("HeapAlloc: %.2f MB", float64(mem.HeapAlloc)/(1024*1024)).FontSize(11).Mono()
		ui.Textf("多选区数量: %d", a.doc.SelectionCount()).FontSize(11).Mono()

		if len(a.benchResults) > 0 {
			ui.Divider()
			ui.Text("10KB ~ 10MB 实测结果").FontSize(11).Weight(gfx.WeightSemibold)
			if a.benchEnvSummary != "" {
				ui.Text(a.benchEnvSummary).FontSize(10).Muted()
			}
			ui.Scroll().Fill().Children(func() {
				ui.Column().FillWidth().Gap(6).Children(func() {
					for _, r := range a.benchResults {
						ui.Column().FillWidth().Pad(8).Gap(2).Radius(6).
							Background(a.theme.Background).Border(1, a.theme.Border).Children(func() {
							ui.Textf("%s (%.1f KB)", r.Label, float64(r.ActualBytes)/1024.0).FontSize(11).Weight(gfx.WeightSemibold)
							ui.Textf("加载: %.2f ms | 首帧: %.2f ms", r.LoadMs, r.FirstRenderMs).FontSize(10).Mono().Muted()
							ui.Textf("输入(无折): %.2f ms | 含折: %.2f ms", r.TypingMs, r.TypingFoldedMs).FontSize(10).Mono().Muted()
							ui.Textf("搜索: %.2f ms | 滚动: %.2f ms", r.SearchLiteralMs, r.ScrollAvgMs).FontSize(10).Mono().Muted()
							ui.Textf("内存增量: %.2f MB", r.MemoryDeltaMB).FontSize(10).Mono().Muted()
						})
					}
				})
			})
		} else {
			ui.Spacer()
			ui.Text("点击「运行基准」可现场测算 10KB/100KB/1MB/10MB 真实性能指标。").FontSize(11).Muted()
		}
	})
}

func (a *App) renderStatusBar() {
	bg, fg, mutedFg, hoverBg := statusBarColors(a.darkTheme)
	relLine, relCol := a.ActiveBlockRelativePosition()
	langName := "Markdown"
	curBlockLang := blockengine.LangMarkdown
	if a.index != nil && len(a.index.Blocks) > 0 && a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
		curBlockLang = a.index.Blocks[a.activeBlock].Language
		langName = langservice.DisplayName(curBlockLang)
	}
	bufTitle := "草稿本"
	updatedLabel := a.saveState
	if a.workspace != nil {
		if active, ok := a.workspace.ActiveBuffer(); ok {
			bufTitle = active.Title
			if !active.UpdatedAt.IsZero() && a.saveState != "未保存" {
				updatedLabel = active.UpdatedAt.Format("1月2日 15:04")
			}
		}
	}

	ui.Row().FillWidth().Height(26).PadX(8).Gap(8).Items(ui.Center).
		Background(bg).Children(func() {
		// 左侧：侧边栏开关图标 + 块内相对行列 + 时间/保存状态
		if statusIconButton(iconSidebar, "切换侧边栏", "显示 / 隐藏左侧栏 (⌘B)", a.showSidebar, fg, hoverBg).Clicked() {
			a.SetShowSidebar(!a.showSidebar)
		}
		ui.Textf("Ln %d Col %d", relLine, relCol).FontSize(11).Mono().Color(fg)
		if cnt := a.doc.SelectionCount(); cnt > 1 {
			ui.Textf("%d 光标", cnt).FontSize(11).Mono().Color(fg)
		}
		ui.Text(updatedLabel).FontSize(11).Color(mutedFg)
		if a.statusNotice != "" {
			ui.Text(a.statusNotice).FontSize(11).Color(mutedFg)
		}

		ui.Spacer()

		// 右侧：缓冲区名、语言名与纯图标操作按钮组
		bufBtn := ui.Row().Height(20).PadX(6).Radius(4).Items(ui.Center).
			Hit(ui.ID(), "选择缓冲区").Tooltip("打开笔记选择器 (⌘P)")
		if bufBtn.Clicked() {
			a.OpenModal(ModalBufferPicker)
		}
		bufBtn.Children(func() {
			ui.Text(bufTitle).FontSize(11).Color(fg)
		})

		langBtn := ui.Row().Height(20).PadX(6).Radius(4).Items(ui.Center).
			Hit(ui.ID(), "更改块语言").Tooltip("更改当前块语言 (⌘L)")
		if langBtn.Clicked() {
			a.OpenModal(ModalLanguagePicker)
		}
		langBtn.Children(func() {
			ui.Text(langName).FontSize(11).Color(fg)
		})

		if statusIconButton(iconFormat, "格式化当前块", "格式化当前块 (⌥⇧F)", false, fg, hoverBg).Clicked() {
			a.FormatActiveBlock()
		}
		if statusIconButton(iconWrap, "切换自动折行", "切换自动折行", a.wrap, fg, hoverBg).Clicked() {
			a.SetWrap(!a.wrap)
		}
		if statusIconButton(iconSearch, "查找与替换", "查找与替换 (⌘F)", a.showFind, fg, hoverBg).Clicked() {
			a.openFindBar(false)
		}
		themeIcon := iconMoon
		themeTip := "切换到暗色主题"
		if a.darkTheme {
			themeIcon = iconSun
			themeTip = "切换到亮色主题"
		}
		if statusIconButton(themeIcon, "切换主题", themeTip, false, fg, hoverBg).Clicked() {
			a.SetDarkTheme(!a.darkTheme)
		}

		gearBtn := statusIconButton(iconSettings, "更多操作", "命令、示例与设置", a.settingsMenuOpen, fg, hoverBg)
		if gearBtn.Clicked() {
			a.settingsMenuOpen = !a.settingsMenuOpen
		}
		ui.Menu(gearBtn, &a.settingsMenuOpen, func(menu *ui.MenuItems) {
			if menu.Item("命令面板 (⌘⇧P)").Clicked() {
				a.OpenModal(ModalCommandPalette)
			}
			if menu.Item("在当前块下方新建块 (⌘Enter)").Clicked() {
				a.CreateBlockAfterActive(blockengine.DefaultLanguage)
			}
			if menu.Item("偏好设置 (⌘,)").Clicked() {
				a.OpenModal(ModalSettings)
			}
			if menu.Item("自动检测当前块语言").Clicked() {
				a.DetectActiveBlockLanguage()
			}
			menu.Separator()
			menu.Sub("加载内置示例", func(sub *ui.MenuItems) {
				for _, s := range a.sampleList {
					sample := s
					if sub.Item(sample.Title).Checked(a.selectedSample == sample.ID).Clicked() {
						a.LoadSample(sample.ID)
					}
				}
			})
			if menu.Item("性能诊断面板 (⌘⇧B)").Checked(a.showDiagnostics).Clicked() {
				a.showDiagnostics = !a.showDiagnostics
			}
			if menu.Item("自动折行").Checked(a.wrap).Clicked() {
				a.SetWrap(!a.wrap)
			}
			if menu.Item("暗色主题").Checked(a.darkTheme).Clicked() {
				a.SetDarkTheme(!a.darkTheme)
			}
			menu.Separator()
			if menu.Item("立即保存 (⌘⇧S)").Clicked() {
				_ = a.SaveNow()
			}
		})
	})
}
