package namefully

import "testing"

func TestNewBuilder(t *testing.T) {
	b := NewBuilder()
	if b.Size() != 0 {
		t.Errorf("Size() = %d, want 0", b.Size())
	}
}

func TestBuilder_AddAndSize(t *testing.T) {
	b := NewBuilder()
	b.Add(Name{Value: "John", Type: FirstType})
	if b.Size() != 1 {
		t.Errorf("Size() after one Add = %d, want 1", b.Size())
	}
	b.Add(Name{Value: "Smith", Type: LastType})
	if b.Size() != 2 {
		t.Errorf("Size() after two Adds = %d, want 2", b.Size())
	}
}

func TestBuilder_AddFirst(t *testing.T) {
	b := NewBuilder()
	b.Add(Name{Value: "Smith", Type: LastType})
	b.AddFirst(Name{Value: "John", Type: FirstType})

	n, err := b.Build()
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

func TestBuilder_AddLast(t *testing.T) {
	b := NewBuilder()
	b.Add(Name{Value: "John", Type: FirstType})
	b.AddLast(Name{Value: "Smith", Type: LastType})

	n, err := b.Build()
	if err != nil {
		t.Fatal(err)
	}
	if n.Last() != "Smith" {
		t.Errorf("Last() = %q, want %q", n.Last(), "Smith")
	}
}

func TestBuilder_Remove(t *testing.T) {
	b := NewBuilder()
	mid := Name{Value: "Ben", Type: MiddleType}
	b.Add(
		Name{Value: "John", Type: FirstType},
		mid,
		Name{Value: "Smith", Type: LastType},
	)
	if b.Size() != 3 {
		t.Errorf("Size() before remove = %d, want 3", b.Size())
	}

	if ok := b.Remove(mid); !ok {
		t.Error("Remove() = false, want true")
	}
	if b.Size() != 2 {
		t.Errorf("Size() after remove = %d, want 2", b.Size())
	}

	if ok := b.Remove(Name{Value: "Nonexistent", Type: MiddleType}); ok {
		t.Error("Remove() = true for missing name, want false")
	}
}

func TestBuilder_RemoveFirst(t *testing.T) {
	b := NewBuilder()
	b.Add(
		Name{Value: "John", Type: FirstType},
		Name{Value: "Smith", Type: LastType},
	)

	removed := b.RemoveFirst()
	if removed == nil {
		t.Fatal("RemoveFirst() = nil, want non-nil")
	}
	if removed.Value != "John" {
		t.Errorf("RemoveFirst().Value = %q, want %q", removed.Value, "John")
	}
	if b.Size() != 1 {
		t.Errorf("Size() = %d, want 1", b.Size())
	}
}

func TestBuilder_RemoveFirst_Empty(t *testing.T) {
	b := NewBuilder()
	if got := b.RemoveFirst(); got != nil {
		t.Errorf("RemoveFirst() on empty = %v, want nil", got)
	}
}

func TestBuilder_RemoveLast(t *testing.T) {
	b := NewBuilder()
	b.Add(
		Name{Value: "John", Type: FirstType},
		Name{Value: "Smith", Type: LastType},
	)

	removed := b.RemoveLast()
	if removed == nil {
		t.Fatal("RemoveLast() = nil, want non-nil")
	}
	if removed.Value != "Smith" {
		t.Errorf("RemoveLast().Value = %q, want %q", removed.Value, "Smith")
	}
	if b.Size() != 1 {
		t.Errorf("Size() = %d, want 1", b.Size())
	}
}

func TestBuilder_RemoveLast_Empty(t *testing.T) {
	b := NewBuilder()
	if got := b.RemoveLast(); got != nil {
		t.Errorf("RemoveLast() on empty = %v, want nil", got)
	}
}

func TestBuilder_Clear(t *testing.T) {
	b := NewBuilder()
	b.Add(
		Name{Value: "John", Type: FirstType},
		Name{Value: "Smith", Type: LastType},
	)
	b.Clear()
	if b.Size() != 0 {
		t.Errorf("Size() after Clear = %d, want 0", b.Size())
	}
}

func TestBuilder_Build(t *testing.T) {
	b := NewBuilder()
	b.Add(
		Name{Value: "John", Type: FirstType},
		Name{Value: "Smith", Type: LastType},
	)

	n, err := b.Build()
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

func TestBuilder_BuildError_NoFirstName(t *testing.T) {
	b := NewBuilder()
	b.Add(
		Name{Value: "Ben", Type: MiddleType},
		Name{Value: "Smith", Type: LastType},
	)
	_, err := b.Build()
	if err == nil {
		t.Error("expected error when building without first name")
	}
}

func TestBuilder_BuildError_NoLastName(t *testing.T) {
	b := NewBuilder()
	b.Add(
		Name{Value: "John", Type: FirstType},
		Name{Value: "Ben", Type: MiddleType},
	)
	_, err := b.Build()
	if err == nil {
		t.Error("expected error when building without last name")
	}
}

func TestBuilder_BuildWithOptions(t *testing.T) {
	b := NewBuilder(WithOrder(ByFirstName))
	b.Add(
		Name{Value: "John", Type: FirstType},
		Name{Value: "Smith", Type: LastType},
	)

	n, err := b.Build(WithOrder(ByLastName))
	if err != nil {
		t.Fatal(err)
	}
	if n.Config().OrderedBy != ByLastName {
		t.Errorf("OrderedBy = %q, want %q", n.Config().OrderedBy, ByLastName)
	}
	if got := n.FullName(); got != "Smith John" {
		t.Errorf("FullName() = %q, want %q", got, "Smith John")
	}
}
