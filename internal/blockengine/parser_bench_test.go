package blockengine

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkParseEdit(b *testing.B) {
	bench := func(name, before, after string) {
		b.Run(name, func(b *testing.B) {
			prev := Parse(before, nil)
			b.ReportAllocs()
			for b.Loop() {
				Parse(after, prev)
			}
		})
	}
	lines := strings.Repeat("正文 line 1234567890\r\n", 50000)
	bench("Lines50K", lines, lines+"x")
	long := strings.Repeat("界🙂", 100000)
	bench("LongUnicode", long, long+"x")

	var doc strings.Builder
	for i := 0; i < 4000; i++ {
		fmt.Fprintf(&doc, "∞∞∞go\nitem %d\n", i)
	}
	base := doc.String()
	inserted := "∞∞∞json\n{}\n" + base
	bench("Blocks4K", base, base+"x")
	bench("Insert4K", base, inserted)
	bench("Delete4K", inserted, base)
	duplicates := strings.Repeat("∞∞∞go\nsame\n", 4000)
	bench("Duplicate4K", duplicates, "∞∞∞go\nsame\n"+duplicates)
}
