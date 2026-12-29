package bench

import "testing"

func TestRunOneProducesRealMetrics(t *testing.T) {
	res := runOne("Test (10 KB)", 10*1024)
	if res.ActualBytes < 10*1024 || res.Lines <= 0 || res.Blocks <= 0 {
		t.Fatalf("基准基础数据异常: %+v", res)
	}
	if res.SearchMatches <= 0 {
		t.Fatalf("期望找到目标匹配项，实际: %d", res.SearchMatches)
	}
}
