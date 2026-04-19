package namefully

import "testing"

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Name != "default" {
		t.Errorf("Name = %q, want %q", cfg.Name, "default")
	}
	if cfg.OrderedBy != ByFirstName {
		t.Errorf("OrderedBy = %q, want %q", cfg.OrderedBy, ByFirstName)
	}
	if cfg.Separator != SepSpace {
		t.Errorf("Separator = %v, want SepSpace", cfg.Separator)
	}
	if cfg.Title != TitleUK {
		t.Errorf("Title = %v, want TitleUK", cfg.Title)
	}
	if cfg.Ending != false {
		t.Error("Ending = true, want false")
	}
	if cfg.Bypass != true {
		t.Error("Bypass = false, want true")
	}
	if cfg.Surname != SurnameFather {
		t.Errorf("Surname = %q, want %q", cfg.Surname, SurnameFather)
	}
	if cfg.Mono != false {
		t.Error("Mono = true, want false")
	}
}

func TestNewConfig_NoOptions(t *testing.T) {
	cfg := NewConfig()
	def := DefaultConfig()

	if cfg.OrderedBy != def.OrderedBy {
		t.Errorf("OrderedBy = %q, want %q", cfg.OrderedBy, def.OrderedBy)
	}
	if cfg.Title != def.Title {
		t.Errorf("Title = %v, want %v", cfg.Title, def.Title)
	}
}

func TestWithOrder(t *testing.T) {
	cfg := NewConfig(WithOrder(ByLastName))
	if cfg.OrderedBy != ByLastName {
		t.Errorf("OrderedBy = %q, want %q", cfg.OrderedBy, ByLastName)
	}
}

func TestWithSeparator(t *testing.T) {
	cfg := NewConfig(WithSeparator(SepHyphen))
	if cfg.Separator != SepHyphen {
		t.Errorf("Separator = %v, want SepHyphen", cfg.Separator)
	}
}

func TestWithTitle(t *testing.T) {
	cfg := NewConfig(WithTitle(TitleUS))
	if cfg.Title != TitleUS {
		t.Errorf("Title = %v, want TitleUS", cfg.Title)
	}
}

func TestWithEnding(t *testing.T) {
	cfg := NewConfig(WithEnding(true))
	if !cfg.Ending {
		t.Error("Ending = false, want true")
	}
}

func TestWithBypass(t *testing.T) {
	cfg := NewConfig(WithBypass(false))
	if cfg.Bypass {
		t.Error("Bypass = true, want false")
	}
}

func TestWithSurname(t *testing.T) {
	cfg := NewConfig(WithSurname(SurnameHyphenated))
	if cfg.Surname != SurnameHyphenated {
		t.Errorf("Surname = %q, want %q", cfg.Surname, SurnameHyphenated)
	}
}

func TestWithMono(t *testing.T) {
	cfg := NewConfig(WithMono(true))
	if !cfg.Mono {
		t.Error("Mono = false, want true")
	}
}

func TestWithName(t *testing.T) {
	cfg := NewConfig(WithName("custom"))
	if cfg.Name != "custom" {
		t.Errorf("Name = %q, want %q", cfg.Name, "custom")
	}
}

func TestNewConfig_MultipleOptions(t *testing.T) {
	cfg := NewConfig(
		WithOrder(ByLastName),
		WithTitle(TitleUS),
		WithEnding(true),
		WithBypass(false),
		WithSurname(SurnameAll),
		WithMono(true),
		WithSeparator(SepComma),
		WithName("multi"),
	)
	if cfg.OrderedBy != ByLastName {
		t.Errorf("OrderedBy = %q, want %q", cfg.OrderedBy, ByLastName)
	}
	if cfg.Title != TitleUS {
		t.Errorf("Title = %v, want TitleUS", cfg.Title)
	}
	if !cfg.Ending {
		t.Error("Ending = false, want true")
	}
	if cfg.Bypass {
		t.Error("Bypass = true, want false")
	}
	if cfg.Surname != SurnameAll {
		t.Errorf("Surname = %q, want %q", cfg.Surname, SurnameAll)
	}
	if !cfg.Mono {
		t.Error("Mono = false, want true")
	}
	if cfg.Separator != SepComma {
		t.Errorf("Separator = %v, want SepComma", cfg.Separator)
	}
	if cfg.Name != "multi" {
		t.Errorf("Name = %q, want %q", cfg.Name, "multi")
	}
}

func TestConfig_Update(t *testing.T) {
	cfg := DefaultConfig()

	cfg.Update(ByLastName, TitleUS, true)

	if cfg.OrderedBy != ByLastName {
		t.Errorf("OrderedBy = %q, want %q", cfg.OrderedBy, ByLastName)
	}
	if cfg.Title != TitleUS {
		t.Errorf("Title = %v, want TitleUS", cfg.Title)
	}
	if !cfg.Ending {
		t.Error("Ending = false, want true")
	}
	if cfg.Bypass != true {
		t.Error("Update should not change Bypass")
	}
	if cfg.Surname != SurnameFather {
		t.Error("Update should not change Surname")
	}
}
