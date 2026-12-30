package vivaadapter

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/left56/znote/internal/blockengine"
	"github.com/vivaui/viva/text"
)

func TestProjectionRuneBoundaries(t *testing.T) {
	src := "序🚀\r\n∞∞∞auto\r\n∞∞∞richtext\r\n图[[img:assets/abc123.png|w=260]]后\r\ne\u0301\r\n∞∞∞auto\r\n你好𠮷\r\n∞∞∞text"
	doc := text.NewEditor(src)
	idx := blockengine.Parse(doc.String(), nil)
	opts := defaultProjLayoutOpts()
	opts.imageDims = func(string) (int, int, bool) { return 400, 200, true }
	p := buildDisplayProjection(doc, idx, opts, nil)
	if len(p.Blocks) != 5 || len(p.Images) != 1 || len(p.SpacerLines) == 0 || p.TotalRunes != utf8.RuneCountInString(p.Text) {
		t.Fatalf("unexpected projection %q", p.Text)
	}
	check := func(off, got int) {
		t.Helper()
		if want := doc.RuneIndex(off); got != want {
			t.Fatalf("byte %d: got rune %d, want %d", off, got, want)
		}
	}
	for _, b := range p.Blocks {
		check(b.DocStart, b.DocStartRune)
		check(b.DocEnd, b.DocEndRune)
	}
	for _, s := range p.Segs {
		check(s.DocStart, s.DocStartRune)
		check(s.DocEnd, s.DocEndRune)
	}
	opts.lineHeight *= 2
	resized := buildDisplayProjection(doc, idx, opts, p)
	if resized.Images[0].SpacerRows == p.Images[0].SpacerRows || !reflect.DeepEqual(resized, buildDisplayProjection(doc, idx, opts, nil)) {
		t.Fatal("layout change did not match a fresh projection")
	}
}

func TestProjectionAutoReuse(t *testing.T) {
	a := &App{doc: text.NewEditor("∞∞∞auto\n{}\n∞∞∞text\n[]\n∞∞∞auto\n保留")}
	prev := a.ensureProjection()
	// 标记上次识别结果，让复用与重新识别可区分。
	prev.Blocks[0].EffectiveLanguage = "changed"
	prev.Blocks[2].EffectiveLanguage = "reused"
	a.doc.ReplaceRange(text.Range{End: a.doc.RuneCount()}, "∞∞∞auto\nxx\n∞∞∞auto\n[]\n∞∞∞text\n新增\n∞∞∞auto\n保留")
	p := a.ensureProjection()
	for i, want := range []string{blockengine.LangText, blockengine.LangJSON, blockengine.LangText, "reused"} {
		if got := p.Blocks[i].EffectiveLanguage; got != want {
			t.Fatalf("block %d: got %q, want %q", i, got, want)
		}
	}
	a.proj = nil
	if got := a.ensureProjection().Blocks[3].EffectiveLanguage; got != blockengine.LangText {
		t.Fatalf("unexpected language after reset: %q", got)
	}
}

func TestProjectedLineStartsAfterEdits(t *testing.T) {
	var prev *displayProjection
	for _, src := range []string{
		"", "a\n\n中🚀\n", "∞∞∞text", "∞∞∞text\n\n",
		"∞∞∞go\n∞∞∞text\nabc\n∞∞∞json", "首行\r\n∞∞∞go\r\n界\r\n\r\n",
		"∞∞∞richtext\n图[[img:assets/image.png|w=80]]尾\n下一行\n∞∞∞go\n界\n",
		"∞∞∞richtext\n首行\n[[img:assets/image.png|w=80]]\n",
		"∞∞∞text\n首行\n[[img:assets/image.png|w=80]]\n",
	} {
		doc := text.NewEditor(src)
		idx := blockengine.Parse(doc.String(), nil)
		p := buildDisplayProjection(doc, idx, defaultProjLayoutOpts(), prev)
		if want := buildDispLineStarts(p.Text); !reflect.DeepEqual(want, p.LineStarts) {
			t.Fatalf("%q: line starts %v, want %v", src, p.LineStarts, want)
		}
		if len(p.DispLineDocLine) != len(p.LineStarts) || len(p.DispLineLogical) != len(p.LineStarts) {
			t.Fatalf("%q: line maps differ in length", src)
		}
		for i, line := range p.LineStarts {
			b, ok := p.BlockAtDisplayLine(i)
			if !ok || b.Index != p.firstVisibleBlock(i) || lineAtOffset(p.LineStarts, line) != i {
				t.Fatalf("%q: bad block or offset on line %d", src, i)
			}
		}
		if fresh := buildDisplayProjection(doc, idx, defaultProjLayoutOpts(), nil); !reflect.DeepEqual(p, fresh) {
			t.Fatalf("%q: incremental and fresh projections differ", src)
		}
		prev = p
	}
}

func BenchmarkProjectionAuto(b *testing.B) {
	src := strings.ReplaceAll(benchmarkDocument(), "∞∞∞text", "∞∞∞auto")
	opts := defaultProjLayoutOpts()
	docs := []*text.Editor{text.NewEditor(src), text.NewEditor(strings.Replace(src, "TODO", "xODO", 1))}
	indexes := []*blockengine.DocumentIndex{blockengine.Parse(docs[0].String(), nil), blockengine.Parse(docs[1].String(), nil)}
	for _, mode := range []string{"Fresh", "Reuse"} {
		b.Run(mode, func(b *testing.B) {
			prev := buildDisplayProjection(docs[0], indexes[0], opts, nil)
			i := 0
			for b.Loop() {
				i = 1 - i
				if mode == "Fresh" {
					prev = nil
				}
				prev = buildDisplayProjection(docs[i], indexes[i], opts, prev)
			}
		})
	}
}
