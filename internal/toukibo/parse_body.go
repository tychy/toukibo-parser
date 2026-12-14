package toukibo

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	deletedTextMarker         = "\u2063"
	registryWarekiDatePattern = `(?:明治|大正|昭和|平成|令和)[　 ]*(?:元|[０-９0-9]+)年[　 ]*[０-９0-9]+月[　 ]*[０-９0-9]+日`

	revert1 = "┃　　　　　　　　├─────────────────────────────────────┨"
	revert2 = "┃　　　　　　　　├───────────────────────┬─────────────┨"
	revert3 = "┃　　　　　　　　├───────────────────────┼─────────────┨"
	revert4 = "┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　├─────────────┨"
	revert5 = "┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　┌─────────────┨"
)

// 本文の行ごとに繰り返し使う固定の正規表現
var (
	revertSplitPattern = regexp.MustCompile(fmt.Sprintf("%s|%s|%s|%s|%s", revert1, revert2, revert3, revert4, revert5))
)

// revertで先に分割、複数行にまたがっているのを結合、それぞれの単位で値、登記日を取得する
// [{value, valid, since}, ]
// sinceの""は最初の登記
func splitReverts(s string) []string {
	return revertSplitPattern.Split(s, -1)
}

func getValue(s string) (string, error) {
	var value string
	for _, l := range ExtractLines(s) {
		_, remain := getPartOne(l)
		b, _ := getPartTwo(remain)
		value += trimLeadingTrailingSpace(b)
	}
	return value, nil
}

func GetHoujinValue(s string) (HoujinValueArray, error) {
	parts := splitReverts(s)
	va := make(HoujinValueArray, len(parts))

	for idx, p := range parts {
		// 役職以外の場合は、2行目に登記日が記載されている場合がある
		// （役職の場合は右端の3行目に登記日が記載されている）
		// したがって、先ににと登記日を掃除しておく
		var registerAt string
		p, _, registerAt = trimChangeAndRegisterAt(p)
		if registerAt == "" {
			p, registerAt = trimRegisterAt(p)
		}

		value, err := getValue(p)
		if err != nil {
			return nil, err
		}

		isLast := idx == len(parts)-1
		v := HoujinValue{
			Value:      value,
			IsValid:    isLast,
			RegisterAt: registerAt,
		}

		va[idx] = v
	}

	return va, nil
}

// ┃ * ┃ or ┃ * ┨ の中身を抽出
func ExtractLines(s string) []string {
	var res []string
	cur := ""
	for _, r := range s {
		if r == '┃' || r == '┨' {
			if len(cur) > 0 {
				res = append(res, cur)
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	return res
}

func getPartOne(s string) (string, string) {
	cur := ""
	for _, r := range s {
		if r == '│' {
			return cur, s[len(cur)+3:] // 3は仕切りの大きさ
		}
		cur += string(r)
	}
	return cur, ""
}

func getPartTwo(s string) (string, string) {
	cur := ""
	for _, r := range s {
		if r == '│' || r == '├' {
			return cur, s[len(cur)+3:] // 3は仕切りの大きさ
		}
		cur += string(r)
	}
	return cur, ""
}

func splitThree(s string) (string, string, string) {
	partOne, remain := getPartOne(s)
	partTwo, partThree := getPartTwo(remain)
	return trimLeadingTrailingSpace(partOne), trimLeadingTrailingSpace(partTwo), trimLeadingTrailingSpace(partThree)
}

func (h *HoujinBody) ConsumeHoujinNumber(s string) bool {
	// 正規表現パターン: 全角数字で構成された法人番号
	pattern := "([０-９]{4}－[０-９]{2}－[０-９]{6})"
	regex := regexp.MustCompile(pattern)

	matches := regex.FindStringSubmatch(s)
	if len(matches) > 0 {
		//2600-01-037869
		houjinNumber := ZenkakuToHankaku(matches[1])
		h.HoujinNumber = houjinNumber[:4] + houjinNumber[5:7] + houjinNumber[8:]
		return true
	}
	return false
}

func (h *HoujinBody) ConsumeHoujinName(s string) bool {
	return strings.Contains(s, "商　号") || strings.Contains(s, "名　称")
}

func (h *HoujinBody) ConsumeHoujinAddress(s string) bool {
	return strings.Contains(s, "本　店") || strings.Contains(s, "主たる事務所")
}

func (h *HoujinBody) ConsumeHoujinPurpose(s string) bool {
	return strings.Contains(s, "┃目　的") || strings.Contains(s, "┃目的等")
}

func (h *HoujinBody) ConsumeHoujinKoukoku(s string) bool {
	pattern := `(公告をする方法|公告の方法|法人の公告方法)　*│　*(.+)┃`
	regex := regexp.MustCompile(pattern)

	matches := regex.FindStringSubmatch(s)
	if len(matches) > 0 {
		v, err := GetHoujinValue(s)
		if err != nil || len(v) == 0 {
			return false
		}
		h.HoujinKoukoku = v[0].Value
		return true
	}
	return false
}

func (h *HoujinBody) ConsumeHoujinCapital(s string) bool {
	return strings.HasPrefix(s, " ┃資本金の額") || strings.HasPrefix(s, " ┃特定資本金の額") ||
		strings.Contains(s, " ┃資本金") ||
		strings.Contains(s, "払込済出資総額") || strings.Contains(s, "出資の総額") ||
		strings.Contains(s, "資産の総額") || strings.Contains(s, "基本財産の総額") || strings.Contains(s, "特定資本の額") ||
		strings.Contains(s, "払い込んだ出資の") // sample 520用のハック
}

func (h *HoujinBody) ConsumeHoujinStock(s string) bool {
	return strings.HasPrefix(s, " ┃発行済株式の総数")
}

func (h *HoujinBody) ConsumeHoujinToukiRecord(s string) bool {
	return strings.Contains(s, "登記記録に関する")
}

// 閉鎖された登記簿では、閉鎖の年月日が登記記録に関する事項の欄に「令和８年８月３日閉鎖」と入る。
var toukiClosedAtPattern = regexp.MustCompile(fmt.Sprintf(`(%s)[　 ]*閉鎖`, registryWarekiDatePattern))

var toukiRecordDatePattern = regexp.MustCompile(registryWarekiDatePattern)

// 登記記録に関する事項を読み、閉鎖の年月日と、解散の記載から解散日を取る。
// 閉鎖された登記簿には「解　散」の欄が無く、「…サンプル株式会社に合併し解散」のように
// 解散が登記記録の欄にだけ書かれるため、ここで拾う。
func (h *HoujinBody) ConsumeHoujinClosedRecord(s string) {
	var merged string
	for _, p := range ExtractLines(s) {
		_, b, _ := splitThree(p)
		merged += b
	}

	if m := toukiClosedAtPattern.FindAllStringSubmatch(merged, -1); len(m) > 0 {
		h.HoujinClosedAt = normalizeWarekiDate(m[len(m)-1][1])
	}
	if h.HoujinDissolvedAt != "" {
		return
	}
	// 解散の記載の直前にある日付を解散日とする。記載の後ろにある登記日・閉鎖日を拾わない。
	for _, keyword := range []string{"により解散", "合併し解散"} {
		idx := strings.LastIndex(merged, keyword)
		if idx < 0 {
			continue
		}
		dates := toukiRecordDatePattern.FindAllStringIndex(merged, -1)
		for i := len(dates) - 1; i >= 0; i-- {
			if dates[i][1] <= idx {
				h.HoujinDissolvedAt = normalizeWarekiDate(merged[dates[i][0]:dates[i][1]])
				return
			}
		}
	}
}

func (h *HoujinBody) ConsumeHoujinExecutive(s string) bool {
	return strings.Contains(s, "役員に関する事項") || strings.Contains(s, "社員に関する事項")
}

func (h *HoujinBody) ConsumeHoujinCreatedAt(s string) bool {
	pattern := fmt.Sprintf(`(会社|法人)成立の年月日　*│　*([%s　]+)`, ZenkakuStringPattern)
	regex := regexp.MustCompile(pattern)

	matches := regex.FindStringSubmatch(s)
	if len(matches) > 0 {
		h.HoujinCreatedAt = ZenkakuToHankaku(strings.TrimSpace(matches[2]))
		return true
	}
	return false
}

func (h *HoujinBody) ConsumeHoujinBankruptedAt(s string) bool {
	// 破産日は特殊なフォーマットなので専用パターンを使う
	pattern := fmt.Sprintf("┃破　産　*│　*([%s]+日)([%s]*)", ZenkakuStringPattern, ZenkakuStringPattern)
	regex := regexp.MustCompile(pattern)

	matches := regex.FindStringSubmatch(s)
	if len(matches) > 0 {
		h.HoujinBankruptedAt = ZenkakuToHankaku(strings.TrimSpace(matches[1]))
		return true
	}
	return false
}

func (h *HoujinBody) ConsumeHoujinDissolvedAt(s string) bool {
	if !strings.Contains(s, "┃解　散") {
		return false
	}

	var s2 string
	for _, p := range ExtractLines(s) {
		_, b, _ := splitThree(p)
		s2 += b
	}

	// ex 北海道知事の命令により解散
	// ex 会社法４７２条第１項の規定により解散
	pattern := fmt.Sprintf(`(%s)[%s]*?により解散`, registryWarekiDatePattern, ZenkakuStringPattern)
	regex := regexp.MustCompile(pattern)

	matches := regex.FindAllStringSubmatch(s2, -1)
	if len(matches) > 0 {
		latest := matches[len(matches)-1]
		h.HoujinDissolvedAt = ZenkakuToHankaku(strings.TrimSpace(latest[1]))
		return true
	}
	return false
}

func (h *HoujinBody) ConsumeHoujinContinuedAt(s string) bool {
	// 継続日も特殊なフォーマット
	pattern := fmt.Sprintf("┃会社継続　*│　*(%s)会社継続", registryWarekiDatePattern)
	regex := regexp.MustCompile(pattern)

	matches := regex.FindAllStringSubmatch(s, -1)
	if len(matches) > 0 {
		latest := matches[len(matches)-1]
		h.HoujinContinuedAt = ZenkakuToHankaku(strings.TrimSpace(latest[1]))
		return true
	}
	return false
}

func (h *HoujinBody) shouldSkipField(s string) bool {
	skipKeywords := []string{
		"発行可能株式総数",
		"出資１口の金額", "出資の総口数", "出資払込の方法",
		"株式の譲渡制限", "株券を発行する旨",
		"取締役等の会社", "非業務執行取締役",
		"取締役会設置会社", "監査役設置会社", "会計監査人設置会",
		"解散の事由", "監査役会設置会社",
		"地　区", "支　店", "従たる事務所",
	}

	for _, keyword := range skipKeywords {
		if strings.Contains(s, keyword) {
			return true
		}
	}
	return false
}

// assignHoujinValue は、区画から読んだ値の一覧を dst に代入する。
// 読めなかった場合は dst を変えず、label を含むエラーを返す。
func assignHoujinValue(dst *HoujinValueArray, s, label string) error {
	v, err := GetHoujinValue(s)
	if err != nil {
		return fmt.Errorf("failed to process houjin %s", label)
	}
	*dst = v
	return nil
}

func (h *HoujinBody) processHoujinCapital(s string) error {
	if err := assignHoujinValue(&h.HoujinCapital, s, "capital"); err != nil {
		return err
	}

	// sample126, sample508用のハック
	// 金０円（債務超過額 金２８７３万８７５４円）のような場合、資本金は金0円とする
	for i, v := range h.HoujinCapital {
		if strings.Contains(v.Value, "債務超過額") {
			pattern := fmt.Sprintf("金([%s]+)円", ZenkakuNumberPattern)
			regex := regexp.MustCompile(pattern)
			matches := regex.FindStringSubmatch(v.Value)
			if len(matches) > 0 {
				h.HoujinCapital[i].Value = "金" + matches[1] + "円"
			}
		}
	}
	return nil
}

func (h *HoujinBody) processHoujinExecutive(s string) bool {
	executives := splitExecutives(s)
	h.HoujinExecutive = make([]HoujinExecutiveValueArray, len(executives))
	for i, e := range executives {
		if strings.Contains(e, "監査役の監査の範囲を会計に関するものに限定") {
			continue
		}

		v, err := GetHoujinExecutiveValue(e)
		if err != nil {
			return false
		}
		h.HoujinExecutive[i] = v
	}
	return true
}

func (h *HoujinBody) ParseBodyMain(s string) error {
	// Underline annotations are only needed while parsing deleted executives.
	// Remove them from other fields so historical names, addresses, and dates
	// retain their original values.
	if !h.ConsumeHoujinExecutive(s) {
		s = strings.ReplaceAll(s, deletedTextMarker, "")
	}

	if h.shouldSkipField(s) {
		return nil
	}

	if h.ConsumeHoujinNumber(s) {
		return nil
	}

	if h.ConsumeHoujinName(s) {
		return assignHoujinValue(&h.HoujinName, s, "name")
	}

	if h.ConsumeHoujinAddress(s) {
		return assignHoujinValue(&h.HoujinAddress, s, "address")
	}
	if h.ConsumeHoujinPurpose(s) {
		return assignHoujinValue(&h.HoujinPurpose, s, "purpose")
	}
	if h.ConsumeHoujinKoukoku(s) {
		return nil
	}
	if h.ConsumeHoujinCreatedAt(s) {
		return nil
	}
	if h.ConsumeHoujinBankruptedAt(s) {
		return nil
	}
	if h.ConsumeHoujinDissolvedAt(s) {
		return nil
	}
	if h.ConsumeHoujinContinuedAt(s) {
		return nil
	}
	if h.ConsumeHoujinCapital(s) {
		return h.processHoujinCapital(s)
	}
	if h.ConsumeHoujinStock(s) {
		return assignHoujinValue(&h.HoujinStock, s, "stock")
	}

	if h.ConsumeHoujinToukiRecord(s) {
		if err := assignHoujinValue(&h.HoujinToukiRecord, s, "touki record"); err != nil {
			return err
		}
		h.ConsumeHoujinClosedRecord(s)
		return nil
	}
	if h.ConsumeHoujinExecutive(s) {
		if !h.processHoujinExecutive(s) {
			return fmt.Errorf("failed to process houjin executive")
		}
		return nil
	}
	return nil
}

func ParseBody(pairs []string) (*HoujinBody, error) {
	h := &HoujinBody{}
	for i := 0; i < len(pairs); i++ {
		err := h.ParseBodyMain(pairs[i])
		if err != nil {
			return nil, err
		}
	}

	return h, nil
}
