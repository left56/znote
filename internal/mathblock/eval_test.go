package mathblock

import (
	"math"
	"testing"
)

func TestEvaluateBlockBasicVarsPercentAndSummary(t *testing.T) {
	input := `// 预算估算
单价 = 120
数量 = 5
小计 = 单价 * 数量
折后 = 小计 - 15%
税费 = 20% of 折后
sum

// 第二段（应重置分段累计）
100 + 50
avg
`
	res := EvaluateBlock(input)
	check := func(line int, want string) {
		t.Helper()
		if !res[line].HasValue || res[line].Formatted != want {
			t.Fatalf("第 %d 行 = (has=%v, %q), 期望 %q", line+1, res[line].HasValue, res[line].Formatted, want)
		}
	}
	if res[0].HasValue {
		t.Fatal("注释行不应有求值结果")
	}
	check(1, "120")
	check(2, "5")
	check(3, "600")
	check(4, "510")
	check(5, "102")
	check(6, "1,337") // 120+5+600+510+102
	check(9, "150")
	check(10, "150")
}

func TestEvaluateBlockUnitsFunctionsAndTolerance(t *testing.T) {
	input := `2.5 km in m
100 c in f
2048 mb in gb
sqrt(144) + pow(2, 3)
这是一句普通说明文字
prev * 2
`
	res := EvaluateBlock(input)
	if res[0].Formatted != "2,500 m" {
		t.Fatalf("长度换算错误: %q", res[0].Formatted)
	}
	if math.Abs(res[1].Value-212) > 1e-6 || res[1].Unit != "°F" {
		t.Fatalf("温度换算错误: %+v", res[1])
	}
	if res[2].Formatted != "2 gb" {
		t.Fatalf("存储换算错误: %q", res[2].Formatted)
	}
	if res[3].Formatted != "20" {
		t.Fatalf("函数计算错误: %q", res[3].Formatted)
	}
	if res[4].HasValue {
		t.Fatal("普通说明文字不应报错或输出数值")
	}
	if res[5].Formatted != "40" {
		t.Fatalf("prev 引用错误: %q", res[5].Formatted)
	}
}
