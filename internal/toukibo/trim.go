package toukibo

import (
	"fmt"
	"regexp"
	"strings"
)

// trim all space
func trimAllSpace(s string) string {
	return strings.ReplaceAll(s, "　", "")
}

func normalizeWarekiDate(s string) string {
	return ZenkakuToHankaku(trimAllSpace(s))
}

func trimLeadingTrailingSpace(s string) string {
	// 先頭のスペースを削除
	s = strings.TrimLeft(s, "　")
	s = strings.TrimLeft(s, " ")
	// 最後のスペースを削除
	s = strings.TrimRight(s, "　")
	s = strings.TrimRight(s, " ")
	return s
}

func trimPattern(s, pattern string) string {
	re := regexp.MustCompile(pattern)
	return re.ReplaceAllString(s, "")
}

// 区画ごとに繰り返し使う固定の正規表現
var (
	// ┃　　　　　　　　│　　　　　　　　　平成３０年　７月３１日変更　　平成３０年　８月２７日登記┃
	changeAndRegisterAtLinePattern = regexp.MustCompile(fmt.Sprintf("┃　*│　*([%s]+)変更　*([%s]+)登記　*┃", ZenkakuStringPattern, ZenkakuStringPattern))
	// ┃事項　　　　　　│　　　　　　　　　　　　　　　　　　　　　　　　平成２０年　７月２５日登記┃
	registerAtLinePattern = regexp.MustCompile(fmt.Sprintf("┃[%s]+　*│　*([%s]+)(登記|移記)　*┃", ZenkakuStringPattern, ZenkakuStringPattern))
)

func trimChangeAndRegisterAt(s string) (string, string, string) {
	matches := changeAndRegisterAtLinePattern.FindStringSubmatch(s)
	if len(matches) > 0 {
		return changeAndRegisterAtLinePattern.ReplaceAllString(s, ""), normalizeWarekiDate(matches[1]), normalizeWarekiDate(matches[2])
	}
	return s, "", ""
}

func trimRegisterAt(s string) (string, string) {
	matches := registerAtLinePattern.FindStringSubmatch(s)
	if len(matches) > 0 {
		return registerAtLinePattern.ReplaceAllString(s, ""), normalizeWarekiDate(matches[1])
	}
	return s, ""
}
