package namefully

import (
	"strings"
	"unicode/utf8"
)

// Name represents a single name part with its type and value.
type Name struct {
	// Value is the string content of this name part.
	Value string
	// Type identifies what kind of name part this is (prefix, first, middle, last, suffix).
	Type      Namon
	capsRange CapsRange
}

// NewName creates a Name with the given value and type.
// By default uses CapsInitial. Returns error if value is empty.
func NewName(value string, typ Namon) (*Name, error) {
	if strings.TrimSpace(value) == "" {
		return nil, NewInputError(value, "must be 1+ characters")
	}
	return &Name{Value: value, Type: typ, capsRange: CapsInitial}, nil
}

// NewPrefix creates a Name typed as PrefixType.
func NewPrefix(value string) (*Name, error) { return NewName(value, PrefixType) }

// NewFirst creates a Name typed as FirstType.
func NewFirst(value string) (*Name, error) { return NewName(value, FirstType) }

// NewMiddle creates a Name typed as MiddleType.
func NewMiddle(value string) (*Name, error) { return NewName(value, MiddleType) }

// NewLast creates a Name typed as LastType.
func NewLast(value string) (*Name, error) { return NewName(value, LastType) }

// NewSuffix creates a Name typed as SuffixType.
func NewSuffix(value string) (*Name, error) { return NewName(value, SuffixType) }

// String returns the name value.
func (n *Name) String() string { return n.Value }

// Len returns the character length of the name value.
func (n *Name) Len() int { return len(n.Value) }

// IsPrefix reports whether this name part is a prefix.
func (n *Name) IsPrefix() bool { return n.Type == PrefixType }

// IsFirstName reports whether this name part is a first name.
func (n *Name) IsFirstName() bool { return n.Type == FirstType }

// IsMiddleName reports whether this name part is a middle name.
func (n *Name) IsMiddleName() bool { return n.Type == MiddleType }

// IsLastName reports whether this name part is a last name.
func (n *Name) IsLastName() bool { return n.Type == LastType }

// IsSuffix reports whether this name part is a suffix.
func (n *Name) IsSuffix() bool { return n.Type == SuffixType }

// Initials returns the first unicode character of the name value.
func (n *Name) Initials() []string {
	if n.Value == "" {
		return nil
	}
	r, _ := utf8.DecodeRuneInString(n.Value)
	return []string{string(r)}
}

// Equal reports whether n and other have the same value and type.
func (n *Name) Equal(other *Name) bool {
	if other == nil {
		return false
	}
	return n.Value == other.Value && n.Type == other.Type
}

// Caps capitalizes the name value according to the given range,
// or the default range if none is provided.
func (n *Name) Caps(r ...CapsRange) {
	cr := n.capsRange
	if len(r) > 0 {
		cr = r[0]
	}
	n.Value = Capitalize(n.Value, cr)
}

// Decaps lowercases the name value according to the given range,
// or the default range if none is provided.
func (n *Name) Decaps(r ...CapsRange) {
	cr := n.capsRange
	if len(r) > 0 {
		cr = r[0]
	}
	n.Value = Decapitalize(n.Value, cr)
}

// ---------------------------------------------------------------------------
// FirstName
// ---------------------------------------------------------------------------

// FirstName represents a first name with optional additional name parts.
type FirstName struct {
	Name
	// More holds additional given names beyond the primary first name.
	More []string
}

// NewFirstName creates a first name. Additional parts can be provided.
func NewFirstName(value string, more ...string) (*FirstName, error) {
	if strings.TrimSpace(value) == "" {
		return nil, NewInputError(value, "must be 1+ characters")
	}
	for _, m := range more {
		if strings.TrimSpace(m) == "" {
			return nil, NewInputError(m, "must be 1+ characters")
		}
	}
	return &FirstName{
		Name: Name{Value: value, Type: FirstType, capsRange: CapsInitial},
		More: more,
	}, nil
}

// HasMore reports whether additional name parts exist.
func (f *FirstName) HasMore() bool { return len(f.More) > 0 }

// AsNames returns each part (including More) as individual Name values.
func (f *FirstName) AsNames() []*Name {
	names := []*Name{{Value: f.Value, Type: FirstType, capsRange: CapsInitial}}
	for _, m := range f.More {
		names = append(names, &Name{Value: m, Type: FirstType, capsRange: CapsInitial})
	}
	return names
}

// String returns the primary first name value without additional parts.
func (f *FirstName) String() string { return f.StringWith(false) }

// StringWith returns the first name, optionally including additional parts.
func (f *FirstName) StringWith(withMore bool) string {
	if withMore && f.HasMore() {
		return strings.TrimSpace(f.Value + " " + strings.Join(f.More, " "))
	}
	return f.Value
}

// Initials returns the initial(s) of the first name, optionally including
// initials from the additional parts.
func (f *FirstName) Initials(withMore ...bool) []string {
	wm := false
	if len(withMore) > 0 {
		wm = withMore[0]
	}
	r, _ := utf8.DecodeRuneInString(f.Value)
	inits := []string{string(r)}
	if wm && f.HasMore() {
		for _, m := range f.More {
			r, _ = utf8.DecodeRuneInString(m)
			inits = append(inits, string(r))
		}
	}
	return inits
}

// Caps capitalizes the first name and all additional parts.
func (f *FirstName) Caps(r ...CapsRange) {
	cr := f.capsRange
	if len(r) > 0 {
		cr = r[0]
	}
	f.Value = Capitalize(f.Value, cr)
	for i, m := range f.More {
		f.More[i] = Capitalize(m, cr)
	}
}

// Decaps lowercases the first name and all additional parts.
func (f *FirstName) Decaps(r ...CapsRange) {
	cr := f.capsRange
	if len(r) > 0 {
		cr = r[0]
	}
	f.Value = Decapitalize(f.Value, cr)
	for i, m := range f.More {
		f.More[i] = Decapitalize(m, cr)
	}
}

// Len returns the total character length of the first name and all additional parts.
func (f *FirstName) Len() int {
	total := len(f.Value)
	for _, m := range f.More {
		total += len(m)
	}
	return total
}

// ---------------------------------------------------------------------------
// LastName
// ---------------------------------------------------------------------------

// LastName represents a last name with an optional mother's surname.
type LastName struct {
	Name
	// Mother is the optional maternal surname for compound last names.
	Mother string
	// Format controls how the compound surname is rendered (father only, hyphenated, etc.).
	Format string
}

// NewLastName creates a last name from the father's surname.
// Optionally provide the mother's surname.
func NewLastName(father string, mother ...string) (*LastName, error) {
	if strings.TrimSpace(father) == "" {
		return nil, NewInputError(father, "must be 1+ characters")
	}
	ln := &LastName{
		Name:   Name{Value: father, Type: LastType, capsRange: CapsInitial},
		Format: SurnameFather,
	}
	if len(mother) > 0 && mother[0] != "" {
		if strings.TrimSpace(mother[0]) == "" {
			return nil, NewInputError(mother[0], "must be 1+ characters")
		}
		ln.Mother = mother[0]
	}
	return ln, nil
}

// NewLastNameWithFormat creates a last name with explicit surname format.
func NewLastNameWithFormat(father string, mother string, format string) (*LastName, error) {
	if strings.TrimSpace(father) == "" {
		return nil, NewInputError(father, "must be 1+ characters")
	}
	return &LastName{
		Name:   Name{Value: father, Type: LastType, capsRange: CapsInitial},
		Mother: mother,
		Format: format,
	}, nil
}

// Father returns the father's surname (same as Value).
func (l *LastName) Father() string { return l.Value }

// HasMother reports whether a mother's surname is set.
func (l *LastName) HasMother() bool { return l.Mother != "" }

// AsNames returns each surname component as individual Name values.
func (l *LastName) AsNames() []*Name {
	names := []*Name{{Value: l.Value, Type: LastType, capsRange: CapsInitial}}
	if l.HasMother() {
		names = append(names, &Name{Value: l.Mother, Type: LastType, capsRange: CapsInitial})
	}
	return names
}

// String returns the last name formatted according to the configured surname format.
func (l *LastName) String() string { return l.StringWith(l.Format) }

// StringWith formats the last name according to the given surname format.
func (l *LastName) StringWith(format ...string) string {
	f := l.Format
	if len(format) > 0 {
		f = format[0]
	}
	switch f {
	case SurnameFather:
		return l.Value
	case SurnameMother:
		if l.HasMother() {
			return l.Mother
		}
		return ""
	case SurnameHyphenated:
		if l.HasMother() {
			return l.Value + "-" + l.Mother
		}
		return l.Value
	case SurnameAll:
		if l.HasMother() {
			return l.Value + " " + l.Mother
		}
		return l.Value
	default:
		return l.Value
	}
}

// InitialsWith returns the initial(s) of the last name according to the given format.
func (l *LastName) InitialsWith(format ...string) []string {
	f := l.Format
	if len(format) > 0 {
		f = format[0]
	}
	switch f {
	case SurnameHyphenated, SurnameAll:
		inits := []string{l.initial()}
		if l.HasMother() {
			r, _ := utf8.DecodeRuneInString(l.Mother)
			inits = append(inits, string(r))
		}
		return inits
	case SurnameMother:
		if l.HasMother() {
			r, _ := utf8.DecodeRuneInString(l.Mother)
			return []string{string(r)}
		}
		return nil
	default:
		return []string{l.initial()}
	}
}

func (l *LastName) initial() string {
	r, _ := utf8.DecodeRuneInString(l.Value)
	return string(r)
}

// Caps capitalizes the father and mother surnames.
func (l *LastName) Caps(r ...CapsRange) {
	cr := l.capsRange
	if len(r) > 0 {
		cr = r[0]
	}
	l.Value = Capitalize(l.Value, cr)
	if l.HasMother() {
		l.Mother = Capitalize(l.Mother, cr)
	}
}

// Decaps lowercases the father and mother surnames.
func (l *LastName) Decaps(r ...CapsRange) {
	cr := l.capsRange
	if len(r) > 0 {
		cr = r[0]
	}
	l.Value = Decapitalize(l.Value, cr)
	if l.HasMother() {
		l.Mother = Decapitalize(l.Mother, cr)
	}
}

// Len returns the total character length of the father and mother surnames.
func (l *LastName) Len() int {
	total := len(l.Value)
	if l.HasMother() {
		total += len(l.Mother)
	}
	return total
}

// ---------------------------------------------------------------------------
// JSON types
// ---------------------------------------------------------------------------

// JsonName represents JSON-serializable name data. FirstName and LastName
// accept string, FirstNameJSON/LastNameJSON, or map[string]interface{} values.
// MiddleName accepts string, []string, or []interface{}.
type JsonName struct {
	// Prefix is the optional name prefix (e.g., "Mr", "Dr").
	Prefix string `json:"prefix,omitempty"`
	// FirstName is the given name (string, FirstNameJSON, or map[string]interface{}).
	FirstName any `json:"firstName"`
	// MiddleName holds middle name(s) (string, []string, or []interface{}).
	MiddleName any `json:"middleName,omitempty"`
	// LastName is the family name (string, LastNameJSON, or map[string]interface{}).
	LastName any `json:"lastName"`
	// Suffix is the optional name suffix (e.g., "Jr", "PhD").
	Suffix string `json:"suffix,omitempty"`
}

// FirstNameJSON is the JSON structure for a first name with extra parts.
type FirstNameJSON struct {
	// Value is the primary first name.
	Value string `json:"value"`
	// More holds additional given names.
	More []string `json:"more,omitempty"`
}

// LastNameJSON is the JSON structure for a compound last name.
type LastNameJSON struct {
	// Father is the paternal surname.
	Father string `json:"father"`
	// Mother is the optional maternal surname.
	Mother string `json:"mother,omitempty"`
}
