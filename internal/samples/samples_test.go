package samples

import (
	"testing"

	"github.com/left56/znote/internal/blockengine"
)

func TestAllSamplesValidAndLargeSize(t *testing.T) {
	all := All()
	if len(all) != 10 {
		t.Fatalf("示例数量 = %d, 期望 10", len(all))
	}
	for _, s := range all {
		idx := blockengine.Parse(s.Content, nil)
		if len(idx.Blocks) == 0 {
			t.Errorf("示例 %s 解析出 0 个块", s.ID)
		}
	}
	large, ok := ByID("large-1mb")
	if !ok {
		t.Fatal("未找到 large-1mb 示例")
	}
	if len(large.Content) < 1024*1024 {
		t.Fatalf("large-1mb 字节数 = %d, 期望 >= 1048576", len(large.Content))
	}
}
