package namefully

import "strings"

// Namon represents a name component type (prefix, first name, middle name, etc.).
type Namon int

const (
	PrefixType Namon = iota
	FirstType
	MiddleType
	LastType
	SuffixType
)

var namonStrings = [...]string{
	"prefix",
	"firstName",
	"middleName",
	"lastName",
	"suffix",
}

// String returns the string key for a Namon value.
func (n Namon) String() string {
	if n >= PrefixType && n <= SuffixType {
		return namonStrings[n]
	}
	return "unknown"
}

// NamonValues returns all Namon values.
func NamonValues() []Namon {
	return []Namon{PrefixType, FirstType, MiddleType, LastType, SuffixType}
}

// NamonFromString maps an exact string key to its Namon value.
func NamonFromString(key string) (Namon, bool) {
	for i, s := range namonStrings {
		if s == key {
			return Namon(i), true
		}
	}
	return 0, false
}

// CastNamon maps a string key or alias to its Namon value using
// case-insensitive matching. Supported aliases:
//
//	prefix, px, p        -> PrefixType
//	firstname, first, fn, f -> FirstType
//	middlename, middle, mid, mn, m -> MiddleType
//	lastname, last, ln, l -> LastType
//	suffix, sx, s        -> SuffixType
func CastNamon(key string) (Namon, bool) {
	k := strings.ToLower(key)
	switch k {
	case "prefix", "px", "p":
		return PrefixType, true
	case "firstname", "first", "fn", "f":
		return FirstType, true
	case "middlename", "middle", "mid", "mn", "m":
		return MiddleType, true
	case "lastname", "last", "ln", "l":
		return LastType, true
	case "suffix", "sx", "s":
		return SuffixType, true
	default:
		return 0, false
	}
}
