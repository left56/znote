package fonts

import "testing"

func TestMapleMonoTTFDataValidSFNT(t *testing.T) {
	faces, err := MapleMonoTTFData()
	if err != nil {
		t.Fatalf("MapleMonoTTFData 失败: %v", err)
	}
	if len(faces) != 2 {
		t.Fatalf("内置字面数量 = %d, 期望 2（Regular + Italic）", len(faces))
	}
	for i, raw := range faces {
		if len(raw) < 1024*1024 {
			t.Fatalf("第 %d 个字体体积异常: %d bytes", i, len(raw))
		}
		header := string(raw[:4])
		if header != "\x00\x01\x00\x00" && header != "OTTO" && header != "true" {
			t.Fatalf("第 %d 个字体 SFNT 文件头无效: %q", i, header)
		}
	}
}
