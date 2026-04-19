package namefully

import (
	"reflect"
	"testing"
)

// ---------------------------------------------------------------------------
// Name
// ---------------------------------------------------------------------------

func TestNewName(t *testing.T) {
	n, err := NewName("John", FirstType)
	if err != nil {
		t.Fatalf("NewName returned unexpected error: %v", err)
	}
	if n.Value != "John" {
		t.Errorf("Value = %q, want %q", n.Value, "John")
	}
	if n.Type != FirstType {
		t.Errorf("Type = %v, want %v", n.Type, FirstType)
	}
}

func TestNewName_EmptyString(t *testing.T) {
	for _, val := range []string{"", "  ", "	"} {
		n, err := NewName(val, FirstType)
		if err == nil {
			t.Errorf("NewName(%q) = %v, want error", val, n)
		}
	}
}

func TestNewPrefix(t *testing.T) {
	n, err := NewPrefix("Mr")
	if err != nil {
		t.Fatal(err)
	}
	if n.Type != PrefixType {
		t.Errorf("Type = %v, want PrefixType", n.Type)
	}
	if n.Value != "Mr" {
		t.Errorf("Value = %q, want %q", n.Value, "Mr")
	}
}

func TestNewFirst(t *testing.T) {
	n, err := NewFirst("Jane")
	if err != nil {
		t.Fatal(err)
	}
	if n.Type != FirstType {
		t.Errorf("Type = %v, want FirstType", n.Type)
	}
}

func TestNewMiddle(t *testing.T) {
	n, err := NewMiddle("Marie")
	if err != nil {
		t.Fatal(err)
	}
	if n.Type != MiddleType {
		t.Errorf("Type = %v, want MiddleType", n.Type)
	}
}

func TestNewLast(t *testing.T) {
	n, err := NewLast("Doe")
	if err != nil {
		t.Fatal(err)
	}
	if n.Type != LastType {
		t.Errorf("Type = %v, want LastType", n.Type)
	}
}

func TestNewSuffix(t *testing.T) {
	n, err := NewSuffix("Jr")
	if err != nil {
		t.Fatal(err)
	}
	if n.Type != SuffixType {
		t.Errorf("Type = %v, want SuffixType", n.Type)
	}
}

func TestName_String(t *testing.T) {
	n, _ := NewName("Alice", FirstType)
	if got := n.String(); got != "Alice" {
		t.Errorf("String() = %q, want %q", got, "Alice")
	}
}

func TestName_Len(t *testing.T) {
	n, _ := NewName("Bob", FirstType)
	if got := n.Len(); got != 3 {
		t.Errorf("Len() = %d, want 3", got)
	}
}

func TestName_TypeChecks(t *testing.T) {
	tests := []struct {
		typ      Namon
		isPrefix bool
		isFirst  bool
		isMiddle bool
		isLast   bool
		isSuffix bool
	}{
		{PrefixType, true, false, false, false, false},
		{FirstType, false, true, false, false, false},
		{MiddleType, false, false, true, false, false},
		{LastType, false, false, false, true, false},
		{SuffixType, false, false, false, false, true},
	}
	for _, tt := range tests {
		n, _ := NewName("X", tt.typ)
		if n.IsPrefix() != tt.isPrefix {
			t.Errorf("Type %v: IsPrefix() = %v, want %v", tt.typ, n.IsPrefix(), tt.isPrefix)
		}
		if n.IsFirstName() != tt.isFirst {
			t.Errorf("Type %v: IsFirstName() = %v, want %v", tt.typ, n.IsFirstName(), tt.isFirst)
		}
		if n.IsMiddleName() != tt.isMiddle {
			t.Errorf("Type %v: IsMiddleName() = %v, want %v", tt.typ, n.IsMiddleName(), tt.isMiddle)
		}
		if n.IsLastName() != tt.isLast {
			t.Errorf("Type %v: IsLastName() = %v, want %v", tt.typ, n.IsLastName(), tt.isLast)
		}
		if n.IsSuffix() != tt.isSuffix {
			t.Errorf("Type %v: IsSuffix() = %v, want %v", tt.typ, n.IsSuffix(), tt.isSuffix)
		}
	}
}

func TestName_Initials(t *testing.T) {
	n, _ := NewName("John", FirstType)
	got := n.Initials()
	want := []string{"J"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Initials() = %v, want %v", got, want)
	}
}

func TestName_Initials_Unicode(t *testing.T) {
	n, _ := NewName("José", FirstType)
	got := n.Initials()
	want := []string{"J"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Initials() = %v, want %v", got, want)
	}
}

func TestName_Equal(t *testing.T) {
	a, _ := NewName("John", FirstType)
	b, _ := NewName("John", FirstType)
	if !a.Equal(b) {
		t.Error("Equal() = false for identical names")
	}
}

func TestName_Equal_DifferentValue(t *testing.T) {
	a, _ := NewName("John", FirstType)
	b, _ := NewName("Jane", FirstType)
	if a.Equal(b) {
		t.Error("Equal() = true for different values")
	}
}

func TestName_Equal_DifferentType(t *testing.T) {
	a, _ := NewName("John", FirstType)
	b, _ := NewName("John", LastType)
	if a.Equal(b) {
		t.Error("Equal() = true for different types")
	}
}

func TestName_Equal_Nil(t *testing.T) {
	a, _ := NewName("John", FirstType)
	if a.Equal(nil) {
		t.Error("Equal(nil) = true")
	}
}

func TestName_Caps(t *testing.T) {
	tests := []struct {
		name string
		cr   CapsRange
		want string
	}{
		{"john", CapsInitial, "John"},
		{"john", CapsAll, "JOHN"},
		{"john", CapsNone, "john"},
	}
	for _, tt := range tests {
		n, _ := NewName(tt.name, FirstType)
		n.Caps(tt.cr)
		if n.Value != tt.want {
			t.Errorf("Caps(%v) on %q = %q, want %q", tt.cr, tt.name, n.Value, tt.want)
		}
	}
}

func TestName_Caps_DefaultRange(t *testing.T) {
	n, _ := NewName("john", FirstType)
	n.Caps() // uses default CapsInitial
	if n.Value != "John" {
		t.Errorf("Caps() default = %q, want %q", n.Value, "John")
	}
}

func TestName_Decaps(t *testing.T) {
	tests := []struct {
		name string
		cr   CapsRange
		want string
	}{
		{"JOHN", CapsInitial, "jOHN"},
		{"JOHN", CapsAll, "john"},
		{"JOHN", CapsNone, "JOHN"},
	}
	for _, tt := range tests {
		n, _ := NewName(tt.name, FirstType)
		n.Decaps(tt.cr)
		if n.Value != tt.want {
			t.Errorf("Decaps(%v) on %q = %q, want %q", tt.cr, tt.name, n.Value, tt.want)
		}
	}
}

func TestName_Decaps_DefaultRange(t *testing.T) {
	n, _ := NewName("JOHN", FirstType)
	n.Decaps() // uses default CapsInitial
	if n.Value != "jOHN" {
		t.Errorf("Decaps() default = %q, want %q", n.Value, "jOHN")
	}
}

// ---------------------------------------------------------------------------
// FirstName
// ---------------------------------------------------------------------------

func TestNewFirstName(t *testing.T) {
	fn, err := NewFirstName("John")
	if err != nil {
		t.Fatal(err)
	}
	if fn.Value != "John" {
		t.Errorf("Value = %q, want %q", fn.Value, "John")
	}
	if fn.Type != FirstType {
		t.Errorf("Type = %v, want FirstType", fn.Type)
	}
}

func TestNewFirstName_WithMore(t *testing.T) {
	fn, err := NewFirstName("John", "Paul", "George")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fn.More, []string{"Paul", "George"}) {
		t.Errorf("More = %v, want [Paul George]", fn.More)
	}
}

func TestNewFirstName_EmptyValue(t *testing.T) {
	_, err := NewFirstName("")
	if err == nil {
		t.Error("expected error for empty first name")
	}
}

func TestNewFirstName_EmptyMore(t *testing.T) {
	_, err := NewFirstName("John", "")
	if err == nil {
		t.Error("expected error for empty More part")
	}
}

func TestFirstName_HasMore(t *testing.T) {
	noMore, _ := NewFirstName("John")
	if noMore.HasMore() {
		t.Error("HasMore() = true, want false")
	}

	withMore, _ := NewFirstName("John", "Paul")
	if !withMore.HasMore() {
		t.Error("HasMore() = false, want true")
	}
}

func TestFirstName_AsNames(t *testing.T) {
	fn, _ := NewFirstName("John", "Paul")
	names := fn.AsNames()
	if len(names) != 2 {
		t.Fatalf("AsNames() returned %d names, want 2", len(names))
	}
	if names[0].Value != "John" || names[0].Type != FirstType {
		t.Errorf("names[0] = {%q, %v}, want {John, FirstType}", names[0].Value, names[0].Type)
	}
	if names[1].Value != "Paul" || names[1].Type != FirstType {
		t.Errorf("names[1] = {%q, %v}, want {Paul, FirstType}", names[1].Value, names[1].Type)
	}
}

func TestFirstName_AsNames_NoMore(t *testing.T) {
	fn, _ := NewFirstName("John")
	names := fn.AsNames()
	if len(names) != 1 {
		t.Fatalf("AsNames() returned %d names, want 1", len(names))
	}
}

func TestFirstName_String(t *testing.T) {
	fn, _ := NewFirstName("John", "Paul")
	if got := fn.String(); got != "John" {
		t.Errorf("String() = %q, want %q", got, "John")
	}
}

func TestFirstName_StringWith(t *testing.T) {
	fn, _ := NewFirstName("John", "Paul")
	if got := fn.StringWith(false); got != "John" {
		t.Errorf("StringWith(false) = %q, want %q", got, "John")
	}
	if got := fn.StringWith(true); got != "John Paul" {
		t.Errorf("StringWith(true) = %q, want %q", got, "John Paul")
	}
}

func TestFirstName_StringWith_NoMore(t *testing.T) {
	fn, _ := NewFirstName("John")
	if got := fn.StringWith(true); got != "John" {
		t.Errorf("StringWith(true) without more = %q, want %q", got, "John")
	}
}

func TestFirstName_Initials(t *testing.T) {
	fn, _ := NewFirstName("John", "Paul")
	got := fn.Initials()
	want := []string{"J"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Initials() = %v, want %v", got, want)
	}
}

func TestFirstName_Initials_WithMore(t *testing.T) {
	fn, _ := NewFirstName("John", "Paul", "George")
	got := fn.Initials(true)
	want := []string{"J", "P", "G"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Initials(true) = %v, want %v", got, want)
	}
}

func TestFirstName_Initials_WithMoreFalse(t *testing.T) {
	fn, _ := NewFirstName("John", "Paul")
	got := fn.Initials(false)
	want := []string{"J"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Initials(false) = %v, want %v", got, want)
	}
}

func TestFirstName_Caps(t *testing.T) {
	fn, _ := NewFirstName("john", "paul")
	fn.Caps(CapsAll)
	if fn.Value != "JOHN" {
		t.Errorf("Caps: Value = %q, want %q", fn.Value, "JOHN")
	}
	if fn.More[0] != "PAUL" {
		t.Errorf("Caps: More[0] = %q, want %q", fn.More[0], "PAUL")
	}
}

func TestFirstName_Caps_Initial(t *testing.T) {
	fn, _ := NewFirstName("john", "paul")
	fn.Caps(CapsInitial)
	if fn.Value != "John" {
		t.Errorf("Caps(CapsInitial): Value = %q, want %q", fn.Value, "John")
	}
	if fn.More[0] != "Paul" {
		t.Errorf("Caps(CapsInitial): More[0] = %q, want %q", fn.More[0], "Paul")
	}
}

func TestFirstName_Decaps(t *testing.T) {
	fn, _ := NewFirstName("JOHN", "PAUL")
	fn.Decaps(CapsAll)
	if fn.Value != "john" {
		t.Errorf("Decaps: Value = %q, want %q", fn.Value, "john")
	}
	if fn.More[0] != "paul" {
		t.Errorf("Decaps: More[0] = %q, want %q", fn.More[0], "paul")
	}
}

func TestFirstName_Decaps_Initial(t *testing.T) {
	fn, _ := NewFirstName("JOHN", "PAUL")
	fn.Decaps(CapsInitial)
	if fn.Value != "jOHN" {
		t.Errorf("Decaps(CapsInitial): Value = %q, want %q", fn.Value, "jOHN")
	}
	if fn.More[0] != "pAUL" {
		t.Errorf("Decaps(CapsInitial): More[0] = %q, want %q", fn.More[0], "pAUL")
	}
}

func TestFirstName_Len(t *testing.T) {
	fn, _ := NewFirstName("John", "Paul")
	if got := fn.Len(); got != 8 {
		t.Errorf("Len() = %d, want 8", got)
	}
}

func TestFirstName_Len_NoMore(t *testing.T) {
	fn, _ := NewFirstName("John")
	if got := fn.Len(); got != 4 {
		t.Errorf("Len() = %d, want 4", got)
	}
}

// ---------------------------------------------------------------------------
// LastName
// ---------------------------------------------------------------------------

func TestNewLastName_FatherOnly(t *testing.T) {
	ln, err := NewLastName("Smith")
	if err != nil {
		t.Fatal(err)
	}
	if ln.Value != "Smith" {
		t.Errorf("Value = %q, want %q", ln.Value, "Smith")
	}
	if ln.Type != LastType {
		t.Errorf("Type = %v, want LastType", ln.Type)
	}
	if ln.Mother != "" {
		t.Errorf("Mother = %q, want empty", ln.Mother)
	}
	if ln.Format != SurnameFather {
		t.Errorf("Format = %v, want SurnameFather", ln.Format)
	}
}

func TestNewLastName_WithMother(t *testing.T) {
	ln, err := NewLastName("Smith", "Jones")
	if err != nil {
		t.Fatal(err)
	}
	if ln.Mother != "Jones" {
		t.Errorf("Mother = %q, want %q", ln.Mother, "Jones")
	}
}

func TestNewLastName_EmptyFather(t *testing.T) {
	_, err := NewLastName("")
	if err == nil {
		t.Error("expected error for empty father")
	}
}

func TestNewLastNameWithFormat(t *testing.T) {
	ln, err := NewLastNameWithFormat("Garcia", "Lopez", SurnameHyphenated)
	if err != nil {
		t.Fatal(err)
	}
	if ln.Value != "Garcia" {
		t.Errorf("Value = %q, want %q", ln.Value, "Garcia")
	}
	if ln.Mother != "Lopez" {
		t.Errorf("Mother = %q, want %q", ln.Mother, "Lopez")
	}
	if ln.Format != SurnameHyphenated {
		t.Errorf("Format = %v, want SurnameHyphenated", ln.Format)
	}
}

func TestNewLastNameWithFormat_EmptyFather(t *testing.T) {
	_, err := NewLastNameWithFormat("", "Lopez", SurnameAll)
	if err == nil {
		t.Error("expected error for empty father")
	}
}

func TestLastName_Father(t *testing.T) {
	ln, _ := NewLastName("Smith")
	if got := ln.Father(); got != "Smith" {
		t.Errorf("Father() = %q, want %q", got, "Smith")
	}
}

func TestLastName_HasMother(t *testing.T) {
	noMother, _ := NewLastName("Smith")
	if noMother.HasMother() {
		t.Error("HasMother() = true, want false")
	}

	withMother, _ := NewLastName("Smith", "Jones")
	if !withMother.HasMother() {
		t.Error("HasMother() = false, want true")
	}
}

func TestLastName_AsNames_FatherOnly(t *testing.T) {
	ln, _ := NewLastName("Smith")
	names := ln.AsNames()
	if len(names) != 1 {
		t.Fatalf("AsNames() returned %d, want 1", len(names))
	}
	if names[0].Value != "Smith" || names[0].Type != LastType {
		t.Errorf("names[0] = {%q, %v}, want {Smith, LastType}", names[0].Value, names[0].Type)
	}
}

func TestLastName_AsNames_WithMother(t *testing.T) {
	ln, _ := NewLastName("Smith", "Jones")
	names := ln.AsNames()
	if len(names) != 2 {
		t.Fatalf("AsNames() returned %d, want 2", len(names))
	}
	if names[1].Value != "Jones" {
		t.Errorf("names[1].Value = %q, want %q", names[1].Value, "Jones")
	}
}

func TestLastName_StringWith(t *testing.T) {
	ln, _ := NewLastName("Smith", "Jones")
	tests := []struct {
		format string
		want   string
	}{
		{SurnameFather, "Smith"},
		{SurnameMother, "Jones"},
		{SurnameHyphenated, "Smith-Jones"},
		{SurnameAll, "Smith Jones"},
	}
	for _, tt := range tests {
		if got := ln.StringWith(tt.format); got != tt.want {
			t.Errorf("StringWith(%v) = %q, want %q", tt.format, got, tt.want)
		}
	}
}

func TestLastName_StringWith_NoMother(t *testing.T) {
	ln, _ := NewLastName("Smith")
	tests := []struct {
		format string
		want   string
	}{
		{SurnameFather, "Smith"},
		{SurnameMother, ""},
		{SurnameHyphenated, "Smith"},
		{SurnameAll, "Smith"},
	}
	for _, tt := range tests {
		if got := ln.StringWith(tt.format); got != tt.want {
			t.Errorf("StringWith(%v) no mother = %q, want %q", tt.format, got, tt.want)
		}
	}
}

func TestLastName_String_UsesFormat(t *testing.T) {
	ln, _ := NewLastNameWithFormat("Smith", "Jones", SurnameHyphenated)
	if got := ln.String(); got != "Smith-Jones" {
		t.Errorf("String() = %q, want %q", got, "Smith-Jones")
	}
}

func TestLastName_InitialsWith(t *testing.T) {
	ln, _ := NewLastName("Smith", "Jones")
	tests := []struct {
		format string
		want   []string
	}{
		{SurnameFather, []string{"S"}},
		{SurnameMother, []string{"J"}},
		{SurnameHyphenated, []string{"S", "J"}},
		{SurnameAll, []string{"S", "J"}},
	}
	for _, tt := range tests {
		got := ln.InitialsWith(tt.format)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("InitialsWith(%v) = %v, want %v", tt.format, got, tt.want)
		}
	}
}

func TestLastName_InitialsWith_NoMother(t *testing.T) {
	ln, _ := NewLastName("Smith")
	if got := ln.InitialsWith(SurnameMother); got != nil {
		t.Errorf("InitialsWith(SurnameMother) no mother = %v, want nil", got)
	}
	if got := ln.InitialsWith(SurnameFather); !reflect.DeepEqual(got, []string{"S"}) {
		t.Errorf("InitialsWith(SurnameFather) = %v, want [S]", got)
	}
	if got := ln.InitialsWith(SurnameHyphenated); !reflect.DeepEqual(got, []string{"S"}) {
		t.Errorf("InitialsWith(SurnameHyphenated) no mother = %v, want [S]", got)
	}
}

func TestLastName_Caps(t *testing.T) {
	ln, _ := NewLastName("smith", "jones")
	ln.Caps(CapsAll)
	if ln.Value != "SMITH" {
		t.Errorf("Caps: Value = %q, want %q", ln.Value, "SMITH")
	}
	if ln.Mother != "JONES" {
		t.Errorf("Caps: Mother = %q, want %q", ln.Mother, "JONES")
	}
}

func TestLastName_Caps_Initial(t *testing.T) {
	ln, _ := NewLastName("smith", "jones")
	ln.Caps(CapsInitial)
	if ln.Value != "Smith" {
		t.Errorf("Caps(Initial): Value = %q, want %q", ln.Value, "Smith")
	}
	if ln.Mother != "Jones" {
		t.Errorf("Caps(Initial): Mother = %q, want %q", ln.Mother, "Jones")
	}
}

func TestLastName_Decaps(t *testing.T) {
	ln, _ := NewLastName("SMITH", "JONES")
	ln.Decaps(CapsAll)
	if ln.Value != "smith" {
		t.Errorf("Decaps: Value = %q, want %q", ln.Value, "smith")
	}
	if ln.Mother != "jones" {
		t.Errorf("Decaps: Mother = %q, want %q", ln.Mother, "jones")
	}
}

func TestLastName_Decaps_NoMother(t *testing.T) {
	ln, _ := NewLastName("SMITH")
	ln.Decaps(CapsAll)
	if ln.Value != "smith" {
		t.Errorf("Decaps: Value = %q, want %q", ln.Value, "smith")
	}
	if ln.Mother != "" {
		t.Errorf("Decaps: Mother = %q, want empty", ln.Mother)
	}
}

func TestLastName_Len_FatherOnly(t *testing.T) {
	ln, _ := NewLastName("Smith")
	if got := ln.Len(); got != 5 {
		t.Errorf("Len() = %d, want 5", got)
	}
}

func TestLastName_Len_WithMother(t *testing.T) {
	ln, _ := NewLastName("Smith", "Jones")
	if got := ln.Len(); got != 10 {
		t.Errorf("Len() = %d, want 10", got)
	}
}
