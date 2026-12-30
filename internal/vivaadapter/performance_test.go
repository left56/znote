package vivaadapter

import (
	"strings"
	"testing"

	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/window"
)

// A mixed UTF-8 scratchpad with 1,000 blocks, 10,000 content lines and
// one search hit per block. Keep the document size constant between edits.
func benchmarkDocument() string {
	return strings.Repeat("∞∞∞text\nTODO 记录进度 🚀\n"+strings.Repeat("当前任务的详细说明和备注 / project notes\n", 9), 1000)
}

func benchmarkEditor(b *testing.B, content string) *App {
	b.Helper()
	a, err := NewApp(Options{InitialContent: content, DisableAutosave: true})
	if err != nil {
		b.Fatal(err)
	}
	a.doc.MoveTo(a.doc.RuneCount(), false)
	a.syncDocumentState()
	return a
}

func benchmarkFind(b *testing.B, a *App) {
	b.Helper()
	a.OpenFindBar(false)
	a.SetFindScope(FindScopeAllBlocks)
	a.SetFindQuery("todo", "")
	if n := len(a.FindMatches()); n != 1000 {
		b.Fatalf("got %d matches, want 1000", n)
	}
}

func BenchmarkEditor(b *testing.B) {
	doc := benchmarkDocument()
	b.Run("MoveCaret", func(b *testing.B) {
		a := benchmarkEditor(b, doc)
		end := a.doc.RuneCount()
		for b.Loop() {
			a.doc.MoveTo(end-1, false)
			a.syncDocumentState()
			a.ActiveBlockRelativePosition()
			a.doc.MoveTo(end, false)
			a.syncDocumentState()
			a.ActiveBlockRelativePosition()
		}
	})
	b.Run("FindNext", func(b *testing.B) {
		a := benchmarkEditor(b, doc)
		benchmarkFind(b, a)
		for b.Loop() {
			a.findStep(true)
		}
	})
	b.Run("ChangeQuery", func(b *testing.B) {
		a := benchmarkEditor(b, doc)
		benchmarkFind(b, a)
		for b.Loop() {
			a.SetFindQuery("记录", "")
			a.SetFindQuery("todo", "")
		}
	})
	for _, tc := range []struct{ name, content string }{
		{"EditText", doc},
		{"EditAuto", strings.ReplaceAll(doc, "∞∞∞text", "∞∞∞auto")},
	} {
		b.Run(tc.name, func(b *testing.B) {
			a := benchmarkEditor(b, tc.content)
			end := a.doc.RuneCount() - 1
			r := text.Range{Start: end - 1, End: end}
			for b.Loop() {
				a.doc.ReplaceRange(r, "x")
				a.markDocumentChanged()
				a.doc.ReplaceRange(r, "s")
				a.markDocumentChanged()
			}
		})
	}
}

// Run in a fresh process with -run '^$' -bench '^BenchmarkFirstEditorFrame$'
// -benchtime=1x to include one-time font registration and the first paint.
func BenchmarkFirstEditorFrame(b *testing.B) {
	if b.N != 1 {
		b.Skip("run the first frame benchmark alone with -benchtime=1x")
	}
	_, session := openTestSession(b, Options{DisableAutosave: true})
	if err := session.Frame(); err != nil {
		b.Fatal(err)
	}
}

// Include the full Viva headless frame, independently of editor-only timings.
func BenchmarkEditorFrame(b *testing.B) {
	for _, mode := range []string{"Plain", "Scroll", "Find", "FindNext", "Edit", "Type"} {
		b.Run(mode, func(b *testing.B) {
			a, session := openTestSession(b, Options{InitialContent: benchmarkDocument(), DisableAutosave: true})
			if mode == "Find" || mode == "FindNext" {
				benchmarkFind(b, a)
			}
			if err := session.Frame(); err != nil {
				b.Fatal(err)
			}
			r := text.Range{Start: a.doc.RuneCount() - 2, End: a.doc.RuneCount() - 1}
			x, y := "x", "s"
			scroll := float32(60)
			insert := window.TextEvent{Kind: window.TextInsert, Text: "中"}
			backspace := window.TextEvent{Kind: window.TextCommandEvent, Command: window.TextDeleteBackward}
			for b.Loop() {
				switch mode {
				case "Scroll":
					a.code.ScrollBy(0, scroll)
					if a.code.ScrollY() == 0 || a.code.ScrollY() == a.code.MaxScrollY() {
						scroll = -scroll
					}
				case "FindNext":
					a.findStep(true)
				case "Type":
					if _, err := a.handleDisplayTextEvent(insert); err != nil {
						b.Fatal(err)
					}
					insert, backspace = backspace, insert
				case "Edit":
					a.doc.ReplaceRange(r, x)
					a.markDocumentChanged()
					x, y = y, x
				}
				if err := session.Frame(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
