package toukibo_test

import (
	"testing"

	"github.com/tychy/toukibo-parser/internal/toukibo"
)

func TestGetStockNumber(t *testing.T) {
	testCases := []struct {
		input    string
		expected int
		remain   string
	}{
		{
			input:    "5万株",
			expected: 50000,
			remain:   "",
		},
		{
			input:    "1万9013株各種の株式の数普通株式",
			expected: 19013,
			remain:   "各種の株式の数普通株式",
		},
	}

	for _, tc := range testCases {
		got, remain := toukibo.GetStockNumber(tc.input)
		if got != tc.expected {
			t.Errorf("GetStockNumber(%s) = %d; want %d", tc.input, got, tc.expected)
		}
		if remain != tc.remain {
			t.Errorf("GetStockNumber(%s) = %s; want %s", tc.input, remain, tc.remain)
		}
	}
}

func TestGetHoujinStockWithNumberedAndDividendPreferredStock(t *testing.T) {
	stock := toukibo.GetHoujinStock("発行済株式の総数600193株各種の株式の数第1回B種優先株式60万株甲種優先配当株式188株丙種優先配当株式5株")

	if stock.Total != 600193 {
		t.Fatalf("total = %d; want 600193", stock.Total)
	}
	want := []toukibo.HoujinPreferredStock{
		{Type: "第1回B種優先株式", Amount: 600000},
		{Type: "甲種優先配当株式", Amount: 188},
		{Type: "丙種優先配当株式", Amount: 5},
	}
	if len(stock.Preferred) != len(want) {
		t.Fatalf("preferred stock count = %d; want %d: %+v", len(stock.Preferred), len(want), stock.Preferred)
	}
	for i := range want {
		if stock.Preferred[i] != want[i] {
			t.Errorf("preferred stock[%d] = %+v; want %+v", i, stock.Preferred[i], want[i])
		}
	}
}

func TestStockToNumber(t *testing.T) {
	testCases := []struct {
		input    string
		expected int
	}{
		{
			input:    "発行済株式の総数5万株",
			expected: 50000,
		},
		{
			input:    "発行済株式の総数１万９０１３株各種の株式の数普通株式　　　１万５２５株Ａ種優先株式　　３４３４株Ａ１種優先株式　１１００株Ａ２種優先株式　２１０３株Ａ３種優先株式　１８５１株",
			expected: 19013,
		},
		{
			// sample1082
			input:    "発行済株式の総数普通株式　　　　　５１３８株Ａ種優先株式　　　１２５０株Ｂ種優先株式　　　３２５０株",
			expected: 9638,
		},
	}

	for _, tc := range testCases {
		if got := toukibo.StockToNumber(tc.input); got != tc.expected {
			t.Errorf("StockToNumber(%s) = %d; want %d", tc.input, got, tc.expected)
		}
	}
}

func TestGetHoujinStockSplitsClassNameAndAmount(t *testing.T) {
	type preferred = toukibo.HoujinPreferredStock
	testCases := []struct {
		name  string
		input string
		total int
		want  []preferred
	}{
		{
			name:  "名称が第N回で始まる",
			input: "発行済株式の総数２５００万１０５０株各種の株式の数普通株式　　　　　１０００株第１回社債型種類株式　　５０株第２回社債型種類株式　　２５００万株",
			total: 25001050,
			want: []preferred{
				{Type: "普通株式", Amount: 1000},
				{Type: "第1回社債型種類株式", Amount: 50},
				{Type: "第2回社債型種類株式", Amount: 25000000},
			},
		},
		{
			name:  "名称に全角ダッシュと数字を含む",
			input: "発行済株式の総数２４万８７５８株各種の株式の数普通株式　　　１０万株Ａ―１種優先株式　　１４万８７５８株",
			total: 248758,
			want: []preferred{
				{Type: "普通株式", Amount: 100000},
				{Type: "A―1種優先株式", Amount: 148758},
			},
		},
		{
			name:  "名称が数字で始まる",
			input: "発行済株式の総数３００株各種の株式の数普通株式　　　２００株１号優先株式　　１００株",
			total: 300,
			want: []preferred{
				{Type: "普通株式", Amount: 200},
				{Type: "1号優先株式", Amount: 100},
			},
		},
		{
			name:  "無議決権株式の後ろに優先株式が続く",
			input: "発行済株式の総数５７００株各種の株式の数無議決権株式　　１６００株Ｂ種優先株式　　２１００株Ａ１種優先株式　２０００株",
			total: 5700,
			want: []preferred{
				{Type: "無議決権株式", Amount: 1600},
				{Type: "B種優先株式", Amount: 2100},
				{Type: "A1種優先株式", Amount: 2000},
			},
		},
		{
			name:  "優先株式・種類株式で終わらない名称",
			input: "発行済株式の総数１万６１０株各種の株式の数普通株式　　　８０００株議決権制限株式　　２０００株完全無議決権普通株式　　６００株拒否権付株式　　１０株",
			total: 10610,
			want: []preferred{
				{Type: "普通株式", Amount: 8000},
				{Type: "議決権制限株式", Amount: 2000},
				{Type: "完全無議決権普通株式", Amount: 600},
				{Type: "拒否権付株式", Amount: 10},
			},
		},
		{
			name:  "名称が株式で終わらない",
			input: "発行済株式の総数６０万１７４０株各種の株式の数種類株式甲　　４万株種類株式乙　　５６万１７４０株",
			total: 601740,
			want: []preferred{
				{Type: "種類株式甲", Amount: 40000},
				{Type: "種類株式乙", Amount: 561740},
			},
		},
		{
			name:  "株数が0株",
			input: "発行済株式の総数３３株各種の株式の数全部取得条項付株式　　０株Ａ種種類株式　　３３株",
			total: 33,
			want: []preferred{
				{Type: "全部取得条項付株式", Amount: 0},
				{Type: "A種種類株式", Amount: 33},
			},
		},
		{
			name:  "名称の後ろに余分な株がある",
			input: "発行済株式の総数５万３０４７株各種の株式の数普通株式　　　１万株Ｂ種優先株式株　　４万３０４７株",
			total: 53047,
			want: []preferred{
				{Type: "普通株式", Amount: 10000},
				{Type: "B種優先株式", Amount: 43047},
			},
		},
		{
			name:  "総数の記載がなければ内訳の合計を総数にする",
			input: "各種の株式の数第１回社債型種類株式５０株第２回社債型種類株式２５００万株",
			total: 25000050,
			want: []preferred{
				{Type: "第1回社債型種類株式", Amount: 50},
				{Type: "第2回社債型種類株式", Amount: 25000000},
			},
		},
		{
			name:  "名称として読めない残りを飛ばして次の株数を保つ",
			input: "発行済株式の総数３００株各種の株式の数普通株式　　　２００株内訳５株Ａ種優先株式　　１００株",
			total: 300,
			want: []preferred{
				{Type: "普通株式", Amount: 200},
				{Type: "A種優先株式", Amount: 100},
			},
		},
		{
			name:  "普通株式・優先株式の後ろに文字が続く名称",
			input: "発行済株式の総数１６００株各種の株式の数普通株式甲　　１０００株普通株式乙　　５００株優先株式甲　　１００株",
			total: 1600,
			want: []preferred{
				{Type: "普通株式甲", Amount: 1000},
				{Type: "普通株式乙", Amount: 500},
				{Type: "優先株式甲", Amount: 100},
			},
		},
		{
			name:  "名称と株数の間に括弧書きがある",
			input: "発行済株式の総数１１００株各種の株式の数普通株式　　１０００株Ａ種優先株式（優先配当金１株につき４００円）１００株",
			total: 1100,
			want: []preferred{
				{Type: "普通株式", Amount: 1000},
				{Type: "A種優先株式", Amount: 100},
			},
		},
		{
			name:  "括弧書きが続いた後ろの種類株式も読む",
			input: "各種の株式の数Ａ種優先株式（優先配当金１株につき４００円。ただし、初年度は１株につき２００円。）（優先中間配当金１株につき２００円）１００株Ｂ種優先株式　　５０株",
			total: 150,
			want: []preferred{
				{Type: "A種優先株式", Amount: 100},
				{Type: "B種優先株式", Amount: 50},
			},
		},
		{
			name:  "名称の一部になっている括弧は残す",
			input: "発行済株式の総数４５０株各種の株式の数（１）Ａ種（甲）株式　　３００株（２）Ａ種（乙）株式（優先配当金１株につき４００円）１５０株",
			total: 450,
			want: []preferred{
				{Type: "A種（甲）株式", Amount: 300},
				{Type: "A種（乙）株式", Amount: 150},
			},
		},
		{
			name:  "括弧付きの項番（sample1042 と同じ形）",
			input: "発行済株式の総数５万１９６０株各種の株式の数（１）Ａ種類株式　４万４１６０株（２）Ｂ種類株式　　　７８００株",
			total: 51960,
			want: []preferred{
				{Type: "A種類株式", Amount: 44160},
				{Type: "B種類株式", Amount: 7800},
			},
		},
		{
			name:  "既知名称が後ろの名称にも含まれる",
			input: "発行済株式の総数１６０株各種の株式の数優先株式　　１００株Ａ種優先株式　　５０株カブアンド種類株式　　１０株",
			total: 160,
			want: []preferred{
				{Type: "優先株式", Amount: 100},
				{Type: "A種優先株式", Amount: 50},
				{Type: "カブアンド種類株式", Amount: 10},
			},
		},
		{
			name:  "総数に達した後の丸数字は直前の種類の内訳（sample1674 と同じ形）",
			input: "発行済株式の総数１９９１万１２２３株各種の株式の数普通株式　１６１５万１５７３株優先株式　　３７５万９６５０株①第二回第四種優先株式（優先配当金１株につき４万２０００円）（優先中間配当金１株につき２万１０００円）６万４５００株⑦第八回第八種優先株式（優先配当金１株につき４万７６００円）（優先中間配当金１株につき２万３８００円）８万５５００株",
			total: 19911223,
			want: []preferred{
				{Type: "普通株式", Amount: 16151573},
				{Type: "優先株式", Amount: 3759650},
			},
		},
		{
			name:  "総数に達していなければ丸数字の後ろの種類を落とさない",
			input: "発行済株式の総数１６０株各種の株式の数優先株式　　１００株①Ａ種優先株式　　５０株②Ｂ種優先株式（優先配当金１株につき３０円）１０株",
			total: 160,
			want: []preferred{
				{Type: "優先株式", Amount: 100},
				{Type: "A種優先株式", Amount: 50},
				{Type: "B種優先株式", Amount: 10},
			},
		},
		{
			name:  "総数の記載がなければ丸数字の後ろの種類を落とさない",
			input: "各種の株式の数①普通株式　　１００株②Ａ種優先株式　　５０株",
			total: 150,
			want: []preferred{
				{Type: "普通株式", Amount: 100},
				{Type: "A種優先株式", Amount: 50},
			},
		},
		{
			name:  "桁区切りと億の単位",
			input: "発行済株式の総数１億６２５万１，９５２株各種の株式の数普通株式　１億６２５万９５２株Ａ種優先株式　　１，０００株",
			total: 106251952,
			want: []preferred{
				{Type: "普通株式", Amount: 106250952},
				{Type: "A種優先株式", Amount: 1000},
			},
		},
		{
			name:  "末尾の株数に株が付いていない",
			input: "各種の株式の数普通株式１００株Ａ種優先株式５０",
			total: 150,
			want: []preferred{
				{Type: "普通株式", Amount: 100},
				{Type: "A種優先株式", Amount: 50},
			},
		},
		{
			name:  "丸数字の項番で総数に達した後の0株も含める",
			input: "発行済株式の総数１００株各種の株式の数①Ａ種優先株式１００株②Ｂ種優先株式０株",
			total: 100,
			want: []preferred{
				{Type: "A種優先株式", Amount: 100},
				{Type: "B種優先株式", Amount: 0},
			},
		},
		{
			name:  "優先株式の小計でなければ総数に達した後の丸数字も落とさない",
			input: "発行済株式の総数１００株各種の株式の数①Ａ種優先株式１００株②Ｂ種優先株式５０株",
			total: 100,
			want: []preferred{
				{Type: "A種優先株式", Amount: 100},
				{Type: "B種優先株式", Amount: 50},
			},
		},
		{
			name:  "単位の後ろに空白がある株数",
			input: "各種の株式の数普通株式１万 ５２５株",
			total: 10525,
			want: []preferred{
				{Type: "普通株式", Amount: 10525},
			},
		},
		{
			name:  "株数を含む括弧の注記を種類として数えない",
			input: "発行済株式の総数１００株各種の株式の数Ａ種優先株式１００株（うち自己株式１０株）",
			total: 100,
			want: []preferred{
				{Type: "A種優先株式", Amount: 100},
			},
		},
		{
			name:  "総数の記載がなくても株数を含む括弧の注記を合計に入れない",
			input: "各種の株式の数普通株式　　２００株（うち自己株式２０株）Ａ種優先株式　　１００株（うち自己株式１万株）",
			total: 300,
			want: []preferred{
				{Type: "普通株式", Amount: 200},
				{Type: "A種優先株式", Amount: 100},
			},
		},
		{
			name:  "優先株式の小計に続く内訳は先頭が0株でも数えない",
			input: "発行済株式の総数１００株各種の株式の数優先株式１００株①Ａ種優先株式０株②Ｂ種優先株式１００株",
			total: 100,
			want: []preferred{
				{Type: "優先株式", Amount: 100},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			stock := toukibo.GetHoujinStock(tc.input)
			if stock.Total != tc.total {
				t.Errorf("total = %d; want %d", stock.Total, tc.total)
			}
			if len(stock.Preferred) != len(tc.want) {
				t.Fatalf("preferred stock count = %d; want %d: %+v", len(stock.Preferred), len(tc.want), stock.Preferred)
			}
			for i := range tc.want {
				if stock.Preferred[i] != tc.want[i] {
					t.Errorf("preferred stock[%d] = %+v; want %+v", i, stock.Preferred[i], tc.want[i])
				}
			}
		})
	}
}
