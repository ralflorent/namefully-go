// Package namefully provides a Go utility for handling personal names.
//
// It formats, parses, and validates personal name components following the
// standard: [prefix] firstName [middleName] lastName [suffix].
//
// The required parts are firstName and lastName. Optional parts include a
// prefix (e.g., Mr, Mrs), middleName, and suffix (e.g., Jr, PhD).
//
// # Creating a name
//
// The primary entry point is [New], which accepts a string, []string,
// []Name, [JsonName], or any [Parser] implementation:
//
//	n, err := namefully.New("John Ben Smith")
//	n, err := namefully.New([]string{"John", "Ben", "Smith"})
//	n, err := namefully.New(namefully.JsonName{FirstName: "John", LastName: "Smith"})
//
// [TryParse] builds a name from free-form text, optionally guided by a
// [NameIndex]:
//
//	n, err := namefully.TryParse("John Smith")
//
// [NewBuilder] provides incremental construction:
//
//	b := namefully.NewBuilder()
//	b.Add(namefully.Name{Value: "John", Type: namefully.FirstType})
//	b.Add(namefully.Name{Value: "Smith", Type: namefully.LastType})
//	n, err := b.Build()
//
// # Configuration
//
// Behavior is controlled through functional [Option] values passed to [New]
// or [NameBuilder.Build]:
//
//	n, err := namefully.New("Smith, John",
//	    namefully.WithOrder(namefully.ByLastName),
//	    namefully.WithSeparator(namefully.SepComma),
//	)
//
// See [WithOrder], [WithSeparator], [WithTitle], [WithEnding], [WithBypass],
// [WithSurname], and [WithMono] for details.
//
// # Formatting and output
//
// [Namefully] provides rich formatting through methods like [Namefully.Format],
// [Namefully.Flatten], [Namefully.Zip], and case transforms
// ([Namefully.ToUpperCase], [Namefully.ToCamelCase], etc.).
//
// The [Namefully.Format] method accepts a pattern string with tokens such as
// f/F (first name), l/L (last name), m/M (middle), p/P (prefix), s/S (suffix),
// and $ followed by f/l/m for initials.
//
// # Serialization
//
// Names and their configuration can be serialized to JSON and restored:
//
//	data, err := n.SerializeJSON()
//	restored, err := namefully.DeserializeJSON(data)
//
// # Error handling
//
// All constructors return (*Namefully, error). Errors are typed as [NameError]
// with categories for input, validation, not-allowed, and unknown errors.
// Use [IsInputError], [IsValidationError], and [IsNotAllowedError] to
// inspect error types.
//
// Source: https://github.com/ralflorent/namefully-go
package namefully
