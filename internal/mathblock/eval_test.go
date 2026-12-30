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

func TestEvaluateBlockFullUnitNamesAndPropagation(t *testing.T) {
	input := `radius = 5
area = radius^2 * PI
13 inches in cm
time = 3900 seconds to minutes
time * 2
`
	res := EvaluateBlock(input)
	if !res[0].HasValue || res[0].Formatted != "5" {
		t.Fatalf("radius = %+v", res[0])
	}
	if !res[1].HasValue || math.Abs(res[1].Value-78.5398163397) > 1e-4 {
		t.Fatalf("area = %+v", res[1])
	}
	if !res[2].HasValue || res[2].Formatted != "33.02 cm" {
		t.Fatalf("13 inches in cm = %q, 期望 33.02 cm", res[2].Formatted)
	}
	if !res[3].HasValue || res[3].Formatted != "65 minutes" {
		t.Fatalf("time = %q, 期望 65 minutes", res[3].Formatted)
	}
	if !res[4].HasValue || res[4].Formatted != "130 minutes" {
		t.Fatalf("time * 2 = %q, 期望 130 minutes", res[4].Formatted)
	}
}

func TestEvaluateBlockCurrencyUnitsAndExtraFunctions(t *testing.T) {
	input := `budget = 100 EUR in USD
budget * 2
100 USD to CNY
1000 ml in l
10 m2 in ft2
100 kmh in mph
10
20
50
median
log2(8) + trunc(3.9)
`
	res := EvaluateBlock(input)
	if !res[0].HasValue || res[0].Formatted != "108 USD" {
		t.Fatalf("100 EUR in USD = %+v", res[0])
	}
	if !res[1].HasValue || res[1].Formatted != "216 USD" {
		t.Fatalf("budget * 2 = %+v", res[1])
	}
	if !res[2].HasValue || res[2].Formatted != "725 CNY" {
		t.Fatalf("100 USD to CNY = %+v", res[2])
	}
	if !res[3].HasValue || res[3].Formatted != "1 l" {
		t.Fatalf("1000 ml in l = %+v", res[3])
	}
	if !res[4].HasValue || res[4].Unit != "ft2" {
		t.Fatalf("10 m2 in ft2 = %+v", res[4])
	}
	if !res[5].HasValue || res[5].Unit != "mph" {
		t.Fatalf("100 kmh in mph = %+v", res[5])
	}
	if !res[9].HasValue || res[9].Value < 10 {
		t.Fatalf("median = %+v", res[9])
	}
	if !res[10].HasValue || res[10].Formatted != "6" {
		t.Fatalf("log2(8)+trunc(3.9) = %+v", res[10])
	}
}
