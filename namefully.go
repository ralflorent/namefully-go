package namefully

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var splitPattern = regexp.MustCompile(`[' -]`)

// Namefully is the main type for organizing personal names.
type Namefully struct {
	fullName *FullName
}

// New creates a Namefully from various input types:
//   - string: parsed using the configured separator
//   - []string: each element is a name part
//   - []Name: typed name parts
//   - JsonName: JSON-structured name data
//   - Parser: custom parser implementation
//
// Options configure behavior (ordering, separator, etc.).
func New(raw interface{}, opts ...Option) (*Namefully, error) {
	cfg := NewConfig(opts...)
	parser, err := toParser(raw, cfg)
	if err != nil {
		return nil, err
	}
	fn, err := parser.Parse(cfg)
	if err != nil {
		return nil, err
	}
	return &Namefully{fullName: fn}, nil
}

func toParser(raw interface{}, cfg *Config) (Parser, error) {
	switch v := raw.(type) {
	case Parser:
		return v, nil
	case string:
		return &stringParser{raw: v}, nil
	case []string:
		return &arrayStringParser{raw: v}, nil
	case []Name:
		return &arrayNameParser{raw: v}, nil
	case JsonName:
		return &namaParser{raw: v}, nil
	default:
		return nil, NewInputError(fmt.Sprintf("%v", raw), "cannot parse raw data; review expected data types")
	}
}

// TryParse attempts to construct a Namefully from text. Returns nil and the
// error if parsing fails.
func TryParse(text string, index ...NameIndex) (*Namefully, error) {
	var parser Parser
	var err error
	if len(index) > 0 {
		parser, err = BuildParser(text, index[0])
	} else {
		parser, err = BuildParser(text)
	}
	if err != nil {
		return nil, err
	}
	return New(parser)
}

// ---------------------------------------------------------------------------
// Getters
// ---------------------------------------------------------------------------

// Config returns the configuration used by this Namefully instance.
func (n *Namefully) Config() *Config { return n.fullName.Config() }

// IsMono reports whether this Namefully wraps a mononym.
func (n *Namefully) IsMono() bool { return n.fullName.IsMono() }

// Length returns the character length of the birth name, or the mononym value
// for mononyms.
func (n *Namefully) Length() int {
	if n.IsMono() {
		return len(n.fullName.String())
	}
	return len(n.BirthName())
}

// Prefix returns the prefix string, or empty if unset.
func (n *Namefully) Prefix() string {
	if p := n.fullName.Prefix(); p != nil {
		return p.Value
	}
	return ""
}

// First returns the first name including any additional parts.
func (n *Namefully) First() string { return n.FirstName(true) }

// Middle returns the first middle name, or empty if none.
func (n *Namefully) Middle() string {
	if n.HasMiddle() {
		mn := n.MiddleName()
		if len(mn) > 0 {
			return mn[0]
		}
	}
	return ""
}

// HasMiddle reports whether middle name parts exist.
func (n *Namefully) HasMiddle() bool { return n.fullName.Has(MiddleType) }

// Last returns the last name using the default surname format.
func (n *Namefully) Last() string { return n.LastNameStr() }

// SuffixStr returns the suffix string, or empty if unset.
func (n *Namefully) SuffixStr() string {
	if s := n.fullName.SuffixPart(); s != nil {
		return s.Value
	}
	return ""
}

// Birth is an alias for BirthName.
func (n *Namefully) Birth() string { return n.BirthName() }

// Short is an alias for Shorten.
func (n *Namefully) Short() string { return n.Shorten() }

// Long is an alias for Birth.
func (n *Namefully) Long() string { return n.Birth() }

// Full is an alias for FullName.
func (n *Namefully) Full() string { return n.FullName() }

// Public returns a formatted name like "F. LastName".
func (n *Namefully) Public() string {
	s, _ := n.Format("f $l")
	return s
}

// Salutation returns a formatted name like "Prefix LastName".
func (n *Namefully) Salutation() string {
	s, _ := n.Format("p l")
	return s
}

// Parts returns all name parts (not flattened).
func (n *Namefully) Parts() []*Name { return n.fullName.Parts(false) }

// Size returns the number of distinct name parts.
func (n *Namefully) Size() int { return len(n.Parts()) }

// String returns the full name string representation.
func (n *Namefully) String() string { return n.Full() }

// ---------------------------------------------------------------------------
// Core methods
// ---------------------------------------------------------------------------

// Get returns the raw Name part(s) for the given key (Namon or string alias).
func (n *Namefully) Get(key interface{}) interface{} {
	var namon Namon
	switch v := key.(type) {
	case Namon:
		namon = v
	case string:
		nm, ok := CastNamon(v)
		if !ok {
			return nil
		}
		namon = nm
	default:
		return nil
	}
	switch namon {
	case PrefixType:
		return n.fullName.Prefix()
	case FirstType:
		return n.fullName.FirstNamePart()
	case MiddleType:
		return n.fullName.MiddleNames()
	case LastType:
		return n.fullName.LastNamePart()
	case SuffixType:
		return n.fullName.SuffixPart()
	}
	return nil
}

// Equal reports whether n and other produce the same full name string.
func (n *Namefully) Equal(other *Namefully) bool {
	return n.String() == other.String()
}

// DeepEqual reports whether every name part in n has a matching counterpart
// in other.
func (n *Namefully) DeepEqual(other *Namefully) bool {
	myParts := n.Parts()
	otherParts := other.Parts()
	for _, p := range myParts {
		found := false
		for _, op := range otherParts {
			if p.Equal(op) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// ToJSON returns a JsonName representation of the name.
func (n *Namefully) ToJSON() JsonName {
	return JsonName{
		Prefix:     n.Prefix(),
		FirstName:  n.First(),
		MiddleName: n.MiddleName(),
		LastName:   n.Last(),
		Suffix:     n.SuffixStr(),
	}
}

// Has reports whether the given name component is present.
func (n *Namefully) Has(key interface{}) bool { return n.fullName.Has(key) }

// ---------------------------------------------------------------------------
// FullName / BirthName
// ---------------------------------------------------------------------------

// FullName returns the complete name string, optionally overriding the
// configured name order.
func (n *Namefully) FullName(orderedBy ...string) string {
	if n.IsMono() {
		return n.fullName.String()
	}

	order := n.Config().OrderedBy
	if len(orderedBy) > 0 {
		order = orderedBy[0]
	}

	sep := ""
	if n.Config().Ending {
		sep = ","
	}

	var names []string
	if px := n.Prefix(); px != "" {
		names = append(names, px)
	}

	if order == ByFirstName {
		names = append(names, n.First())
		names = append(names, n.MiddleName()...)
		names = append(names, n.Last()+sep)
	} else {
		names = append(names, n.Last())
		if n.HasMiddle() {
			names = append(names, n.First())
			names = append(names, strings.Join(n.MiddleName(), " ")+sep)
		} else {
			names = append(names, n.First()+sep)
		}
	}

	if sx := n.SuffixStr(); sx != "" {
		names = append(names, sx)
	}
	return strings.TrimSpace(strings.Join(names, " "))
}

// BirthName returns the name without prefix or suffix, optionally overriding
// the configured name order.
func (n *Namefully) BirthName(orderedBy ...string) string {
	if n.IsMono() {
		return n.fullName.String()
	}

	order := n.Config().OrderedBy
	if len(orderedBy) > 0 {
		order = orderedBy[0]
	}

	var parts []string
	if order == ByFirstName {
		parts = append(parts, n.First())
		parts = append(parts, n.MiddleName()...)
		parts = append(parts, n.Last())
	} else {
		parts = append(parts, n.Last())
		parts = append(parts, n.First())
		parts = append(parts, n.MiddleName()...)
	}
	return strings.Join(parts, " ")
}

// ---------------------------------------------------------------------------
// FirstName / MiddleName / LastName
// ---------------------------------------------------------------------------

// FirstName returns the first name string. By default additional parts are
// included; pass false to exclude them.
func (n *Namefully) FirstName(withMore ...bool) string {
	wm := true
	if len(withMore) > 0 {
		wm = withMore[0]
	}
	return n.fullName.FirstNamePart().StringWith(wm)
}

// MiddleName returns the middle name values as a string slice.
func (n *Namefully) MiddleName() []string {
	mns := n.fullName.MiddleNames()
	result := make([]string, len(mns))
	for i, mn := range mns {
		result[i] = mn.Value
	}
	return result
}

// LastNameStr returns the last name formatted according to the given surname
// format, or the default format if none is provided.
func (n *Namefully) LastNameStr(format ...string) string {
	return n.fullName.LastNamePart().StringWith(format...)
}

// ---------------------------------------------------------------------------
// Initials
// ---------------------------------------------------------------------------

// InitialsOptions configures how initials are generated.
type InitialsOptions struct {
	// OrderedBy overrides the configured name order for initials output.
	OrderedBy string
	// Only restricts initials to a specific name part (first, middle, or last).
	Only string
}

// Initials returns the initials of the name parts.
func (n *Namefully) Initials(opts ...InitialsOptions) []string {
	if n.IsMono() {
		s := n.fullName.String()
		if len(s) > 0 {
			r, _ := utf8.DecodeRuneInString(s)
			return []string{string(r)}
		}
		return nil
	}

	o := InitialsOptions{OrderedBy: n.Config().OrderedBy, Only: TypeBirthName}
	if len(opts) > 0 {
		o = opts[0]
	}

	firstInits := n.fullName.FirstNamePart().Initials()
	midInits := make([]string, 0)
	for _, mn := range n.fullName.MiddleNames() {
		if mn.Value != "" {
			r, _ := utf8.DecodeRuneInString(mn.Value)
			midInits = append(midInits, string(r))
		}
	}
	lastInits := n.fullName.LastNamePart().InitialsWith()

	switch o.Only {
	case TypeFirstName:
		return firstInits
	case TypeMiddleName:
		return midInits
	case TypeLastName:
		return lastInits
	default:
		if o.OrderedBy == ByFirstName {
			result := append(firstInits, midInits...)
			return append(result, lastInits...)
		}
		result := append(lastInits, firstInits...)
		return append(result, midInits...)
	}
}

// ---------------------------------------------------------------------------
// Shorten
// ---------------------------------------------------------------------------

// Shorten returns a short version of the name (first + last only), optionally
// overriding the name order.
func (n *Namefully) Shorten(orderedBy ...string) string {
	if n.IsMono() {
		return n.fullName.String()
	}

	order := n.Config().OrderedBy
	if len(orderedBy) > 0 {
		order = orderedBy[0]
	}

	fn := n.fullName.FirstNamePart()
	ln := n.fullName.LastNamePart()
	if order == ByFirstName {
		return fn.Value + " " + ln.String()
	}
	return ln.String() + " " + fn.Value
}

// ---------------------------------------------------------------------------
// Flatten / Zip
// ---------------------------------------------------------------------------

// FlattenOptions configures how a name is flattened (abbreviated).
type FlattenOptions struct {
	// Limit is the maximum character length for the flattened output (default: 20).
	Limit int
	// By selects which name parts to abbreviate (default: FlatMiddleName).
	By string
	// WithPeriod appends a period after each initial when true.
	WithPeriod bool
	// Recursive tries progressively more aggressive flattening if the result exceeds Limit.
	Recursive bool
	// WithMore includes additional first-name parts in the output when true.
	WithMore bool
	// Surname controls how compound last names are rendered during flattening.
	Surname string
}

// Flatten abbreviates name parts to fit within the configured character limit.
func (n *Namefully) Flatten(opts FlattenOptions) string {
	if opts.Limit == 0 {
		opts.Limit = 20
	}
	if opts.By == "" {
		opts.By = FlatMiddleName
	}

	if n.Length() <= opts.Limit {
		return n.Full()
	}
	if n.IsMono() {
		inits := n.Initials()
		if len(inits) > 0 {
			s := inits[0]
			if opts.WithPeriod {
				s += "."
			}
			return s
		}
		return ""
	}

	fn := n.fullName.FirstNamePart()
	ln := n.fullName.LastNamePart()
	hasMid := n.HasMiddle()

	fnStr := fn.StringWith(opts.WithMore)
	mnStr := strings.Join(n.MiddleName(), " ")
	lnStr := ln.StringWith(opts.Surname)

	sep := ""
	if opts.WithPeriod {
		sep = "."
	}

	fInit := strings.Join(fn.Initials(opts.WithMore), sep+" ") + sep
	lInit := strings.Join(ln.InitialsWith(opts.Surname), sep+" ") + sep
	mInit := ""
	if hasMid {
		mids := n.fullName.MiddleNames()
		midInits := make([]string, len(mids))
		for i, m := range mids {
			r, _ := utf8.DecodeRuneInString(m.Value)
			midInits[i] = string(r)
		}
		mInit = strings.Join(midInits, sep+" ") + sep
	}

	var name []string
	if n.Config().OrderedBy == ByFirstName {
		switch opts.By {
		case FlatFirstName:
			if hasMid {
				name = []string{fInit, mnStr, lnStr}
			} else {
				name = []string{fInit, lnStr}
			}
		case FlatLastName:
			if hasMid {
				name = []string{fnStr, mnStr, lInit}
			} else {
				name = []string{fnStr, lInit}
			}
		case FlatMiddleName:
			if hasMid {
				name = []string{fnStr, mInit, lnStr}
			} else {
				name = []string{fnStr, lnStr}
			}
		case FlatFirstMid:
			if hasMid {
				name = []string{fInit, mInit, lnStr}
			} else {
				name = []string{fInit, lnStr}
			}
		case FlatMidLast:
			if hasMid {
				name = []string{fnStr, mInit, lInit}
			} else {
				name = []string{fnStr, lInit}
			}
		default:
			if hasMid {
				name = []string{fInit, mInit, lInit}
			} else {
				name = []string{fInit, lInit}
			}
		}
	} else {
		switch opts.By {
		case FlatFirstName:
			if hasMid {
				name = []string{lnStr, fInit, mnStr}
			} else {
				name = []string{lnStr, fInit}
			}
		case FlatLastName:
			if hasMid {
				name = []string{lInit, fnStr, mnStr}
			} else {
				name = []string{lInit, fnStr}
			}
		case FlatMiddleName:
			if hasMid {
				name = []string{lnStr, fnStr, mInit}
			} else {
				name = []string{lnStr, fnStr}
			}
		case FlatFirstMid:
			if hasMid {
				name = []string{lnStr, fInit, mInit}
			} else {
				name = []string{lnStr, fInit}
			}
		case FlatMidLast:
			if hasMid {
				name = []string{lInit, fnStr, mInit}
			} else {
				name = []string{lInit, fnStr}
			}
		default:
			if hasMid {
				name = []string{lInit, fInit, mInit}
			} else {
				name = []string{lInit, fInit}
			}
		}
	}

	flat := strings.Join(name, " ")
	if opts.Recursive && len(flat) > opts.Limit {
		next := nextFlat(opts.By)
		if next == opts.By {
			return flat
		}
		opts.By = next
		return n.Flatten(opts)
	}
	return flat
}

func nextFlat(by string) string {
	switch by {
	case FlatFirstName:
		return FlatMiddleName
	case FlatMiddleName:
		return FlatLastName
	case FlatLastName:
		return FlatFirstMid
	case FlatFirstMid:
		return FlatMidLast
	case FlatMidLast:
		return FlatAll
	default:
		return FlatAll
	}
}

// Zip abbreviates the name using initials with periods.
func (n *Namefully) Zip(by ...string) string {
	b := FlatMidLast
	if len(by) > 0 {
		b = by[0]
	}
	return n.Flatten(FlattenOptions{Limit: 0, By: b, WithPeriod: true})
}

// ---------------------------------------------------------------------------
// Format
// ---------------------------------------------------------------------------

// Format returns the name formatted according to a pattern string.
// Recognized tokens include f/F (first), l/L (last), m/M (middle),
// p/P (prefix), s/S (suffix), b/B (birth), o/O (official), and
// $ followed by f/F/l/L/m/M for initials. The special pattern names
// "short", "long", and "public" are also accepted.
func (n *Namefully) Format(pattern string) (string, error) {
	if pattern == "short" {
		return n.Short(), nil
	}
	if pattern == "long" {
		return n.Long(), nil
	}
	if pattern == "public" {
		return n.Public(), nil
	}
	if pattern == "official" {
		pattern = "o"
	}

	var group string
	var formatted []string
	for _, char := range pattern {
		c := string(char)
		if !strings.Contains(AllowedFormatTokens, c) {
			return "", NewNotAllowedError(n.Full(), "format",
				fmt.Sprintf("unsupported character <%s> from %s", c, pattern))
		}
		group += c
		if c == "$" {
			continue
		}

		mapped := n.mapFormat(group)
		if mapped != "" {
			formatted = append(formatted, mapped)
		}
		group = ""
	}
	return strings.TrimSpace(strings.Join(formatted, "")), nil
}

func (n *Namefully) mapFormat(char string) string {
	switch char {
	case "b":
		return n.Birth()
	case "B":
		return strings.ToUpper(n.Birth())
	case "f":
		return n.First()
	case "F":
		return strings.ToUpper(n.First())
	case "l":
		return n.Last()
	case "L":
		return strings.ToUpper(n.Last())
	case "m":
		return strings.Join(n.MiddleName(), " ")
	case "M":
		return strings.ToUpper(strings.Join(n.MiddleName(), " "))
	case "o", "O":
		sep := ""
		if n.Config().Ending {
			sep = ","
		}
		var names []string
		if px := n.Prefix(); px != "" {
			names = append(names, px)
		}
		names = append(names, strings.ToUpper(n.Last())+",")
		if n.HasMiddle() {
			names = append(names, n.First())
			names = append(names, strings.Join(n.MiddleName(), " ")+sep)
		} else {
			names = append(names, n.First()+sep)
		}
		if sx := n.SuffixStr(); sx != "" {
			names = append(names, sx)
		}
		nama := strings.TrimSpace(strings.Join(names, " "))
		if char == "O" {
			return strings.ToUpper(nama)
		}
		return nama
	case "p":
		return n.Prefix()
	case "P":
		return strings.ToUpper(n.Prefix())
	case "s":
		return n.SuffixStr()
	case "S":
		return strings.ToUpper(n.SuffixStr())
	case "$f":
		fp := n.fullName.FirstNamePart()
		if fp != nil && fp.Value != "" {
			r, _ := utf8.DecodeRuneInString(fp.Value)
			return string(r)
		}
		return ""
	case "$F":
		fp := n.fullName.FirstNamePart()
		if fp != nil {
			return strings.Join(fp.Initials(true), "")
		}
		return ""
	case "$l":
		lp := n.fullName.LastNamePart()
		if lp != nil && lp.Value != "" {
			r, _ := utf8.DecodeRuneInString(lp.Value)
			return string(r)
		}
		return ""
	case "$L":
		lp := n.fullName.LastNamePart()
		if lp != nil {
			return strings.Join(lp.InitialsWith(), "")
		}
		return ""
	case "$m":
		if n.HasMiddle() {
			mid := n.Middle()
			if mid != "" {
				r, _ := utf8.DecodeRuneInString(mid)
				return string(r)
			}
		}
		return ""
	case "$M":
		if n.HasMiddle() {
			mns := n.fullName.MiddleNames()
			var inits []string
			for _, mn := range mns {
				r, _ := utf8.DecodeRuneInString(mn.Value)
				inits = append(inits, string(r))
			}
			return strings.Join(inits, "")
		}
		return ""
	default:
		if strings.Contains(AllowedFormatTokens, char) {
			return char
		}
		return ""
	}
}

// ---------------------------------------------------------------------------
// Flip
// ---------------------------------------------------------------------------

// Flip reverses the name order between ByFirstName and ByLastName.
func (n *Namefully) Flip() {
	cfg := n.Config()
	if cfg.OrderedBy == ByFirstName {
		cfg.Update(ByLastName, cfg.Title, cfg.Ending)
	} else {
		cfg.Update(ByFirstName, cfg.Title, cfg.Ending)
	}
}

// ---------------------------------------------------------------------------
// Split / Join / Case transforms
// ---------------------------------------------------------------------------

// Split breaks the birth name into tokens, splitting on spaces, hyphens,
// and apostrophes.
func (n *Namefully) Split(sep ...string) []string {
	return strings.Fields(splitPattern.ReplaceAllString(n.Birth(), " "))
}

// Join concatenates the split name tokens with the given separator.
func (n *Namefully) Join(sep ...string) string {
	s := ""
	if len(sep) > 0 {
		s = sep[0]
	}
	return strings.Join(n.Split(), s)
}

// ToUpperCase returns the birth name in all uppercase.
func (n *Namefully) ToUpperCase() string { return strings.ToUpper(n.Birth()) }

// ToLowerCase returns the birth name in all lowercase.
func (n *Namefully) ToLowerCase() string { return strings.ToLower(n.Birth()) }

// ToCamelCase returns the birth name in camelCase.
func (n *Namefully) ToCamelCase() string {
	return Decapitalize(n.ToPascalCase(), CapsInitial)
}

// ToPascalCase returns the birth name in PascalCase.
func (n *Namefully) ToPascalCase() string {
	parts := n.Split()
	for i, p := range parts {
		parts[i] = Capitalize(p, CapsInitial)
	}
	return strings.Join(parts, "")
}

// ToSnakeCase returns the birth name in snake_case.
func (n *Namefully) ToSnakeCase() string {
	parts := n.Split()
	for i, p := range parts {
		parts[i] = strings.ToLower(p)
	}
	return strings.Join(parts, "_")
}

// ToHyphenCase returns the birth name in hyphen-case.
func (n *Namefully) ToHyphenCase() string {
	parts := n.Split()
	for i, p := range parts {
		parts[i] = strings.ToLower(p)
	}
	return strings.Join(parts, "-")
}

// ToDotCase returns the birth name in dot.case.
func (n *Namefully) ToDotCase() string {
	parts := n.Split()
	for i, p := range parts {
		parts[i] = strings.ToLower(p)
	}
	return strings.Join(parts, ".")
}

// ToToggleCase returns the birth name with every letter's case inverted.
func (n *Namefully) ToToggleCase() string { return ToggleCase(n.Birth()) }
