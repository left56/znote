package blockengine

import (
	"strings"
	"testing"
)

func TestParsePreviewBoundaries(t *testing.T) {
	prefix := strings.Repeat("界🙂", 18)
	for _, tc := range []struct{ text, want string }{
		{"\r\n\u3000\t\r\n", "(空块)"},
		{" \r\n\u3000" + prefix + "\t\r\nextra", prefix},
		{prefix + "é\r\n", prefix + "…"},
		{"a\xff", "a\xff"},
		{"\xff" + prefix, "�" + strings.Repeat("界🙂", 17) + "界…"},
	} {
		if got := Parse(tc.text, nil).Blocks[0].Preview; got != tc.want {
			t.Errorf("Preview(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestParseDelimiterCRLF(t *testing.T) {
	text := "开头\r\n ∞∞∞go\r\n∞∞∞two words\r\n∞∞∞ GO \r\n∞∞∞json\r"
	idx := Parse(text, nil)
	if len(idx.Blocks) != 3 || idx.BlockContent(idx.Blocks[0]) != "开头\r\n ∞∞∞go\r\n∞∞∞two words" {
		t.Fatalf("unexpected blocks: %+v", idx.Blocks)
	}
	goBlock, last := idx.Blocks[1], idx.Blocks[2]
	if goBlock.Language != LangGo || text[goBlock.DelimiterStart:goBlock.DelimiterEnd] != "∞∞∞ GO " ||
		goBlock.ContentStart != goBlock.ContentEnd || last.Language != LangJSON || last.ContentStart != len(text) {
		t.Fatalf("unexpected delimiter boundaries: %+v", idx.Blocks)
	}
}

func TestParseMetadataOrder(t *testing.T) {
	prev := Parse("∞∞∞go\na\n∞∞∞go\na\n∞∞∞go\na\n∞∞∞json\na", nil)
	prev.Blocks[0].Collapsed = true
	prev.Blocks[2].Collapsed = true
	for _, tc := range []struct {
		text string
		ids  []string
	}{
		// 同位置回退先占用第二个 a，后续匹配须跳过它。
		{"∞∞∞json\na\n∞∞∞go\nb\n∞∞∞go\na\n∞∞∞go\na\n∞∞∞go\na", []string{"blk-0004", "blk-0002", "blk-0001", "blk-0003", "blk-0005"}},
		{"∞∞∞go\na\n∞∞∞go\na", []string{"blk-0001", "blk-0002"}},
		{"∞∞∞json\na\n∞∞∞go\nb\n∞∞∞go\nc\n∞∞∞go\nd", []string{"blk-0001", "blk-0002", "blk-0003", "blk-0004"}},
	} {
		idx := Parse(tc.text, prev)
		if len(idx.Blocks) != len(tc.ids) {
			t.Fatalf("unexpected blocks: %+v", idx.Blocks)
		}
		for i, id := range tc.ids {
			b := idx.Blocks[i]
			if b.Index != i || b.ID != id || b.Collapsed != (id == "blk-0001" || id == "blk-0003") {
				t.Errorf("block %d = %+v, want ID %s with inherited fold state", i, b, id)
			}
		}
	}
}
