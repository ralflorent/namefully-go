package namefully

// Version is the current version of the namefully-go library.
const Version = "1.0.0"

// MinParts is the minimum number of name parts required (firstName + lastName).
const MinParts = 2

// MaxParts is the maximum number of name parts allowed
// (prefix + firstName + middleName + lastName + suffix).
const MaxParts = 5

// AllowedFormatTokens contains all characters permitted in name format strings.
const AllowedFormatTokens = " .,_-()[]<>'\"bBfFlLmMnNoOpPsS$"

// ZeroWidthSpace is a Unicode zero-width space character (U+200B) used as
// an internal placeholder for empty name slots in mononyms.
const ZeroWidthSpace = "\u200B"
