package namefully

import "testing"

func TestTitle_Values(t *testing.T) {
	if TitleUK != "UK" {
		t.Errorf("TitleUK = %q, want %q", TitleUK, "UK")
	}
	if TitleUS != "US" {
		t.Errorf("TitleUS = %q, want %q", TitleUS, "US")
	}
}

func TestSurname_Values(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{SurnameFather, "father"},
		{SurnameMother, "mother"},
		{SurnameHyphenated, "hyphenated"},
		{SurnameAll, "all"},
	}
	for _, tt := range tests {
		if tt.s != tt.want {
			t.Errorf("Surname = %q, want %q", tt.s, tt.want)
		}
	}
}

func TestNameOrder_Values(t *testing.T) {
	if ByFirstName != "firstName" {
		t.Errorf("ByFirstName = %q, want %q", ByFirstName, "firstName")
	}
	if ByLastName != "lastName" {
		t.Errorf("ByLastName = %q, want %q", ByLastName, "lastName")
	}
}

func TestNameType_Values(t *testing.T) {
	tests := []struct {
		nt   string
		want string
	}{
		{TypeFirstName, "firstName"},
		{TypeMiddleName, "middleName"},
		{TypeLastName, "lastName"},
		{TypeBirthName, "birthName"},
	}
	for _, tt := range tests {
		if tt.nt != tt.want {
			t.Errorf("NameType = %q, want %q", tt.nt, tt.want)
		}
	}
}

func TestFlat_Values(t *testing.T) {
	tests := []struct {
		f    string
		want string
	}{
		{FlatFirstName, "firstName"},
		{FlatMiddleName, "middleName"},
		{FlatLastName, "lastName"},
		{FlatFirstMid, "firstMid"},
		{FlatMidLast, "midLast"},
		{FlatAll, "all"},
	}
	for _, tt := range tests {
		if tt.f != tt.want {
			t.Errorf("Flat = %q, want %q", tt.f, tt.want)
		}
	}
}

func TestCapsRange_IotaValues(t *testing.T) {
	if CapsNone != 0 {
		t.Errorf("CapsNone = %d, want 0", CapsNone)
	}
	if CapsInitial != 1 {
		t.Errorf("CapsInitial = %d, want 1", CapsInitial)
	}
	if CapsAll != 2 {
		t.Errorf("CapsAll = %d, want 2", CapsAll)
	}
}
