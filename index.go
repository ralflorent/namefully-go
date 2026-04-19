package namefully

// NameIndex provides positional indices for name parts in an ordered list.
// A value of -1 indicates the part is absent.
type NameIndex struct {
	// Prefix is the position of the prefix part, or -1 if absent.
	Prefix int
	// FirstName is the position of the first name part.
	FirstName int
	// MiddleName is the position of the middle name part, or -1 if absent.
	MiddleName int
	// LastName is the position of the last name part.
	LastName int
	// Suffix is the position of the suffix part, or -1 if absent.
	Suffix int
}

// BaseIndex returns the default index layout: firstName at 0, lastName at 1,
// with all optional parts absent (-1).
func BaseIndex() NameIndex {
	return NameIndex{
		Prefix:     -1,
		FirstName:  0,
		MiddleName: -1,
		LastName:   1,
		Suffix:     -1,
	}
}

// IndexFor returns the positional indices for name parts based on the given
// order and number of parts (2-5). Counts outside that range fall back to
// BaseIndex.
func IndexFor(order string, count int) NameIndex {
	if order == ByFirstName {
		switch count {
		case 2:
			return NameIndex{-1, 0, -1, 1, -1}
		case 3:
			return NameIndex{-1, 0, 1, 2, -1}
		case 4:
			return NameIndex{0, 1, 2, 3, -1}
		case 5:
			return NameIndex{0, 1, 2, 3, 4}
		default:
			return BaseIndex()
		}
	}

	switch count {
	case 2:
		return NameIndex{-1, 1, -1, 0, -1}
	case 3:
		return NameIndex{-1, 1, 2, 0, -1}
	case 4:
		return NameIndex{0, 2, 3, 1, -1}
	case 5:
		return NameIndex{0, 2, 3, 1, 4}
	default:
		return BaseIndex()
	}
}

// OnlyIndex creates a NameIndex with explicitly specified positions.
func OnlyIndex(prefix, firstName, middleName, lastName, suffix int) NameIndex {
	return NameIndex{
		Prefix:     prefix,
		FirstName:  firstName,
		MiddleName: middleName,
		LastName:   lastName,
		Suffix:     suffix,
	}
}

// ToMap returns a map of namon string key to positional index for every part
// that is present (index >= 0).
func (idx NameIndex) ToMap() map[string]int {
	m := make(map[string]int)
	if idx.Prefix >= 0 {
		m[PrefixType.String()] = idx.Prefix
	}
	if idx.FirstName >= 0 {
		m[FirstType.String()] = idx.FirstName
	}
	if idx.MiddleName >= 0 {
		m[MiddleType.String()] = idx.MiddleName
	}
	if idx.LastName >= 0 {
		m[LastType.String()] = idx.LastName
	}
	if idx.Suffix >= 0 {
		m[SuffixType.String()] = idx.Suffix
	}
	return m
}
