package editorcore

import "testing"

func TestTextTransformsAndCheckboxes(t *testing.T) {
	// Markdown 复选框切换（保留缩进与列表符号）
	got := ToggleMarkdownCheckbox("  - [ ] todo\n- [x] done\n* item\nplain")
	want := "  - [x] todo\n- [ ] done\n* [ ] item\n- [ ] plain"
	if got != want {
		t.Fatalf("ToggleMarkdownCheckbox = %q, 期望 %q", got, want)
	}

	// 排序、去重、反转、去空行、去空白、合并
	if s := SortLines("b\nA\nc", false); s != "A\nb\nc" {
		t.Fatalf("SortLines asc = %q", s)
	}
	if s := SortLines("b\nA\nc", true); s != "c\nb\nA" {
		t.Fatalf("SortLines desc = %q", s)
	}
	if s := DeduplicateLines("a\nb\na\nc\nb"); s != "a\nb\nc" {
		t.Fatalf("DeduplicateLines = %q", s)
	}
	if s := ReverseLines("1\n2\n3"); s != "3\n2\n1" {
		t.Fatalf("ReverseLines = %q", s)
	}
	if s := RemoveEmptyLines("a\n   \n\nb"); s != "a\nb" {
		t.Fatalf("RemoveEmptyLines = %q", s)
	}
	if s := TrimLines("  hi \n\tworld\t"); s != "hi\nworld" {
		t.Fatalf("TrimLines = %q", s)
	}
	if s := JoinLines("a\n\n  b\nc", ", "); s != "a, b, c" {
		t.Fatalf("JoinLines = %q", s)
	}

	// 大小写转换
	if s := TransformCase("hello world", CaseUpper); s != "HELLO WORLD" {
		t.Fatalf("CaseUpper = %q", s)
	}
	if s := TransformCase("HELLO", CaseLower); s != "hello" {
		t.Fatalf("CaseLower = %q", s)
	}
	if s := TransformCase("hello_world go", CaseTitle); s != "Hello_World Go" {
		t.Fatalf("CaseTitle = %q", s)
	}
	for _, tc := range []struct {
		in     string
		pascal string
		camel  string
	}{
		{"hello_world", "HelloWorld", "helloWorld"},
		{"hello-world", "HelloWorld", "helloWorld"},
		{"hello world", "HelloWorld", "helloWorld"},
		{"userId", "UserId", "userId"},
		{"HelloWorld", "HelloWorld", "helloWorld"},
		{"HTTPServer", "HttpServer", "httpServer"},
		{"getHTTPResponse", "GetHttpResponse", "getHttpResponse"},
		{"api_v2_name", "ApiV2Name", "apiV2Name"},
		{"  first_line\n\tsecond-line  ", "  FirstLine\n\tSecondLine  ", "  firstLine\n\tsecondLine  "},
	} {
		if got := TransformCase(tc.in, CasePascal); got != tc.pascal {
			t.Errorf("CasePascal(%q) = %q, 期望 %q", tc.in, got, tc.pascal)
		}
		if got := TransformCase(tc.in, CaseCamel); got != tc.camel {
			t.Errorf("CaseCamel(%q) = %q, 期望 %q", tc.in, got, tc.camel)
		}
	}

	// Base64 与 URL 编解码
	enc := Base64Encode("你好 Heynote!")
	dec, err := Base64Decode(enc)
	if err != nil || dec != "你好 Heynote!" {
		t.Fatalf("Base64 roundtrip 失败: %q err=%v", dec, err)
	}
	if _, err := Base64Decode("!!!invalid!!!"); err == nil {
		t.Fatal("非法 Base64 应返回错误")
	}
	uenc := URLEncode("q=你好&a=1 2")
	udec, err := URLDecode(uenc)
	if err != nil || udec != "q=你好&a=1 2" {
		t.Fatalf("URL roundtrip 失败: %q err=%v", udec, err)
	}
}
