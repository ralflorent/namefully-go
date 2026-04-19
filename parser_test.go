package namefully

import "testing"

// ---------------------------------------------------------------------------
// Direct parser tests (unexported types, same package)
// ---------------------------------------------------------------------------

func TestStringParser(t *testing.T) {
	p := &stringParser{raw: "John Smith"}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want %q", fn.FirstNamePart().Value, "John")
	}
	if fn.LastNamePart().Value != "Smith" {
		t.Errorf("last = %q, want %q", fn.LastNamePart().Value, "Smith")
	}
}

func TestArrayStringParser_TwoParts(t *testing.T) {
	p := &arrayStringParser{raw: []string{"John", "Smith"}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want %q", fn.FirstNamePart().Value, "John")
	}
	if fn.LastNamePart().Value != "Smith" {
		t.Errorf("last = %q, want %q", fn.LastNamePart().Value, "Smith")
	}
	if len(fn.MiddleNames()) != 0 {
		t.Errorf("middle names count = %d, want 0", len(fn.MiddleNames()))
	}
}

func TestArrayStringParser_ThreeParts(t *testing.T) {
	p := &arrayStringParser{raw: []string{"John", "Ben", "Smith"}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want %q", fn.FirstNamePart().Value, "John")
	}
	if fn.LastNamePart().Value != "Smith" {
		t.Errorf("last = %q, want %q", fn.LastNamePart().Value, "Smith")
	}
	mids := fn.MiddleNames()
	if len(mids) != 1 || mids[0].Value != "Ben" {
		t.Errorf("middle = %v, want [Ben]", mids)
	}
}

func TestArrayStringParser_FiveParts(t *testing.T) {
	p := &arrayStringParser{raw: []string{"Mr", "John", "Ben", "Smith", "Jr"}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.Prefix() == nil || fn.Prefix().Value != "Mr" {
		t.Errorf("prefix = %v, want Mr", fn.Prefix())
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want %q", fn.FirstNamePart().Value, "John")
	}
	mids := fn.MiddleNames()
	if len(mids) != 1 || mids[0].Value != "Ben" {
		t.Errorf("middle = %v, want [Ben]", mids)
	}
	if fn.LastNamePart().Value != "Smith" {
		t.Errorf("last = %q, want %q", fn.LastNamePart().Value, "Smith")
	}
	if fn.SuffixPart() == nil || fn.SuffixPart().Value != "Jr" {
		t.Errorf("suffix = %v, want Jr", fn.SuffixPart())
	}
}

func TestNamaParser(t *testing.T) {
	p := &namaParser{raw: JsonName{
		FirstName:  "John",
		MiddleName: "Ben",
		LastName:   "Smith",
	}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want %q", fn.FirstNamePart().Value, "John")
	}
	mids := fn.MiddleNames()
	if len(mids) != 1 || mids[0].Value != "Ben" {
		t.Errorf("middle = %v, want [Ben]", mids)
	}
	if fn.LastNamePart().Value != "Smith" {
		t.Errorf("last = %q, want %q", fn.LastNamePart().Value, "Smith")
	}
}

func TestArrayNameParser(t *testing.T) {
	p := &arrayNameParser{raw: []Name{
		{Value: "John", Type: FirstType},
		{Value: "Ben", Type: MiddleType},
		{Value: "Smith", Type: LastType},
	}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want %q", fn.FirstNamePart().Value, "John")
	}
	mids := fn.MiddleNames()
	if len(mids) != 1 || mids[0].Value != "Ben" {
		t.Errorf("middle = %v, want [Ben]", mids)
	}
	if fn.LastNamePart().Value != "Smith" {
		t.Errorf("last = %q, want %q", fn.LastNamePart().Value, "Smith")
	}
}

func TestMonoParser(t *testing.T) {
	p := &monoParser{raw: "Plato"}
	fn, err := p.Parse(NewConfig(WithMono(true)))
	if err != nil {
		t.Fatal(err)
	}
	if !fn.IsMono() {
		t.Error("expected mononym")
	}
	if fn.String() != "Plato" {
		t.Errorf("String() = %q, want %q", fn.String(), "Plato")
	}
}

// ---------------------------------------------------------------------------
// BuildParser
// ---------------------------------------------------------------------------

func TestBuildParser_TwoParts(t *testing.T) {
	p, err := BuildParser("John Smith")
	if err != nil {
		t.Fatal(err)
	}
	n, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	if n.First() != "John" {
		t.Errorf("First() = %q, want %q", n.First(), "John")
	}
	if n.Last() != "Smith" {
		t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
	}
}

func TestBuildParser_ThreeParts(t *testing.T) {
	p, err := BuildParser("John Ben Smith")
	if err != nil {
		t.Fatal(err)
	}
	n, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	if n.First() != "John" {
		t.Errorf("First() = %q, want %q", n.First(), "John")
	}
	mn := n.MiddleName()
	if len(mn) != 1 || mn[0] != "Ben" {
		t.Errorf("MiddleName() = %v, want [Ben]", mn)
	}
	if n.Last() != "Smith" {
		t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
	}
}

func TestBuildParser_FourPlusParts(t *testing.T) {
	p, err := BuildParser("John Ben Alex Smith")
	if err != nil {
		t.Fatal(err)
	}
	n, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	if n.First() != "John" {
		t.Errorf("First() = %q, want %q", n.First(), "John")
	}
	mn := n.MiddleName()
	if len(mn) != 2 || mn[0] != "Ben" || mn[1] != "Alex" {
		t.Errorf("MiddleName() = %v, want [Ben Alex]", mn)
	}
	if n.Last() != "Smith" {
		t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
	}
}

func TestBuildParser_WithNameIndex(t *testing.T) {
	idx := NameIndex{
		Prefix:     -1,
		FirstName:  1,
		MiddleName: -1,
		LastName:   0,
		Suffix:     -1,
	}
	p, err := BuildParser("Smith John", idx)
	if err != nil {
		t.Fatal(err)
	}
	n, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	if n.First() != "John" {
		t.Errorf("First() = %q, want %q", n.First(), "John")
	}
	if n.Last() != "Smith" {
		t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
	}
}

func TestBuildParser_TooFewParts(t *testing.T) {
	_, err := BuildParser("John")
	if err == nil {
		t.Error("expected error for single name part")
	}
}

// ---------------------------------------------------------------------------
// Parser nil config paths
// ---------------------------------------------------------------------------

func TestStringParser_NilConfig(t *testing.T) {
	p := &stringParser{raw: "John Smith"}
	fn, err := p.Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want John", fn.FirstNamePart().Value)
	}
}

func TestArrayStringParser_NilConfig(t *testing.T) {
	p := &arrayStringParser{raw: []string{"John", "Smith"}}
	fn, err := p.Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want John", fn.FirstNamePart().Value)
	}
}

func TestNamaParser_NilConfig(t *testing.T) {
	p := &namaParser{raw: JsonName{
		FirstName: "John",
		LastName:  "Smith",
	}}
	fn, err := p.Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want John", fn.FirstNamePart().Value)
	}
}

func TestArrayNameParser_NilConfig(t *testing.T) {
	p := &arrayNameParser{raw: []Name{
		{Value: "John", Type: FirstType},
		{Value: "Smith", Type: LastType},
	}}
	fn, err := p.Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want John", fn.FirstNamePart().Value)
	}
}

func TestMonoParser_NilConfig(t *testing.T) {
	p := &monoParser{raw: "Plato"}
	fn, err := p.Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !fn.IsMono() {
		t.Error("expected mononym")
	}
}

// ---------------------------------------------------------------------------
// MonoParser with Name type
// ---------------------------------------------------------------------------

func TestMonoParser_WithName(t *testing.T) {
	p := &monoParser{raw: Name{Value: "Plato", Type: LastType}}
	fn, err := p.Parse(NewConfig(WithMono(true)))
	if err != nil {
		t.Fatal(err)
	}
	if !fn.IsMono() {
		t.Error("expected mononym")
	}
	if fn.LastNamePart().Value != "Plato" {
		t.Errorf("LastName = %q, want Plato", fn.LastNamePart().Value)
	}
}

func TestMonoParser_WithNamePtr(t *testing.T) {
	p := &monoParser{raw: &Name{Value: "Madonna", Type: FirstType}}
	fn, err := p.Parse(NewConfig(WithMono(true)))
	if err != nil {
		t.Fatal(err)
	}
	if !fn.IsMono() {
		t.Error("expected mononym")
	}
}

func TestMonoParser_UnsupportedType(t *testing.T) {
	p := &monoParser{raw: 42}
	_, err := p.Parse(NewConfig(WithMono(true)))
	if err == nil {
		t.Error("expected error for unsupported mononym type")
	}
}

func TestMonoParser_WithValidation(t *testing.T) {
	p := &monoParser{raw: "123"}
	_, err := p.Parse(NewConfig(WithMono(true), WithBypass(false)))
	if err == nil {
		t.Error("expected validation error for invalid mononym")
	}
}

// ---------------------------------------------------------------------------
// ArrayStringParser with mono
// ---------------------------------------------------------------------------

func TestArrayStringParser_Mono(t *testing.T) {
	p := &arrayStringParser{raw: []string{"Plato"}}
	fn, err := p.Parse(NewConfig(WithMono(true)))
	if err != nil {
		t.Fatal(err)
	}
	if !fn.IsMono() {
		t.Error("expected mononym")
	}
}

// ---------------------------------------------------------------------------
// ArrayNameParser with mono
// ---------------------------------------------------------------------------

func TestArrayNameParser_Mono(t *testing.T) {
	p := &arrayNameParser{raw: []Name{{Value: "Plato", Type: FirstType}}}
	fn, err := p.Parse(NewConfig(WithMono(true)))
	if err != nil {
		t.Fatal(err)
	}
	if !fn.IsMono() {
		t.Error("expected mononym")
	}
}

// ---------------------------------------------------------------------------
// ArrayStringParser with validation (bypass=false)
// ---------------------------------------------------------------------------

func TestArrayStringParser_WithValidation(t *testing.T) {
	p := &arrayStringParser{raw: []string{"John", "Smith"}}
	fn, err := p.Parse(NewConfig(WithBypass(false)))
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want John", fn.FirstNamePart().Value)
	}
}

func TestArrayStringParser_WithValidation_Invalid(t *testing.T) {
	p := &arrayStringParser{raw: []string{"123", "Smith"}}
	_, err := p.Parse(NewConfig(WithBypass(false)))
	if err == nil {
		t.Error("expected validation error")
	}
}

func TestArrayStringParser_FourParts(t *testing.T) {
	p := &arrayStringParser{raw: []string{"Mr", "John", "Ben", "Smith"}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.Prefix() == nil || fn.Prefix().Value != "Mr" {
		t.Errorf("prefix = %v, want Mr", fn.Prefix())
	}
}

// ---------------------------------------------------------------------------
// NamaParser with validation (bypass=false)
// ---------------------------------------------------------------------------

func TestNamaParser_WithValidation(t *testing.T) {
	p := &namaParser{raw: JsonName{
		FirstName: "John",
		LastName:  "Smith",
	}}
	fn, err := p.Parse(NewConfig(WithBypass(false)))
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want John", fn.FirstNamePart().Value)
	}
}

// ---------------------------------------------------------------------------
// NamaParser with various JsonName types
// ---------------------------------------------------------------------------

func TestNamaParser_FirstNameJSON(t *testing.T) {
	p := &namaParser{raw: JsonName{
		FirstName: FirstNameJSON{Value: "John", More: []string{"Paul"}},
		LastName:  "Smith",
	}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want John", fn.FirstNamePart().Value)
	}
}

func TestNamaParser_FirstNameMap(t *testing.T) {
	p := &namaParser{raw: JsonName{
		FirstName: map[string]interface{}{"value": "John"},
		LastName:  "Smith",
	}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.FirstNamePart().Value != "John" {
		t.Errorf("first = %q, want John", fn.FirstNamePart().Value)
	}
}

func TestNamaParser_LastNameJSON(t *testing.T) {
	p := &namaParser{raw: JsonName{
		FirstName: "John",
		LastName:  LastNameJSON{Father: "Smith", Mother: "Jones"},
	}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.LastNamePart().Value != "Smith" {
		t.Errorf("last = %q, want Smith", fn.LastNamePart().Value)
	}
}

func TestNamaParser_LastNameMap(t *testing.T) {
	p := &namaParser{raw: JsonName{
		FirstName: "John",
		LastName:  map[string]interface{}{"father": "Smith"},
	}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.LastNamePart().Value != "Smith" {
		t.Errorf("last = %q, want Smith", fn.LastNamePart().Value)
	}
}

func TestNamaParser_MiddleNameSlice(t *testing.T) {
	p := &namaParser{raw: JsonName{
		FirstName:  "John",
		MiddleName: []string{"Ben", "Paul"},
		LastName:   "Smith",
	}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(fn.MiddleNames()) != 2 {
		t.Errorf("middle count = %d, want 2", len(fn.MiddleNames()))
	}
}

func TestNamaParser_MiddleNameInterfaceSlice(t *testing.T) {
	p := &namaParser{raw: JsonName{
		FirstName:  "John",
		MiddleName: []interface{}{"Ben"},
		LastName:   "Smith",
	}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(fn.MiddleNames()) != 1 {
		t.Errorf("middle count = %d, want 1", len(fn.MiddleNames()))
	}
}

// ---------------------------------------------------------------------------
// ArrayNameParser with prefix/suffix
// ---------------------------------------------------------------------------

func TestArrayNameParser_WithPrefixSuffix(t *testing.T) {
	p := &arrayNameParser{raw: []Name{
		{Value: "Mr", Type: PrefixType},
		{Value: "John", Type: FirstType},
		{Value: "Ben", Type: MiddleType},
		{Value: "Smith", Type: LastType},
		{Value: "Jr", Type: SuffixType},
	}}
	fn, err := p.Parse(NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if fn.Prefix() == nil || fn.Prefix().Value != "Mr" {
		t.Errorf("prefix = %v, want Mr", fn.Prefix())
	}
	if fn.SuffixPart() == nil || fn.SuffixPart().Value != "Jr" {
		t.Errorf("suffix = %v, want Jr", fn.SuffixPart())
	}
}
