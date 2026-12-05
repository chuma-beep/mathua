package abstract

import (
	"regexp"
	"strings"
)

var (
	texBlackboardRe = regexp.MustCompile(`\b[ZF]([_\[\]^() ]|$)|\b[QRC]([\[\]^() ]|$)`)
	texSubscriptRe  = regexp.MustCompile(`_(\d+)`)
)

// abstractTeX converts a plain group or ring name such as "Z_12", "D_10",
// "Z_2 x Z_2" or "M_2(R)" to KaTeX for question text. The plain name stays in
// the published facts, which are compared as strings.
func abstractTeX(name string) string {
	s := texBlackboardRe.ReplaceAllStringFunc(name, func(m string) string {
		return `\mathbb{` + m[:1] + `}` + m[1:]
	})
	s = texSubscriptRe.ReplaceAllString(s, "_{$1}")
	return strings.ReplaceAll(s, " x ", ` \times `)
}
