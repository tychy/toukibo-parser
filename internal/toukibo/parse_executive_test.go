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

// 「監査役の監査の範囲を会計に関するものに限定する旨の定款の定めがある」は役員ではなく注記。
// 注記とその日付（設定・登記・廃止）だけを読み飛ばし、同じ区画や前後の区画の役員には影響させない。
func TestGetHoujinExecutiveValueAuditScopeNote(t *testing.T) {
	sep := "┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　├－－－－－－－－－－－－－┨"
	auditor := "┃　　　　　　　　│　監査役　　　　　佐　藤　次　郎　　　　　　　　　　　　　　　　　　　　　┃"
	note := "┃　　　　　　　　│　監査役の監査の範囲を会計に関するものに限定　│　　　　　　　　　　　　　┃" +
		"┃　　　　　　　　│　する旨の定款の定めがある　　　　　　　　　　├－－－－－－－－－－－－－┨" +
		"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　３年　５月２４日登記┃"

	t.Run("note date is not applied to the auditor before it", func(t *testing.T) {
		got, err := GetHoujinExecutiveValue(auditor + revert2 + note)
		if err != nil {
			t.Fatal(err)
		}
		assertExecutives(t, got, []wantExecutive{
			{Name: "佐藤次郎", Position: "監査役", IsValid: true},
		})
	})

	t.Run("setting and abolition of the note do not resign the auditor", func(t *testing.T) {
		s := auditor + revert2 +
			"┃　　　　　　　　│　監査役の監査の範囲を会計に関するものに限定　│平成２８年　５月３０日設定┃" +
			"┃　　　　　　　　│　する旨の定款の定めがある　　　　　　　　　　├－－－－－－－－－－－－－┨" +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│平成２８年　５月３１日登記┃" +
			revert4 +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　５年１１月３０日廃止┃" + sep +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　５年１２月　７日登記┃"

		got, err := GetHoujinExecutiveValue(s)
		if err != nil {
			t.Fatal(err)
		}
		assertExecutives(t, got, []wantExecutive{
			{Name: "佐藤次郎", Position: "監査役", IsValid: true},
		})
		if got[0].ResignedReason != "" || got[0].StartedAt != "" {
			t.Fatalf("auditor must not take the note's events: got %+v", got[0])
		}
	})

	t.Run("resignation of the auditor before the note is kept", func(t *testing.T) {
		s := "┃　　　　　　　　│　監査役　　　　　佐　藤　次　郎　　　　　　　│令和　２年　６月２５日就任┃" + sep +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　２年　６月３０日登記┃" +
			revert4 +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　３年　４月　１日辞任┃" + sep +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　３年　４月　８日登記┃" +
			revert2 + note

		got, err := GetHoujinExecutiveValue(s)
		if err != nil {
			t.Fatal(err)
		}
		assertExecutives(t, got, []wantExecutive{
			{Name: "佐藤次郎", Position: "監査役", RegisterAt: "令和3年4月8日", ResignedAt: "令和3年4月1日"},
		})
	})

	t.Run("executive after the note is kept with its own dates", func(t *testing.T) {
		s := auditor + revert2 + note + revert2 +
			"┃　　　　　　　　│　監査役　　　　　高　橋　三　郎　　　　　　　│令和　４年　６月２５日就任┃" + sep +
			"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　４年　６月３０日登記┃"

		got, err := GetHoujinExecutiveValue(s)
		if err != nil {
			t.Fatal(err)
		}
		assertExecutives(t, got, []wantExecutive{
			{Name: "佐藤次郎", Position: "監査役", IsValid: true},
			{Name: "高橋三郎", Position: "監査役", RegisterAt: "令和4年6月30日", IsValid: true},
		})
	})

	t.Run("note without a date column", func(t *testing.T) {
		s := auditor + revert1 +
			"┃　　　　　　　　│　監査役の監査の範囲を会計に関するものに限定　　　　　　　　　　　　　　　┃" +
			"┃　　　　　　　　│　する旨の定款の定めがある　　　　　　　　　　　　　　　　　　　　　　　　┃"

		got, err := GetHoujinExecutiveValue(s)
		if err != nil {
			t.Fatal(err)
		}
		assertExecutives(t, got, []wantExecutive{
			{Name: "佐藤次郎", Position: "監査役", IsValid: true},
		})
	})
}

func TestProcessHoujinExecutiveAuditScopeNote(t *testing.T) {
	sep := "┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　├－－－－－－－－－－－－－┨"
	s := "┃役員に関する事項│　取締役　　　　　鈴　木　花　子　　　　　　　│令和　２年　６月２５日就任┃" + sep +
		"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　２年　６月３０日登記┃" +
		revert4 +
		"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　３年　４月　１日辞任┃" + sep +
		"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　３年　４月　８日登記┃" +
		splitExecutive1 +
		"┃　　　　　　　　│" + deletedTextMarker + "　監査役　　　　　山　田　太　郎　　　　　　　　　　　　　　　　　　　　　┃" +
		splitExecutive1 +
		"┃　　　　　　　　│　監査役　　　　　佐　藤　次　郎　　　　　　　　　　　　　　　　　　　　　┃" +
		revert2 +
		"┃　　　　　　　　│　監査役の監査の範囲を会計に関するものに限定　│　　　　　　　　　　　　　┃" +
		"┃　　　　　　　　│　する旨の定款の定めがある　　　　　　　　　　├－－－－－－－－－－－－－┨" +
		"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　３年　５月２４日登記┃" +
		splitExecutive1 +
		"┃　　　　　　　　│　会計参与　　　　高　橋　三　郎　　　　　　　│令和　４年　６月２５日就任┃" + sep +
		"┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　│令和　４年　６月３０日登記┃"

	h := &HoujinBody{}
	if !h.processHoujinExecutive(s) {
		t.Fatal("processHoujinExecutive failed")
	}
	var got HoujinExecutiveValueArray
	for _, section := range h.HoujinExecutive {
		got = append(got, section...)
	}
	assertExecutives(t, got, []wantExecutive{
		{Name: "鈴木花子", Position: "取締役", RegisterAt: "令和3年4月8日", ResignedAt: "令和3年4月1日"},
		{Name: "山田太郎", Position: "監査役"},
		{Name: "佐藤次郎", Position: "監査役", IsValid: true},
		{Name: "高橋三郎", Position: "会計参与", RegisterAt: "令和4年6月30日", IsValid: true},
	})
	if got[0].ResignedReason != "辞任" {
		t.Fatalf("resigned reason: want 辞任, got %q", got[0].ResignedReason)
	}
}
