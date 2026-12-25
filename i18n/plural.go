package i18n

import (
	"math"
	"strconv"
	"strings"
)

// PluralCategory is the CLDR cardinal plural category ("one" or "other") for the eight Khoj languages.
//
//	en, mr, ta, te: one when n is exactly 1 (en also needs no visible fraction digits)
//	hi, bn, gu, kn: one when the integer part is 0, or n is 1 (so 0, 0.5 and 1 are "one")
func PluralCategory(locale string, n float64) string {
	n = math.Abs(n)
	switch Normalize(locale) {
	case "hi", "bn", "gu", "kn":
		if math.Trunc(n) == 0 || n == 1 {
			return "one"
		}
	case "en":
		if n == 1 && !hasFraction(n) {
			return "one"
		}
	default: // mr, ta, te
		if n == 1 {
			return "one"
		}
	}
	return "other"
}

func hasFraction(n float64) bool {
	return strings.Contains(strconv.FormatFloat(n, 'f', -1, 64), ".")
}

// OrdinalCategory is the CLDR ordinal category for the eight languages (for selectordinal).
func OrdinalCategory(locale string, n float64) string {
	if n != math.Trunc(n) || n < 0 {
		return "other"
	}
	i := int64(n)
	switch Normalize(locale) {
	case "en":
		switch {
		case i%10 == 1 && i%100 != 11:
			return "one"
		case i%10 == 2 && i%100 != 12:
			return "two"
		case i%10 == 3 && i%100 != 13:
			return "few"
		}
	case "hi", "gu":
		switch {
		case i == 1:
			return "one"
		case i == 2 || i == 3:
			return "two"
		case i == 4:
			return "few"
		case i == 6:
			return "many"
		}
	case "bn":
		switch {
		case i == 1 || i == 5 || i == 7 || i == 8 || i == 9 || i == 10:
			return "one"
		case i == 2 || i == 3:
			return "two"
		case i == 4:
			return "few"
		case i == 6:
			return "many"
		}
	case "mr":
		switch {
		case i == 1:
			return "one"
		case i == 2 || i == 3:
			return "two"
		case i == 4:
			return "few"
		}
	}
	return "other" // ta, te, kn have only "other"
}
