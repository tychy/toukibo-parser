package toukibo

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	splitExecutive1 = "┃　　　　　　　　├───────────────────────┼─────────────┨"
	splitExecutive2 = "┃　　　　　　　　├─────────────────────────────────────┨"
	splitExecutive3 = "┃　　　　　　　　├───────────────────────┴─────────────┨"
	splitExecutive4 = "┃　　　　　　　　│　（特定社員）　　　　　　　　　　　　　　　　　　　　　　　　　　　　　　┃ ┃　　　　　　　　├───────────────────────┬─────────────┨" // sample133を通すためのハック

	trimExecutive1 = "┃　　　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　├－－－－－－－－－－－－－┨"

	// 役員の区画に入る注記「監査役の監査の範囲を会計に関するものに限定する旨の定款の定めがある」の書き出し
	auditScopeNoteHead = "監査役の監査の範囲を会計に関するものに限定"

	positionsPattern = "代表取締役|取締役・監査等|取締役|監査役|会計監査人|代表理事|理事長|理事|監事|代表社員|" +
		"業務執行社員|会長|代表清算人|清算人|代表役員|会計参与|無限責任社員|有限責任社員|破産管財人|評議員|代表者|" +
		"会頭|学長|代表執行役|執行役|報酬委員|監査委員|指名委員|職務執行者|保全管財人"

	// 役員の氏名に限って、normalizeKanji が未対応の外字（BMP の私用領域 U+E000〜U+F8FF）も氏名の文字として受け取る。
	// 外字で氏名が途切れたり役員の行が消えたりするのを防ぎ、未対応の外字は出力に残して検出できるようにする。
	executiveNamePattern = ZenkakuStringPattern + `\x{E000}-\x{F8FF}`
)

// 役員の区画の行ごとに繰り返し使う固定の正規表現
var (
	executiveSplitPattern     = regexp.MustCompile(fmt.Sprintf("%s|%s|%s|%s", splitExecutive1, splitExecutive2, splitExecutive3, splitExecutive4))
	shainPattern              = regexp.MustCompile(fmt.Sprintf("社員　*([%s]+)", executiveNamePattern))
	blankLinePattern          = regexp.MustCompile("^　*$")
	outsideOfficerLinePattern = regexp.MustCompile(`^　*社外(監査役|取締役)　*$`)
	positionAndNamePattern    = regexp.MustCompile(fmt.Sprintf("(%s)　+([%s]+)", positionsPattern, executiveNamePattern))
)

func splitExecutives(s string) []string {
	return executiveSplitPattern.Split(s, -1)
}

func getShain(s string) (string, string, string) {
	matches := shainPattern.FindStringSubmatch(s)
	if len(matches) > 0 {
		s = shainPattern.ReplaceAllString(s, "┃　　　　　　　　")
		return s, "社員", trimAllSpace(matches[1])
	}
	return s, "", ""
}

func normalizeExecutiveName(s string) string {
	name := trimAllSpace(s)
	// 金額の記載がある場合、役員名から削除
	name = trimPattern(name, fmt.Sprintf("金[%s]+(?:万円|円)全部履行", ZenkakuNumberPattern))
	name = trimPattern(name, fmt.Sprintf("金[%s]+(?:万円|円)", ZenkakuNumberPattern)) // sample519用のハック

	// 生年月日の記載がある場合は削除
	// NOTE: 取締役に同姓同名の別人がいる場合は、例外的に生年月日が登記される
	name = trimPattern(name, "(大正|昭和|平成|令和)[0-9０-９]+年[0-9０-９]+月[0-9０-９]+日生")
	return name
}

func getMultipleExecutiveNamesAndPositions(s string) (result []struct {
	Name, Position string
	IsDeleted      bool
}, three []string) {
	var onNameAndPos bool
	for _, l := range ExtractLines(s) {
		_, remain := getPartOne(l)
		b, c := getPartTwo(remain)
		three = append(three, c)

		if blankLinePattern.MatchString(b) {
			// 空行挟んで名前や役職が続く場合があるため、何もせずにスキップ
			continue
		}

		isDeleted := strings.Contains(b, deletedTextMarker)
		b = strings.ReplaceAll(b, deletedTextMarker, "")

		if onNameAndPos {
			// 前の行に役職 + 名前が記述されていた場合

			// NOTE: 役職が「取締役・監査等委員」の場合は、役職部分が2行にまたがる
			if result[len(result)-1].Position == "取締役・監査等" && strings.HasPrefix(b, "　委員") {
				result[len(result)-1].Name += trimLeadingTrailingSpace(strings.TrimPrefix(b, "　委員"))
				result[len(result)-1].Position += "委員"
				continue
			}

			// 字下げされている場合は、名前の続きとして扱う
			if strings.HasPrefix(b, "　　") {
				result[len(result)-1].Name += trimLeadingTrailingSpace(b)
				continue
			}

			onNameAndPos = false
		}
		// 「社外監査役」「社外取締役」だけの行は資格注記。役職パターンの末尾一致で空氏名の別人を作らない。
		if outsideOfficerLinePattern.MatchString(b) {
			continue
		}
		if match := positionAndNamePattern.FindStringSubmatch(b); len(match) == 3 {
			name := trimAllSpace(match[2])
			if name == "" {
				continue
			}
			// NOTE: 名前や役職が複数行にまたがる可能性があり、Name と Position は次行以降の内容も踏まえて確定させる必要がある
			onNameAndPos = true
			result = append(result, struct {
				Name, Position string
				IsDeleted      bool
			}{Name: name, Position: trimAllSpace(match[1]), IsDeleted: isDeleted})
			continue
		}

		if _, pos, name := getShain(b); pos != "" {
			result = append(result, struct {
				Name, Position string
				IsDeleted      bool
			}{Name: name, Position: pos, IsDeleted: isDeleted})
			continue
		}
	}

	n := 0
	for i := 0; i < len(result); i++ {
		result[i].Name = normalizeExecutiveName(result[i].Name)
		if result[i].Name == "" {
			continue
		}
		result[n] = result[i]
		n++
	}
	result = result[:n]

	return
}

func extractExecutiveInfo(part string) ([]HoujinExecutiveValue, []string) {
	posAndNames, three := getMultipleExecutiveNamesAndPositions(part)
	evs := make([]HoujinExecutiveValue, 0, len(posAndNames))

	for _, posAndName := range posAndNames {
		ev := HoujinExecutiveValue{
			IsValid:  !posAndName.IsDeleted,
			Name:     posAndName.Name,
			Position: posAndName.Position,
		}
		evs = append(evs, ev)
	}

	return evs, three
}

func applyDatesToExecutives(evs []HoujinExecutiveValue, three []string) {
	registerAt, resigned, found := extractDates(three)

	if startedAt := startedDateOf(three); startedAt != "" {
		for i := range evs {
			evs[i].StartedAt = startedAt
		}
	}

	if registerAt != "" {
		for i := range evs {
			evs[i].RegisterAt = registerAt
		}
	}
	if found {
		for i := range evs {
			setResigned(&evs[i], resigned)
		}
	}
}

func setResigned(ev *HoujinExecutiveValue, resigned resignedAt) {
	ev.ResignedAt = resigned.At
	ev.ResignedReason = resigned.Reason
	ev.IsValid = false
}

func handlePreviousExecutiveRelation(evsArr HoujinExecutiveValueArray, idx int,
	currentEvs []HoujinExecutiveValue, three []string, registerAt string, resigned resignedAt, found bool) {

	if idx == 0 {
		return
	}

	if len(currentEvs) == 0 {
		// 「重任の登記」「令和７年８月６日抹消」のように就任・重任の登記そのものが抹消された場合、
		// 前の行の始まりの日付は無効になる（回復した行は、さらに前の行から引き継ぐ）
		if startRegistrationErasedPattern.MatchString(strings.Join(three, "")) {
			evsArr[idx-1].StartedAt = ""
		}
		// 退任日を直す更正（「令和８年３月３１日辞任」「令和８年４月１７日更正」）は登記日を伴わない。
		// 直された元の退任は下線で抹消されているので、更正後の退任を前の役員に付ける。
		if registerAt == "" && found && strings.Contains(strings.Join(three, ""), "更正") {
			setResigned(&evsArr[idx-1], resigned)
			return
		}
		// 役員がないのに登記日がある場合は前の役員を対象にする
		if registerAt != "" {
			// 下線（抹消）付きの出来事の記載（取り消された辞任など）の登記日は、その欄の登記日として使わない
			if !hasDeletedEvent(three) {
				evsArr[idx-1].RegisterAt = registerAt
			}
			if found {
				setResigned(&evsArr[idx-1], resigned)
			} else {
				evsArr[idx-1].IsValid = false
			}
		}
		return
	}

	if len(currentEvs) == 1 {
		// 氏の変更で書き直した行は氏名が変わるので、氏名での引き継ぎの代わりにここで始まりの日付を引き継ぐ
		prev := evsArr[idx-1]
		if currentEvs[0].StartedAt == "" && prev.Position == currentEvs[0].Position && prev.ResignedReason == "" &&
			isNameChange(strings.Join(three, ""), prev.Name) {
			currentEvs[0].StartedAt = prev.StartedAt
		}
		handleSingleExecutive(evsArr, idx, currentEvs[0], three)
		// 責任変更の場合、同一人物の過去の役職エントリも無効化
		joinedThree := strings.Join(three, "")
		if strings.Contains(joinedThree, "責任変更") {
			for i := 0; i < idx; i++ {
				if evsArr[i].Name == currentEvs[0].Name && evsArr[i].Position != currentEvs[0].Position {
					evsArr[i].IsValid = false
				}
			}
		}
	}
}

func handleSingleExecutive(evsArr HoujinExecutiveValueArray, idx int,
	currentEv HoujinExecutiveValue, three []string) {

	prev := &evsArr[idx-1]

	// 同一役員チェック
	if prev.Name == currentEv.Name && prev.Position == currentEv.Position {
		prev.IsValid = false
		return
	}

	joinedThree := strings.Join(three, "")

	// 資格変更チェック
	// 資格変更は現在の役職エントリに記録され、同じ役職の直前の人物を置き換える。
	// 重任は同一役員チェックで置き換える。別の役員の重任では直前の現任者を無効化しない。
	if strings.Contains(joinedThree, "資格変更") && prev.Position == currentEv.Position {
		prev.IsValid = false
		return
	}

	// 氏名変更チェック
	if isNameChange(joinedThree, prev.Name) {
		prev.IsValid = false
		return
	}

	// 更正チェック
	if strings.Contains(joinedThree, "更正") {
		prev.IsValid = false
		return
	}

	// 責任変更チェック（同一人物で役職が変わった場合）
	if strings.Contains(joinedThree, "責任変更") && prev.Name == currentEv.Name {
		prev.IsValid = false
		return
	}
}

func isNameChange(text, name string) bool {
	// 氏名変更の各種パターンをチェック
	patterns := []string{
		name + "の氏変更",
		name + "の氏名変更",
		name + "の名称変更",
		name + "の名",
	}

	for _, pattern := range patterns {
		if strings.Contains(text, pattern) {
			return true
		}
	}
	return false
}

func GetHoujinExecutiveValue(s string) (HoujinExecutiveValueArray, error) {
	if DebugOn {
		PrintBar()
	}

	s = trimPattern(s, trimExecutive1) // 必要のない仕切りを削除
	parts := splitReverts(s)
	evsArr := make(HoujinExecutiveValueArray, 0, len(parts))

	// 直前までの区切りが監査の範囲の限定の注記（とそれに続く日付だけの記載）だったか
	var afterAuditScopeNote bool
	for _, p := range parts {
		if DebugOn {
			PrintSlice(ExtractLines(p))
		}

		// 監査の範囲の限定の注記は役員ではない。注記の日付を前の役員に付けない
		if strings.Contains(p, auditScopeNoteHead) {
			afterAuditScopeNote = true
			continue
		}

		// 役員情報の抽出
		evs, three := extractExecutiveInfo(p)

		if len(evs) > 0 {
			afterAuditScopeNote = false
		} else if afterAuditScopeNote {
			// 注記に続く日付だけの区切り（注記の廃止など）も、前の役員の記載として扱わない
			continue
		}

		// 日付情報の適用
		applyDatesToExecutives(evs, three)

		// 日付だけ抽出（前の役員処理用）
		registerAt, resigned, found := extractDates(three)

		// 前の役員との関係処理
		currentIdx := len(evsArr)
		handlePreviousExecutiveRelation(evsArr, currentIdx, evs, three, registerAt, resigned, found)

		// 結果の更新
		if len(evs) > 0 {
			start := len(evsArr)
			evsArr = append(evsArr, evs...)
			inheritRegisterAtFromPrevious(evsArr, start)
			inheritStartedAtFromPrevious(evsArr, start)
		} else if currentIdx > 0 && registerAt != "" {
			// 役員がないのに登記日がある場合は前の役員処理は上で完了しているので、ここではスキップ
			continue
		}
	}

	// 後処理：責任変更があった場合、同一人物の過去の異なる役職を無効化
	postProcessResponsibilityChanges(evsArr)

	if DebugOn {
		fmt.Println(evsArr)
	}

	return evsArr, nil
}

func inheritRegisterAtFromPrevious(evsArr HoujinExecutiveValueArray, start int) {
	for i := start; i < len(evsArr); i++ {
		if evsArr[i].RegisterAt != "" || evsArr[i].ResignedAt != "" {
			continue
		}
		for j := i - 1; j >= 0; j-- {
			if evsArr[j].Name != evsArr[i].Name || evsArr[j].Position != evsArr[i].Position {
				continue
			}
			if evsArr[j].RegisterAt != "" && evsArr[j].ResignedAt == "" {
				evsArr[i].RegisterAt = evsArr[j].RegisterAt
			}
			break
		}
	}
}

// inheritStartedAtFromPrevious は、始まりの日付が無い行（住所移転・氏の変更・更正・回復などで書き直した行）に、
// 同じ氏名・資格の前の行の始まりの日付を引き継ぐ。始まりの日付が無い行は飛ばしてさらに前を見るが、
// 退任で終わった行より前には遡らない。
func inheritStartedAtFromPrevious(evsArr HoujinExecutiveValueArray, start int) {
	for i := start; i < len(evsArr); i++ {
		if evsArr[i].StartedAt != "" {
			continue
		}
		for j := i - 1; j >= 0; j-- {
			if evsArr[j].Name != evsArr[i].Name || evsArr[j].Position != evsArr[i].Position {
				continue
			}
			// 退任で終わった行より前には遡らない
			if evsArr[j].ResignedReason != "" {
				break
			}
			// 登記が抹消されて始まりの日付が無効になった行などは飛ばして、さらに前の行を見る
			if evsArr[j].StartedAt != "" {
				evsArr[i].StartedAt = evsArr[j].StartedAt
				break
			}
		}
	}
}
