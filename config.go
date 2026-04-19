package namefully

// Config holds the configuration for name handling.
type Config struct {
	// Name is an optional label for this configuration (default: "default").
	Name string
	// OrderedBy determines the order of appearance of name parts.
	OrderedBy string
	// Separator is the token used to split a raw string input into parts.
	Separator Separator
	// Title controls prefix abbreviation style (UK: "Mr", US: "Mr.").
	Title string
	// Ending appends a comma before the suffix in formatted output.
	Ending bool
	// Bypass skips strict regex validation of name content when true.
	Bypass bool
	// Surname controls how compound last names are formatted.
	Surname string
	// Mono treats a single-element input as a mononym when true.
	Mono bool
}

// Option is a functional option applied to a Config.
type Option func(*Config)

// DefaultConfig returns a Config populated with default values.
func DefaultConfig() *Config {
	return &Config{
		Name:      "default",
		OrderedBy: ByFirstName,
		Separator: SepSpace,
		Title:     TitleUK,
		Ending:    false,
		Bypass:    true,
		Surname:   SurnameFather,
		Mono:      false,
	}
}

// NewConfig creates a Config by applying the given options to the defaults.
func NewConfig(opts ...Option) *Config {
	cfg := DefaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

// WithName sets the configuration name.
func WithName(name string) Option {
	return func(c *Config) { c.Name = name }
}

// WithOrder sets the name ordering convention.
func WithOrder(order string) Option {
	return func(c *Config) { c.OrderedBy = order }
}

// WithSeparator sets the separator used between name parts.
func WithSeparator(sep Separator) Option {
	return func(c *Config) { c.Separator = sep }
}

// WithTitle sets the title abbreviation style.
func WithTitle(title string) Option {
	return func(c *Config) { c.Title = title }
}

// WithEnding controls whether the name ends with a suffix.
func WithEnding(ending bool) Option {
	return func(c *Config) { c.Ending = ending }
}

// WithBypass controls whether validation is bypassed.
func WithBypass(bypass bool) Option {
	return func(c *Config) { c.Bypass = bypass }
}

// WithSurname sets the compound surname format.
func WithSurname(surname string) Option {
	return func(c *Config) { c.Surname = surname }
}

// WithMono controls whether the input is treated as a mononym.
func WithMono(mono bool) Option {
	return func(c *Config) { c.Mono = mono }
}

// Update replaces the mutable configuration fields in place.
func (c *Config) Update(orderedBy string, title string, ending bool) {
	c.OrderedBy = orderedBy
	c.Title = title
	c.Ending = ending
}
