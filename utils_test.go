package namefully

import "testing"

func TestCapitalize(t *testing.T) {
	tests := []struct {
		name  string
		input string
		caps  CapsRange
		want  string
	}{
		{"none leaves unchanged", "hello", CapsNone, "hello"},
		{"initial capitalizes first letter", "hello", CapsInitial, "Hello"},
		{"initial lowercases rest", "hELLO", CapsInitial, "Hello"},
		{"all uppercases everything", "hello", CapsAll, "HELLO"},
		{"all on mixed input", "hElLo", CapsAll, "HELLO"},
		{"none on uppercase", "HELLO", CapsNone, "HELLO"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Capitalize(tt.input, tt.caps); got != tt.want {
				t.Errorf("Capitalize(%q, %d) = %q, want %q", tt.input, tt.caps, got, tt.want)
			}
		})
	}
}

func TestCapitalize_EmptyString(t *testing.T) {
	for _, r := range []CapsRange{CapsNone, CapsInitial, CapsAll} {
		if got := Capitalize("", r); got != "" {
			t.Errorf("Capitalize(%q, %d) = %q, want %q", "", r, got, "")
		}
	}
}

func TestCapitalize_Unicode(t *testing.T) {
	tests := []struct {
		name  string
		input string
		caps  CapsRange
		want  string
	}{
		{"initial with accented", "éric", CapsInitial, "Éric"},
		{"all with accented", "éric", CapsAll, "ÉRIC"},
		{"none with accented", "éric", CapsNone, "éric"},
		{"initial with german sharp s", "über", CapsInitial, "Über"},
		{"all with german", "über", CapsAll, "ÜBER"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Capitalize(tt.input, tt.caps); got != tt.want {
				t.Errorf("Capitalize(%q, %d) = %q, want %q", tt.input, tt.caps, got, tt.want)
			}
		})
	}
}

func TestDecapitalize(t *testing.T) {
	tests := []struct {
		name  string
		input string
		caps  CapsRange
		want  string
	}{
		{"none leaves unchanged", "Hello", CapsNone, "Hello"},
		{"initial lowercases first letter", "Hello", CapsInitial, "hello"},
		{"initial preserves rest", "HELLO", CapsInitial, "hELLO"},
		{"all lowercases everything", "HELLO", CapsAll, "hello"},
		{"all on mixed input", "HeLLo", CapsAll, "hello"},
		{"none on lowercase", "hello", CapsNone, "hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Decapitalize(tt.input, tt.caps); got != tt.want {
				t.Errorf("Decapitalize(%q, %d) = %q, want %q", tt.input, tt.caps, got, tt.want)
			}
		})
	}
}

func TestDecapitalize_EmptyString(t *testing.T) {
	for _, r := range []CapsRange{CapsNone, CapsInitial, CapsAll} {
		if got := Decapitalize("", r); got != "" {
			t.Errorf("Decapitalize(%q, %d) = %q, want %q", "", r, got, "")
		}
	}
}

func TestToggleCase(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"basic", "Hello", "hELLO"},
		{"all upper", "HELLO", "hello"},
		{"all lower", "hello", "HELLO"},
		{"mixed", "hElLo", "HeLlO"},
		{"empty", "", ""},
		{"single upper", "A", "a"},
		{"single lower", "a", "A"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToggleCase(tt.input); got != tt.want {
				t.Errorf("ToggleCase(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestToggleCase_NonLetters(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"digits unchanged", "Hello123", "hELLO123"},
		{"spaces unchanged", "Hello World", "hELLO wORLD"},
		{"special chars", "Hi!@#", "hI!@#"},
		{"only digits", "12345", "12345"},
		{"only special", "!@#$%", "!@#$%"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToggleCase(tt.input); got != tt.want {
				t.Errorf("ToggleCase(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestToggleCase_Unicode(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"accented", "Éric", "éRIC"},
		{"german", "Über", "üBER"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToggleCase(tt.input); got != tt.want {
				t.Errorf("ToggleCase(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
