package fonts

import (
	"bytes"
	"compress/gzip"
	"io"
	"testing"
)

func BenchmarkMapleMonoTTFData(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := MapleMonoTTFData(); err != nil {
			b.Fatal(err)
		}
	}
}

func TestMapleMonoTTFDataValidSFNT(t *testing.T) {
	faces, err := MapleMonoTTFData()
	if err != nil {
		t.Fatalf("MapleMonoTTFData 失败: %v", err)
	}
	if len(faces) != 2 {
		t.Fatalf("内置字面数量 = %d, 期望 2（Regular + Italic）", len(faces))
	}
	for i, style := range []string{"Regular", "Italic"} {
		raw := faces[i]
		compressed, err := embeddedAssets.ReadFile("assets/MapleMono-NF-CN-" + style + ".ttf.gz")
		if err != nil {
			t.Fatal(err)
		}
		zr, err := gzip.NewReader(bytes.NewReader(compressed))
		if err != nil {
			t.Fatal(err)
		}
		want, err := io.ReadAll(zr)
		zr.Close()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(raw, want) {
			t.Fatalf("第 %d 个字体与 %s 原始数据不一致", i, style)
		}
		if len(raw) < 1024*1024 {
			t.Fatalf("第 %d 个字体体积异常: %d bytes", i, len(raw))
		}
		header := string(raw[:4])
		if header != "\x00\x01\x00\x00" && header != "OTTO" && header != "true" {
			t.Fatalf("第 %d 个字体 SFNT 文件头无效: %q", i, header)
		}
	}
}
