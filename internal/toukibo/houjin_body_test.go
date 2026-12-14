package toukibo

import (
	"slices"
	"testing"
)

func TestDissolvedHoujinWithoutLiquidator(t *testing.T) {
	h := &HoujinBody{
		HoujinDissolvedAt: "令和3年12月15日",
		HoujinExecutive: []HoujinExecutiveValueArray{{
			{Name: "山田太郎", Position: "監査役", IsValid: true},
		}},
	}

	representatives, err := h.GetHoujinRepresentatives()
	if err != nil {
		t.Fatal(err)
	}
	if len(representatives) != 0 {
		t.Fatalf("representative count: want 0, got %d", len(representatives))
	}
}

func TestContinuedHoujinUsesCurrentRepresentative(t *testing.T) {
	h := &HoujinBody{
		HoujinDissolvedAt: "令和1年12月11日",
		HoujinContinuedAt: "令和2年7月1日",
		HoujinExecutive: []HoujinExecutiveValueArray{{
			{Name: "山田太郎", Position: "代表取締役", IsValid: true},
		}},
	}

	representatives, err := h.GetHoujinRepresentatives()
	if err != nil {
		t.Fatal(err)
	}
	if len(representatives) != 1 || representatives[0].Name != "山田太郎" {
		t.Fatalf("representatives: got %+v", representatives)
	}
}

func TestDissolvedAgainAfterContinuationHasNoRepresentative(t *testing.T) {
	h := &HoujinBody{
		HoujinDissolvedAt: "令和5年12月15日",
		HoujinContinuedAt: "令和4年1月22日",
		HoujinExecutive: []HoujinExecutiveValueArray{{
			{Name: "山田太郎", Position: "監査役", IsValid: true},
		}},
	}

	representatives, err := h.GetHoujinRepresentatives()
	if err != nil {
		t.Fatal(err)
	}
	if len(representatives) != 0 {
		t.Fatalf("representative count: want 0, got %d", len(representatives))
	}
}

func TestWarekiDateValueSupportsFirstYear(t *testing.T) {
	got, ok := warekiDateValue("令和　元年　5月　1日")
	if !ok || got != 20190501 {
		t.Fatalf("warekiDateValue: want 20190501, got %d (ok %v)", got, ok)
	}
}

func executiveNames(evs []HoujinExecutiveValue) []string {
	names := make([]string, 0, len(evs))
	for _, v := range evs {
		names = append(names, v.Position+":"+v.Name)
	}
	return names
}

func TestGetHoujinRepresentativesPriority(t *testing.T) {
	ev := func(position, name string) HoujinExecutiveValue {
		return HoujinExecutiveValue{Name: name, Position: position, IsValid: true}
	}
	invalid := func(position, name string) HoujinExecutiveValue {
		return HoujinExecutiveValue{Name: name, Position: position}
	}
	const dissolved = "令和3年12月15日"

	tests := []struct {
		name      string
		kaku      HoujinkakuType
		dissolved string
		continued string
		execs     []HoujinExecutiveValueArray
		want      []string
		wantErr   bool
	}{
		{
			name:    "役員の区画が無ければエラー",
			wantErr: true,
		},
		{
			name:      "役員の区画が無くても解散していれば空",
			dissolved: dissolved,
		},
		{
			name:  "代表清算人が最優先",
			execs: []HoujinExecutiveValueArray{{ev("代表取締役", "A"), ev("清算人", "B")}, {ev("破産管財人", "C"), ev("代表清算人", "D")}},
			want:  []string{"代表清算人:D"},
		},
		{
			name:  "清算人は破産管財人より優先",
			execs: []HoujinExecutiveValueArray{{ev("保全管財人", "A"), ev("破産管財人", "B")}, {ev("清算人", "C"), ev("清算人", "D")}},
			want:  []string{"清算人:C", "清算人:D"},
		},
		{
			name:  "破産管財人は保全管財人より優先",
			execs: []HoujinExecutiveValueArray{{ev("保全管財人", "A"), ev("代表取締役", "B")}, {ev("破産管財人", "C")}},
			want:  []string{"破産管財人:C"},
		},
		{
			name:  "保全管財人は代表取締役より優先",
			execs: []HoujinExecutiveValueArray{{ev("代表取締役", "A")}, {ev("保全管財人", "B")}},
			want:  []string{"保全管財人:B"},
		},
		{
			name:      "解散していても清算人は代表",
			dissolved: dissolved,
			execs:     []HoujinExecutiveValueArray{{ev("代表取締役", "A"), ev("清算人", "B")}},
			want:      []string{"清算人:B"},
		},
		{
			name:      "解散後は代表取締役を代表にしない",
			dissolved: dissolved,
			execs:     []HoujinExecutiveValueArray{{ev("代表取締役", "A"), ev("理事", "B"), ev("社員", "C")}},
		},
		{
			name:  "代表の役職は同順位で区画をまたいで記載順",
			execs: []HoujinExecutiveValueArray{{ev("会長", "A"), ev("取締役", "B")}, {ev("代表取締役", "C"), ev("理事", "D")}, {ev("代表執行役", "E"), ev("学長", "F")}},
			want:  []string{"会長:A", "代表取締役:C", "代表執行役:E", "学長:F"},
		},
		{
			name:  "無効な行は選ばない",
			execs: []HoujinExecutiveValueArray{{invalid("代表清算人", "A"), invalid("代表取締役", "B"), ev("理事", "C")}, {ev("代表理事", "D")}},
			want:  []string{"代表理事:D"},
		},
		{
			name:  "有限会社は取締役が理事より優先",
			kaku:  HoujinKakuYugen,
			execs: []HoujinExecutiveValueArray{{ev("理事", "A"), ev("取締役", "B")}, {ev("無限責任社員", "C"), ev("取締役", "D")}},
			want:  []string{"取締役:B", "取締役:D"},
		},
		{
			name:  "特定目的会社は取締役が代表",
			kaku:  HoujinKakuTokuteiMokuteki,
			execs: []HoujinExecutiveValueArray{{ev("監査役", "A"), ev("取締役", "B")}},
			want:  []string{"取締役:B"},
		},
		{
			name:  "有限会社でも代表取締役がいれば取締役より優先",
			kaku:  HoujinKakuYugen,
			execs: []HoujinExecutiveValueArray{{ev("取締役", "A"), ev("代表取締役", "B")}},
			want:  []string{"代表取締役:B"},
		},
		{
			name:  "株式会社の取締役は代表にせず監査役へ進む",
			kaku:  HoujinKakuKabusiki,
			execs: []HoujinExecutiveValueArray{{ev("取締役", "A"), ev("社員", "B"), ev("監査役", "C")}},
			want:  []string{"監査役:C"},
		},
		{
			name:  "合資会社は無限責任社員が理事より優先",
			kaku:  HoujinKakuGousi,
			execs: []HoujinExecutiveValueArray{{ev("有限責任社員", "A"), ev("理事", "B"), ev("無限責任社員", "C")}, {ev("取締役", "D")}},
			want:  []string{"無限責任社員:C"},
		},
		{
			name:  "合資会社以外の無限責任社員は代表にしない",
			kaku:  HoujinKakuGoumei,
			execs: []HoujinExecutiveValueArray{{ev("無限責任社員", "A"), ev("社員", "B")}},
			want:  []string{"社員:B"},
		},
		{
			name:  "理事は監査役・社員より優先",
			execs: []HoujinExecutiveValueArray{{ev("社員", "A"), ev("監査役", "B")}, {ev("理事", "C"), ev("理事", "D")}},
			want:  []string{"理事:C", "理事:D"},
		},
		{
			name:  "監査役は社員より優先",
			execs: []HoujinExecutiveValueArray{{ev("社員", "A")}, {ev("監査役", "B")}},
			want:  []string{"監査役:B"},
		},
		{
			name:    "代表になれる役職が無ければエラー",
			execs:   []HoujinExecutiveValueArray{{ev("取締役", "A"), ev("会計参与", "B"), invalid("代表取締役", "C")}},
			wantErr: true,
		},
		{
			name:      "継続後は代表取締役を代表にする",
			dissolved: "令和1年12月11日",
			continued: "令和2年7月1日",
			execs:     []HoujinExecutiveValueArray{{ev("代表取締役", "A")}},
			want:      []string{"代表取締役:A"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &HoujinBody{
				HoujinKaku:        tt.kaku,
				HoujinDissolvedAt: tt.dissolved,
				HoujinContinuedAt: tt.continued,
				HoujinExecutive:   tt.execs,
			}
			got, err := h.GetHoujinRepresentatives()
			if (err != nil) != tt.wantErr {
				t.Fatalf("error: want %v, got %v", tt.wantErr, err)
			}
			if got == nil {
				t.Fatal("representatives must not be nil")
			}
			if names := executiveNames(got); !slices.Equal(names, tt.want) {
				t.Fatalf("representatives: want %v, got %v", tt.want, names)
			}
		})
	}
}

// 区画をまたぐ後処理は代表者の選択には効かない（各区画の IsValid をそのまま見る）。
func TestGetHoujinRepresentativesUsesSectionIsValid(t *testing.T) {
	h := &HoujinBody{
		HoujinExecutive: []HoujinExecutiveValueArray{
			{{Name: "A", Position: "社員", IsValid: true, ResignedReason: "責任変更"}},
		},
	}
	got, err := h.GetHoujinRepresentatives()
	if err != nil {
		t.Fatal(err)
	}
	if names := executiveNames(got); !slices.Equal(names, []string{"社員:A"}) {
		t.Fatalf("representatives: got %v", names)
	}
	if !h.HoujinExecutive[0][0].IsValid {
		t.Fatal("GetHoujinRepresentatives must not rewrite HoujinExecutive")
	}
}

func TestPostProcessResponsibilityChanges(t *testing.T) {
	evs := []HoujinExecutiveValue{
		{Name: "A", Position: "有限責任社員", IsValid: true},                         // 0: 後ろの無限責任社員 A で無効
		{Name: "B", Position: "無限責任社員", IsValid: true, ResignedReason: "責任変更"}, // 1: 責任変更で無効
		{Name: "B", Position: "有限責任社員", IsValid: true},                         // 2: 無限責任社員 B は無効なので残る
		{Name: "A", Position: "無限責任社員", IsValid: true},                         // 3
		{Name: "A", Position: "有限責任社員", IsValid: true},                         // 4: 無効
		{Name: "C", Position: "無限責任社員"},                                        // 5: 無効な行は相手を無効にしない
		{Name: "C", Position: "有限責任社員", IsValid: true},                         // 6: 残る
		{Name: "A", Position: "無限責任社員", IsValid: true},                         // 7: 同名の2人目も残る
		{Name: "A", Position: "社員", IsValid: true},                             // 8: 役職が違うので残る
		{Name: "D", Position: "有限責任社員", IsValid: true},                         // 9: 同名の無限責任社員なし
		{Name: "D", Position: "取締役", IsValid: true, ResignedReason: "責任変更"},    // 10: 無効
	}
	want := []bool{false, false, true, true, false, false, true, true, true, true, false}

	postProcessResponsibilityChanges(evs)

	for i, v := range evs {
		if v.IsValid != want[i] {
			t.Errorf("evs[%d] %s %s: IsValid want %v, got %v", i, v.Position, v.Name, want[i], v.IsValid)
		}
	}
}
