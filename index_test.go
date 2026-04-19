package namefully

import "testing"

// ---------------------------------------------------------------------------
// BaseIndex
// ---------------------------------------------------------------------------

func TestBaseIndex(t *testing.T) {
	idx := BaseIndex()
	if idx.Prefix != -1 {
		t.Errorf("Prefix = %d, want -1", idx.Prefix)
	}
	if idx.FirstName != 0 {
		t.Errorf("FirstName = %d, want 0", idx.FirstName)
	}
	if idx.MiddleName != -1 {
		t.Errorf("MiddleName = %d, want -1", idx.MiddleName)
	}
	if idx.LastName != 1 {
		t.Errorf("LastName = %d, want 1", idx.LastName)
	}
	if idx.Suffix != -1 {
		t.Errorf("Suffix = %d, want -1", idx.Suffix)
	}
}

// ---------------------------------------------------------------------------
// IndexFor - ByFirstName
// ---------------------------------------------------------------------------

func TestIndexFor_ByFirstName_2(t *testing.T) {
	idx := IndexFor(ByFirstName, 2)
	assertIndex(t, idx, -1, 0, -1, 1, -1)
}

func TestIndexFor_ByFirstName_3(t *testing.T) {
	idx := IndexFor(ByFirstName, 3)
	assertIndex(t, idx, -1, 0, 1, 2, -1)
}

func TestIndexFor_ByFirstName_4(t *testing.T) {
	idx := IndexFor(ByFirstName, 4)
	assertIndex(t, idx, 0, 1, 2, 3, -1)
}

func TestIndexFor_ByFirstName_5(t *testing.T) {
	idx := IndexFor(ByFirstName, 5)
	assertIndex(t, idx, 0, 1, 2, 3, 4)
}

func TestIndexFor_ByFirstName_Default(t *testing.T) {
	for _, count := range []int{0, 1, 6, 100} {
		idx := IndexFor(ByFirstName, count)
		assertIndex(t, idx, -1, 0, -1, 1, -1)
	}
}

// ---------------------------------------------------------------------------
// IndexFor - ByLastName
// ---------------------------------------------------------------------------

func TestIndexFor_ByLastName_2(t *testing.T) {
	idx := IndexFor(ByLastName, 2)
	assertIndex(t, idx, -1, 1, -1, 0, -1)
}

func TestIndexFor_ByLastName_3(t *testing.T) {
	idx := IndexFor(ByLastName, 3)
	assertIndex(t, idx, -1, 1, 2, 0, -1)
}

func TestIndexFor_ByLastName_4(t *testing.T) {
	idx := IndexFor(ByLastName, 4)
	assertIndex(t, idx, 0, 2, 3, 1, -1)
}

func TestIndexFor_ByLastName_5(t *testing.T) {
	idx := IndexFor(ByLastName, 5)
	assertIndex(t, idx, 0, 2, 3, 1, 4)
}

func TestIndexFor_ByLastName_Default(t *testing.T) {
	idx := IndexFor(ByLastName, 0)
	assertIndex(t, idx, -1, 0, -1, 1, -1)
}

// ---------------------------------------------------------------------------
// OnlyIndex
// ---------------------------------------------------------------------------

func TestOnlyIndex(t *testing.T) {
	idx := OnlyIndex(3, 0, 1, 2, 4)
	assertIndex(t, idx, 3, 0, 1, 2, 4)
}

func TestOnlyIndex_AllNegative(t *testing.T) {
	idx := OnlyIndex(-1, -1, -1, -1, -1)
	assertIndex(t, idx, -1, -1, -1, -1, -1)
}

// ---------------------------------------------------------------------------
// ToMap
// ---------------------------------------------------------------------------

func TestToMap_BaseIndex(t *testing.T) {
	m := BaseIndex().ToMap()
	if len(m) != 2 {
		t.Errorf("ToMap() len = %d, want 2", len(m))
	}
	if v, ok := m["firstName"]; !ok || v != 0 {
		t.Errorf("ToMap()[firstName] = %d, %v; want 0, true", v, ok)
	}
	if v, ok := m["lastName"]; !ok || v != 1 {
		t.Errorf("ToMap()[lastName] = %d, %v; want 1, true", v, ok)
	}
	if _, ok := m["prefix"]; ok {
		t.Error("ToMap() should not contain prefix for BaseIndex")
	}
}

func TestToMap_FullIndex(t *testing.T) {
	idx := IndexFor(ByFirstName, 5)
	m := idx.ToMap()
	if len(m) != 5 {
		t.Errorf("ToMap() len = %d, want 5", len(m))
	}
	expected := map[string]int{
		"prefix":     0,
		"firstName":  1,
		"middleName": 2,
		"lastName":   3,
		"suffix":     4,
	}
	for k, want := range expected {
		got, ok := m[k]
		if !ok {
			t.Errorf("ToMap() missing key %q", k)
			continue
		}
		if got != want {
			t.Errorf("ToMap()[%q] = %d, want %d", k, got, want)
		}
	}
}

func TestToMap_OnlyPresent(t *testing.T) {
	idx := IndexFor(ByFirstName, 3)
	m := idx.ToMap()
	if len(m) != 3 {
		t.Errorf("ToMap() len = %d, want 3", len(m))
	}
	if _, ok := m["prefix"]; ok {
		t.Error("ToMap() should not include prefix for 3-part index")
	}
	if _, ok := m["suffix"]; ok {
		t.Error("ToMap() should not include suffix for 3-part index")
	}
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func assertIndex(t *testing.T, idx NameIndex, prefix, first, middle, last, suffix int) {
	t.Helper()
	if idx.Prefix != prefix {
		t.Errorf("Prefix = %d, want %d", idx.Prefix, prefix)
	}
	if idx.FirstName != first {
		t.Errorf("FirstName = %d, want %d", idx.FirstName, first)
	}
	if idx.MiddleName != middle {
		t.Errorf("MiddleName = %d, want %d", idx.MiddleName, middle)
	}
	if idx.LastName != last {
		t.Errorf("LastName = %d, want %d", idx.LastName, last)
	}
	if idx.Suffix != suffix {
		t.Errorf("Suffix = %d, want %d", idx.Suffix, suffix)
	}
}
