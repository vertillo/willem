package matching

import (
	"regexp"
	"strings"

	"github.com/mozillazg/go-unidecode"
)

var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9]`)
var textRules = []struct {
	pattern *regexp.Regexp
	weight  float64
}{
	{regexp.MustCompile(`^the `), 0.1},
	{regexp.MustCompile(`[\[\(]?(ep|single)[\]\)]?`), 0},
	{regexp.MustCompile(`[\[\(]?\b(featuring|feat|ft)\b[\. :].+`), 0.1},
	{regexp.MustCompile(`\(.*?\)`), 0.3},
	{regexp.MustCompile(`\[.*?\]`), 0.3},
	{regexp.MustCompile(`(, )?(pt\.|part) .+`), 0.2},
}

func StringDistance(a, b *string) float64 {
	if a == nil && b == nil {
		return 0
	}
	if a == nil || b == nil {
		return 1
	}
	left, right := prepare(*a), prepare(*b)
	base, total := plainDistance(left, right), 0.0
	for _, rule := range textRules {
		shortLeft := rule.pattern.ReplaceAllString(left, "")
		shortRight := rule.pattern.ReplaceAllString(right, "")
		if shortLeft == left && shortRight == right {
			continue
		}
		shortDist := plainDistance(shortLeft, shortRight)
		if shortDist < base {
			total += rule.weight * (base - shortDist)
			base = shortDist
			left, right = shortLeft, shortRight
		}
	}
	return base + total
}

func prepare(value string) string {
	value = strings.ToLower(value)
	for _, article := range []string{"the", "a", "an"} {
		if stem, found := strings.CutSuffix(value, ", "+article); found {
			value = article + " " + stem
			break
		}
	}
	return strings.ReplaceAll(value, "&", "and")
}

func plainDistance(a, b string) float64 {
	a = nonAlphanumeric.ReplaceAllString(strings.ToLower(unidecode.Unidecode(a)), "")
	b = nonAlphanumeric.ReplaceAllString(strings.ToLower(unidecode.Unidecode(b)), "")
	if len(a) < len(b) {
		a, b = b, a
	}
	if a == "" {
		return 0
	}
	return float64(levenshtein(a, b)) / float64(len(a))
}

func levenshtein(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 0; i < len(a); i++ {
		diagonal := row[0]
		row[0] = i + 1
		for j := 0; j < len(b); j++ {
			old := row[j+1]
			change := 1
			if a[i] == b[j] {
				change = 0
			}
			row[j+1] = min(old+1, row[j]+1, diagonal+change)
			diagonal = old
		}
	}
	return row[len(b)]
}
