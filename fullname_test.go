package namefully

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// FullName
// ---------------------------------------------------------------------------

func TestNewFullName(t *testing.T) {
	cfg := NewConfig()
	fn := NewFullName(cfg)
	if fn == nil {
		t.Fatal("NewFullName returned nil")
	}
	if fn.Config() != cfg {
		t.Error("Config() does not match provided config")
	}
}

func TestNewFullName_NilConfig(t *testing.T) {
	fn := NewFullName(nil)
	if fn == nil {
		t.Fatal("NewFullName(nil) returned nil")
	}
	if fn.Config() == nil {
		t.Error("Config() is nil, want default config")
	}
}

func TestFullName_SetFirstName_String(t *testing.T) {
	fn := NewFullName(NewConfig())
	if err := fn.SetFirstName("John"); err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart() == nil || fn.FirstNamePart().Value != "John" {
		t.Errorf("FirstName = %v, want John", fn.FirstNamePart())
	}
}

func TestFullName_SetFirstName_Data(t *testing.T) {
	fn := NewFullName(NewConfig())
	fnd, _ := NewFirstName("John", "Paul")
	if err := fn.SetFirstName(fnd); err != nil {
		t.Fatal(err)
	}
	if !fn.FirstNamePart().HasMore() {
		t.Error("FirstNamePart should have more names")
	}
}

func TestFullName_SetLastName_String(t *testing.T) {
	fn := NewFullName(NewConfig())
	if err := fn.SetLastName("Doe"); err != nil {
		t.Fatal(err)
	}
	if fn.LastNamePart() == nil || fn.LastNamePart().Value != "Doe" {
		t.Errorf("LastName = %v, want Doe", fn.LastNamePart())
	}
}

func TestFullName_SetLastName_Data(t *testing.T) {
	fn := NewFullName(NewConfig())
	lnd, _ := NewLastName("Smith", "Jones")
	if err := fn.SetLastName(lnd); err != nil {
		t.Fatal(err)
	}
	if !fn.LastNamePart().HasMother() {
		t.Error("LastNamePart should have mother")
	}
}

func TestFullName_SetMiddleName(t *testing.T) {
	fn := NewFullName(NewConfig())
	if err := fn.SetMiddleName([]string{"Marie", "Anne"}); err != nil {
		t.Fatal(err)
	}
	if len(fn.MiddleNames()) != 2 {
		t.Errorf("MiddleNames count = %d, want 2", len(fn.MiddleNames()))
	}
	if fn.MiddleNames()[0].Value != "Marie" {
		t.Errorf("MiddleNames[0] = %q, want Marie", fn.MiddleNames()[0].Value)
	}
}

func TestFullName_SetPrefix_String(t *testing.T) {
	fn := NewFullName(NewConfig())
	if err := fn.SetPrefix("Mr"); err != nil {
		t.Fatal(err)
	}
	if fn.Prefix() == nil || fn.Prefix().Value != "Mr" {
		t.Errorf("Prefix = %v, want Mr", fn.Prefix())
	}
}

func TestFullName_SetPrefix_Name(t *testing.T) {
	fn := NewFullName(NewConfig())
	prefix, _ := NewPrefix("Dr")
	if err := fn.SetPrefix(prefix); err != nil {
		t.Fatal(err)
	}
	if fn.Prefix().Value != "Dr" {
		t.Errorf("Prefix = %q, want Dr", fn.Prefix().Value)
	}
}

func TestFullName_SetPrefix_TitleUS(t *testing.T) {
	fn := NewFullName(NewConfig(WithTitle(TitleUS)))
	if err := fn.SetPrefix("Mr"); err != nil {
		t.Fatal(err)
	}
	if fn.Prefix().Value != "Mr." {
		t.Errorf("Prefix = %q, want Mr.", fn.Prefix().Value)
	}
}

func TestFullName_SetPrefix_TitleUS_AlreadyHasPeriod(t *testing.T) {
	fn := NewFullName(NewConfig(WithTitle(TitleUS)))
	if err := fn.SetPrefix("Mr."); err != nil {
		t.Fatal(err)
	}
	if fn.Prefix().Value != "Mr." {
		t.Errorf("Prefix = %q, want Mr.", fn.Prefix().Value)
	}
}

func TestFullName_SetPrefix_Nil(t *testing.T) {
	fn := NewFullName(NewConfig())
	if err := fn.SetPrefix(nil); err != nil {
		t.Fatal(err)
	}
	if fn.Prefix() != nil {
		t.Error("Prefix should be nil after setting nil")
	}
}

func TestFullName_SetPrefix_EmptyString(t *testing.T) {
	fn := NewFullName(NewConfig())
	if err := fn.SetPrefix(""); err != nil {
		t.Fatal(err)
	}
	if fn.Prefix() != nil {
		t.Error("Prefix should be nil after setting empty string")
	}
}

func TestFullName_SetSuffix_String(t *testing.T) {
	fn := NewFullName(NewConfig())
	if err := fn.SetSuffix("Jr"); err != nil {
		t.Fatal(err)
	}
	if fn.SuffixPart() == nil || fn.SuffixPart().Value != "Jr" {
		t.Errorf("Suffix = %v, want Jr", fn.SuffixPart())
	}
}

func TestFullName_SetSuffix_Nil(t *testing.T) {
	fn := NewFullName(NewConfig())
	if err := fn.SetSuffix(nil); err != nil {
		t.Fatal(err)
	}
	if fn.SuffixPart() != nil {
		t.Error("Suffix should be nil after setting nil")
	}
}

func TestFullName_SetSuffix_EmptyString(t *testing.T) {
	fn := NewFullName(NewConfig())
	if err := fn.SetSuffix(""); err != nil {
		t.Fatal(err)
	}
	if fn.SuffixPart() != nil {
		t.Error("Suffix should be nil after setting empty string")
	}
}

func TestFullName_Has_Namon(t *testing.T) {
	fn := NewFullName(NewConfig())
	fn.SetFirstName("John")
	fn.SetLastName("Doe")

	if !fn.Has(FirstType) {
		t.Error("Has(FirstType) = false")
	}
	if !fn.Has(LastType) {
		t.Error("Has(LastType) = false")
	}
	if fn.Has(PrefixType) {
		t.Error("Has(PrefixType) = true, want false")
	}
	if fn.Has(MiddleType) {
		t.Error("Has(MiddleType) = true, want false")
	}
	if fn.Has(SuffixType) {
		t.Error("Has(SuffixType) = true, want false")
	}
}

func TestFullName_Has_StringAlias(t *testing.T) {
	fn := NewFullName(NewConfig())
	fn.SetFirstName("John")
	fn.SetLastName("Doe")

	if !fn.Has("first") {
		t.Error("Has(\"first\") = false")
	}
	if !fn.Has("lastName") {
		t.Error("Has(\"lastName\") = false")
	}
	if fn.Has("prefix") {
		t.Error("Has(\"prefix\") = true, want false")
	}
	if fn.Has("invalidKey") {
		t.Error("Has(\"invalidKey\") = true, want false")
	}
}

func TestFullName_Has_UnsupportedType(t *testing.T) {
	fn := NewFullName(NewConfig())
	if fn.Has(42) {
		t.Error("Has(42) = true, want false")
	}
}

func TestFullName_String(t *testing.T) {
	fn := NewFullName(NewConfig())
	fn.SetFirstName("John")
	fn.SetMiddleName([]string{"Marie"})
	fn.SetLastName("Doe")

	got := fn.String()
	if got != "John Marie Doe" {
		t.Errorf("String() = %q, want %q", got, "John Marie Doe")
	}
}

func TestFullName_String_WithPrefixSuffix(t *testing.T) {
	fn := NewFullName(NewConfig())
	fn.SetPrefix("Mr")
	fn.SetFirstName("John")
	fn.SetLastName("Doe")
	fn.SetSuffix("Jr")

	got := fn.String()
	if got != "Mr John Doe Jr" {
		t.Errorf("String() = %q, want %q", got, "Mr John Doe Jr")
	}
}

func TestFullName_Parts_Flat(t *testing.T) {
	fn := NewFullName(NewConfig())
	fn.SetPrefix("Mr")
	fnd, _ := NewFirstName("John", "Paul")
	fn.SetFirstName(fnd)
	fn.SetMiddleName([]string{"Marie"})
	lnd, _ := NewLastName("Smith", "Jones")
	fn.SetLastName(lnd)
	fn.SetSuffix("Jr")

	parts := fn.Parts(true)
	values := make([]string, len(parts))
	for i, p := range parts {
		values[i] = p.Value
	}
	// flat: prefix, first, more-first, middle, last-father, last-mother, suffix
	want := "Mr John Paul Marie Smith Jones Jr"
	got := strings.Join(values, " ")
	if got != want {
		t.Errorf("Parts(true) = %q, want %q", got, want)
	}
}

func TestFullName_Parts_NotFlat(t *testing.T) {
	fn := NewFullName(NewConfig())
	fnd, _ := NewFirstName("John", "Paul")
	fn.SetFirstName(fnd)
	lnd, _ := NewLastName("Smith", "Jones")
	fn.SetLastName(lnd)

	parts := fn.Parts(false)
	// not flat: first (single Name), last (single Name)
	if len(parts) != 2 {
		t.Fatalf("Parts(false) count = %d, want 2", len(parts))
	}
	if parts[0].Value != "John" {
		t.Errorf("parts[0].Value = %q, want John", parts[0].Value)
	}
	if parts[1].Value != "Smith" {
		t.Errorf("parts[1].Value = %q, want Smith", parts[1].Value)
	}
}

// ---------------------------------------------------------------------------
// ParseFullName
// ---------------------------------------------------------------------------

func TestParseFullName_StringNames(t *testing.T) {
	json := JsonName{
		FirstName: "John",
		LastName:  "Doe",
	}
	fn, err := ParseFullName(json, NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("FirstName = %q, want John", fn.FirstNamePart().Value)
	}
	if fn.LastNamePart().Value != "Doe" {
		t.Errorf("LastName = %q, want Doe", fn.LastNamePart().Value)
	}
}

func TestParseFullName_WithPrefixMiddleSuffix(t *testing.T) {
	json := JsonName{
		Prefix:     "Mr",
		FirstName:  "John",
		MiddleName: "Paul",
		LastName:   "Doe",
		Suffix:     "Jr",
	}
	fn, err := ParseFullName(json, NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.Prefix().Value != "Mr" {
		t.Errorf("Prefix = %q, want Mr", fn.Prefix().Value)
	}
	if fn.SuffixPart().Value != "Jr" {
		t.Errorf("Suffix = %q, want Jr", fn.SuffixPart().Value)
	}
	if len(fn.MiddleNames()) != 1 || fn.MiddleNames()[0].Value != "Paul" {
		t.Error("MiddleName not set correctly")
	}
}

func TestParseFullName_MiddleNameSlice(t *testing.T) {
	json := JsonName{
		FirstName:  "John",
		MiddleName: []string{"Paul", "George"},
		LastName:   "Doe",
	}
	fn, err := ParseFullName(json, NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(fn.MiddleNames()) != 2 {
		t.Errorf("MiddleNames count = %d, want 2", len(fn.MiddleNames()))
	}
}

func TestParseFullName_FirstNameJSON(t *testing.T) {
	json := JsonName{
		FirstName: FirstNameJSON{Value: "John", More: []string{"Paul"}},
		LastName:  "Doe",
	}
	fn, err := ParseFullName(json, NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("FirstName = %q, want John", fn.FirstNamePart().Value)
	}
	if !fn.FirstNamePart().HasMore() {
		t.Error("FirstNamePart should have more")
	}
	if fn.FirstNamePart().More[0] != "Paul" {
		t.Errorf("FirstName.More[0] = %q, want Paul", fn.FirstNamePart().More[0])
	}
}

func TestParseFullName_LastNameJSON(t *testing.T) {
	json := JsonName{
		FirstName: "John",
		LastName:  LastNameJSON{Father: "Smith", Mother: "Jones"},
	}
	fn, err := ParseFullName(json, NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.LastNamePart().Value != "Smith" {
		t.Errorf("LastName = %q, want Smith", fn.LastNamePart().Value)
	}
	if fn.LastNamePart().Mother != "Jones" {
		t.Errorf("Mother = %q, want Jones", fn.LastNamePart().Mother)
	}
}

func TestParseFullName_NilConfig(t *testing.T) {
	json := JsonName{
		FirstName: "John",
		LastName:  "Doe",
	}
	fn, err := ParseFullName(json, nil)
	if err != nil {
		t.Fatal(err)
	}
	if fn.Config() == nil {
		t.Error("Config() should not be nil")
	}
}

// ---------------------------------------------------------------------------
// Mononym
// ---------------------------------------------------------------------------

func TestNewMononym(t *testing.T) {
	fn, err := NewMononym("Plato", FirstType, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !fn.IsMono() {
		t.Error("IsMono() = false, want true")
	}
	if got := fn.String(); got != "Plato" {
		t.Errorf("String() = %q, want %q", got, "Plato")
	}
}

func TestNewMononym_AsLastName(t *testing.T) {
	fn, err := NewMononym("Voltaire", LastType, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !fn.IsMono() {
		t.Error("IsMono() = false")
	}
	if fn.LastNamePart().Value != "Voltaire" {
		t.Errorf("LastName = %q, want Voltaire", fn.LastNamePart().Value)
	}
}

func TestNewMononym_AsMiddleName(t *testing.T) {
	fn, err := NewMononym("Solo", MiddleType, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !fn.IsMono() {
		t.Error("IsMono() = false")
	}
	if len(fn.MiddleNames()) != 1 || fn.MiddleNames()[0].Value != "Solo" {
		t.Error("MiddleName not set correctly for mononym")
	}
}

func TestNewMononym_AsPrefix(t *testing.T) {
	fn, err := NewMononym("Dr", PrefixType, nil)
	if err != nil {
		t.Fatal(err)
	}
	if fn.Prefix().Value != "Dr" {
		t.Errorf("Prefix = %q, want Dr", fn.Prefix().Value)
	}
}

func TestNewMononym_AsSuffix(t *testing.T) {
	fn, err := NewMononym("III", SuffixType, nil)
	if err != nil {
		t.Fatal(err)
	}
	if fn.SuffixPart().Value != "III" {
		t.Errorf("Suffix = %q, want III", fn.SuffixPart().Value)
	}
}

func TestNewMononym_WithConfig(t *testing.T) {
	cfg := NewConfig(WithMono(true))
	fn, err := NewMononym("Madonna", FirstType, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if fn.Config() != cfg {
		t.Error("Config does not match")
	}
}

func TestNewMononym_NotMono_RegularFullName(t *testing.T) {
	fn := NewFullName(NewConfig())
	fn.SetFirstName("John")
	fn.SetLastName("Doe")
	if fn.IsMono() {
		t.Error("Regular FullName should not be mono")
	}
}

// ---------------------------------------------------------------------------
// SetSuffix (*Name path)
// ---------------------------------------------------------------------------

func TestFullName_SetSuffix_Name(t *testing.T) {
	fn := NewFullName(NewConfig())
	suffix, _ := NewSuffix("PhD")
	if err := fn.SetSuffix(suffix); err != nil {
		t.Fatal(err)
	}
	if fn.SuffixPart().Value != "PhD" {
		t.Errorf("Suffix = %q, want PhD", fn.SuffixPart().Value)
	}
}

// ---------------------------------------------------------------------------
// Validation paths (bypass=false)
// ---------------------------------------------------------------------------

func TestFullName_SetPrefix_Validation(t *testing.T) {
	fn := NewFullName(NewConfig(WithBypass(false)))
	err := fn.SetPrefix("123")
	if err == nil {
		t.Error("expected validation error for invalid prefix string")
	}
}

func TestFullName_SetPrefix_Name_Validation(t *testing.T) {
	fn := NewFullName(NewConfig(WithBypass(false)))
	n := &Name{Value: "123", Type: PrefixType}
	err := fn.SetPrefix(n)
	if err == nil {
		t.Error("expected validation error for invalid prefix *Name")
	}
}

func TestFullName_SetPrefix_Name_TitleUS(t *testing.T) {
	fn := NewFullName(NewConfig(WithTitle(TitleUS)))
	prefix, _ := NewPrefix("Dr")
	if err := fn.SetPrefix(prefix); err != nil {
		t.Fatal(err)
	}
	if fn.Prefix().Value != "Dr." {
		t.Errorf("Prefix = %q, want Dr.", fn.Prefix().Value)
	}
}

func TestFullName_SetFirstName_Validation(t *testing.T) {
	fn := NewFullName(NewConfig(WithBypass(false)))
	err := fn.SetFirstName("123")
	if err == nil {
		t.Error("expected validation error for invalid first name string")
	}
}

func TestFullName_SetFirstName_Data_Validation(t *testing.T) {
	fn := NewFullName(NewConfig(WithBypass(false)))
	fnd, _ := NewFirstName("John", "123invalid")
	if fnd != nil {
		err := fn.SetFirstName(fnd)
		if err == nil {
			t.Error("expected validation error for invalid FirstName")
		}
	}
}

func TestFullName_SetLastName_Validation(t *testing.T) {
	fn := NewFullName(NewConfig(WithBypass(false)))
	err := fn.SetLastName("123")
	if err == nil {
		t.Error("expected validation error for invalid last name string")
	}
}

func TestFullName_SetLastName_Data_Validation(t *testing.T) {
	fn := NewFullName(NewConfig(WithBypass(false)))
	lnd, _ := NewLastName("Smith")
	if lnd != nil {
		lnd.Mother = "123invalid"
		err := fn.SetLastName(lnd)
		if err == nil {
			t.Error("expected validation error for invalid LastName")
		}
	}
}

func TestFullName_SetMiddleName_Validation(t *testing.T) {
	fn := NewFullName(NewConfig(WithBypass(false)))
	err := fn.SetMiddleName([]string{"123"})
	if err == nil {
		t.Error("expected validation error for invalid middle name")
	}
}

func TestFullName_SetSuffix_String_Validation(t *testing.T) {
	fn := NewFullName(NewConfig(WithBypass(false)))
	err := fn.SetSuffix("123")
	if err == nil {
		t.Error("expected validation error for invalid suffix string")
	}
}

func TestFullName_SetSuffix_Name_Validation(t *testing.T) {
	fn := NewFullName(NewConfig(WithBypass(false)))
	n := &Name{Value: "123", Type: SuffixType}
	err := fn.SetSuffix(n)
	if err == nil {
		t.Error("expected validation error for invalid suffix *Name")
	}
}

// ---------------------------------------------------------------------------
// ParseFullName (map[string]interface{} paths)
// ---------------------------------------------------------------------------

func TestParseFullName_FirstNameMap(t *testing.T) {
	j := JsonName{
		FirstName: map[string]interface{}{
			"value": "John",
			"more":  []interface{}{"Paul"},
		},
		LastName: "Doe",
	}
	fn, err := ParseFullName(j, NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("FirstName = %q, want John", fn.FirstNamePart().Value)
	}
	if !fn.FirstNamePart().HasMore() {
		t.Error("FirstNamePart should have more")
	}
}

func TestParseFullName_LastNameMap(t *testing.T) {
	j := JsonName{
		FirstName: "John",
		LastName: map[string]interface{}{
			"father": "Smith",
			"mother": "Jones",
		},
	}
	fn, err := ParseFullName(j, NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.LastNamePart().Value != "Smith" {
		t.Errorf("LastName = %q, want Smith", fn.LastNamePart().Value)
	}
	if fn.LastNamePart().Mother != "Jones" {
		t.Errorf("Mother = %q, want Jones", fn.LastNamePart().Mother)
	}
}

func TestParseFullName_MiddleNameInterfaceSlice(t *testing.T) {
	j := JsonName{
		FirstName:  "John",
		MiddleName: []interface{}{"Paul", "George"},
		LastName:   "Doe",
	}
	fn, err := ParseFullName(j, NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(fn.MiddleNames()) != 2 {
		t.Errorf("MiddleNames count = %d, want 2", len(fn.MiddleNames()))
	}
}
