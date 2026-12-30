package i18n

import "testing"

func TestNormalizeLocale(t *testing.T) {
	cases := []struct {
		in   string
		want Locale
	}{
		{"", LocaleZHCN},
		{"zh-CN", LocaleZHCN},
		{"zh_CN", LocaleZHCN},
		{"zh", LocaleZHCN},
		{"zh-TW", LocaleZHTW},
		{"zh-HK", LocaleZHTW},
		{"zh-Hant", LocaleZHTW},
		{"en", LocaleEN},
		{"en-US", LocaleEN},
		{"ru", LocaleRU},
		{"ru-RU", LocaleRU},
		{"fr", LocaleZHCN},
	}
	for _, tc := range cases {
		if got := NormalizeLocale(tc.in); got != tc.want {
			t.Errorf("NormalizeLocale(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestAllLocalesHaveKeyParity(t *testing.T) {
	base := messages[LocaleZHCN]
	if len(base) == 0 {
		t.Fatal("zh-CN message table is empty")
	}
	for _, loc := range SupportedLocales() {
		tbl := messages[loc]
		if len(tbl) == 0 {
			t.Fatalf("locale %q table is empty", loc)
		}
		for k := range base {
			v, ok := tbl[k]
			if !ok || v == "" {
				t.Errorf("locale %q missing or empty key %q", loc, k)
			}
		}
		for k := range tbl {
			if _, ok := base[k]; !ok {
				t.Errorf("locale %q has orphan key %q not in zh-CN", loc, k)
			}
		}
	}
}
