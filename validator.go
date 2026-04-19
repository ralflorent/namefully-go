package namefully

import (
	"fmt"
	"regexp"
	"strings"
)

var basePattern = `[a-zA-Z\x{00C0}-\x{00D6}\x{00D8}-\x{00f6}\x{00f8}-\x{00ff}\x{0400}-\x{04FF}\x{0386}-\x{03C9}\x{0391}-\x{03CE}]`

var namonRegex = regexp.MustCompile(`^` + basePattern + `+(([' -]` + basePattern + `)?` + basePattern + `*)*$`)

func validateNamon(value string) error {
	if !namonRegex.MatchString(value) {
		return NewValidationError(value, "namon", "invalid name content")
	}
	return nil
}

func validateStringSlice(values []string, index NameIndex) error {
	n := len(values)
	if n == 0 || n < MinParts || n > MaxParts {
		return NewInputError(
			strings.Join(values, " "),
			fmt.Sprintf("expecting a list of %d-%d elements", MinParts, MaxParts),
		)
	}
	if err := validateNamon(values[index.FirstName]); err != nil {
		return err
	}
	if err := validateNamon(values[index.LastName]); err != nil {
		return err
	}
	if n >= 3 {
		if err := validateNamon(values[index.MiddleName]); err != nil {
			return err
		}
	}
	if n >= 4 {
		if err := validateNamon(values[index.Prefix]); err != nil {
			return err
		}
	}
	if n == 5 {
		if err := validateNamon(values[index.Suffix]); err != nil {
			return err
		}
	}
	return nil
}

func validateStringSliceIndex(values []string) error {
	if len(values) == 0 || len(values) < MinParts || len(values) > MaxParts {
		return NewInputError(
			strings.Join(values, " "),
			fmt.Sprintf("expecting a list of %d-%d elements", MinParts, MaxParts),
		)
	}
	return nil
}

func validateNameSlice(names []Name) error {
	if len(names) < MinParts {
		return NewInputError(
			namesToString(names),
			fmt.Sprintf("expecting at least %d elements", MinParts),
		)
	}
	hasFirst := false
	hasLast := false
	for _, n := range names {
		if n.Type == FirstType {
			hasFirst = true
		}
		if n.Type == LastType {
			hasLast = true
		}
	}
	if !hasFirst || !hasLast {
		return NewInputError(namesToString(names), "both first and last names are required")
	}
	return nil
}

func namesToString(names []Name) string {
	parts := make([]string, len(names))
	for i, n := range names {
		parts[i] = n.Value
	}
	return strings.Join(parts, " ")
}

func validateNamaKeys(nama map[Namon]string) error {
	if len(nama) == 0 {
		return NewInputError("<undefined>", "map must not be empty")
	}
	if len(nama) < MinParts || len(nama) > MaxParts {
		return NewInputError(
			namaValues(nama),
			fmt.Sprintf("expecting %d-%d fields", MinParts, MaxParts),
		)
	}
	if _, ok := nama[FirstType]; !ok {
		return NewInputError(namaValues(nama), "\"firstName\" is a required key")
	}
	if _, ok := nama[LastType]; !ok {
		return NewInputError(namaValues(nama), "\"lastName\" is a required key")
	}
	return nil
}

func validateNama(nama map[Namon]string) error {
	if err := validateNamaKeys(nama); err != nil {
		return err
	}
	if err := validateNamon(nama[FirstType]); err != nil {
		return err
	}
	if err := validateNamon(nama[LastType]); err != nil {
		return err
	}
	if v, ok := nama[PrefixType]; ok {
		if err := validateNamon(v); err != nil {
			return err
		}
	}
	if v, ok := nama[SuffixType]; ok {
		if err := validateNamon(v); err != nil {
			return err
		}
	}
	return nil
}

func namaValues(nama map[Namon]string) string {
	parts := make([]string, 0, len(nama))
	for _, v := range nama {
		parts = append(parts, v)
	}
	return strings.Join(parts, " ")
}
