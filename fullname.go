package namefully

import "strings"

// FullName represents a complete name set with all components.
type FullName struct {
	prefix     *Name
	firstName  *FirstName
	middleName []*Name
	lastName   *LastName
	suffix     *Name
	config     *Config
	isMono     bool
	monoName   string
	monoType   Namon
}

// NewFullName creates a FullName with the given config.
func NewFullName(cfg *Config) *FullName {
	if cfg == nil {
		cfg = NewConfig()
	}
	return &FullName{config: cfg, middleName: make([]*Name, 0)}
}

// Config returns the configuration used by this FullName.
func (fn *FullName) Config() *Config { return fn.config }

// Prefix returns the prefix Name, or nil if unset.
func (fn *FullName) Prefix() *Name { return fn.prefix }

// FirstNamePart returns the first name data.
func (fn *FullName) FirstNamePart() *FirstName { return fn.firstName }

// LastNamePart returns the last name data.
func (fn *FullName) LastNamePart() *LastName { return fn.lastName }

// MiddleNames returns the slice of middle name parts.
func (fn *FullName) MiddleNames() []*Name { return fn.middleName }

// SuffixPart returns the suffix Name, or nil if unset.
func (fn *FullName) SuffixPart() *Name { return fn.suffix }

// IsMono reports whether this FullName wraps a mononym.
func (fn *FullName) IsMono() bool { return fn.isMono }

// SetPrefix sets the prefix from a string or *Name. Nil or empty values are
// silently ignored. When the configured title style is US, a trailing period
// is appended if not already present.
func (fn *FullName) SetPrefix(name interface{}) error {
	switch v := name.(type) {
	case nil:
		return nil
	case string:
		if v == "" {
			return nil
		}
		if !fn.config.Bypass {
			if err := validateNamon(v); err != nil {
				return err
			}
		}
		if fn.config.Title == TitleUS && !strings.HasSuffix(v, ".") {
			v += "."
		}
		n, err := NewPrefix(v)
		if err != nil {
			return err
		}
		fn.prefix = n
	case *Name:
		val := v.Value
		if !fn.config.Bypass {
			if err := validateNamon(val); err != nil {
				return err
			}
		}
		if fn.config.Title == TitleUS && !strings.HasSuffix(val, ".") {
			val += "."
		}
		n, err := NewPrefix(val)
		if err != nil {
			return err
		}
		fn.prefix = n
	}
	return nil
}

// SetFirstName sets the first name from a string or *FirstName.
func (fn *FullName) SetFirstName(name interface{}) error {
	switch v := name.(type) {
	case string:
		if !fn.config.Bypass {
			if err := validateNamon(v); err != nil {
				return err
			}
		}
		fnd, err := NewFirstName(v)
		if err != nil {
			return err
		}
		fn.firstName = fnd
	case *FirstName:
		if !fn.config.Bypass {
			for _, n := range v.AsNames() {
				if err := validateNamon(n.Value); err != nil {
					return err
				}
			}
		}
		fn.firstName = v
	}
	return nil
}

// SetLastName sets the last name from a string or *LastName.
func (fn *FullName) SetLastName(name interface{}) error {
	switch v := name.(type) {
	case string:
		if !fn.config.Bypass {
			if err := validateNamon(v); err != nil {
				return err
			}
		}
		lnd, err := NewLastName(v)
		if err != nil {
			return err
		}
		fn.lastName = lnd
	case *LastName:
		if !fn.config.Bypass {
			for _, n := range v.AsNames() {
				if err := validateNamon(n.Value); err != nil {
					return err
				}
			}
		}
		fn.lastName = v
	}
	return nil
}

// SetMiddleName sets the middle name parts from a string slice.
func (fn *FullName) SetMiddleName(names []string) error {
	if !fn.config.Bypass {
		for _, n := range names {
			if err := validateNamon(n); err != nil {
				return err
			}
		}
	}
	fn.middleName = make([]*Name, 0, len(names))
	for _, n := range names {
		fn.middleName = append(fn.middleName, &Name{Value: n, Type: MiddleType, capsRange: CapsInitial})
	}
	return nil
}

// SetSuffix sets the suffix from a string or *Name. Nil or empty values are
// silently ignored.
func (fn *FullName) SetSuffix(name interface{}) error {
	switch v := name.(type) {
	case nil:
		return nil
	case string:
		if v == "" {
			return nil
		}
		if !fn.config.Bypass {
			if err := validateNamon(v); err != nil {
				return err
			}
		}
		n, err := NewSuffix(v)
		if err != nil {
			return err
		}
		fn.suffix = n
	case *Name:
		if !fn.config.Bypass {
			if err := validateNamon(v.Value); err != nil {
				return err
			}
		}
		n, err := NewSuffix(v.Value)
		if err != nil {
			return err
		}
		fn.suffix = n
	}
	return nil
}

// Has reports whether the given name component is present. The key may be a
// Namon value or a string alias accepted by CastNamon.
func (fn *FullName) Has(key interface{}) bool {
	var namon Namon
	switch v := key.(type) {
	case Namon:
		namon = v
	case string:
		n, ok := CastNamon(v)
		if !ok {
			return false
		}
		namon = n
	default:
		return false
	}
	switch namon {
	case PrefixType:
		return fn.prefix != nil
	case FirstType:
		return fn.firstName != nil
	case MiddleType:
		return len(fn.middleName) > 0
	case LastType:
		return fn.lastName != nil
	case SuffixType:
		return fn.suffix != nil
	}
	return false
}

// String returns the full name as a space-separated string. For mononyms,
// only the mononym value is returned.
func (fn *FullName) String() string {
	if fn.isMono {
		return fn.monoName
	}
	parts := fn.Parts(true)
	strs := make([]string, len(parts))
	for i, p := range parts {
		strs[i] = p.Value
	}
	return strings.Join(strs, " ")
}

// Parts returns all name parts as a flat or grouped slice. When flat is true,
// FirstName and LastName are expanded into individual Name values.
func (fn *FullName) Parts(flat bool) []*Name {
	var parts []*Name
	if fn.prefix != nil {
		parts = append(parts, fn.prefix)
	}
	if flat {
		if fn.firstName != nil {
			parts = append(parts, fn.firstName.AsNames()...)
		}
		parts = append(parts, fn.middleName...)
		if fn.lastName != nil {
			parts = append(parts, fn.lastName.AsNames()...)
		}
	} else {
		if fn.firstName != nil {
			parts = append(parts, &fn.firstName.Name)
		}
		parts = append(parts, fn.middleName...)
		if fn.lastName != nil {
			parts = append(parts, &fn.lastName.Name)
		}
	}
	if fn.suffix != nil {
		parts = append(parts, fn.suffix)
	}
	return parts
}

// ParseFullName parses a JsonName into a FullName using the given config.
func ParseFullName(json JsonName, cfg *Config) (*FullName, error) {
	fn := NewFullName(cfg)

	if json.Prefix != "" {
		if err := fn.SetPrefix(json.Prefix); err != nil {
			return nil, err
		}
	}

	switch v := json.FirstName.(type) {
	case string:
		if err := fn.SetFirstName(v); err != nil {
			return nil, err
		}
	case map[string]interface{}:
		value, _ := v["value"].(string)
		var more []string
		if moreRaw, ok := v["more"]; ok {
			if moreSlice, ok := moreRaw.([]interface{}); ok {
				for _, m := range moreSlice {
					if s, ok := m.(string); ok {
						more = append(more, s)
					}
				}
			}
		}
		fnd, err := NewFirstName(value, more...)
		if err != nil {
			return nil, err
		}
		if err := fn.SetFirstName(fnd); err != nil {
			return nil, err
		}
	case FirstNameJSON:
		fnd, err := NewFirstName(v.Value, v.More...)
		if err != nil {
			return nil, err
		}
		if err := fn.SetFirstName(fnd); err != nil {
			return nil, err
		}
	}

	switch v := json.MiddleName.(type) {
	case string:
		if v != "" {
			if err := fn.SetMiddleName([]string{v}); err != nil {
				return nil, err
			}
		}
	case []string:
		if len(v) > 0 {
			if err := fn.SetMiddleName(v); err != nil {
				return nil, err
			}
		}
	case []interface{}:
		var strs []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				strs = append(strs, s)
			}
		}
		if len(strs) > 0 {
			if err := fn.SetMiddleName(strs); err != nil {
				return nil, err
			}
		}
	}

	switch v := json.LastName.(type) {
	case string:
		if err := fn.SetLastName(v); err != nil {
			return nil, err
		}
	case map[string]interface{}:
		father, _ := v["father"].(string)
		mother, _ := v["mother"].(string)
		lnd, err := NewLastName(father, mother)
		if err != nil {
			return nil, err
		}
		if err := fn.SetLastName(lnd); err != nil {
			return nil, err
		}
	case LastNameJSON:
		lnd, err := NewLastName(v.Father, v.Mother)
		if err != nil {
			return nil, err
		}
		if err := fn.SetLastName(lnd); err != nil {
			return nil, err
		}
	}

	if json.Suffix != "" {
		if err := fn.SetSuffix(json.Suffix); err != nil {
			return nil, err
		}
	}

	return fn, nil
}

// NewMononym creates a FullName configured as a mononym (single-word name).
// The name is placed in the slot corresponding to typ; all other required
// slots are filled with zero-width space placeholders.
func NewMononym(name string, typ Namon, cfg *Config) (*FullName, error) {
	if cfg == nil {
		cfg = NewConfig(WithMono(true))
	}

	fn := &FullName{
		config:     cfg,
		middleName: make([]*Name, 0),
		isMono:     true,
		monoName:   name,
		monoType:   typ,
	}

	fn.firstName = &FirstName{
		Name: Name{Value: ZeroWidthSpace, Type: FirstType, capsRange: CapsInitial},
	}
	ln, _ := NewLastName(ZeroWidthSpace)
	fn.lastName = ln

	switch typ {
	case FirstType:
		fnd, err := NewFirstName(name)
		if err != nil {
			return nil, err
		}
		fn.firstName = fnd
	case LastType:
		lnd, err := NewLastName(name)
		if err != nil {
			return nil, err
		}
		fn.lastName = lnd
	case MiddleType:
		n, err := NewMiddle(name)
		if err != nil {
			return nil, err
		}
		fn.middleName = []*Name{n}
	case PrefixType:
		n, err := NewPrefix(name)
		if err != nil {
			return nil, err
		}
		fn.prefix = n
	case SuffixType:
		n, err := NewSuffix(name)
		if err != nil {
			return nil, err
		}
		fn.suffix = n
	}

	return fn, nil
}
