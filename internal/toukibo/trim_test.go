package toukibo

import "testing"

func TestTrimChangeAndRegisterAt(t *testing.T) {
	changeLine := "┃　　　　　　　　│　　　　　　　　　平成３０年　７月３１日変更　　平成３０年　８月２７日登記┃"
	valueLine := "┃商　号　　　　　│　株式会社サンプル　　　　　　　　　　　　　　　　　　　　　　　　　　　┃"

	tests := []struct {
		name           string
		in             string
		wantRest       string
		wantChangeAt   string
		wantRegisterAt string
	}{
		{"変更日と登記日の行を取り除く", valueLine + changeLine, valueLine, "平成30年7月31日", "平成30年8月27日"},
		{"同じ形の行はすべて取り除き、日付は最初の行から取る",
			changeLine + valueLine + "┃　　　　　　　　│　令和　元年　５月　１日変更　令和　元年　５月１０日登記　┃",
			valueLine, "平成30年7月31日", "平成30年8月27日"},
		{"該当行が無ければそのまま", valueLine, valueLine, "", ""},
		{"見出しのある行は対象外",
			"┃事項　　　　　　│　　平成３０年　７月３１日変更　　平成３０年　８月２７日登記┃",
			"┃事項　　　　　　│　　平成３０年　７月３１日変更　　平成３０年　８月２７日登記┃", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rest, changeAt, registerAt := trimChangeAndRegisterAt(tt.in)
			if rest != tt.wantRest || changeAt != tt.wantChangeAt || registerAt != tt.wantRegisterAt {
				t.Fatalf("want (%q, %q, %q), got (%q, %q, %q)", tt.wantRest, tt.wantChangeAt, tt.wantRegisterAt, rest, changeAt, registerAt)
			}
		})
	}
}

func TestTrimRegisterAt(t *testing.T) {
	valueLine := "┃登記記録に関する│　設立　　　　　　　　　　　　　　　　　　　　　　　　　　　　　　　　　┃"
	registerLine := "┃事項　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　　平成２０年　７月２５日登記┃"

	tests := []struct {
		name           string
		in             string
		wantRest       string
		wantRegisterAt string
	}{
		{"登記日の行を取り除く", valueLine + registerLine, valueLine, "平成20年7月25日"},
		{"移記の行も取り除く", valueLine + "┃事項　　　　　　│　　令和　元年　５月　１日移記　┃", valueLine, "令和元年5月1日"},
		{"同じ形の行はすべて取り除き、日付は最初の行から取る",
			registerLine + valueLine + "┃事項　　　　　　│　　令和　２年　３月　４日登記┃", valueLine, "平成20年7月25日"},
		{"該当行が無ければそのまま", valueLine, valueLine, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rest, registerAt := trimRegisterAt(tt.in)
			if rest != tt.wantRest || registerAt != tt.wantRegisterAt {
				t.Fatalf("want (%q, %q), got (%q, %q)", tt.wantRest, tt.wantRegisterAt, rest, registerAt)
			}
		})
	}
}

func TestTrimPattern(t *testing.T) {
	if got := trimPattern("金１００万円全部履行山田太郎", "金[０-９]+(?:万円|円)全部履行"); got != "山田太郎" {
		t.Fatalf("trimPattern: got %q", got)
	}
}
