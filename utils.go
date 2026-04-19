package namefully

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Capitalize applies capitalization to s according to the given CapsRange.
func Capitalize(s string, r CapsRange) string {
	switch r {
	case CapsInitial:
		return capitalizeFirst(s)
	case CapsAll:
		return strings.ToUpper(s)
	default:
		return s
	}
}

// Decapitalize applies lowercasing to s according to the given CapsRange.
func Decapitalize(s string, r CapsRange) string {
	switch r {
	case CapsInitial:
		return lowercaseFirst(s)
	case CapsAll:
		return strings.ToLower(s)
	default:
		return s
	}
}

// ToggleCase swaps the case of every letter in s.
func ToggleCase(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsUpper(r) {
			b.WriteRune(unicode.ToLower(r))
		} else if unicode.IsLower(r) {
			b.WriteRune(unicode.ToUpper(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func capitalizeFirst(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + strings.ToLower(s[size:])
}

func lowercaseFirst(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToLower(r)) + s[size:]
}
