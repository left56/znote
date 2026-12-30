package vivaadapter

import (
	"slices"
	"strings"
	"testing"

	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/text/find"
)

func TestFindCacheTracksSelectionAndEdits(t *testing.T) {
	a, session := openTestSession(t, Options{
		InitialContent:  "∞∞∞text\nOne one 𠮷\n∞∞∞go\none stone",
		DisableAutosave: true,
	})
	a.OpenFindBar(false)
	a.SetFindScope(FindScopeAllBlocks)
	a.SetFindQuery("one", "next")
	check := func(n int) {
		t.Helper()
		if err := session.Frame(); err != nil {
			t.Fatal(err)
		}
		if len(a.findMatches) != n || !slices.Equal(a.snapshot.Marks, a.findMatches) {
			t.Fatalf("want %d matches, got %v, marks %v", n, a.findMatches, a.snapshot.Marks)
		}
		if n > 0 {
			if len(a.dispMarks) != n {
				t.Fatalf("got %d projected marks", len(a.dispMarks))
			}
			for i, m := range a.findMatches {
				span := a.dispMarks[i]
				if a.proj.Text[span.Start:span.End] != a.doc.String()[m.Start:m.End] {
					t.Fatalf("stale projected match %d: %+v", i, span)
				}
			}
		}
	}
	check(4)
	a.findStep(true)
	check(4)
	if a.snapshot.CurrentMark != a.findMatches[1] {
		t.Fatal("next match did not update the current mark")
	}
	a.findSession.Options.CaseSensitive = true
	check(3)
	a.findSession.Options.WholeWord = true
	check(2)
	a.SetFindScope(FindScopeCurrentBlock)
	check(1)
	a.JumpToBlock(1)
	check(1)
	if a.findMatches[0].Start != a.index.Blocks[1].ContentStart {
		t.Fatal("current-block search kept the previous block")
	}
	a.findStep(true)
	if !a.findReplaceCurrent() {
		t.Fatal("expected a replacement")
	}
	check(0)
	if !a.doc.Undo() {
		t.Fatal("undo failed")
	}
	check(1)
	a.findSession.Options.Regexp = true
	a.SetFindQuery("[", "")
	check(0)
	if a.findErr == nil {
		t.Fatal("invalid expression should be reported")
	}
	a.SetFindQuery("o.e", "")
	check(1)
	if a.findErr != nil {
		t.Fatal(a.findErr)
	}
	a.showFind = false
	check(0)
	if a.marksProjection != nil || a.findKey.index != nil || a.snapshot.CurrentMark != (text.Span{}) {
		t.Fatal("closed find bar retained a document or current mark")
	}
	a.doc.MoveTo(a.doc.RuneCount(), false)
	a.OpenFindBar(false)
	check(1)
}

func TestFindFilterAndTruncation(t *testing.T) {
	a, err := NewApp(Options{InitialContent: "text\r\n∞∞∞text\r\ntext\n∞∞∞text\n" + strings.Repeat("a", find.DefaultLimit+1), DisableAutosave: true})
	if err != nil {
		t.Fatal(err)
	}
	a.OpenFindBar(false)
	a.SetFindScope(FindScopeAllBlocks)
	a.SetFindQuery("text", "")
	if len(a.findMatches) != 2 || a.findMatches[0].Start != 0 || a.findMatches[1].Start != a.index.Blocks[1].ContentStart {
		t.Fatalf("delimiter in results: %v", a.findMatches)
	}
	a.findSession.Options.Regexp = true
	a.SetFindQuery(`text\r?\n∞`, "")
	if len(a.findMatches) != 0 {
		t.Fatalf("match crossing delimiter: %v", a.findMatches)
	}
	a.findSession.Options = find.Options{CaseSensitive: true}
	a.SetFindQuery("a", "")
	a.findStep(true)
	if !a.findTruncated || len(a.findMatches) != find.DefaultLimit {
		t.Fatal("truncation was lost during navigation")
	}
	a.SetFindQuery("missing", "")
	if a.findTruncated || len(a.findMatches) != 0 {
		t.Fatal("stale truncation or matches")
	}
}
