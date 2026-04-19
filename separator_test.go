package namefully

import "testing"

func TestSeparator_Predefined(t *testing.T) {
	tests := []struct {
		sep       Separator
		wantName  string
		wantToken string
	}{
		{SepComma, "comma", ","},
		{SepColon, "colon", ":"},
		{SepDoubleQuote, "doubleQuote", "\""},
		{SepEmpty, "empty", ""},
		{SepHyphen, "hyphen", "-"},
		{SepPeriod, "period", "."},
		{SepSemiColon, "semiColon", ";"},
		{SepSingleQuote, "singleQuote", "'"},
		{SepSpace, "space", " "},
		{SepUnderscore, "underscore", "_"},
	}
	for _, tt := range tests {
		if tt.sep.Name != tt.wantName {
			t.Errorf("Separator %q: Name = %q, want %q", tt.wantName, tt.sep.Name, tt.wantName)
		}
		if tt.sep.Token != tt.wantToken {
			t.Errorf("Separator %q: Token = %q, want %q", tt.wantName, tt.sep.Token, tt.wantToken)
		}
	}
}

func TestSeparator_String(t *testing.T) {
	tests := []struct {
		sep  Separator
		want string
	}{
		{SepComma, "Separator.comma"},
		{SepSpace, "Separator.space"},
		{SepHyphen, "Separator.hyphen"},
		{SepEmpty, "Separator.empty"},
	}
	for _, tt := range tests {
		if got := tt.sep.String(); got != tt.want {
			t.Errorf("Separator.String() = %q, want %q", got, tt.want)
		}
	}
}

func TestSeparators(t *testing.T) {
	seps := Separators()
	if len(seps) != 10 {
		t.Fatalf("Separators() returned %d items, want 10", len(seps))
	}
}

func TestSeparatorTokens(t *testing.T) {
	tokens := SeparatorTokens()
	if len(tokens) != 10 {
		t.Fatalf("SeparatorTokens() returned %d items, want 10", len(tokens))
	}
	expected := []string{",", ":", "\"", "", "-", ".", ";", "'", " ", "_"}
	for i, tok := range tokens {
		if tok != expected[i] {
			t.Errorf("SeparatorTokens()[%d] = %q, want %q", i, tok, expected[i])
		}
	}
}

func TestCastSeparator_ByToken(t *testing.T) {
	tests := []struct {
		token    string
		wantName string
	}{
		{",", "comma"},
		{":", "colon"},
		{"\"", "doubleQuote"},
		{"", "empty"},
		{"-", "hyphen"},
		{".", "period"},
		{";", "semiColon"},
		{"'", "singleQuote"},
		{" ", "space"},
		{"_", "underscore"},
	}
	for _, tt := range tests {
		got, ok := CastSeparator(tt.token)
		if !ok {
			t.Errorf("CastSeparator(%q) returned false, want true", tt.token)
			continue
		}
		if got.Name != tt.wantName {
			t.Errorf("CastSeparator(%q).Name = %q, want %q", tt.token, got.Name, tt.wantName)
		}
	}
}

func TestCastSeparator_ByName(t *testing.T) {
	tests := []struct {
		name     string
		wantName string
	}{
		{"comma", "comma"},
		{"COMMA", "comma"},
		{"Comma", "comma"},
		{"space", "space"},
		{"SPACE", "space"},
		{"hyphen", "hyphen"},
		{"Hyphen", "hyphen"},
		{"underscore", "underscore"},
		{"semiColon", "semiColon"},
		{"SEMICOLON", "semiColon"},
	}
	for _, tt := range tests {
		got, ok := CastSeparator(tt.name)
		if !ok {
			t.Errorf("CastSeparator(%q) returned false, want true", tt.name)
			continue
		}
		if got.Name != tt.wantName {
			t.Errorf("CastSeparator(%q).Name = %q, want %q", tt.name, got.Name, tt.wantName)
		}
	}
}

func TestCastSeparator_Unknown(t *testing.T) {
	unknowns := []string{"pipe", "|", "tab", "unknown", "xyz"}
	for _, key := range unknowns {
		_, ok := CastSeparator(key)
		if ok {
			t.Errorf("CastSeparator(%q) returned true, want false", key)
		}
	}
}
