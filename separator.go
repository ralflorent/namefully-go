package namefully

import "strings"

// Separator defines a named token used to separate name parts.
type Separator struct {
	// Name is the human-readable identifier (e.g., "comma", "space").
	Name string
	// Token is the actual delimiter string (e.g., ",", " ").
	Token string
}

var (
	SepComma       = Separator{"comma", ","}
	SepColon       = Separator{"colon", ":"}
	SepDoubleQuote = Separator{"doubleQuote", "\""}
	SepEmpty       = Separator{"empty", ""}
	SepHyphen      = Separator{"hyphen", "-"}
	SepPeriod      = Separator{"period", "."}
	SepSemiColon   = Separator{"semiColon", ";"}
	SepSingleQuote = Separator{"singleQuote", "'"}
	SepSpace       = Separator{"space", " "}
	SepUnderscore  = Separator{"underscore", "_"}
)

// String returns a human-readable representation of the separator.
func (s Separator) String() string {
	return "Separator." + s.Name
}

// Separators returns all predefined separators.
func Separators() []Separator {
	return []Separator{
		SepComma,
		SepColon,
		SepDoubleQuote,
		SepEmpty,
		SepHyphen,
		SepPeriod,
		SepSemiColon,
		SepSingleQuote,
		SepSpace,
		SepUnderscore,
	}
}

// SeparatorTokens returns the token strings for all predefined separators.
func SeparatorTokens() []string {
	seps := Separators()
	tokens := make([]string, len(seps))
	for i, s := range seps {
		tokens[i] = s.Token
	}
	return tokens
}

// CastSeparator matches a string to a predefined separator by token value
// or by name (case-insensitive).
func CastSeparator(key string) (Separator, bool) {
	for _, s := range Separators() {
		if s.Token == key || strings.EqualFold(s.Name, key) {
			return s, true
		}
	}
	return Separator{}, false
}
