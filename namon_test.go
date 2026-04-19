package namefully

import "testing"

func TestNamon_IotaValues(t *testing.T) {
	tests := []struct {
		n    Namon
		want int
	}{
		{PrefixType, 0},
		{FirstType, 1},
		{MiddleType, 2},
		{LastType, 3},
		{SuffixType, 4},
	}
	for _, tt := range tests {
		if int(tt.n) != tt.want {
			t.Errorf("Namon %v = %d, want %d", tt.n, int(tt.n), tt.want)
		}
	}
}

func TestNamon_String(t *testing.T) {
	tests := []struct {
		n    Namon
		want string
	}{
		{PrefixType, "prefix"},
		{FirstType, "firstName"},
		{MiddleType, "middleName"},
		{LastType, "lastName"},
		{SuffixType, "suffix"},
		{Namon(-1), "unknown"},
		{Namon(99), "unknown"},
	}
	for _, tt := range tests {
		if got := tt.n.String(); got != tt.want {
			t.Errorf("Namon(%d).String() = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestNamonValues(t *testing.T) {
	vals := NamonValues()
	if len(vals) != 5 {
		t.Fatalf("NamonValues() returned %d items, want 5", len(vals))
	}
	expected := []Namon{PrefixType, FirstType, MiddleType, LastType, SuffixType}
	for i, v := range vals {
		if v != expected[i] {
			t.Errorf("NamonValues()[%d] = %v, want %v", i, v, expected[i])
		}
	}
}

func TestNamonFromString(t *testing.T) {
	tests := []struct {
		key    string
		want   Namon
		wantOk bool
	}{
		{"prefix", PrefixType, true},
		{"firstName", FirstType, true},
		{"middleName", MiddleType, true},
		{"lastName", LastType, true},
		{"suffix", SuffixType, true},
		{"Prefix", 0, false},
		{"FIRSTNAME", 0, false},
		{"unknown", 0, false},
		{"", 0, false},
	}
	for _, tt := range tests {
		got, ok := NamonFromString(tt.key)
		if ok != tt.wantOk {
			t.Errorf("NamonFromString(%q) ok = %v, want %v", tt.key, ok, tt.wantOk)
		}
		if ok && got != tt.want {
			t.Errorf("NamonFromString(%q) = %v, want %v", tt.key, got, tt.want)
		}
	}
}

func TestCastNamon_ValidAliases(t *testing.T) {
	tests := []struct {
		key  string
		want Namon
	}{
		{"prefix", PrefixType},
		{"px", PrefixType},
		{"p", PrefixType},
		{"PX", PrefixType},

		{"firstname", FirstType},
		{"first", FirstType},
		{"fn", FirstType},
		{"f", FirstType},
		{"FIRST", FirstType},
		{"Fn", FirstType},

		{"middlename", MiddleType},
		{"middle", MiddleType},
		{"mid", MiddleType},
		{"mn", MiddleType},
		{"m", MiddleType},
		{"MIDDLE", MiddleType},

		{"lastname", LastType},
		{"last", LastType},
		{"ln", LastType},
		{"l", LastType},
		{"LAST", LastType},
		{"Ln", LastType},

		{"suffix", SuffixType},
		{"sx", SuffixType},
		{"s", SuffixType},
		{"SUFFIX", SuffixType},
	}
	for _, tt := range tests {
		got, ok := CastNamon(tt.key)
		if !ok {
			t.Errorf("CastNamon(%q) returned false, want true", tt.key)
			continue
		}
		if got != tt.want {
			t.Errorf("CastNamon(%q) = %v, want %v", tt.key, got, tt.want)
		}
	}
}

func TestCastNamon_Invalid(t *testing.T) {
	invalids := []string{"", "xyz", "name", "123", "prefixname"}
	for _, key := range invalids {
		_, ok := CastNamon(key)
		if ok {
			t.Errorf("CastNamon(%q) returned true, want false", key)
		}
	}
}
