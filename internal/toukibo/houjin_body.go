package toukibo

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type HoujinBody struct {
	HoujinNumber       string
	HoujinKaku         HoujinkakuType
	HoujinName         HoujinValueArray
	HoujinAddress      HoujinValueArray
	HoujinPurpose      HoujinValueArray
	HoujinKoukoku      string
	HoujinCreatedAt    string
	HoujinBankruptedAt string
	HoujinDissolvedAt  string
	HoujinClosedAt     string
	HoujinContinuedAt  string
	HoujinCapital      HoujinValueArray
	HoujinStock        HoujinValueArray
	HoujinToukiRecord  HoujinValueArray
	HoujinExecutive    []HoujinExecutiveValueArray
}

func (h *HoujinBody) String() string {
	out := fmt.Sprintf("Body\n法人番号 : %s\n法人名  : %s\n法人住所 : %s\n目的   : %s\n公告   : %s\n成立年月日: %s\n解散年月日: %s\n閉鎖年月日: %s\n資本金  : %s\n登記記録 : %s\n",
		h.HoujinNumber,
		h.HoujinName,
		h.HoujinAddress,
		h.HoujinPurpose,
		h.HoujinKoukoku,
		h.HoujinCreatedAt,
		h.HoujinDissolvedAt,
		h.HoujinClosedAt,
		h.HoujinCapital,
		h.HoujinToukiRecord,
	)
	out += "役員  : \n"
	for _, e := range h.HoujinExecutive {
		out += "[" + e.String() + "],\n"
	}
	return out
}

func (h *HoujinBody) GetHoujinKaku() HoujinkakuType {
	if h.HoujinKaku == HoujinKakuUnknown {
		return HoujinKakuUnknown
	}
	return h.HoujinKaku
}

var warekiDatePattern = regexp.MustCompile(`^(明治|大正|昭和|平成|令和)(元|[0-9]+)年([0-9]+)月([0-9]+)日$`)

func warekiDateValue(s string) (int, bool) {
	normalized := strings.Join(strings.Fields(ZenkakuToHankaku(s)), "")
	matches := warekiDatePattern.FindStringSubmatch(normalized)
	if len(matches) != 5 {
		return 0, false
	}
	eraStart := map[string]int{
		"明治": 1868,
		"大正": 1912,
		"昭和": 1926,
		"平成": 1989,
		"令和": 2019,
	}[matches[1]]
	year := 1
	var err error
	if matches[2] != "元" {
		year, err = strconv.Atoi(matches[2])
		if err != nil {
			return 0, false
		}
	}
	month, err := strconv.Atoi(matches[3])
	if err != nil {
		return 0, false
	}
	day, err := strconv.Atoi(matches[4])
	if err != nil {
		return 0, false
	}
	return (eraStart+year-1)*10000 + month*100 + day, true
}

func (h *HoujinBody) isCurrentlyDissolved() bool {
	if h.HoujinDissolvedAt == "" {
		return false
	}
	if h.HoujinContinuedAt == "" {
		return true
	}
	dissolvedAt, dissolvedOK := warekiDateValue(h.HoujinDissolvedAt)
	continuedAt, continuedOK := warekiDateValue(h.HoujinContinuedAt)
	return dissolvedOK && continuedOK && dissolvedAt > continuedAt
}

// postProcessResponsibilityChanges は、責任変更で置き換わった社員の行を無効にする。
// 役員の区画ごと（GetHoujinExecutiveValue）と、全区画をまとめた一覧（collectExecutives）の両方で呼ぶ。
func postProcessResponsibilityChanges(evsArr []HoujinExecutiveValue) {
	// 1. 責任変更で退任した役員を無効化
	for i := range evsArr {
		if !evsArr[i].IsValid {
			continue
		}

		if evsArr[i].ResignedReason == "責任変更" {
			evsArr[i].IsValid = false
			if DebugOn {
				fmt.Printf("Invalidating (resigned): %s %s\n", evsArr[i].Name, evsArr[i].Position)
			}
		}
	}

	// 2. 無限責任社員と有限責任社員の同一人物がいる場合、有限責任社員を無効化
	//    （有限→無限への責任変更を想定）
	//    有効な有限責任社員の位置を氏名ごとに記載順で持ち、一覧の走査を1回で済ませる。
	//    ここで無効にするのは有限責任社員だけなので、無限責任社員の有効・無効は途中で変わらない。
	var limitedByName map[string][]int
	for i := range evsArr {
		if !evsArr[i].IsValid || evsArr[i].Position != "無限責任社員" {
			continue
		}
		if DebugOn {
			fmt.Printf("Found 無限責任社員: %s\n", evsArr[i].Name)
		}
		if limitedByName == nil {
			limitedByName = make(map[string][]int)
			for j := range evsArr {
				if evsArr[j].IsValid && evsArr[j].Position == "有限責任社員" {
					limitedByName[evsArr[j].Name] = append(limitedByName[evsArr[j].Name], j)
				}
			}
		}
		// 同じ名前の有限責任社員を無効化
		for _, j := range limitedByName[evsArr[i].Name] {
			if DebugOn {
				fmt.Printf("Invalidating 有限責任社員: %s (found matching 無限責任社員)\n", evsArr[j].Name)
			}
			evsArr[j].IsValid = false
		}
		delete(limitedByName, evsArr[i].Name)
	}
}

// collectExecutives は、全区画の役員を記載順にコピーして1つにまとめ、
// 区画をまたぐ責任変更の後処理をかけて返す。h.HoujinExecutive は書き換えない。
func (h *HoujinBody) collectExecutives() []HoujinExecutiveValue {
	n := 0
	for _, e := range h.HoujinExecutive {
		n += len(e)
	}
	all := make([]HoujinExecutiveValue, 0, n)
	for _, e := range h.HoujinExecutive {
		all = append(all, e...)
	}
	postProcessResponsibilityChanges(all)
	return all
}

func (h *HoujinBody) GetHoujinExecutives() ([]HoujinExecutiveValue, error) {
	if len(h.HoujinExecutive) == 0 {
		if h.isCurrentlyDissolved() {
			// 法人が解散していれば役員はいなくても良い
			return []HoujinExecutiveValue{}, nil
		}
		return []HoujinExecutiveValue{}, fmt.Errorf("not found executives")
	}

	all := h.collectExecutives()

	// IsValidな役員のみを返す
	var res []HoujinExecutiveValue
	for _, v := range all {
		if v.IsValid {
			res = append(res, v)
		}
	}

	if len(res) > 0 {
		return res, nil
	}
	if h.isCurrentlyDissolved() {
		return []HoujinExecutiveValue{}, nil
	}
	return []HoujinExecutiveValue{}, fmt.Errorf("not found executives")
}

// GetHoujinExecutiveHistory は、登記簿の役員欄に記載されている役員の各行を、記載順で返す。
// 現在の役員（IsValid=true）に加え、退任・辞任などで登記記録が終了した行も含む。
// 終了は ResignedAt または ResignedReason で示される（日付が読み取れない場合は
// ResignedAt が空で ResignedReason のみ入る）。
// 重任・資格変更などで後任の登記に置き換わり、取り消し線だけが付いた行は、
// 終了の記載が無いため含まない。
func (h *HoujinBody) GetHoujinExecutiveHistory() HoujinExecutiveValueArray {
	if len(h.HoujinExecutive) == 0 {
		return HoujinExecutiveValueArray{}
	}

	all := h.collectExecutives()

	res := make(HoujinExecutiveValueArray, 0, len(all))
	for _, v := range all {
		if !v.IsValid && v.ResignedReason == "" {
			continue
		}
		res = append(res, v)
	}
	return res
}

// GetHoujinFormerExecutives は、GetHoujinExecutiveHistory から現在の役員を除いた行を返す。
func (h *HoujinBody) GetHoujinFormerExecutives() HoujinExecutiveValueArray {
	history := h.GetHoujinExecutiveHistory()
	res := make(HoujinExecutiveValueArray, 0, len(history))
	for _, v := range history {
		if !v.IsValid {
			res = append(res, v)
		}
	}
	return res
}

func (h *HoujinBody) GetHoujinRepresentatives() ([]HoujinExecutiveValue, error) {
	if len(h.HoujinExecutive) == 0 {
		if h.isCurrentlyDissolved() {
			// 法人が解散していれば代表はいなくても良い
			return []HoujinExecutiveValue{}, nil
		}
		return []HoujinExecutiveValue{}, fmt.Errorf("not found representative")
	}

	// 優先順位（小さいほど優先）ごとに探し直さず、1回の走査で最も優先される役職の役員を記載順に集める。
	houjinKaku := h.GetHoujinKaku()
	best := representativeRankNone
	var res []HoujinExecutiveValue
	for _, e := range h.HoujinExecutive {
		for _, v := range e {
			if !v.IsValid {
				continue
			}
			rank := representativeRank(v.Position, houjinKaku)
			if rank == representativeRankNone || rank > best {
				continue
			}
			if rank < best {
				best = rank
				res = nil
			}
			res = append(res, v)
		}
	}

	// 解散後は取締役等を代表者として扱わない。清算人等が登記されて
	// いない場合も、現在の代表者なしとして正常に返す。
	if best > representativeRankLastLiquidation && h.isCurrentlyDissolved() {
		return []HoujinExecutiveValue{}, nil
	}
	if len(res) > 0 {
		return res, nil
	}
	return []HoujinExecutiveValue{}, fmt.Errorf("not found representative")
}

const (
	// 清算人・管財人のうち最も低い順位。これより後ろの役職は解散後は代表者として扱わない。
	representativeRankLastLiquidation = 3
	// 代表者になれない役職
	representativeRankNone = 10
)

// representativeRank は、役職が代表者として選ばれる優先順位を返す（小さいほど優先）。
// 代表者になれない役職は representativeRankNone を返す。
func representativeRank(position string, houjinKaku HoujinkakuType) int {
	switch position {
	case "代表清算人":
		return 0
	case "清算人":
		return 1
	case "破産管財人":
		return 2
	case "保全管財人":
		// 今のところこのケースは見つけていないが、sample1047を見て必要だと判断
		return representativeRankLastLiquidation
	case "代表取締役", "代表理事", "代表社員", "会長",
		"代表役員", "代表者", "理事長", "会頭", "学長", "代表執行役":
		return 4
	case "取締役":
		// 特定目的会社、有限会社は取締役が代表となる
		if houjinKaku == HoujinKakuYugen || houjinKaku == HoujinKakuTokuteiMokuteki {
			return 5
		}
	case "無限責任社員":
		if houjinKaku == HoujinKakuGousi {
			return 6
		}
	case "理事":
		return 7
	case "監査役":
		return 8
	case "社員":
		return 9
	}
	return representativeRankNone
}
