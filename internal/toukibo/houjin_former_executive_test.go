package toukibo

import (
	"reflect"
	"testing"
)

func TestGetHoujinFormerExecutives(t *testing.T) {
	body := &HoujinBody{
		HoujinExecutive: []HoujinExecutiveValueArray{
			{
				// 現任
				{Name: "現任太郎", Position: "代表取締役", RegisterAt: "令和3年4月1日", IsValid: true},
				// 重任で置き換わった過去の行（退任日なし）
				{Name: "重任花子", Position: "取締役", RegisterAt: "令和2年4月1日", IsValid: false},
				{Name: "重任花子", Position: "取締役", RegisterAt: "令和3年4月1日", IsValid: true},
			},
			{
				// 辞任した役員
				{Name: "退任次郎", Position: "取締役", RegisterAt: "令和3年5月12日", ResignedAt: "令和3年2月28日", ResignedReason: "辞任", IsValid: false},
				// 死亡した役員
				{Name: "死亡三郎", Position: "監査役", RegisterAt: "令和2年6月1日", ResignedAt: "令和4年7月3日", ResignedReason: "死亡", IsValid: false},
			},
		},
	}

	got := body.GetHoujinFormerExecutives()
	want := []struct {
		name, position, registerAt, resignedAt, resignedReason string
	}{
		{"退任次郎", "取締役", "令和3年5月12日", "令和3年2月28日", "辞任"},
		{"死亡三郎", "監査役", "令和2年6月1日", "令和4年7月3日", "死亡"},
	}

	if len(got) != len(want) {
		t.Fatalf("former executive count: want %d, got %d (%+v)", len(want), len(got), got)
	}
	for i, w := range want {
		g := got[i]
		if g.Name != w.name || g.Position != w.position || g.RegisterAt != w.registerAt ||
			g.ResignedAt != w.resignedAt || g.ResignedReason != w.resignedReason || g.IsValid {
			t.Fatalf("former executive[%d] = %+v, want %+v", i, g, w)
		}
	}
}

func TestGetHoujinFormerExecutivesEmpty(t *testing.T) {
	body := &HoujinBody{}
	if got := body.GetHoujinFormerExecutives(); len(got) != 0 {
		t.Fatalf("want empty, got %+v", got)
	}

	// 現任だけの法人では空になる
	body = &HoujinBody{
		HoujinExecutive: []HoujinExecutiveValueArray{
			{{Name: "現任太郎", Position: "代表取締役", RegisterAt: "令和3年4月1日", IsValid: true}},
		},
	}
	if got := body.GetHoujinFormerExecutives(); len(got) != 0 {
		t.Fatalf("want empty, got %+v", got)
	}
}

func TestGetHoujinExecutiveHistory(t *testing.T) {
	body := &HoujinBody{
		HoujinExecutive: []HoujinExecutiveValueArray{
			{
				{Name: "現任太郎", Position: "代表取締役", RegisterAt: "令和3年4月1日", IsValid: true},
				// 重任で置き換わっただけの行は履歴に含めない
				{Name: "重任花子", Position: "取締役", RegisterAt: "令和2年4月1日", IsValid: false},
				{Name: "重任花子", Position: "取締役", RegisterAt: "令和3年4月1日", IsValid: true},
			},
			{
				{Name: "退任次郎", Position: "取締役", RegisterAt: "令和3年5月12日", ResignedAt: "令和3年2月28日", ResignedReason: "辞任", IsValid: false},
				// 退任日が読み取れない行も、事由があれば履歴に含める
				{Name: "不明三郎", Position: "監査役", ResignedReason: "退任", IsValid: false},
			},
		},
	}

	got := body.GetHoujinExecutiveHistory()
	want := []struct {
		name, position, resignedAt, resignedReason string
		isValid                                    bool
	}{
		{"現任太郎", "代表取締役", "", "", true},
		{"重任花子", "取締役", "", "", true},
		{"退任次郎", "取締役", "令和3年2月28日", "辞任", false},
		{"不明三郎", "監査役", "", "退任", false},
	}

	if len(got) != len(want) {
		t.Fatalf("history count: want %d, got %d (%+v)", len(want), len(got), got)
	}
	for i, w := range want {
		g := got[i]
		if g.Name != w.name || g.Position != w.position || g.ResignedAt != w.resignedAt ||
			g.ResignedReason != w.resignedReason || g.IsValid != w.isValid {
			t.Fatalf("history[%d] = %+v, want %+v", i, g, w)
		}
	}
}

// 区画をまたぐ責任変更（有限→無限）が現職・履歴の両方に反映され、元の区画は書き換わらない。
func TestExecutivesAcrossSectionsDoNotMutateInput(t *testing.T) {
	newBody := func() *HoujinBody {
		return &HoujinBody{
			HoujinExecutive: []HoujinExecutiveValueArray{
				{
					{Name: "山田太郎", Position: "有限責任社員", IsValid: true},
					{Name: "佐藤花子", Position: "有限責任社員", ResignedAt: "令和3年5月19日", ResignedReason: "責任変更", IsValid: true},
				},
				{},
				{
					{Name: "山田太郎", Position: "無限責任社員", IsValid: true},
					{Name: "鈴木一郎", Position: "有限責任社員", IsValid: true},
				},
			},
		}
	}
	body := newBody()
	orig := newBody()

	current, err := body.GetHoujinExecutives()
	if err != nil {
		t.Fatalf("GetHoujinExecutives: %v", err)
	}
	wantCurrent := []HoujinExecutiveValue{
		{Name: "山田太郎", Position: "無限責任社員", IsValid: true},
		{Name: "鈴木一郎", Position: "有限責任社員", IsValid: true},
	}
	if !reflect.DeepEqual(current, wantCurrent) {
		t.Fatalf("current = %+v, want %+v", current, wantCurrent)
	}

	history := body.GetHoujinExecutiveHistory()
	wantHistory := HoujinExecutiveValueArray{
		{Name: "佐藤花子", Position: "有限責任社員", ResignedAt: "令和3年5月19日", ResignedReason: "責任変更", IsValid: false},
		{Name: "山田太郎", Position: "無限責任社員", IsValid: true},
		{Name: "鈴木一郎", Position: "有限責任社員", IsValid: true},
	}
	if !reflect.DeepEqual(history, wantHistory) {
		t.Fatalf("history = %+v, want %+v", history, wantHistory)
	}

	if !reflect.DeepEqual(body.HoujinExecutive, orig.HoujinExecutive) {
		t.Fatalf("HoujinExecutive was mutated: %+v", body.HoujinExecutive)
	}
}

func TestExecutivesEmptySections(t *testing.T) {
	body := &HoujinBody{HoujinExecutive: []HoujinExecutiveValueArray{{}, nil}}

	current, err := body.GetHoujinExecutives()
	if err == nil || err.Error() != "not found executives" {
		t.Fatalf("err = %v, want not found executives", err)
	}
	if current == nil || len(current) != 0 {
		t.Fatalf("current = %#v, want empty non-nil slice", current)
	}
	if history := body.GetHoujinExecutiveHistory(); history == nil || len(history) != 0 {
		t.Fatalf("history = %#v, want empty non-nil slice", history)
	}
}
