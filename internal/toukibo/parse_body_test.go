package toukibo

import (
	"strings"
	"testing"
)

func TestConsumeHoujinDissolvedAtUsesLatestDate(t *testing.T) {
	h := &HoujinBody{}
	s := "┃解　散　　　　│　令和3年1月1日株主総会の決議により解散┃" +
		"┃解　散　　　　│　令和5年12月15日株主総会の決議により解散┃"
	if !h.ConsumeHoujinDissolvedAt(s) {
		t.Fatal("dissolution was not consumed")
	}
	if h.HoujinDissolvedAt != "令和5年12月15日" {
		t.Fatalf("latest dissolution: want 令和5年12月15日, got %q", h.HoujinDissolvedAt)
	}
}

func TestConsumeHoujinContinuedAtUsesLatestDate(t *testing.T) {
	h := &HoujinBody{}
	s := "┃会社継続　　　│　令和4年1月22日会社継続┃" +
		"┃会社継続　　　│　令和6年2月3日会社継続┃"
	if !h.ConsumeHoujinContinuedAt(s) {
		t.Fatal("continuation was not consumed")
	}
	if h.HoujinContinuedAt != "令和6年2月3日" {
		t.Fatalf("latest continuation: want 令和6年2月3日, got %q", h.HoujinContinuedAt)
	}
}

func TestGetHoujinExecutiveValueDeletedUnderline(t *testing.T) {
	s := "┃　　　　　　　　│" + deletedTextMarker + "　取締役　　　　　山　田　太　郎　　　　　　　　　　　　　　　　　　　　　┃" +
		revert2 +
		"┃　　　　　　　　│　取締役　　　　　鈴　木　花　子　　　　　　　│令和　３年　３月３１日就任┃"

	executives, err := GetHoujinExecutiveValue(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(executives) != 2 {
		t.Fatalf("executive count: want 2, got %d", len(executives))
	}
	if executives[0].IsValid {
		t.Fatal("underlined executive must be invalid")
	}
	if executives[0].Name != "山田太郎" || executives[0].Position != "取締役" {
		t.Fatalf("deleted executive: got %+v", executives[0])
	}
	if !executives[1].IsValid {
		t.Fatal("current executive must remain valid")
	}
	if executives[1].Name != "鈴木花子" || executives[1].Position != "取締役" {
		t.Fatalf("current executive: got %+v", executives[1])
	}
}

func TestGetHoujinExecutiveValueQualificationChange(t *testing.T) {
	s := "┃　　　　　　　　│　社員　　　　　　山　田　太　郎　　　　　　　　　　　　　　　　　　　　　┃" +
		revert2 +
		"┃　　　　　　　　│　社員　　　　　　鈴　木　花　子　　　　　　　│令和　３年　３月３１日資格┃" +
		"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│変更　　　　　　　　　　　┃" +
		"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　├－－－－－－－－－－－－－┨" +
		"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　３年　３月３１日登記┃"

	executives, err := GetHoujinExecutiveValue(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(executives) != 2 {
		t.Fatalf("executive count: want 2, got %d", len(executives))
	}

	if executives[0].Name != "山田太郎" || executives[0].Position != "社員" {
		t.Fatalf("previous executive: got %+v", executives[0])
	}
	if executives[0].IsValid {
		t.Fatal("previous executive must be invalid after qualification change")
	}

	if executives[1].Name != "鈴木花子" || executives[1].Position != "社員" {
		t.Fatalf("current executive: got %+v", executives[1])
	}
	if !executives[1].IsValid {
		t.Fatal("current executive must remain valid after qualification change")
	}
	if executives[1].RegisterAt != "令和3年3月31日" {
		t.Fatalf("current executive registerAt: want 令和3年3月31日, got %q", executives[1].RegisterAt)
	}
}

// 各行の中央列だけを、前後の空白を除いて連結する。
func TestGetHoujinValueJoinsMiddleColumn(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"折返しを連結し途中の空白は残す", "┃本　店　　　　　│　東京都港区　一丁目　　┃┃　　　　　　　　│　　１番１号　　　　　┃", "東京都港区　一丁目１番１号"},
		{"右列を除く", "┃役員に関する事項│　取締役　山　田　太　郎　│令和　３年　３月３１日就任┃", "取締役　山　田　太　郎"},
		{"右列の罫線で切る", "┃　　　　　　　　│　取締役　鈴　木　花　子　├－－－－－－－－－－－－－┨", "取締役　鈴　木　花　子"},
		{"空の行を挟む", "┃商　号　　　　　│　サンプル　　┃┃　　　　　　　　│　　　　　　　┃┃　　　　　　　　│　株式会社　　┃", "サンプル株式会社"},
		{"仕切りが無い行は値にしない", "┃会社法人等番号　１２３４┃", ""},
		{"空文字", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetHoujinValue(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].Value != tt.want {
				t.Fatalf("want %q, got %+v", tt.want, got)
			}
		})
	}
}

func wantString(t *testing.T, label, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: want %q, got %q", label, want, got)
	}
}

func wantLatest(t *testing.T, label string, got HoujinValueArray, want string) {
	t.Helper()
	if len(got) == 0 {
		t.Fatalf("%s: no value", label)
	}
	last := got[len(got)-1]
	if last.Value != want || !last.IsValid {
		t.Fatalf("%s: want valid %q, got %+v", label, want, last)
	}
}

// 合成した本文の区画。実際の登記簿と同じ罫線の形で、主要な欄を1つずつ含む。
func syntheticBodyParts() []string {
	return []string{
		" ┃会社法人等番号　│　０１００－０１－１２３４５６　　　　　　　　　　　　　　　　　　　　　　┃ ",
		" ┃商　号　　　　　│　旧サンプル株式会社　　　　　　　　　　　　　　　　　　　　　　　　　　　┃" +
			revert1 +
			"┃　　　　　　　　│　サンプル株式会社　　　　　　　　　　　　　　　　　　　　　　　　　　　　┃" +
			"┃　　　　　　　　│　　　　　　　　　令和　３年　４月　１日変更　　令和　３年　４月　８日登記┃ ",
		" ┃本　店　　　　　│　東京都港区麻布台一丁目３番１号　　　　　　　　　　　　　　　　　　　　　┃ ",
		" ┃公告をする方法　│　官報に掲載してする。　　　　　　　　　　　　　　　　　　　　　　　　　　┃" +
			revert1 +
			"┃　　　　　　　　│　電子公告により行う。　　　　　　　　　　　　　　　　　　　　　　　　　　┃ ",
		" ┃会社成立の年月日│　平成３０年　４月　２日　　　　　　　　　　　　　　　　　　　　　　　　　┃ ",
		" ┃目　的　　　　　│　１．ソフトウェアの企画、開発及び販売　　　　　　　　　　　　　　　　　　┃" +
			strings.Repeat(" ┃　　　　　　　　│　２．前各号に附帯関連する一切の業務　　　　　　　　　　　　　　　　　　　┃", 20) + " ",
		" ┃発行可能株式総数│　１万株　　　　　　　　　　　　　　　　　　　　　　　　　　　　　　　　　┃ ",
		" ┃発行済株式の総数│　発行済株式の総数　　　　　　　　　　　　　　　　　　　　　　　　　　　　┃" +
			" ┃並びに種類及び数│　　　１０００株　　　　　　　　　　　　　　　　　　　　　　　　　　　　　┃ ",
		" ┃資本金の額　　　│　金０円（債務超過額　金２８７３万８７５４円）　　　　　　　　　　　　　　┃ ",
		" ┃破　産　　　　　│　令和５年６月１日午後３時東京地方裁判所の破産手続開始　　　　　　　　　　┃ ",
		" ┃解　散　　　　　│　令和５年１２月１５日株主総会の決議に　　　　　　　　　　　　　　　　　　┃" +
			" ┃　　　　　　　　│　より解散　　　　　　　　　　　　　　　　　　　　　　　　　　　　　　　　┃ ",
		" ┃会社継続　　　　│　令和６年２月３日会社継続　　　　　　　　　　　　　　　　　　　　　　　　┃ ",
		closedToukiRecordPart,
	}
}

func TestParseBodySynthetic(t *testing.T) {
	h, err := ParseBody(syntheticBodyParts())
	if err != nil {
		t.Fatal(err)
	}
	wantString(t, "number", h.HoujinNumber, "010001123456")
	if len(h.HoujinName) != 2 || h.HoujinName[0].Value != "旧サンプル株式会社" || h.HoujinName[0].IsValid {
		t.Fatalf("name history: got %+v", h.HoujinName)
	}
	wantLatest(t, "name", h.HoujinName, "サンプル株式会社")
	wantString(t, "name register at", h.HoujinName[1].RegisterAt, "令和3年4月8日")
	wantLatest(t, "address", h.HoujinAddress, "東京都港区麻布台一丁目３番１号")
	// 公告は履歴があっても先頭（変更前）の記載を返す
	wantString(t, "koukoku", h.HoujinKoukoku, "官報に掲載してする。")
	wantString(t, "created at", h.HoujinCreatedAt, "平成30年 4月 2日")
	wantLatest(t, "purpose", h.HoujinPurpose,
		"１．ソフトウェアの企画、開発及び販売"+strings.Repeat("２．前各号に附帯関連する一切の業務", 20))
	wantLatest(t, "stock", h.HoujinStock, "発行済株式の総数１０００株")
	// 債務超過額の併記は資本金だけを残す
	wantLatest(t, "capital", h.HoujinCapital, "金０円")
	wantString(t, "bankrupted at", h.HoujinBankruptedAt, "令和5年6月1日")
	// 解散は折返しをまたいで読む
	wantString(t, "dissolved at", h.HoujinDissolvedAt, "令和5年12月15日")
	wantString(t, "continued at", h.HoujinContinuedAt, "令和6年2月3日")
	wantString(t, "closed at", h.HoujinClosedAt, "令和8年8月3日")
}

func BenchmarkParseBodySynthetic(b *testing.B) {
	parts := syntheticBodyParts()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ParseBody(parts); err != nil {
			b.Fatal(err)
		}
	}
}
