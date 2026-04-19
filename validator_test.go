package namefully

import "testing"

// ---------------------------------------------------------------------------
// validateNamon
// ---------------------------------------------------------------------------

func TestValidateNamon_Valid(t *testing.T) {
	valid := []string{
		"John",
		"Marie",
		"José",
		"François",
		"O'Brien",
		"Jean-Pierre",
		"Müller",
		"Ana",
		"Ñoño",
		"Алексей",
	}
	for _, name := range valid {
		if err := validateNamon(name); err != nil {
			t.Errorf("validateNamon(%q) returned error: %v", name, err)
		}
	}
}

func TestValidateNamon_Invalid(t *testing.T) {
	invalid := []string{
		"",
		"123",
		"john@",
		"hello!",
		"foo#bar",
		"test$",
	}
	for _, name := range invalid {
		if err := validateNamon(name); err == nil {
			t.Errorf("validateNamon(%q) = nil, want error", name)
		}
	}
}

func TestValidateNamon_ErrorType(t *testing.T) {
	err := validateNamon("123")
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsValidationError(err) {
		t.Errorf("expected ValidationError, got %T", err)
	}
}

// ---------------------------------------------------------------------------
// validateStringSliceIndex
// ---------------------------------------------------------------------------

func TestValidateStringSliceIndex_Valid(t *testing.T) {
	tests := [][]string{
		{"John", "Doe"},
		{"John", "Marie", "Doe"},
		{"Mr", "John", "Marie", "Doe"},
		{"Mr", "John", "Marie", "Doe", "Jr"},
	}
	for _, names := range tests {
		if err := validateStringSliceIndex(names); err != nil {
			t.Errorf("validateStringSliceIndex(%v) returned error: %v", names, err)
		}
	}
}

func TestValidateStringSliceIndex_Empty(t *testing.T) {
	if err := validateStringSliceIndex(nil); err == nil {
		t.Error("validateStringSliceIndex(nil) = nil, want error")
	}
	if err := validateStringSliceIndex([]string{}); err == nil {
		t.Error("validateStringSliceIndex([]) = nil, want error")
	}
}

func TestValidateStringSliceIndex_TooFew(t *testing.T) {
	if err := validateStringSliceIndex([]string{"John"}); err == nil {
		t.Error("validateStringSliceIndex([1]) = nil, want error")
	}
}

func TestValidateStringSliceIndex_TooMany(t *testing.T) {
	if err := validateStringSliceIndex([]string{"a", "b", "c", "d", "e", "f"}); err == nil {
		t.Error("validateStringSliceIndex([6]) = nil, want error")
	}
}

func TestValidateStringSliceIndex_ErrorType(t *testing.T) {
	err := validateStringSliceIndex([]string{"only"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsInputError(err) {
		t.Errorf("expected InputError, got %T", err)
	}
}

// ---------------------------------------------------------------------------
// validateNameSlice
// ---------------------------------------------------------------------------

func TestValidateNameSlice_Valid(t *testing.T) {
	names := []Name{
		{Value: "John", Type: FirstType},
		{Value: "Doe", Type: LastType},
	}
	if err := validateNameSlice(names); err != nil {
		t.Errorf("validateNameSlice returned error: %v", err)
	}
}

func TestValidateNameSlice_WithMiddle(t *testing.T) {
	names := []Name{
		{Value: "John", Type: FirstType},
		{Value: "Marie", Type: MiddleType},
		{Value: "Doe", Type: LastType},
	}
	if err := validateNameSlice(names); err != nil {
		t.Errorf("validateNameSlice returned error: %v", err)
	}
}

func TestValidateNameSlice_MissingFirst(t *testing.T) {
	names := []Name{
		{Value: "Marie", Type: MiddleType},
		{Value: "Doe", Type: LastType},
	}
	if err := validateNameSlice(names); err == nil {
		t.Error("validateNameSlice missing first = nil, want error")
	}
}

func TestValidateNameSlice_MissingLast(t *testing.T) {
	names := []Name{
		{Value: "John", Type: FirstType},
		{Value: "Marie", Type: MiddleType},
	}
	if err := validateNameSlice(names); err == nil {
		t.Error("validateNameSlice missing last = nil, want error")
	}
}

func TestValidateNameSlice_TooFew(t *testing.T) {
	names := []Name{
		{Value: "John", Type: FirstType},
	}
	if err := validateNameSlice(names); err == nil {
		t.Error("validateNameSlice with 1 element = nil, want error")
	}
}

func TestValidateNameSlice_Empty(t *testing.T) {
	if err := validateNameSlice(nil); err == nil {
		t.Error("validateNameSlice(nil) = nil, want error")
	}
}

// ---------------------------------------------------------------------------
// validateNamaKeys
// ---------------------------------------------------------------------------

func TestValidateNamaKeys_Valid(t *testing.T) {
	nama := map[Namon]string{
		FirstType: "John",
		LastType:  "Doe",
	}
	if err := validateNamaKeys(nama); err != nil {
		t.Errorf("validateNamaKeys returned error: %v", err)
	}
}

func TestValidateNamaKeys_WithAll(t *testing.T) {
	nama := map[Namon]string{
		PrefixType: "Mr",
		FirstType:  "John",
		MiddleType: "Paul",
		LastType:   "Doe",
		SuffixType: "Jr",
	}
	if err := validateNamaKeys(nama); err != nil {
		t.Errorf("validateNamaKeys returned error: %v", err)
	}
}

func TestValidateNamaKeys_Empty(t *testing.T) {
	if err := validateNamaKeys(map[Namon]string{}); err == nil {
		t.Error("validateNamaKeys({}) = nil, want error")
	}
}

func TestValidateNamaKeys_MissingFirstName(t *testing.T) {
	nama := map[Namon]string{
		LastType:   "Doe",
		PrefixType: "Mr",
	}
	if err := validateNamaKeys(nama); err == nil {
		t.Error("validateNamaKeys missing firstName = nil, want error")
	}
}

func TestValidateNamaKeys_MissingLastName(t *testing.T) {
	nama := map[Namon]string{
		FirstType:  "John",
		PrefixType: "Mr",
	}
	if err := validateNamaKeys(nama); err == nil {
		t.Error("validateNamaKeys missing lastName = nil, want error")
	}
}

func TestValidateNamaKeys_TooFew(t *testing.T) {
	nama := map[Namon]string{
		FirstType: "John",
	}
	if err := validateNamaKeys(nama); err == nil {
		t.Error("validateNamaKeys with 1 key = nil, want error")
	}
}

// ---------------------------------------------------------------------------
// validateNama
// ---------------------------------------------------------------------------

func TestValidateNama_Valid(t *testing.T) {
	nama := map[Namon]string{
		FirstType: "John",
		LastType:  "Doe",
	}
	if err := validateNama(nama); err != nil {
		t.Errorf("validateNama returned error: %v", err)
	}
}

func TestValidateNama_ValidWithOptional(t *testing.T) {
	nama := map[Namon]string{
		PrefixType: "Mr",
		FirstType:  "John",
		LastType:   "Doe",
		SuffixType: "Jr",
	}
	if err := validateNama(nama); err != nil {
		t.Errorf("validateNama returned error: %v", err)
	}
}

func TestValidateNama_InvalidFirstName(t *testing.T) {
	nama := map[Namon]string{
		FirstType: "123",
		LastType:  "Doe",
	}
	if err := validateNama(nama); err == nil {
		t.Error("validateNama with invalid firstName = nil, want error")
	}
}

func TestValidateNama_InvalidLastName(t *testing.T) {
	nama := map[Namon]string{
		FirstType: "John",
		LastType:  "456",
	}
	if err := validateNama(nama); err == nil {
		t.Error("validateNama with invalid lastName = nil, want error")
	}
}

func TestValidateNama_InvalidPrefix(t *testing.T) {
	nama := map[Namon]string{
		PrefixType: "123",
		FirstType:  "John",
		LastType:   "Doe",
	}
	if err := validateNama(nama); err == nil {
		t.Error("validateNama with invalid prefix = nil, want error")
	}
}

func TestValidateNama_InvalidSuffix(t *testing.T) {
	nama := map[Namon]string{
		FirstType:  "John",
		LastType:   "Doe",
		SuffixType: "!@#",
	}
	if err := validateNama(nama); err == nil {
		t.Error("validateNama with invalid suffix = nil, want error")
	}
}

func TestValidateNama_MissingKeys(t *testing.T) {
	nama := map[Namon]string{
		FirstType: "John",
	}
	if err := validateNama(nama); err == nil {
		t.Error("validateNama missing keys = nil, want error")
	}
}

// ---------------------------------------------------------------------------
// validateStringSlice
// ---------------------------------------------------------------------------

func TestValidateStringSlice_Valid_TwoParts(t *testing.T) {
	idx := IndexFor(ByFirstName, 2)
	if err := validateStringSlice([]string{"John", "Doe"}, idx); err != nil {
		t.Errorf("validateStringSlice([2]) returned error: %v", err)
	}
}

func TestValidateStringSlice_Valid_ThreeParts(t *testing.T) {
	idx := IndexFor(ByFirstName, 3)
	if err := validateStringSlice([]string{"John", "Paul", "Doe"}, idx); err != nil {
		t.Errorf("validateStringSlice([3]) returned error: %v", err)
	}
}

func TestValidateStringSlice_Valid_FourParts(t *testing.T) {
	idx := IndexFor(ByFirstName, 4)
	if err := validateStringSlice([]string{"Mr", "John", "Paul", "Doe"}, idx); err != nil {
		t.Errorf("validateStringSlice([4]) returned error: %v", err)
	}
}

func TestValidateStringSlice_Valid_FiveParts(t *testing.T) {
	idx := IndexFor(ByFirstName, 5)
	if err := validateStringSlice([]string{"Mr", "John", "Paul", "Doe", "Jr"}, idx); err != nil {
		t.Errorf("validateStringSlice([5]) returned error: %v", err)
	}
}

func TestValidateStringSlice_Empty(t *testing.T) {
	idx := IndexFor(ByFirstName, 2)
	if err := validateStringSlice([]string{}, idx); err == nil {
		t.Error("validateStringSlice([]) = nil, want error")
	}
}

func TestValidateStringSlice_TooMany(t *testing.T) {
	idx := IndexFor(ByFirstName, 5)
	if err := validateStringSlice([]string{"a", "b", "c", "d", "e", "f"}, idx); err == nil {
		t.Error("validateStringSlice([6]) = nil, want error")
	}
}

func TestValidateStringSlice_InvalidFirstName(t *testing.T) {
	idx := IndexFor(ByFirstName, 2)
	if err := validateStringSlice([]string{"123", "Doe"}, idx); err == nil {
		t.Error("validateStringSlice with invalid firstName = nil, want error")
	}
}

func TestValidateStringSlice_InvalidLastName(t *testing.T) {
	idx := IndexFor(ByFirstName, 2)
	if err := validateStringSlice([]string{"John", "123"}, idx); err == nil {
		t.Error("validateStringSlice with invalid lastName = nil, want error")
	}
}

func TestValidateStringSlice_InvalidMiddle(t *testing.T) {
	idx := IndexFor(ByFirstName, 3)
	if err := validateStringSlice([]string{"John", "123", "Doe"}, idx); err == nil {
		t.Error("validateStringSlice with invalid middleName = nil, want error")
	}
}

func TestValidateStringSlice_InvalidPrefix(t *testing.T) {
	idx := IndexFor(ByFirstName, 4)
	if err := validateStringSlice([]string{"123", "John", "Paul", "Doe"}, idx); err == nil {
		t.Error("validateStringSlice with invalid prefix = nil, want error")
	}
}

func TestValidateStringSlice_InvalidSuffix(t *testing.T) {
	idx := IndexFor(ByFirstName, 5)
	if err := validateStringSlice([]string{"Mr", "John", "Paul", "Doe", "!@#"}, idx); err == nil {
		t.Error("validateStringSlice with invalid suffix = nil, want error")
	}
}
