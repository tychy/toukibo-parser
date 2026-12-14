package toukibo

import "testing"

// 以下の氏名はすべて架空。

func TestNormalizeKanjiGaiji(t *testing.T) {
	tests := []struct {
		input rune
		want  string
	}{
		{0xE2A6, "草"},
		{0xE405, "靜"},
		{0xE423, "瀧"},
		{0xE845, "劎"},
		{0xE86E, "呉"},
		{0xE8AB, "尙"},
		{0xE9C8, "翁"},
		{0xEC4F, "喻"},
		{0xED2D, "菂"},
		{0xED38, "年"},
		{0xEE3B, "總"},
		{0xEE65, "藤"},
	}
	for _, tt := range tests {
		if got := normalizeKanji("前" + string(tt.input) + "後"); got != "前"+tt.want+"後" {
			t.Errorf("normalizeKanji(U+%04X) = %q, want %q", tt.input, got, "前"+tt.want+"後")
		}
	}
}

func TestNormalizeKanjiKeepsUnknownPUA(t *testing.T) {
	input := "前\uF000後"
	if got := normalizeKanji(input); got != input {
		t.Errorf("normalizeKanji(%q) = %q, want unchanged", input, got)
	}
}

func TestGetHoujinExecutiveValueKnownPUA(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []wantExecutive
	}{
		{
			name:  "known gaiji at the head of the name",
			input: "┃　　　　　　　　│　取締役　　　　　\uE845　持　一　郎　　　　　　　│令和　３年　３月３１日就任┃",
			want:  []wantExecutive{{Name: "劎持一郎", Position: "取締役", IsValid: true}},
		},
		{
			name:  "known gaiji in the middle of the name",
			input: "┃　　　　　　　　│　監査役　　　　　山　田　\uEE3B　一　　　　　　　│令和　３年　３月３１日就任┃",
			want:  []wantExecutive{{Name: "山田總一", Position: "監査役", IsValid: true}},
		},
		{
			name:  "known gaiji in an accounting auditor name",
			input: "┃　　　　　　　　│　会計監査人　　　\uE423　川　監　査　法　人　　　　　│令和　３年　３月３１日就任┃",
			want:  []wantExecutive{{Name: "瀧川監査法人", Position: "会計監査人", IsValid: true}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetHoujinExecutiveValue(normalizeKanji(tt.input))
			if err != nil {
				t.Fatal(err)
			}
			assertExecutives(t, got, tt.want)
		})
	}
}

func TestGetHoujinExecutiveValueUnknownPUA(t *testing.T) {
	t.Run("unknown gaiji at the head keeps the executive", func(t *testing.T) {
		s := "┃　　　　　　　　│　取締役　　　　　\uF000　田　太　郎　　　　　　　│令和　３年　３月３１日就任┃"

		got, err := GetHoujinExecutiveValue(normalizeKanji(s))
		if err != nil {
			t.Fatal(err)
		}
		assertExecutives(t, got, []wantExecutive{
			{Name: "\uF000田太郎", Position: "取締役", IsValid: true},
		})
	})

	t.Run("unknown gaiji in the middle keeps the whole name", func(t *testing.T) {
		s := "┃　　　　　　　　│　代表取締役　　　山　田　\uF000　郎　　　　　　　│令和　３年　３月３１日就任┃"

		got, err := GetHoujinExecutiveValue(normalizeKanji(s))
		if err != nil {
			t.Fatal(err)
		}
		assertExecutives(t, got, []wantExecutive{
			{Name: "山田\uF000郎", Position: "代表取締役", IsValid: true},
		})
	})

	t.Run("unknown gaiji in a member name", func(t *testing.T) {
		s := "┃　　　　　　　　│　社員　　　　　　\uF000　田　太　郎　　　　　　　　　　　　　　　　　　　　　┃"

		got, err := GetHoujinExecutiveValue(normalizeKanji(s))
		if err != nil {
			t.Fatal(err)
		}
		assertExecutives(t, got, []wantExecutive{
			{Name: "\uF000田太郎", Position: "社員", IsValid: true},
		})
	})

	t.Run("resignation applies to the executive whose name starts with unknown gaiji", func(t *testing.T) {
		s := "┃　　　　　　　　│　取締役　　　　　鈴　木　花　子　　　　　　　│令和　２年　６月２５日就任┃" +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　├－－－－－－－－－－－－－┨" +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　２年　６月３０日登記┃" +
			revert3 +
			"┃　　　　　　　　│　取締役　　　　　\uF000　田　太　郎　　　　　　　│令和　２年　６月２５日就任┃" +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　├－－－－－－－－－－－－－┨" +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　２年　６月３０日登記┃" +
			revert4 +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　３年　６月２１日辞任┃" +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　├－－－－－－－－－－－－－┨" +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　３年　６月２９日登記┃"

		got, err := GetHoujinExecutiveValue(normalizeKanji(s))
		if err != nil {
			t.Fatal(err)
		}
		assertExecutives(t, got, []wantExecutive{
			{Name: "鈴木花子", Position: "取締役", RegisterAt: "令和2年6月30日", IsValid: true},
			{Name: "\uF000田太郎", Position: "取締役", RegisterAt: "令和3年6月29日", ResignedAt: "令和3年6月21日"},
		})
		if got[1].ResignedReason != "辞任" {
			t.Fatalf("resigned reason: want 辞任, got %q", got[1].ResignedReason)
		}
	})
}

// 別の役員の重任は、同じ役職の直前の現任者を無効化しない。同名同職の重任は旧行だけを置き換える。
func TestGetHoujinExecutiveValueReappointment(t *testing.T) {
	sep := "┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　├－－－－－－－－－－－－－┨"

	t.Run("reappointment of another executive keeps the previous one valid", func(t *testing.T) {
		s := "┃　　　　　　　　│　取締役　　　　　鈴　木　花　子　　　　　　　│令和　２年　６月２５日就任┃" + sep +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　２年　６月３０日登記┃" +
			revert3 +
			"┃　　　　　　　　│　取締役　　　　　山　田　太　郎　　　　　　　│令和　３年　６月２５日重任┃" + sep +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　３年　６月３０日登記┃"

		got, err := GetHoujinExecutiveValue(normalizeKanji(s))
		if err != nil {
			t.Fatal(err)
		}
		assertExecutives(t, got, []wantExecutive{
			{Name: "鈴木花子", Position: "取締役", RegisterAt: "令和2年6月30日", IsValid: true},
			{Name: "山田太郎", Position: "取締役", RegisterAt: "令和3年6月30日", IsValid: true},
		})
	})

	t.Run("reappointment of the same executive replaces only the old row", func(t *testing.T) {
		s := "┃　　　　　　　　│　取締役　　　　　山　田　太　郎　　　　　　　│令和　２年　６月２５日就任┃" + sep +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　２年　６月３０日登記┃" +
			revert4 +
			"┃　　　　　　　　│　取締役　　　　　山　田　太　郎　　　　　　　│令和　３年　６月２５日重任┃" + sep +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　３年　６月３０日登記┃"

		got, err := GetHoujinExecutiveValue(normalizeKanji(s))
		if err != nil {
			t.Fatal(err)
		}
		assertExecutives(t, got, []wantExecutive{
			{Name: "山田太郎", Position: "取締役", RegisterAt: "令和2年6月30日", IsValid: false},
			{Name: "山田太郎", Position: "取締役", RegisterAt: "令和3年6月30日", IsValid: true},
		})
	})
}
