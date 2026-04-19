package namefully

import "testing"

func stringsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func mustNew(t *testing.T, raw interface{}, opts ...Option) *Namefully {
	t.Helper()
	n, err := New(raw, opts...)
	if err != nil {
		t.Fatalf("New(%v): %v", raw, err)
	}
	return n
}

// ---------------------------------------------------------------------------
// Construction
// ---------------------------------------------------------------------------

func TestNew_FromString(t *testing.T) {
	n := mustNew(t, "John Smith")
	if n.First() != "John" {
		t.Errorf("First() = %q, want %q", n.First(), "John")
	}
	if n.Last() != "Smith" {
		t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
	}
}

func TestNew_FromStringWithMiddle(t *testing.T) {
	n := mustNew(t, "John Ben Smith")
	if n.First() != "John" {
		t.Errorf("First() = %q, want %q", n.First(), "John")
	}
	mn := n.MiddleName()
	if !stringsEqual(mn, []string{"Ben"}) {
		t.Errorf("MiddleName() = %v, want [Ben]", mn)
	}
	if n.Last() != "Smith" {
		t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
	}
}

func TestNew_FromStringSlice(t *testing.T) {
	n := mustNew(t, []string{"John", "Smith"})
	if n.First() != "John" {
		t.Errorf("First() = %q, want %q", n.First(), "John")
	}
	if n.Last() != "Smith" {
		t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
	}
}

func TestNew_FromNameSlice(t *testing.T) {
	n := mustNew(t, []Name{
		{Value: "John", Type: FirstType},
		{Value: "Smith", Type: LastType},
	})
	if n.First() != "John" {
		t.Errorf("First() = %q, want %q", n.First(), "John")
	}
	if n.Last() != "Smith" {
		t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
	}
}

func TestNew_FromJsonName(t *testing.T) {
	n := mustNew(t, JsonName{
		FirstName: "John",
		LastName:  "Smith",
	})
	if n.First() != "John" {
		t.Errorf("First() = %q, want %q", n.First(), "John")
	}
	if n.Last() != "Smith" {
		t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
	}
}

func TestNew_WithOptions(t *testing.T) {
	n := mustNew(t, "Smith,John", WithOrder(ByLastName), WithSeparator(SepComma))
	if n.First() != "John" {
		t.Errorf("First() = %q, want %q", n.First(), "John")
	}
	if n.Last() != "Smith" {
		t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
	}
	if n.Config().OrderedBy != ByLastName {
		t.Errorf("OrderedBy = %q, want %q", n.Config().OrderedBy, ByLastName)
	}
	if n.Config().Separator != SepComma {
		t.Errorf("Separator = %v, want %v", n.Config().Separator, SepComma)
	}
}

func TestNew_UnsupportedType(t *testing.T) {
	_, err := New(42)
	if err == nil {
		t.Error("expected error for unsupported input type")
	}
}

// ---------------------------------------------------------------------------
// Getters
// ---------------------------------------------------------------------------

func TestGetters_Simple(t *testing.T) {
	n := mustNew(t, "John Smith")

	if n.Prefix() != "" {
		t.Errorf("Prefix() = %q, want empty", n.Prefix())
	}
	if n.First() != "John" {
		t.Errorf("First() = %q, want %q", n.First(), "John")
	}
	if n.Middle() != "" {
		t.Errorf("Middle() = %q, want empty", n.Middle())
	}
	if n.Last() != "Smith" {
		t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
	}
	if n.SuffixStr() != "" {
		t.Errorf("SuffixStr() = %q, want empty", n.SuffixStr())
	}
	if n.HasMiddle() {
		t.Error("HasMiddle() = true, want false")
	}
	if n.Length() != 10 {
		t.Errorf("Length() = %d, want 10", n.Length())
	}
	if n.Size() != 2 {
		t.Errorf("Size() = %d, want 2", n.Size())
	}
	if n.IsMono() {
		t.Error("IsMono() = true, want false")
	}
	if n.Full() != "John Smith" {
		t.Errorf("Full() = %q, want %q", n.Full(), "John Smith")
	}
	if n.Short() != "John Smith" {
		t.Errorf("Short() = %q, want %q", n.Short(), "John Smith")
	}
	if n.Long() != "John Smith" {
		t.Errorf("Long() = %q, want %q", n.Long(), "John Smith")
	}
	if n.Birth() != "John Smith" {
		t.Errorf("Birth() = %q, want %q", n.Birth(), "John Smith")
	}
}

func TestGetters_WithMiddle(t *testing.T) {
	n := mustNew(t, "John Ben Smith")

	if n.Middle() != "Ben" {
		t.Errorf("Middle() = %q, want %q", n.Middle(), "Ben")
	}
	if !n.HasMiddle() {
		t.Error("HasMiddle() = false, want true")
	}
	if n.Length() != 14 {
		t.Errorf("Length() = %d, want 14", n.Length())
	}
	if n.Size() != 3 {
		t.Errorf("Size() = %d, want 3", n.Size())
	}
	if n.Full() != "John Ben Smith" {
		t.Errorf("Full() = %q, want %q", n.Full(), "John Ben Smith")
	}
	if n.Short() != "John Smith" {
		t.Errorf("Short() = %q, want %q", n.Short(), "John Smith")
	}
	if n.Long() != "John Ben Smith" {
		t.Errorf("Long() = %q, want %q", n.Long(), "John Ben Smith")
	}
}

func TestGetters_Mononym(t *testing.T) {
	n := mustNew(t, "Plato", WithMono(true))

	if !n.IsMono() {
		t.Error("IsMono() = false, want true")
	}
	if n.Full() != "Plato" {
		t.Errorf("Full() = %q, want %q", n.Full(), "Plato")
	}
	if n.Length() != 5 {
		t.Errorf("Length() = %d, want 5", n.Length())
	}
}

// ---------------------------------------------------------------------------
// FullName / BirthName
// ---------------------------------------------------------------------------

func TestFullNameMethod(t *testing.T) {
	n := mustNew(t, "John Smith")

	if got := n.FullName(); got != "John Smith" {
		t.Errorf("FullName() = %q, want %q", got, "John Smith")
	}
	if got := n.FullName(ByLastName); got != "Smith John" {
		t.Errorf("FullName(ByLastName) = %q, want %q", got, "Smith John")
	}
}

func TestFullNameMethod_WithMiddle(t *testing.T) {
	n := mustNew(t, "John Ben Smith")

	if got := n.FullName(); got != "John Ben Smith" {
		t.Errorf("FullName() = %q, want %q", got, "John Ben Smith")
	}
	if got := n.FullName(ByLastName); got != "Smith John Ben" {
		t.Errorf("FullName(ByLastName) = %q, want %q", got, "Smith John Ben")
	}
}

func TestBirthNameMethod(t *testing.T) {
	n := mustNew(t, "John Smith")

	if got := n.BirthName(); got != "John Smith" {
		t.Errorf("BirthName() = %q, want %q", got, "John Smith")
	}
	if got := n.BirthName(ByLastName); got != "Smith John" {
		t.Errorf("BirthName(ByLastName) = %q, want %q", got, "Smith John")
	}
}

func TestBirthNameMethod_WithMiddle(t *testing.T) {
	n := mustNew(t, "John Ben Smith")

	if got := n.BirthName(); got != "John Ben Smith" {
		t.Errorf("BirthName() = %q, want %q", got, "John Ben Smith")
	}
	if got := n.BirthName(ByLastName); got != "Smith John Ben" {
		t.Errorf("BirthName(ByLastName) = %q, want %q", got, "Smith John Ben")
	}
}

// ---------------------------------------------------------------------------
// FirstName / MiddleName / LastName
// ---------------------------------------------------------------------------

func TestFirstNameMethod(t *testing.T) {
	n := mustNew(t, JsonName{
		FirstName: FirstNameJSON{Value: "Jean", More: []string{"Pierre"}},
		LastName:  "Smith",
	})

	if got := n.FirstName(true); got != "Jean Pierre" {
		t.Errorf("FirstName(true) = %q, want %q", got, "Jean Pierre")
	}
	if got := n.FirstName(false); got != "Jean" {
		t.Errorf("FirstName(false) = %q, want %q", got, "Jean")
	}
}

func TestMiddleNameMethod(t *testing.T) {
	t.Run("with middle", func(t *testing.T) {
		n := mustNew(t, "John Ben Smith")
		mn := n.MiddleName()
		if !stringsEqual(mn, []string{"Ben"}) {
			t.Errorf("MiddleName() = %v, want [Ben]", mn)
		}
	})

	t.Run("without middle", func(t *testing.T) {
		n := mustNew(t, "John Smith")
		mn := n.MiddleName()
		if len(mn) != 0 {
			t.Errorf("MiddleName() = %v, want empty", mn)
		}
	})
}

func TestLastNameStr(t *testing.T) {
	n := mustNew(t, JsonName{
		FirstName: "John",
		LastName:  LastNameJSON{Father: "Smith", Mother: "Jones"},
	})

	tests := []struct {
		name   string
		format string
		want   string
	}{
		{"father", SurnameFather, "Smith"},
		{"mother", SurnameMother, "Jones"},
		{"hyphenated", SurnameHyphenated, "Smith-Jones"},
		{"all", SurnameAll, "Smith Jones"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := n.LastNameStr(tt.format); got != tt.want {
				t.Errorf("LastNameStr(%v) = %q, want %q", tt.format, got, tt.want)
			}
		})
	}

	if got := n.LastNameStr(); got != "Smith" {
		t.Errorf("LastNameStr() default = %q, want %q", got, "Smith")
	}
}

// ---------------------------------------------------------------------------
// Initials
// ---------------------------------------------------------------------------

func TestInitials(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		n := mustNew(t, "John Smith")
		inits := n.Initials()
		if !stringsEqual(inits, []string{"J", "S"}) {
			t.Errorf("Initials() = %v, want [J S]", inits)
		}
	})

	t.Run("with middle", func(t *testing.T) {
		n := mustNew(t, "John Ben Smith")
		inits := n.Initials()
		if !stringsEqual(inits, []string{"J", "B", "S"}) {
			t.Errorf("Initials() = %v, want [J B S]", inits)
		}
	})

	t.Run("last name first order", func(t *testing.T) {
		n := mustNew(t, "John Smith")
		inits := n.Initials(InitialsOptions{OrderedBy: ByLastName})
		if !stringsEqual(inits, []string{"S", "J"}) {
			t.Errorf("Initials(ByLastName) = %v, want [S J]", inits)
		}
	})

	t.Run("first name only", func(t *testing.T) {
		n := mustNew(t, "John Ben Smith")
		inits := n.Initials(InitialsOptions{Only: TypeFirstName})
		if !stringsEqual(inits, []string{"J"}) {
			t.Errorf("Initials(TypeFirstName) = %v, want [J]", inits)
		}
	})

	t.Run("middle name only", func(t *testing.T) {
		n := mustNew(t, "John Ben Smith")
		inits := n.Initials(InitialsOptions{Only: TypeMiddleName})
		if !stringsEqual(inits, []string{"B"}) {
			t.Errorf("Initials(TypeMiddleName) = %v, want [B]", inits)
		}
	})

	t.Run("last name only", func(t *testing.T) {
		n := mustNew(t, "John Ben Smith")
		inits := n.Initials(InitialsOptions{Only: TypeLastName})
		if !stringsEqual(inits, []string{"S"}) {
			t.Errorf("Initials(TypeLastName) = %v, want [S]", inits)
		}
	})
}

// ---------------------------------------------------------------------------
// Shorten
// ---------------------------------------------------------------------------

func TestShorten(t *testing.T) {
	n := mustNew(t, "John Ben Smith")

	if got := n.Shorten(); got != "John Smith" {
		t.Errorf("Shorten() = %q, want %q", got, "John Smith")
	}
	if got := n.Shorten(ByLastName); got != "Smith John" {
		t.Errorf("Shorten(ByLastName) = %q, want %q", got, "Smith John")
	}
}

// ---------------------------------------------------------------------------
// Format
// ---------------------------------------------------------------------------

func TestFormat(t *testing.T) {
	n := mustNew(t, "John Smith")

	tests := []struct {
		pattern string
		want    string
		wantErr bool
	}{
		{"f l", "John Smith", false},
		{"L, f", "SMITH, John", false},
		{"short", "John Smith", false},
		{"long", "John Smith", false},
		{"f $l", "John S", false},
		{"f!l", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			got, err := n.Format(tt.pattern)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Format(%q) = %q, want %q", tt.pattern, got, tt.want)
			}
		})
	}
}

func TestFormat_WithMiddle(t *testing.T) {
	n := mustNew(t, "John Ben Smith")

	got, err := n.Format("long")
	if err != nil {
		t.Fatal(err)
	}
	if got != "John Ben Smith" {
		t.Errorf("Format(\"long\") = %q, want %q", got, "John Ben Smith")
	}

	got, err = n.Format("short")
	if err != nil {
		t.Fatal(err)
	}
	if got != "John Smith" {
		t.Errorf("Format(\"short\") = %q, want %q", got, "John Smith")
	}
}

// ---------------------------------------------------------------------------
// Case transforms
// ---------------------------------------------------------------------------

func TestCaseTransforms(t *testing.T) {
	n := mustNew(t, "John Smith")

	tests := []struct {
		name string
		fn   func() string
		want string
	}{
		{"ToUpperCase", n.ToUpperCase, "JOHN SMITH"},
		{"ToLowerCase", n.ToLowerCase, "john smith"},
		{"ToCamelCase", n.ToCamelCase, "johnSmith"},
		{"ToPascalCase", n.ToPascalCase, "JohnSmith"},
		{"ToSnakeCase", n.ToSnakeCase, "john_smith"},
		{"ToHyphenCase", n.ToHyphenCase, "john-smith"},
		{"ToDotCase", n.ToDotCase, "john.smith"},
		{"ToToggleCase", n.ToToggleCase, "jOHN sMITH"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fn(); got != tt.want {
				t.Errorf("%s() = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Flip
// ---------------------------------------------------------------------------

func TestFlip(t *testing.T) {
	n := mustNew(t, "John Smith")

	if n.Config().OrderedBy != ByFirstName {
		t.Errorf("initial order = %q, want %q", n.Config().OrderedBy, ByFirstName)
	}
	if got := n.FullName(); got != "John Smith" {
		t.Errorf("FullName() before flip = %q, want %q", got, "John Smith")
	}

	n.Flip()

	if n.Config().OrderedBy != ByLastName {
		t.Errorf("flipped order = %q, want %q", n.Config().OrderedBy, ByLastName)
	}
	if got := n.FullName(); got != "Smith John" {
		t.Errorf("FullName() after flip = %q, want %q", got, "Smith John")
	}
}

// ---------------------------------------------------------------------------
// Equal
// ---------------------------------------------------------------------------

func TestEqual(t *testing.T) {
	n1 := mustNew(t, "John Smith")
	n2 := mustNew(t, "John Smith")
	n3 := mustNew(t, "Jane Smith")

	if !n1.Equal(n2) {
		t.Error("Equal() = false for identical names, want true")
	}
	if n1.Equal(n3) {
		t.Error("Equal() = true for different names, want false")
	}
}

// ---------------------------------------------------------------------------
// TryParse
// ---------------------------------------------------------------------------

func TestTryParse(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		n, err := TryParse("John Smith")
		if err != nil {
			t.Fatal(err)
		}
		if n.First() != "John" {
			t.Errorf("First() = %q, want %q", n.First(), "John")
		}
		if n.Last() != "Smith" {
			t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
		}
	})

	t.Run("error for single name", func(t *testing.T) {
		_, err := TryParse("J")
		if err == nil {
			t.Error("expected error for single-part name")
		}
	})

	t.Run("with name index", func(t *testing.T) {
		idx := NameIndex{
			Prefix:     -1,
			FirstName:  1,
			MiddleName: -1,
			LastName:   0,
			Suffix:     -1,
		}
		n, err := TryParse("Smith John", idx)
		if err != nil {
			t.Fatal(err)
		}
		if n.First() != "John" {
			t.Errorf("First() = %q, want %q", n.First(), "John")
		}
		if n.Last() != "Smith" {
			t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
		}
	})
}

// ---------------------------------------------------------------------------
// Public / Salutation
// ---------------------------------------------------------------------------

func TestPublic(t *testing.T) {
	n := mustNew(t, "John Smith")
	got := n.Public()
	if got != "John S" {
		t.Errorf("Public() = %q, want %q", got, "John S")
	}
}

func TestPublic_WithPrefix(t *testing.T) {
	n := mustNew(t, []string{"Mr", "John", "Ben", "Smith"})
	got := n.Public()
	if got != "John S" {
		t.Errorf("Public() = %q, want %q", got, "John S")
	}
}

func TestSalutation(t *testing.T) {
	n := mustNew(t, []string{"Mr", "John", "Ben", "Smith"})
	got := n.Salutation()
	if got != "Mr Smith" {
		t.Errorf("Salutation() = %q, want %q", got, "Mr Smith")
	}
}

func TestSalutation_NoPrefix(t *testing.T) {
	n := mustNew(t, "John Smith")
	got := n.Salutation()
	if got != "Smith" {
		t.Errorf("Salutation() = %q, want %q", got, "Smith")
	}
}

// ---------------------------------------------------------------------------
// Get
// ---------------------------------------------------------------------------

func TestGet_ByNamon(t *testing.T) {
	n := mustNew(t, []string{"Mr", "John", "Ben", "Smith", "Jr"})

	if v := n.Get(PrefixType); v == nil {
		t.Error("Get(PrefixType) = nil, want *Name")
	}
	if v := n.Get(FirstType); v == nil {
		t.Error("Get(FirstType) = nil, want *FirstName")
	}
	if v := n.Get(MiddleType); v == nil {
		t.Error("Get(MiddleType) = nil, want []*Name")
	}
	if v := n.Get(LastType); v == nil {
		t.Error("Get(LastType) = nil, want *LastName")
	}
	if v := n.Get(SuffixType); v == nil {
		t.Error("Get(SuffixType) = nil, want *Name")
	}
}

func TestGet_ByStringAlias(t *testing.T) {
	n := mustNew(t, "John Smith")

	if v := n.Get("first"); v == nil {
		t.Error("Get(\"first\") = nil, want value")
	}
	if v := n.Get("lastName"); v == nil {
		t.Error("Get(\"lastName\") = nil, want value")
	}
	if v := n.Get("invalidKey"); v != nil {
		t.Errorf("Get(\"invalidKey\") = %v, want nil", v)
	}
}

func TestGet_UnsupportedType(t *testing.T) {
	n := mustNew(t, "John Smith")
	if v := n.Get(42); v != nil {
		t.Errorf("Get(42) = %v, want nil", v)
	}
}

// ---------------------------------------------------------------------------
// DeepEqual
// ---------------------------------------------------------------------------

func TestDeepEqual(t *testing.T) {
	n1 := mustNew(t, "John Smith")
	n2 := mustNew(t, "John Smith")
	n3 := mustNew(t, "Jane Smith")

	if !n1.DeepEqual(n2) {
		t.Error("DeepEqual() = false for identical names, want true")
	}
	if n1.DeepEqual(n3) {
		t.Error("DeepEqual() = true for different names, want false")
	}
}

func TestDeepEqual_WithMiddle(t *testing.T) {
	n1 := mustNew(t, "John Ben Smith")
	n2 := mustNew(t, "John Ben Smith")
	n3 := mustNew(t, "John Paul Smith")

	if !n1.DeepEqual(n2) {
		t.Error("DeepEqual() = false for same names with middle, want true")
	}
	if n1.DeepEqual(n3) {
		t.Error("DeepEqual() = true for different middle names, want false")
	}
}

// ---------------------------------------------------------------------------
// ToJSON
// ---------------------------------------------------------------------------

func TestToJSON(t *testing.T) {
	n := mustNew(t, "John Smith")
	j := n.ToJSON()

	if j.FirstName != "John" {
		t.Errorf("ToJSON().FirstName = %v, want John", j.FirstName)
	}
	if j.LastName != "Smith" {
		t.Errorf("ToJSON().LastName = %v, want Smith", j.LastName)
	}
	if j.Prefix != "" {
		t.Errorf("ToJSON().Prefix = %q, want empty", j.Prefix)
	}
	if j.Suffix != "" {
		t.Errorf("ToJSON().Suffix = %q, want empty", j.Suffix)
	}
}

func TestToJSON_WithAllParts(t *testing.T) {
	n := mustNew(t, []string{"Mr", "John", "Ben", "Smith", "Jr"})
	j := n.ToJSON()

	if j.Prefix != "Mr" {
		t.Errorf("ToJSON().Prefix = %q, want Mr", j.Prefix)
	}
	if j.Suffix != "Jr" {
		t.Errorf("ToJSON().Suffix = %q, want Jr", j.Suffix)
	}
}

// ---------------------------------------------------------------------------
// Has (on Namefully)
// ---------------------------------------------------------------------------

func TestNamefully_Has(t *testing.T) {
	n := mustNew(t, []string{"Mr", "John", "Ben", "Smith", "Jr"})

	if !n.Has(PrefixType) {
		t.Error("Has(PrefixType) = false, want true")
	}
	if !n.Has(FirstType) {
		t.Error("Has(FirstType) = false, want true")
	}
	if !n.Has(MiddleType) {
		t.Error("Has(MiddleType) = false, want true")
	}
	if !n.Has(LastType) {
		t.Error("Has(LastType) = false, want true")
	}
	if !n.Has(SuffixType) {
		t.Error("Has(SuffixType) = false, want true")
	}
}

func TestNamefully_Has_Absent(t *testing.T) {
	n := mustNew(t, "John Smith")

	if n.Has(PrefixType) {
		t.Error("Has(PrefixType) = true, want false")
	}
	if n.Has(MiddleType) {
		t.Error("Has(MiddleType) = true, want false")
	}
	if n.Has(SuffixType) {
		t.Error("Has(SuffixType) = true, want false")
	}
}

// ---------------------------------------------------------------------------
// Flatten
// ---------------------------------------------------------------------------

func TestFlatten_ShortName(t *testing.T) {
	n := mustNew(t, "John Smith")
	got := n.Flatten(FlattenOptions{Limit: 50})
	if got != "John Smith" {
		t.Errorf("Flatten(limit=50) = %q, want %q", got, "John Smith")
	}
}

func TestFlatten_ByFirstName(t *testing.T) {
	n := mustNew(t, "Jonathan Benjamin Smitherson")
	got := n.Flatten(FlattenOptions{Limit: 20, By: FlatFirstName})
	if got == "" {
		t.Error("Flatten(FlatFirstName) returned empty string")
	}
	if len(got) > len("Jonathan Benjamin Smitherson") {
		t.Errorf("Flatten should abbreviate, got %q", got)
	}
}

func TestFlatten_ByLastName(t *testing.T) {
	n := mustNew(t, "Jonathan Benjamin Smitherson")
	got := n.Flatten(FlattenOptions{Limit: 20, By: FlatLastName})
	if got == "" {
		t.Error("Flatten(FlatLastName) returned empty string")
	}
}

func TestFlatten_ByMiddleName(t *testing.T) {
	n := mustNew(t, "Jonathan Benjamin Smitherson")
	got := n.Flatten(FlattenOptions{Limit: 20, By: FlatMiddleName})
	if got == "" {
		t.Error("Flatten(FlatMiddleName) returned empty string")
	}
}

func TestFlatten_ByFirstMid(t *testing.T) {
	n := mustNew(t, "Jonathan Benjamin Smitherson")
	got := n.Flatten(FlattenOptions{Limit: 20, By: FlatFirstMid})
	if got == "" {
		t.Error("Flatten(FlatFirstMid) returned empty string")
	}
}

func TestFlatten_ByMidLast(t *testing.T) {
	n := mustNew(t, "Jonathan Benjamin Smitherson")
	got := n.Flatten(FlattenOptions{Limit: 20, By: FlatMidLast})
	if got == "" {
		t.Error("Flatten(FlatMidLast) returned empty string")
	}
}

func TestFlatten_ByAll(t *testing.T) {
	n := mustNew(t, "Jonathan Benjamin Smitherson")
	got := n.Flatten(FlattenOptions{Limit: 20, By: FlatAll})
	if got == "" {
		t.Error("Flatten(FlatAll) returned empty string")
	}
}

func TestFlatten_WithPeriod(t *testing.T) {
	n := mustNew(t, "Jonathan Benjamin Smitherson")
	got := n.Flatten(FlattenOptions{Limit: 20, By: FlatFirstName, WithPeriod: true})
	if got == "" {
		t.Error("Flatten with period returned empty string")
	}
}

func TestFlatten_NoMiddle(t *testing.T) {
	n := mustNew(t, "Jonathan Smithersonberg")
	for _, by := range []string{FlatFirstName, FlatLastName, FlatMiddleName, FlatFirstMid, FlatMidLast, FlatAll} {
		got := n.Flatten(FlattenOptions{Limit: 15, By: by})
		if got == "" {
			t.Errorf("Flatten(%s) without middle returned empty", by)
		}
	}
}

func TestFlatten_Recursive(t *testing.T) {
	n := mustNew(t, "Jonathan Benjamin Smitherson")
	got := n.Flatten(FlattenOptions{Limit: 10, By: FlatFirstName, Recursive: true})
	if got == "" {
		t.Error("Flatten recursive returned empty string")
	}
}

func TestFlatten_OrderByLastName(t *testing.T) {
	n := mustNew(t, "Jonathan Benjamin Smitherson", WithOrder(ByLastName))
	for _, by := range []string{FlatFirstName, FlatLastName, FlatMiddleName, FlatFirstMid, FlatMidLast, FlatAll} {
		got := n.Flatten(FlattenOptions{Limit: 20, By: by})
		if got == "" {
			t.Errorf("Flatten(%s) LNF returned empty", by)
		}
	}
}

func TestFlatten_OrderByLastName_NoMiddle(t *testing.T) {
	n := mustNew(t, "Jonathan Smithersonberg", WithOrder(ByLastName))
	for _, by := range []string{FlatFirstName, FlatLastName, FlatMiddleName, FlatFirstMid, FlatMidLast, FlatAll} {
		got := n.Flatten(FlattenOptions{Limit: 15, By: by})
		if got == "" {
			t.Errorf("Flatten(%s) LNF no-mid returned empty", by)
		}
	}
}

func TestFlatten_Mononym(t *testing.T) {
	n := mustNew(t, "Aristotelianismus", WithMono(true))
	got := n.Flatten(FlattenOptions{Limit: 5, WithPeriod: true})
	if got != "A." {
		t.Errorf("Flatten mononym = %q, want %q", got, "A.")
	}
}

func TestFlatten_Defaults(t *testing.T) {
	n := mustNew(t, "Jonathan Benjamin Smitherson")
	got := n.Flatten(FlattenOptions{})
	if got == "" {
		t.Error("Flatten with zero-value opts returned empty")
	}
}

// ---------------------------------------------------------------------------
// Zip
// ---------------------------------------------------------------------------

func TestZip(t *testing.T) {
	n := mustNew(t, "John Smith")
	got := n.Zip()
	if got == "" {
		t.Error("Zip() returned empty string")
	}
}

func TestZip_WithFlat(t *testing.T) {
	n := mustNew(t, "John Ben Smith")
	got := n.Zip(FlatFirstName)
	if got == "" {
		t.Error("Zip(FlatFirstName) returned empty string")
	}
}

// ---------------------------------------------------------------------------
// Join
// ---------------------------------------------------------------------------

func TestJoin(t *testing.T) {
	n := mustNew(t, "John Smith")
	got := n.Join("-")
	if got != "John-Smith" {
		t.Errorf("Join(\"-\") = %q, want %q", got, "John-Smith")
	}
}

func TestJoin_NoSep(t *testing.T) {
	n := mustNew(t, "John Smith")
	got := n.Join()
	if got != "JohnSmith" {
		t.Errorf("Join() = %q, want %q", got, "JohnSmith")
	}
}

// ---------------------------------------------------------------------------
// Format (extended coverage for mapFormat)
// ---------------------------------------------------------------------------

func TestFormat_Extended(t *testing.T) {
	n := mustNew(t, []string{"Mr", "John", "Ben", "Smith", "Jr"})

	tests := []struct {
		pattern string
		want    string
	}{
		{"b", "John Ben Smith"},
		{"B", "JOHN BEN SMITH"},
		{"F", "JOHN"},
		{"l", "Smith"},
		{"L", "SMITH"},
		{"m", "Ben"},
		{"M", "BEN"},
		{"p", "Mr"},
		{"P", "MR"},
		{"s", "Jr"},
		{"S", "JR"},
		{"$f", "J"},
		{"$F", "J"},
		{"$l", "S"},
		{"$L", "S"},
		{"$m", "B"},
		{"$M", "B"},
	}

	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			got, err := n.Format(tt.pattern)
			if err != nil {
				t.Fatalf("Format(%q) error: %v", tt.pattern, err)
			}
			if got != tt.want {
				t.Errorf("Format(%q) = %q, want %q", tt.pattern, got, tt.want)
			}
		})
	}
}

func TestFormat_Official(t *testing.T) {
	n := mustNew(t, []string{"Mr", "John", "Ben", "Smith", "Jr"})
	got, err := n.Format("official")
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Error("Format(\"official\") returned empty")
	}
}

func TestFormat_OfficialUppercase(t *testing.T) {
	n := mustNew(t, "John Smith")
	got, err := n.Format("O")
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Error("Format(\"O\") returned empty")
	}
}

func TestFormat_Public(t *testing.T) {
	n := mustNew(t, "John Smith")
	got, err := n.Format("public")
	if err != nil {
		t.Fatal(err)
	}
	if got != "John S" {
		t.Errorf("Format(\"public\") = %q, want %q", got, "John S")
	}
}

func TestFormat_NoMiddle(t *testing.T) {
	n := mustNew(t, "John Smith")
	got, err := n.Format("$m")
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Errorf("Format(\"$m\") no-middle = %q, want empty", got)
	}

	got, err = n.Format("$M")
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Errorf("Format(\"$M\") no-middle = %q, want empty", got)
	}
}

func TestFormat_WithEnding(t *testing.T) {
	n := mustNew(t, "John Ben Smith", WithEnding(true))
	got, err := n.Format("o")
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Error("Format(\"o\") with ending returned empty")
	}
}

func TestFormat_OfficialNoMiddle(t *testing.T) {
	n := mustNew(t, "John Smith")
	got, err := n.Format("o")
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Error("Format(\"o\") no-middle returned empty")
	}
}

func TestFormat_Punctuation(t *testing.T) {
	n := mustNew(t, "John Smith")
	got, err := n.Format("l, f")
	if err != nil {
		t.Fatal(err)
	}
	if got != "Smith, John" {
		t.Errorf("Format(\"l, f\") = %q, want %q", got, "Smith, John")
	}
}

// ---------------------------------------------------------------------------
// Flip (extended)
// ---------------------------------------------------------------------------

func TestFlip_FromByLastName(t *testing.T) {
	n := mustNew(t, "Smith John", WithOrder(ByLastName))
	if n.Config().OrderedBy != ByLastName {
		t.Fatalf("initial order = %q, want %q", n.Config().OrderedBy, ByLastName)
	}

	n.Flip()

	if n.Config().OrderedBy != ByFirstName {
		t.Errorf("flipped order = %q, want %q", n.Config().OrderedBy, ByFirstName)
	}
}

// ---------------------------------------------------------------------------
// FullName / BirthName (with prefix, suffix, ending)
// ---------------------------------------------------------------------------

func TestFullNameMethod_WithPrefixAndSuffix(t *testing.T) {
	n := mustNew(t, []string{"Mr", "John", "Ben", "Smith", "Jr"})

	got := n.FullName()
	if got != "Mr John Ben Smith Jr" {
		t.Errorf("FullName() = %q, want %q", got, "Mr John Ben Smith Jr")
	}
}

func TestFullNameMethod_WithEnding(t *testing.T) {
	n := mustNew(t, "John Smith", WithEnding(true))
	got := n.FullName()
	if got != "John Smith," {
		t.Errorf("FullName() with ending = %q, want %q", got, "John Smith,")
	}
}

func TestFullNameMethod_LNF_WithMiddle(t *testing.T) {
	n := mustNew(t, "John Ben Smith")
	got := n.FullName(ByLastName)
	if got != "Smith John Ben" {
		t.Errorf("FullName(LNF) with middle = %q, want %q", got, "Smith John Ben")
	}
}

func TestBirthNameMethod_Mononym(t *testing.T) {
	n := mustNew(t, "Plato", WithMono(true))
	got := n.BirthName()
	if got != "Plato" {
		t.Errorf("BirthName() mononym = %q, want %q", got, "Plato")
	}
}

// ---------------------------------------------------------------------------
// Prefix / SuffixStr with values
// ---------------------------------------------------------------------------

func TestPrefix_Present(t *testing.T) {
	n := mustNew(t, []string{"Mr", "John", "Ben", "Smith"})
	if n.Prefix() != "Mr" {
		t.Errorf("Prefix() = %q, want Mr", n.Prefix())
	}
}

func TestSuffixStr_Present(t *testing.T) {
	n := mustNew(t, []string{"Mr", "John", "Ben", "Smith", "Jr"})
	if n.SuffixStr() != "Jr" {
		t.Errorf("SuffixStr() = %q, want Jr", n.SuffixStr())
	}
}

// ---------------------------------------------------------------------------
// Split
// ---------------------------------------------------------------------------

func TestSplit(t *testing.T) {
	n := mustNew(t, "John Smith")
	parts := n.Split()
	if !stringsEqual(parts, []string{"John", "Smith"}) {
		t.Errorf("Split() = %v, want [John Smith]", parts)
	}
}

// ---------------------------------------------------------------------------
// Initials for mononym
// ---------------------------------------------------------------------------

func TestInitials_Mononym(t *testing.T) {
	n := mustNew(t, "Plato", WithMono(true))
	inits := n.Initials()
	if !stringsEqual(inits, []string{"P"}) {
		t.Errorf("Initials() mononym = %v, want [P]", inits)
	}
}

// ---------------------------------------------------------------------------
// Shorten for mononym
// ---------------------------------------------------------------------------

func TestShorten_Mononym(t *testing.T) {
	n := mustNew(t, "Plato", WithMono(true))
	got := n.Shorten()
	if got != "Plato" {
		t.Errorf("Shorten() mononym = %q, want Plato", got)
	}
}
