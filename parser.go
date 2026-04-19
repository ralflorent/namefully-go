package namefully

import (
	"fmt"
	"strings"
)

// Parser is the interface for custom name parsers.
type Parser interface {
	Parse(cfg *Config) (*FullName, error)
}

// stringParser splits a raw string on the configured separator token and
// delegates to arrayStringParser.
type stringParser struct {
	raw string
}

func (p *stringParser) Parse(cfg *Config) (*FullName, error) {
	if cfg == nil {
		cfg = NewConfig()
	}
	names := strings.Split(p.raw, cfg.Separator.Token)
	return (&arrayStringParser{raw: names}).Parse(cfg)
}

// arrayStringParser maps a string slice to name parts using positional indices.
type arrayStringParser struct {
	raw []string
}

func (p *arrayStringParser) Parse(cfg *Config) (*FullName, error) {
	if cfg == nil {
		cfg = NewConfig()
	}

	if len(p.raw) == 1 && cfg.Mono {
		return (&monoParser{raw: p.raw[0]}).Parse(cfg)
	}

	raw := make([]string, len(p.raw))
	for i, n := range p.raw {
		raw[i] = strings.TrimSpace(n)
	}

	index := IndexFor(cfg.OrderedBy, len(raw))

	if cfg.Bypass {
		if err := validateStringSliceIndex(raw); err != nil {
			return nil, err
		}
	} else {
		if err := validateStringSlice(raw, index); err != nil {
			return nil, err
		}
	}

	fn := NewFullName(cfg)

	fnd, err := NewFirstName(raw[index.FirstName])
	if err != nil {
		return nil, err
	}
	if err := fn.SetFirstName(fnd); err != nil {
		return nil, err
	}

	lnd, err := NewLastName(raw[index.LastName])
	if err != nil {
		return nil, err
	}
	if err := fn.SetLastName(lnd); err != nil {
		return nil, err
	}

	if len(raw) >= 3 {
		midParts := strings.Split(raw[index.MiddleName], cfg.Separator.Token)
		if err := fn.SetMiddleName(midParts); err != nil {
			return nil, err
		}
	}
	if len(raw) >= 4 {
		if err := fn.SetPrefix(raw[index.Prefix]); err != nil {
			return nil, err
		}
	}
	if len(raw) == 5 {
		if err := fn.SetSuffix(raw[index.Suffix]); err != nil {
			return nil, err
		}
	}

	return fn, nil
}

// namaParser parses a JsonName into a FullName, validating the key/value map.
type namaParser struct {
	raw JsonName
}

func (p *namaParser) Parse(cfg *Config) (*FullName, error) {
	if cfg == nil {
		cfg = NewConfig()
	}

	nama := make(map[Namon]string)
	for key, val := range jsonNameToMap(p.raw) {
		n, ok := CastNamon(key)
		if !ok {
			return nil, NewInputError(key, fmt.Sprintf("unsupported key %q", key))
		}
		nama[n] = val
	}

	if cfg.Bypass {
		if err := validateNamaKeys(nama); err != nil {
			return nil, err
		}
	} else {
		if err := validateNama(nama); err != nil {
			return nil, err
		}
	}

	return ParseFullName(p.raw, cfg)
}

func jsonNameToMap(j JsonName) map[string]string {
	m := make(map[string]string)
	if j.Prefix != "" {
		m["prefix"] = j.Prefix
	}
	if j.Suffix != "" {
		m["suffix"] = j.Suffix
	}

	switch v := j.FirstName.(type) {
	case string:
		m["firstName"] = v
	case FirstNameJSON:
		m["firstName"] = v.Value
	case map[string]interface{}:
		if val, ok := v["value"].(string); ok {
			m["firstName"] = val
		}
	}

	switch v := j.MiddleName.(type) {
	case string:
		if v != "" {
			m["middleName"] = v
		}
	case []string:
		if len(v) > 0 {
			m["middleName"] = strings.Join(v, " ")
		}
	case []interface{}:
		var parts []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				parts = append(parts, s)
			}
		}
		if len(parts) > 0 {
			m["middleName"] = strings.Join(parts, " ")
		}
	}

	switch v := j.LastName.(type) {
	case string:
		m["lastName"] = v
	case LastNameJSON:
		m["lastName"] = v.Father
	case map[string]interface{}:
		if val, ok := v["father"].(string); ok {
			m["lastName"] = val
		}
	}

	return m
}

// arrayNameParser maps a typed Name slice to FullName parts by Namon type.
type arrayNameParser struct {
	raw []Name
}

func (p *arrayNameParser) Parse(cfg *Config) (*FullName, error) {
	if cfg == nil {
		cfg = NewConfig()
	}

	if len(p.raw) == 1 && cfg.Mono {
		return (&monoParser{raw: p.raw[0]}).Parse(cfg)
	}

	if err := validateNameSlice(p.raw); err != nil {
		return nil, err
	}

	fn := NewFullName(cfg)
	for i := range p.raw {
		name := p.raw[i]
		switch {
		case name.IsPrefix():
			if err := fn.SetPrefix(&name); err != nil {
				return nil, err
			}
		case name.IsSuffix():
			if err := fn.SetSuffix(&name); err != nil {
				return nil, err
			}
		case name.IsFirstName():
			fnd, err := NewFirstName(name.Value)
			if err != nil {
				return nil, err
			}
			if err := fn.SetFirstName(fnd); err != nil {
				return nil, err
			}
		case name.IsMiddleName():
			fn.middleName = append(fn.middleName, &Name{Value: name.Value, Type: MiddleType, capsRange: CapsInitial})
		case name.IsLastName():
			lnd, err := NewLastName(name.Value)
			if err != nil {
				return nil, err
			}
			lnd.Format = cfg.Surname
			if err := fn.SetLastName(lnd); err != nil {
				return nil, err
			}
		}
	}
	return fn, nil
}

// monoParser parses a single value (string, Name, or *Name) as a mononym.
type monoParser struct {
	raw interface{}
}

func (p *monoParser) Parse(cfg *Config) (*FullName, error) {
	if cfg == nil {
		cfg = NewConfig(WithMono(true))
	}

	var nameStr string
	typ := FirstType

	switch v := p.raw.(type) {
	case string:
		nameStr = strings.TrimSpace(v)
	case Name:
		nameStr = v.Value
		typ = v.Type
	case *Name:
		nameStr = v.Value
		typ = v.Type
	default:
		return nil, NewInputError(fmt.Sprintf("%v", p.raw), "expected string or Name for mononym")
	}

	if !cfg.Bypass {
		if err := validateNamon(nameStr); err != nil {
			return nil, err
		}
	}

	return NewMononym(nameStr, typ, cfg)
}

// BuildParser creates a Parser from free-form text, optionally guided by a
// NameIndex. Without an index, the text is split on whitespace and mapped
// positionally.
func BuildParser(text string, index ...NameIndex) (Parser, error) {
	parts := strings.Fields(strings.TrimSpace(text))
	length := len(parts)

	if len(index) > 0 {
		idx := index[0]
		idxMap := idx.ToMap()
		names := make([]Name, 0, len(idxMap))
		for key, position := range idxMap {
			if position >= 0 && position < length {
				namon, ok := NamonFromString(key)
				if !ok {
					continue
				}
				names = append(names, Name{Value: parts[position], Type: namon, capsRange: CapsInitial})
			}
		}
		return &arrayNameParser{raw: names}, nil
	}

	if length < 2 {
		return nil, NewInputError(text, "expecting at least 2 name parts")
	}
	if length == 2 || length == 3 {
		return &stringParser{raw: text}, nil
	}

	last := parts[length-1]
	first := parts[0]
	middles := strings.Join(parts[1:length-1], " ")
	return &arrayStringParser{raw: []string{first, middles, last}}, nil
}
