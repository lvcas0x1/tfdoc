package check

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Normalize applies NFKC, so full-width digits and letters become ASCII
// (design D6), and removes thousands separators between digits.
func Normalize(s string) string {
	s = norm.NFKC.String(s)
	return thousands.ReplaceAllString(s, "$1$2")
}

var (
	thousands = regexp.MustCompile(`(\d),(\d{3})`)
	numberRe  = regexp.MustCompile(`\d+(?:\.\d+)?`)
)

// firstNumber returns the first number in normalized text.
func firstNumber(text string) (float64, bool) {
	m := numberRe.FindString(Normalize(text))
	if m == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(m, 64)
	return f, err == nil
}

// DefaultBoolLabels are used for boolean facts without mapping labels.
var DefaultBoolLabels = map[string]string{"true": "有効", "false": "無効"}

// PublishedLabels are the labels of the sla.published fact.
var PublishedLabels = map[string]string{"true": "公開されている", "false": "公開されていない"}

// valueKey renders a scalar fact value as the key used in label maps.
func valueKey(v any) string {
	switch x := v.(type) {
	case bool:
		return strconv.FormatBool(x)
	case string:
		return x
	case int, int64, float64:
		return fmt.Sprint(x)
	}
	return ""
}

// Matches reports whether link text states the fact value (design D6):
//   - numbers: the first number in the text equals the value
//   - values with labels (and booleans): the longest label contained in the
//     text is the value's label
//   - other strings: the text contains the value
//   - lists: the text contains every element
func Matches(text string, value any, labels map[string]string) bool {
	text = Normalize(text)
	if _, isBool := value.(bool); isBool && len(labels) == 0 {
		labels = DefaultBoolLabels
	}
	if want, ok := labels[valueKey(value)]; ok {
		return longestLabel(text, labels) == want
	}
	switch x := value.(type) {
	case int:
		return numberEquals(text, float64(x))
	case int64:
		return numberEquals(text, float64(x))
	case float64:
		return numberEquals(text, x)
	case string:
		return strings.Contains(text, Normalize(x))
	case []any:
		for _, e := range x {
			if !strings.Contains(text, Normalize(fmt.Sprint(e))) {
				return false
			}
		}
		return len(x) > 0
	}
	return false
}

func numberEquals(text string, want float64) bool {
	got, ok := firstNumber(text)
	return ok && got == want
}

func longestLabel(text string, labels map[string]string) string {
	best := ""
	for _, l := range labels {
		if strings.Contains(text, Normalize(l)) && len(l) > len(best) {
			best = l
		}
	}
	return best
}
