package namefully

import "testing"

func TestSerializeDeserialize(t *testing.T) {
	original, err := New("John Ben Smith")
	if err != nil {
		t.Fatal(err)
	}

	serialized := original.Serialize()
	restored, err := Deserialize(serialized)
	if err != nil {
		t.Fatal(err)
	}

	if restored.First() != original.First() {
		t.Errorf("First() = %q, want %q", restored.First(), original.First())
	}
	if restored.Last() != original.Last() {
		t.Errorf("Last() = %q, want %q", restored.Last(), original.Last())
	}
	if restored.Full() != original.Full() {
		t.Errorf("Full() = %q, want %q", restored.Full(), original.Full())
	}
}

func TestSerializeDeserializeJSON(t *testing.T) {
	original, err := New("John Ben Smith")
	if err != nil {
		t.Fatal(err)
	}

	data, err := original.SerializeJSON()
	if err != nil {
		t.Fatal(err)
	}

	restored, err := DeserializeJSON(data)
	if err != nil {
		t.Fatal(err)
	}

	if restored.First() != original.First() {
		t.Errorf("First() = %q, want %q", restored.First(), original.First())
	}
	if restored.Last() != original.Last() {
		t.Errorf("Last() = %q, want %q", restored.Last(), original.Last())
	}
	if restored.Full() != original.Full() {
		t.Errorf("Full() = %q, want %q", restored.Full(), original.Full())
	}
}

func TestSerializePreservesConfig(t *testing.T) {
	original, err := New("John Smith", WithOrder(ByLastName), WithEnding(true))
	if err != nil {
		t.Fatal(err)
	}

	s := original.Serialize()

	if s.Config.OrderedBy != string(ByLastName) {
		t.Errorf("OrderedBy = %q, want %q", s.Config.OrderedBy, string(ByLastName))
	}
	if !s.Config.Ending {
		t.Error("Ending = false, want true")
	}
	if s.Config.Separator != " " {
		t.Errorf("Separator = %q, want %q", s.Config.Separator, " ")
	}
	if s.Config.Surname != SurnameFather {
		t.Errorf("Surname = %q, want %q", s.Config.Surname, SurnameFather)
	}
}

func TestDeserializeJSON_InvalidJSON(t *testing.T) {
	_, err := DeserializeJSON([]byte("not valid json"))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestDeserialize_WithPrefixSuffix(t *testing.T) {
	original, err := New([]string{"Mr", "John", "Ben", "Smith", "Jr"})
	if err != nil {
		t.Fatal(err)
	}

	serialized := original.Serialize()
	restored, err := Deserialize(serialized)
	if err != nil {
		t.Fatal(err)
	}

	if restored.Prefix() != original.Prefix() {
		t.Errorf("Prefix() = %q, want %q", restored.Prefix(), original.Prefix())
	}
	if restored.SuffixStr() != original.SuffixStr() {
		t.Errorf("SuffixStr() = %q, want %q", restored.SuffixStr(), original.SuffixStr())
	}
	if restored.First() != original.First() {
		t.Errorf("First() = %q, want %q", restored.First(), original.First())
	}
}

func TestDeserialize_WithTitleUS(t *testing.T) {
	original, err := New([]string{"Mr", "John", "Ben", "Smith"}, WithTitle(TitleUS))
	if err != nil {
		t.Fatal(err)
	}

	serialized := original.Serialize()
	restored, err := Deserialize(serialized)
	if err != nil {
		t.Fatal(err)
	}

	if restored.First() != original.First() {
		t.Errorf("First() = %q, want %q", restored.First(), original.First())
	}
}

func TestDeserialize_WithSurname(t *testing.T) {
	original, err := New("John Smith", WithSurname(SurnameAll))
	if err != nil {
		t.Fatal(err)
	}

	serialized := original.Serialize()
	restored, err := Deserialize(serialized)
	if err != nil {
		t.Fatal(err)
	}

	if restored.Full() != original.Full() {
		t.Errorf("Full() = %q, want %q", restored.Full(), original.Full())
	}
}

func TestSerializeDeserializeJSON_RoundTrip(t *testing.T) {
	original, err := New([]string{"Mr", "John", "Ben", "Smith", "Jr"}, WithEnding(true))
	if err != nil {
		t.Fatal(err)
	}

	data, err := original.SerializeJSON()
	if err != nil {
		t.Fatal(err)
	}

	restored, err := DeserializeJSON(data)
	if err != nil {
		t.Fatal(err)
	}

	if restored.First() != original.First() {
		t.Errorf("First() = %q, want %q", restored.First(), original.First())
	}
	if restored.Last() != original.Last() {
		t.Errorf("Last() = %q, want %q", restored.Last(), original.Last())
	}
}

func TestSerialize_WithMiddleSingle(t *testing.T) {
	original, err := New("John Ben Smith")
	if err != nil {
		t.Fatal(err)
	}

	s := original.Serialize()
	if s.Names.MiddleName == nil {
		t.Error("MiddleName should not be nil")
	}
}

func TestSerialize_WithMultipleMiddle(t *testing.T) {
	original, err := New(JsonName{
		FirstName:  "John",
		MiddleName: []string{"Ben", "Paul"},
		LastName:   "Smith",
	})
	if err != nil {
		t.Fatal(err)
	}

	s := original.Serialize()
	if s.Names.MiddleName == nil {
		t.Error("MiddleName should not be nil for multiple middles")
	}
}

func TestSerialize_WithFirstNameMore(t *testing.T) {
	original, err := New(JsonName{
		FirstName: FirstNameJSON{Value: "Jean", More: []string{"Pierre"}},
		LastName:  "Smith",
	})
	if err != nil {
		t.Fatal(err)
	}

	s := original.Serialize()
	if s.Names.FirstName == nil {
		t.Error("FirstName should not be nil")
	}
}

func TestSerialize_WithMotherLastName(t *testing.T) {
	original, err := New(JsonName{
		FirstName: "John",
		LastName:  LastNameJSON{Father: "Smith", Mother: "Jones"},
	})
	if err != nil {
		t.Fatal(err)
	}

	s := original.Serialize()
	if s.Names.LastName == nil {
		t.Error("LastName should not be nil")
	}
}

func TestDeserializeCompoundNames(t *testing.T) {
	original, err := New(JsonName{
		FirstName: FirstNameJSON{Value: "Jean", More: []string{"Pierre"}},
		LastName:  LastNameJSON{Father: "Smith", Mother: "Jones"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if original.FirstName(true) != "Jean Pierre" {
		t.Errorf("original FirstName(true) = %q, want %q", original.FirstName(true), "Jean Pierre")
	}
	if original.LastNameStr(SurnameAll) != "Smith Jones" {
		t.Errorf("original LastNameStr(All) = %q, want %q", original.LastNameStr(SurnameAll), "Smith Jones")
	}

	serialized := original.Serialize()
	restored, err := Deserialize(serialized)
	if err != nil {
		t.Fatal(err)
	}

	if restored.FirstName(false) != "Jean" {
		t.Errorf("restored FirstName(false) = %q, want %q", restored.FirstName(false), "Jean")
	}
	if restored.Last() != "Smith" {
		t.Errorf("restored Last() = %q, want %q", restored.Last(), "Smith")
	}
}
