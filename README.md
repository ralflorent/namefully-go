# namefully-go

[![Go Reference](https://pkg.go.dev/badge/github.com/ralflorent/namefully-go.svg)](https://pkg.go.dev/github.com/ralflorent/namefully-go)
[![CI](https://github.com/ralflorent/namefully-go/actions/workflows/ci.yml/badge.svg)](https://github.com/ralflorent/namefully-go/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A Go library for handling personal names. It formats, parses, and validates
name components following the standard:

```txt
[prefix] firstName [middleName] lastName [suffix]
```

The required parts are **firstName** and **lastName**. Optional parts include a
**prefix** (e.g., Mr, Mrs), **middleName**, and **suffix** (e.g., Jr, PhD).

---

- **Zero dependencies** -- only the Go standard library
- **Go 1.21+**
- **MIT License**

## Installation

```bash
go get github.com/ralflorent/namefully-go
```

## Quick Start

```go
package main

import (
    "fmt"

    namefully "github.com/ralflorent/namefully-go"
)

func main() {
    n, err := namefully.New("John Ben Smith")
    if err != nil {
        panic(err)
    }

    fmt.Println(n.Full())      // John Ben Smith
    fmt.Println(n.First())     // John
    fmt.Println(n.Middle())    // Ben
    fmt.Println(n.Last())      // Smith
    fmt.Println(n.Initials())  // [J B S]
    fmt.Println(n.Shorten())   // John Smith
}
```

## Creating a Name

`New` accepts several input types and optional configuration:

```go
func New(raw interface{}, opts ...Option) (*Namefully, error)
```

### From a string

```go
n, _ := namefully.New("John Ben Smith")
```

### From a string slice

```go
n, _ := namefully.New([]string{"John", "Ben", "Smith"})
```

### From typed `Name` values

```go
first := namefully.Name{Value: "John", Type: namefully.FirstType}
mid   := namefully.Name{Value: "Ben",  Type: namefully.MiddleType}
last  := namefully.Name{Value: "Smith", Type: namefully.LastType}

n, _ := namefully.New([]namefully.Name{first, mid, last})
```

### From a `JsonName` struct

```go
n, _ := namefully.New(namefully.JsonName{
    Prefix:    "Mr",
    FirstName: "John",
    MiddleName: "Ben",
    LastName:  "Smith",
    Suffix:    "Jr",
})
```

### From a custom `Parser`

Any type that implements the `Parser` interface can be passed directly:

```go
n, _ := namefully.New(myParser)
```

### With `TryParse`

`TryParse` builds a `Namefully` from free-form text, optionally guided by a
`NameIndex`:

```go
n, _ := namefully.TryParse("John Smith")

// With an explicit index mapping
idx := namefully.OnlyIndex(-1, 1, -1, 0, -1) // lastName firstName
n, _ = namefully.TryParse("Smith John", idx)
```

## Configuration

Options are passed as variadic arguments to `New` or `NewBuilder`:

```go
n, _ := namefully.New("Smith, John", namefully.WithSeparator(namefully.SepComma))
```

| Option          | Type        | Default          | Description                                          |
| --------------- | ----------- | ---------------- | ---------------------------------------------------- |
| `WithOrder`     | `string`    | `ByFirstName` | Name ordering: `ByFirstName` or `ByLastName`            |
| `WithSeparator` | `Separator` | `SepSpace`       | Token used to split a string input                   |
| `WithTitle`     | `string`    | `TitleUK`        | Prefix style: `TitleUK` (Mr) or `TitleUS` (Mr.)      |
| `WithEnding`    | `bool`      | `false`          | Append a comma before the suffix in formatted output |
| `WithBypass`    | `bool`      | `true`           | Skip strict regex validation of name content         |
| `WithSurname`   | `string`    | `SurnameFather`  | Compound surname format                              |
| `WithMono`      | `bool`      | `false`          | Treat a single-element input as a mononym            |

### Surname formats

| Value               | Output for father="De Leon", mother="Cruz" |
| ------------------- | ------------------------------------------ |
| `SurnameFather`     | De Leon                                    |
| `SurnameMother`     | Cruz                                       |
| `SurnameHyphenated` | De Leon-Cruz                               |
| `SurnameAll`        | De Leon Cruz                               |

### Predefined separators

`SepSpace`, `SepComma`, `SepColon`, `SepHyphen`, `SepPeriod`, `SepSemiColon`, `SepUnderscore`, `SepSingleQuote`, `SepDoubleQuote`, `SepEmpty`

## API Reference

### Core Methods

| Method                              | Return            | Description                                          |
| ----------------------------------- | ----------------- | ---------------------------------------------------- |
| `FullName(orderedBy ...string)`     | `string`          | Complete name including prefix and suffix            |
| `BirthName(orderedBy ...string)`    | `string`          | Name without prefix or suffix                        |
| `FirstName(withMore ...bool)`       | `string`          | First name; pass `false` to exclude additional parts |
| `MiddleName()`                      | `[]string`        | Middle name parts as a string slice                  |
| `LastNameStr(format ...string)`     | `string`          | Last name formatted per surname style                |
| `Initials(opts ...InitialsOptions)` | `[]string`        | Initials of the name parts                           |
| `Shorten(orderedBy ...string)`      | `string`          | Short version: first + last only                     |
| `Flatten(opts FlattenOptions)`      | `string`          | Abbreviate parts to fit a character limit            |
| `Zip(by ...string)`                 | `string`          | Abbreviate with initials and periods                 |
| `Format(pattern string)`            | `(string, error)` | Format using a pattern string (see below)            |
| `Flip()`                            |                   | Reverse the name order in place                      |

### Convenience Getters

| Method         | Description                            |
| -------------- | -------------------------------------- |
| `Full()`       | Alias for `FullName()`                 |
| `Birth()`      | Alias for `BirthName()`                |
| `First()`      | First name including additional parts  |
| `Middle()`     | First middle name, or empty string     |
| `Last()`       | Last name using default surname format |
| `Short()`      | Alias for `Shorten()`                  |
| `Long()`       | Alias for `Birth()`                    |
| `Public()`     | Formatted as "F. LastName"             |
| `Salutation()` | Formatted as "Prefix LastName"         |
| `Prefix()`     | Prefix string, or empty                |
| `SuffixStr()`  | Suffix string, or empty                |
| `HasMiddle()`  | Whether middle name parts exist        |
| `IsMono()`     | Whether the name is a mononym          |

### Case Transforms

All transforms operate on the birth name:

| Method           | Example (John Ben Smith) |
| ---------------- | ------------------------ |
| `ToUpperCase()`  | `JOHN BEN SMITH`         |
| `ToLowerCase()`  | `john ben smith`         |
| `ToCamelCase()`  | `johnBenSmith`           |
| `ToPascalCase()` | `JohnBenSmith`           |
| `ToSnakeCase()`  | `john_ben_smith`         |
| `ToHyphenCase()` | `john-ben-smith`         |
| `ToDotCase()`    | `john.ben.smith`         |
| `ToToggleCase()` | `jOHN bEN sMITH`         |

### Format Patterns

The `Format` method accepts a pattern string with the following tokens:

| Token       | Meaning                                    |
| ----------- | ------------------------------------------ |
| `f` / `F`   | First name / FIRST NAME                    |
| `l` / `L`   | Last name / LAST NAME                      |
| `m` / `M`   | Middle name(s) / MIDDLE NAME(S)            |
| `p` / `P`   | Prefix / PREFIX                            |
| `s` / `S`   | Suffix / SUFFIX                            |
| `b` / `B`   | Birth name / BIRTH NAME                    |
| `o` / `O`   | Official format (LAST, First Middle)       |
| `$f` / `$F` | First initial / All first-name initials    |
| `$l` / `$L` | Last initial / All last-name initials      |
| `$m` / `$M` | First middle initial / All middle initials |

Named shortcuts: `"short"`, `"long"`, `"public"`, `"official"`.

```go
n, _ := namefully.New("John Ben Smith")

s, _ := n.Format("L, f m")  // SMITH, John Ben
s, _ = n.Format("$f. l")    // J. Smith
s, _ = n.Format("short")    // John Smith
```

### Serialization

```go
// Serialize to a struct
data := n.Serialize()

// Serialize to JSON bytes
jsonBytes, err := n.SerializeJSON()

// Deserialize from a struct
restored, err := namefully.Deserialize(data)

// Deserialize from JSON bytes
restored, err = namefully.DeserializeJSON(jsonBytes)
```

### Equality

```go
n1, _ := namefully.New("John Smith")
n2, _ := namefully.New("John Smith")

n1.Equal(n2)     // true -- same full-name string
n1.DeepEqual(n2) // true -- every name part matches
```

### Other

| Method / Field         | Description                                      |
| ---------------------- | ------------------------------------------------ |
| `Config()`             | Returns the `*Config` used by this instance      |
| `Length()`             | Character count of the birth name                |
| `Size()`               | Number of distinct name parts                    |
| `Parts()`              | All name parts as `[]*Name`                      |
| `Get(key)`             | Raw `Name` part(s) for a `Namon` or string alias |
| `Has(key)`             | Whether a name component exists                  |
| `ToJSON()`             | Returns a `JsonName` representation              |
| `Split(sep ...string)` | Tokenize the birth name                          |
| `Join(sep ...string)`  | Join tokens with a separator                     |

## Name Types

### `Name`

A single name part with a value and type:

```go
name, err := namefully.NewName("John", namefully.FirstName)
```

Convenience constructors: `NewPrefix`, `NewFirst`, `NewMiddle`, `NewLast`, `NewSuffix`.

### `FirstName`

Extends `Name` with optional additional parts:

```go
fn, err := namefully.NewFirstName("Mary", "Jane") // Mary with "Jane" as extra
fn.HasMore()           // true
fn.StringWith(true)    // "Mary Jane"
fn.Initials(true)      // ["M", "J"]
```

### `LastName`

Extends `Name` with an optional mother's surname:

```go
ln, err := namefully.NewLastName("De Leon", "Cruz")
ln.Father()                         // "De Leon"
ln.HasMother()                      // true
ln.StringWith(namefully.SurnameAll) // "De Leon Cruz"
```

### `JsonName`

A struct for JSON-based name input. `FirstName` and `LastName` fields accept
`string`, `FirstNameJSON`, or `LastNameJSON` for compound names:

```go
jn := namefully.JsonName{
    FirstName:  namefully.FirstNameJSON{Value: "Mary", More: []string{"Jane"}},
    LastName:   namefully.LastNameJSON{Father: "De Leon", Mother: "Cruz"},
    MiddleName: "Ann",
}
n, _ := namefully.New(jn)
```

## Builder

`NameBuilder` collects `Name` values incrementally:

```go
b := namefully.NewBuilder(namefully.WithOrder(namefully.ByFirstName))

b.Add(
    namefully.Name{Value: "Mr", Type: namefully.PrefixType},
    namefully.Name{Value: "John", Type: namefully.FirstType},
    namefully.Name{Value: "Ben", Type: namefully.MiddleType},
    namefully.Name{Value: "Smith", Type: namefully.LastType},
)

n, err := b.Build()
fmt.Println(n.Full()) // Mr John Ben Smith
```

Builder methods: `Add`, `AddFirst`, `AddLast`, `Remove`, `RemoveFirst`, `RemoveLast`, `Clear`, `Size`, `Build`.

## Custom Parser

Implement the `Parser` interface to create names from any data source:

```go
type Parser interface {
    Parse(cfg *Config) (*FullName, error)
}
```

Example:

```go
type CSVParser struct {
    Line string
}

func (p *CSVParser) Parse(cfg *namefully.Config) (*namefully.FullName, error) {
    parts := strings.Split(p.Line, ",")
    if len(parts) < 2 {
        return nil, fmt.Errorf("expected at least first,last")
    }

    fn := namefully.NewFullName(cfg)

    first, err := namefully.NewFirstName(strings.TrimSpace(parts[0]))
    if err != nil {
        return nil, err
    }
    fn.SetFirstName(first)

    last, err := namefully.NewLastName(strings.TrimSpace(parts[1]))
    if err != nil {
        return nil, err
    }
    fn.SetLastName(last)

    return fn, nil
}

// Usage
n, _ := namefully.New(&CSVParser{Line: "John,Smith"})
fmt.Println(n.Full()) // John Smith
```

## Error Handling

All constructors return `(*Namefully, error)`. Errors are typed as `*NameError`
with four categories:

| Type            | Constructor          | When                                           |
| --------------- | -------------------- | ---------------------------------------------- |
| `ErrInput`      | `NewInputError`      | Malformed or unsupported input                 |
| `ErrValidation` | `NewValidationError` | Content fails regex validation                 |
| `ErrNotAllowed` | `NewNotAllowedError` | Unsupported operation (e.g., bad format token) |
| `ErrUnknown`    | `NewUnknownError`    | Unexpected internal error                      |

Type-check helpers: `IsInputError(err)`, `IsValidationError(err)`, `IsNotAllowedError(err)`.

```go
n, err := namefully.New("")
if namefully.IsInputError(err) {
    fmt.Println("bad input:", err)
}
```

## Examples

### Last-name-first ordering

```go
n, _ := namefully.New("Smith John", namefully.WithOrder(namefully.ByLastName))
fmt.Println(n.First()) // John
fmt.Println(n.Last())  // Smith
```

### Compound last name

```go
ln, _ := namefully.NewLastName("De Leon", "Cruz")
fn, _ := namefully.NewFirstName("Maria")

n, _ := namefully.New([]namefully.Name{
    *fn.AsNames()[0],
    *ln.AsNames()[0],
}, namefully.WithSurname(namefully.SurnameHyphenated))

fmt.Println(n.Last()) // De Leon
```

### Mononym

```go
n, _ := namefully.New("Prince", namefully.WithMono(true))
fmt.Println(n.Full()) // Prince
fmt.Println(n.IsMono()) // true
```

### Flattening to fit a limit

```go
n, _ := namefully.New("John Benjamin Alexander Smith")
flat := n.Flatten(namefully.FlattenOptions{
    Limit:      20,
    By:         namefully.FlatMiddleName,
    WithPeriod: true,
    Recursive:  true,
})
fmt.Println(flat)
```

### Serialization round-trip

```go
n, _ := namefully.New("John Ben Smith")

jsonBytes, _ := n.SerializeJSON()
restored, _ := namefully.DeserializeJSON(jsonBytes)

fmt.Println(restored.Full()) // John Ben Smith
```

## Contributing

Contributions are welcome. Please follow the [contributing guideline](./CONTRIBUTING.md) to proceed.

## License

[MIT](LICENSE) -- Copyright (c) 2020 Ralph Florent
