package namefully

// Title constants control prefix abbreviation style.
// US style adds a period after the prefix (e.g., "Mr."), UK style does not (e.g., "Mr").
const (
	TitleUK = "UK"
	TitleUS = "US"
)

// Surname constants control how compound last names are formatted.
const (
	SurnameFather     = "father"
	SurnameMother     = "mother"
	SurnameHyphenated = "hyphenated"
	SurnameAll        = "all"
)

// NameOrder constants determine the order of appearance of name parts.
const (
	ByFirstName = "firstName"
	ByLastName  = "lastName"
)

// NameType constants categorize a name part.
const (
	TypeFirstName  = "firstName"
	TypeMiddleName = "middleName"
	TypeLastName   = "lastName"
	TypeBirthName  = "birthName"
)

// Flat constants indicate which parts to abbreviate when flattening a full name.
const (
	FlatFirstName  = "firstName"
	FlatMiddleName = "middleName"
	FlatLastName   = "lastName"
	FlatFirstMid   = "firstMid"
	FlatMidLast    = "midLast"
	FlatAll        = "all"
)

// CapsRange determines the scope of capitalization applied to a name.
type CapsRange int

const (
	CapsNone    CapsRange = iota // No capitalization
	CapsInitial                  // First letter only
	CapsAll                      // All letters
)
