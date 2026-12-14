package toukibo

import (
	"regexp"
	"strings"
)

// 株数の表記（例: 50株、2500万株、14万8758株）。
// 単位の後ろの空白（1万 525株）と、文字列の末尾で「株」が欠けた表記（…A種優先株式50）も株数として読む。
var stockAmountPattern = regexp.MustCompile(`([0-9][0-9,，]*(?:[兆億万]\s*[0-9,，]*)*)\s*(?:株|$)`)

// 名称ではない全角括弧の注記。項番（「（1）」）、配当の注記（「（優先配当金1株につき400円）」）、
// 株数を含む注記（「（うち自己株式10株）」）だけを対象にし、
// 「A種（甲）株式」のように名称の一部になっている括弧は残す。
var stockNotePattern = regexp.MustCompile(`（(?:[0-9]+|[^（）]*配当[^（）]*|[^（）]*[0-9兆億万]\s*株[^（）]*)）`)

// splitStockNameAndNumber は先頭の「名称 + 株数」を名称・株数・残りに分ける。
// 名称には数字を含むもの（第1回社債型種類株式、A1種優先株式、1号優先株式）や
// 「株式」で終わらないもの（種類株式甲、普通株式甲）があるため、最初に現れる株数の手前までを名称とする。
// 株数が見つからなければ ok は false。名称として読めないときは name を空で返す。
func splitStockNameAndNumber(s string) (name string, num int, rest string, ok bool) {
	pos := 0
	for {
		m := stockAmountPattern.FindStringSubmatchIndex(s[pos:])
		if m == nil {
			return "", 0, "", false
		}
		start, end := pos+m[0], pos+m[1]
		if strings.HasPrefix(s[end:], "式") {
			pos = end // 「1株式」のように株式の一部になっている
			continue
		}

		num, err := ParseJapaneseNumber(s[pos+m[2]:pos+m[3]], JapaneseNumberUnits)
		if err != nil {
			num = 0
		}
		return normalizeStockName(s[:start]), num, s[end:], true
	}
}

// normalizeStockName は株数の手前の文字列から種類株式の名称を取り出す。
// 名称として読めないときは空文字を返す。
func normalizeStockName(s string) string {
	// 「①第一回第二種優先株式」のような先頭の丸数字は項番なので除く
	s = strings.TrimSpace(strings.TrimLeftFunc(strings.TrimSpace(s), isCircledNumber))
	// 「B種優先株式株4万3047株」のように名称の後ろへ余分に付いた「株」を除く
	for strings.HasSuffix(s, "株式株") {
		s = strings.TrimSpace(strings.TrimSuffix(s, "株"))
	}
	if !strings.Contains(s, "株式") {
		return ""
	}
	return s
}

func isCircledNumber(r rune) bool {
	return r >= '①' && r <= '⑳'
}

func GetStockNumber(s string) (int, string) {
	// 株の位置を探す
	kabuIndex := strings.Index(s, "株")
	if kabuIndex == -1 {
		// 株が見つからない場合
		num, err := ParseJapaneseNumber(s, JapaneseNumberUnits)
		if err != nil {
			return 0, ""
		}
		return num, ""
	}

	// 株までの部分を抽出
	numPart := s[:kabuIndex]
	remaining := s[kabuIndex+len("株"):]

	// 数値をパース
	num, err := ParseJapaneseNumber(numPart, JapaneseNumberUnits)
	if err != nil {
		return 0, remaining
	}

	return num, remaining
}

// startsWithCircledNumber は先頭（空白を除く）が丸数字（①〜⑳）かを返す。
func startsWithCircledNumber(s string) bool {
	for _, r := range strings.TrimSpace(s) {
		return isCircledNumber(r)
	}
	return false
}

// isPreferredStockSubtotal は、直前に読んだ種類が「優先株式」で、そこまでの合計が
// 記載された総数に達しているかを返す。
func isPreferredStockSubtotal(res HoujinStock) bool {
	n := len(res.Preferred)
	return n > 0 && res.Preferred[n-1].Type == "優先株式" && res.Total != 0 && res.Sum() == res.Total
}

func GetHoujinStock(stock string) HoujinStock {
	stock = ZenkakuToHankaku(stock)
	stock = trimAllSpace(stock)
	// 項番と配当の注記は内訳を読む前に一度だけ取り除く（sample1042 の「（1）」など）
	stock = stockNotePattern.ReplaceAllString(stock, "")
	res := HoujinStock{}

	for {
		if stock == "" {
			break
		}

		if strings.HasPrefix(stock, "発行済株式の総数") {
			stock = strings.TrimPrefix(stock, "発行済株式の総数")
			if strings.HasPrefix(stock, "普通株式") {
				continue // sample1082用のハック
			}

			sums, s := GetStockNumber(stock)
			stock = s
			res.Total = sums
			continue
		}

		if strings.HasPrefix(stock, "各種の株式の数") {
			stock = strings.TrimPrefix(stock, "各種の株式の数")
			continue
		}

		// 先頭から「名称 + 株数」を1組ずつ切り出す
		circled := startsWithCircledNumber(stock)
		name, num, rest, ok := splitStockNameAndNumber(stock)
		if !ok {
			// 株数が続かない残りは種類株式として扱わない
			break
		}
		if circled && num > 0 && isPreferredStockSubtotal(res) {
			// 「優先株式 X株①第一回第二種優先株式 Y株…」（sample1674）のように、優先株式の小計で
			// 総数に達した後へ丸数字で続く株数は小計の内訳なので、二重に数えないよう打ち切る
			break
		}
		stock = rest
		if name == "" {
			// 名称として読めない残りは飛ばし、次の種類株式から続ける
			continue
		}
		res.Preferred = append(res.Preferred, HoujinPreferredStock{Type: name, Amount: num})
	}
	if res.Total == 0 {
		res.Total = res.Sum()
	}

	return res
}

func StockToNumber(stock string) int {
	res := GetHoujinStock(stock)
	return res.Total
}
