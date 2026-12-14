package toukibo

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	registerEventRejectPattern = regexp.MustCompile(`就任|重任|辞任|退任|死亡|抹消|廃止|解任|退社|脱退|合併|移記|更正|資格|責任変更`)
	registerWarekiDateCapture  = regexp.MustCompile(`((?:明治|大正|昭和|平成|令和)[　 ]*(?:元|[０-９0-9]+)年[　 ]*[０-９0-9]+月[　 ]*[０-９0-9]+日)`)
)

func getRegisterAt(s string) (string, error) {
	matches := registerWarekiDateCapture.FindAllStringSubmatchIndex(s, -1)
	for i := len(matches) - 1; i >= 0; i-- {
		dateRaw := s[matches[i][2]:matches[i][3]]
		rest := s[matches[i][1]:]
		regIdx := strings.Index(rest, "登記")
		if regIdx < 0 {
			continue
		}
		if registerEventRejectPattern.MatchString(rest[:regIdx]) {
			continue
		}
		date := normalizeWarekiDate(dateRaw)
		if _, ok := warekiDateValue(date); !ok {
			continue
		}
		return date, nil
	}
	return "", fmt.Errorf("failed to get registerAt from %s", s)
}

// resignedAt は役員の退任日とその事由。
// At は正規化した和暦日付（例: 令和3年6月22日）、Reason は辞任・退任などの事由。
type resignedAt struct {
	At     string
	Reason string
}

var (
	// 辞任/退任の他に死亡、抹消、廃止、解任、退社、脱退（士業法人の社員）、合併（会計監査人の監査法人）、責任変更も含める
	// 注：資格変更は新しい役職側に記録されるため、対象エントリ自体の退任とは扱わない
	resignedSuffixes = []string{"辞任", "退任", "死亡", "抹消", "廃止", "解任", "退社", "脱退", "合併", "責任変更"}
	resignedPattern  = regexp.MustCompile(fmt.Sprintf(`([%s]+)　*(%s)`, ZenkakuStringPattern, strings.Join(resignedSuffixes, "|")))
)

func getResignedAt(s string) (resignedAt, bool) {
	matches := resignedPattern.FindStringSubmatch(s)
	if len(matches) != 3 {
		return resignedAt{}, false
	}
	// 「職務執行者辞任」のように日付を伴わない記載では、日付部分が役職名などになる。
	// 日付として解釈できない場合も退任の記載自体はあるので、理由だけ返す。
	at := normalizeWarekiDate(matches[1])
	if _, ok := warekiDateValue(at); !ok {
		return resignedAt{Reason: matches[2]}, true
	}
	return resignedAt{At: at, Reason: matches[2]}, true
}

// 登記の抹消により役員の地位が戻った記載（「令和５年９月１１日抹消」「により回復」）。
// 右の列で行が分かれるので、記載全体をつなげて判定する。
var restoredByErasurePattern = regexp.MustCompile(`抹消[　 ]*により回復`)

// 定めの廃止に伴って役員の登記を書き直した記載（「令和６年３月２１日監査役会の定めの廃止により変更」）。
// 社外監査役の注記が外れるなどの変更で、退任ではない。
var changedByAbolitionPattern = regexp.MustCompile(`廃止[　 ]*により変更`)

// 日付と事由の間に別の出来事を表す語があれば、その日付は別の記載のものとして扱う。
var resignedDateBetweenRejectPattern = regexp.MustCompile(`登記|就任|重任|辞任|退任|死亡|抹消|廃止|解任|退社|脱退|合併|移記|更正|資格|責任変更|回復|変更`)

// resignedDateBefore は、右の列の各行 three をつないだ記載から、事由（辞任など）の直前にある日付を返す。
// 次の場合は別の記載の日付なので採用しない。
//   - 日付と事由の間に「登記」・別の出来事を表す語・別の日付・下線（抹消）の印がある
//   - 日付の行に下線（抹消）の印がある（印は文字列の塊の先頭に付くので、日付の前にあることもある）
func resignedDateBefore(three []string, reason string) string {
	if reason == "" {
		return ""
	}
	return eventDateBefore(three, regexp.MustCompile(regexp.QuoteMeta(reason)), resignedDateBetweenRejectPattern, true)
}

// 任期の始まりを表す語。「職務執行者就任」「東京地方裁判所の選任」のように前に語句が付くこともある。
var startedEventPattern = regexp.MustCompile(`就任|重任|加入|入社|資格変更|代表権付与|業務執行権付与|選任`)

// 日付と始まりの語の間にこれらの語があれば、その日付は別の出来事のものとして扱う。
var startedDateBetweenRejectPattern = regexp.MustCompile(`登記|辞任|退任|死亡|抹消|廃止|解任|退社|脱退|移記|更正|修正|責任変更|回復|変更|移転`)

// 就任・重任などの登記そのものを抹消した記載（「重任の登記」「令和７年８月６日抹消」）。
var startRegistrationErasedPattern = regexp.MustCompile(`(就任|重任|加入|入社|資格変更|代表権付与|業務執行権付与|選任)の登記[　 ]*(?:明治|大正|昭和|平成|令和)[^登]*抹消`)

// 「令和３年５月１７日登記」のように登記日だけの行。
var registerOnlyLinePattern = regexp.MustCompile(`^[　 ]*(?:明治|大正|昭和|平成|令和)[　 ]*(?:元|[０-９0-9]+)年[　 ]*[０-９0-9]+月[　 ]*[０-９0-9]+日登記[　 ]*$`)

// hasDeletedEvent は、記載の右の列に、登記日だけの行以外で下線（抹消）の印が付いた行があるかを返す。
// 取り消された辞任などの出来事の記載を見分けるため、登記日の行だけに付いた下線は数えない。
func hasDeletedEvent(three []string) bool {
	for _, t := range three {
		if !strings.Contains(t, deletedTextMarker) {
			continue
		}
		if registerOnlyLinePattern.MatchString(strings.ReplaceAll(t, deletedTextMarker, "")) {
			continue
		}
		return true
	}
	return false
}

// startedDateOf は、記載の右の列から任期の始まり（就任・重任など）の日付を返す。無ければ空。
// 重任などで置き換わった行は下線付きだが、その行の始まりの日付は有効なので下線の印は取り除いて読む。
func startedDateOf(three []string) string {
	cleaned := make([]string, len(three))
	for i, t := range three {
		cleaned[i] = strings.ReplaceAll(t, deletedTextMarker, "")
	}
	return eventDateBefore(cleaned, startedEventPattern, startedDateBetweenRejectPattern, false)
}

// eventDateBefore は、右の列の各行 three をつないだ記載から、word に当たる語の直前にある日付を返す。
// 日付と語の間に reject に当たる語・別の日付がある日付は採用しない。
// skipDeleted が true のときは、間や日付の行に下線（抹消）の印がある日付も採用しない。
func eventDateBefore(three []string, word, reject *regexp.Regexp, skipDeleted bool) string {
	joined := strings.Join(three, "")
	// 各行の終わりの位置（joined 上のバイト位置）
	lineEnds := make([]int, len(three))
	end := 0
	for i, t := range three {
		end += len(t)
		lineEnds[i] = end
	}
	lineOf := func(pos int) string {
		for i, e := range lineEnds {
			if pos < e {
				return three[i]
			}
		}
		return ""
	}

	for _, m := range registerWarekiDateCapture.FindAllStringSubmatchIndex(joined, -1) {
		rest := joined[m[1]:]
		loc := word.FindStringIndex(rest)
		if loc == nil {
			continue
		}
		between := rest[:loc[0]]
		if reject.MatchString(between) || registerWarekiDateCapture.MatchString(between) {
			continue
		}
		if skipDeleted && (strings.Contains(between, deletedTextMarker) || strings.Contains(lineOf(m[2]), deletedTextMarker)) {
			continue
		}
		at := normalizeWarekiDate(joined[m[2]:m[3]])
		if _, ok := warekiDateValue(at); ok {
			return at
		}
	}
	return ""
}

func extractDates(three []string) (registerAt string, resigned resignedAt, found bool) {
	joined := strings.Join(three, "")
	restored := restoredByErasurePattern.MatchString(joined)
	changedByAbolition := changedByAbolitionPattern.MatchString(joined)
	for _, t := range three {
		if at, _ := getRegisterAt(t); at != "" {
			registerAt = at
		}
		r, ok := getResignedAt(t)
		if !ok {
			continue
		}
		// 「抹消により回復」は地位が戻った記載で、退任ではない
		if restored && r.Reason == "抹消" {
			continue
		}
		// 「定めの廃止により変更」は登記の書き直しで、退任ではない
		if changedByAbolition && r.Reason == "廃止" {
			continue
		}
		found = true
		// 日付付きの記載を優先し、日付を伴わない記載で上書きしない
		if r.At != "" || resigned.At == "" {
			resigned = r
		}
	}
	if found && resigned.At == "" {
		// 「令和７年３月３１日職務」「執行者辞任」のように右の列で折り返され、
		// 日付と事由が別の行にある場合は、記載をつないで事由の直前の日付を探す
		resigned.At = resignedDateBefore(three, resigned.Reason)
	}
	if registerAt == "" {
		if at, _ := getRegisterAt(joined); at != "" {
			registerAt = at
		}
	}
	return
}
