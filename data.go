package namefully

import "encoding/json"

// SerializedName is the JSON-serializable representation of a Namefully instance.
type SerializedName struct {
	// Names holds the name components.
	Names JsonName `json:"names"`
	// Config holds the configuration that was active when serialized.
	Config SerializedConfig `json:"config"`
}

// SerializedConfig is the JSON-serializable representation of a Config.
type SerializedConfig struct {
	// Name is the configuration label.
	Name string `json:"name"`
	// OrderedBy is the name ordering ("firstName" or "lastName").
	OrderedBy string `json:"orderedBy"`
	// Separator is the token string used to split name parts.
	Separator string `json:"separator"`
	// Title is the prefix style ("UK" or "US").
	Title string `json:"title"`
	// Ending indicates whether a comma precedes the suffix.
	Ending bool `json:"ending"`
	// Bypass indicates whether validation was skipped.
	Bypass bool `json:"bypass"`
	// Surname is the compound surname format.
	Surname string `json:"surname"`
	// Mono indicates whether the name is a mononym.
	Mono bool `json:"mono"`
}

// Serialize converts a Namefully instance into a SerializedName.
func (n *Namefully) Serialize() SerializedName {
	cfg := n.Config()
	fn := n.fullName.FirstNamePart()
	ln := n.fullName.LastNamePart()

	var firstName interface{}
	if fn != nil {
		if fn.HasMore() {
			firstName = FirstNameJSON{Value: fn.Value, More: fn.More}
		} else {
			firstName = fn.Value
		}
	}

	var middleName interface{}
	if n.HasMiddle() {
		mn := n.MiddleName()
		if len(mn) == 1 {
			middleName = mn[0]
		} else {
			middleName = mn
		}
	}

	var lastName interface{}
	if ln != nil {
		if ln.HasMother() {
			lastName = LastNameJSON{Father: ln.Father(), Mother: ln.Mother}
		} else {
			lastName = ln.Value
		}
	}

	return SerializedName{
		Names: JsonName{
			Prefix:     n.Prefix(),
			FirstName:  firstName,
			MiddleName: middleName,
			LastName:   lastName,
			Suffix:     n.SuffixStr(),
		},
		Config: SerializedConfig{
			Name:      cfg.Name,
			OrderedBy: cfg.OrderedBy,
			Separator: cfg.Separator.Token,
			Title:     cfg.Title,
			Ending:    cfg.Ending,
			Bypass:    cfg.Bypass,
			Surname:   cfg.Surname,
			Mono:      cfg.Mono,
		},
	}
}

// SerializeJSON converts a Namefully instance into a JSON byte slice.
func (n *Namefully) SerializeJSON() ([]byte, error) {
	return json.Marshal(n.Serialize())
}

// Deserialize reconstructs a Namefully instance from a SerializedName.
func Deserialize(data SerializedName) (*Namefully, error) {
	builder := NewBuilder()
	names := data.Names

	if names.Prefix != "" {
		n, err := NewPrefix(names.Prefix)
		if err != nil {
			return nil, err
		}
		builder.Add(*n)
	}

	if names.Suffix != "" {
		n, err := NewSuffix(names.Suffix)
		if err != nil {
			return nil, err
		}
		builder.Add(*n)
	}

	switch v := names.MiddleName.(type) {
	case string:
		if v != "" {
			n, err := NewMiddle(v)
			if err != nil {
				return nil, err
			}
			builder.Add(*n)
		}
	case []string:
		for _, m := range v {
			n, err := NewMiddle(m)
			if err != nil {
				return nil, err
			}
			builder.Add(*n)
		}
	case []interface{}:
		for _, item := range v {
			if s, ok := item.(string); ok && s != "" {
				n, err := NewMiddle(s)
				if err != nil {
					return nil, err
				}
				builder.Add(*n)
			}
		}
	}

	switch v := names.FirstName.(type) {
	case string:
		n, err := NewFirst(v)
		if err != nil {
			return nil, err
		}
		builder.Add(*n)
	case map[string]interface{}:
		value, _ := v["value"].(string)
		n, err := NewFirst(value)
		if err != nil {
			return nil, err
		}
		builder.Add(*n)
	case FirstNameJSON:
		n, err := NewFirst(v.Value)
		if err != nil {
			return nil, err
		}
		builder.Add(*n)
	}

	switch v := names.LastName.(type) {
	case string:
		n, err := NewLast(v)
		if err != nil {
			return nil, err
		}
		builder.Add(*n)
	case map[string]interface{}:
		father, _ := v["father"].(string)
		n, err := NewLast(father)
		if err != nil {
			return nil, err
		}
		builder.Add(*n)
	case LastNameJSON:
		n, err := NewLast(v.Father)
		if err != nil {
			return nil, err
		}
		builder.Add(*n)
	}

	cfg := data.Config
	var opts []Option
	if cfg.OrderedBy != "" {
		opts = append(opts, WithOrder(cfg.OrderedBy))
	}
	if sep, ok := CastSeparator(cfg.Separator); ok {
		opts = append(opts, WithSeparator(sep))
	}
	if cfg.Title == "US" {
		opts = append(opts, WithTitle(TitleUS))
	}
	opts = append(opts, WithEnding(cfg.Ending))
	opts = append(opts, WithBypass(cfg.Bypass))
	if cfg.Surname != "" {
		opts = append(opts, WithSurname(cfg.Surname))
	}
	opts = append(opts, WithMono(cfg.Mono))

	return builder.Build(opts...)
}

// DeserializeJSON reconstructs a Namefully instance from a JSON byte slice.
func DeserializeJSON(data []byte) (*Namefully, error) {
	var serialized SerializedName
	if err := json.Unmarshal(data, &serialized); err != nil {
		return nil, NewUnknownError(string(data), "could not deserialize data", err)
	}
	return Deserialize(serialized)
}
