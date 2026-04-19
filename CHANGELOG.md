# Change Log

This file contains the documentation on the notable changes and bug fixes, and
is formatted following this [standard](https://keepachangelog.com/en/1.0.0/).
This project also adheres to [Semantic Versioning](https://semver.org/).

## [1.0.0] - 2026-04-17

Initial release. Ported from the JavaScript/TypeScript
[namefully](https://github.com/ralflorent/namefully) library (v2.2.0).

**Added**:

- Core `Namefully` struct with full name handling API
- Multiple input types: `string`, `[]string`, `[]Name`, `JsonName`, and custom `Parser`
- Functional options for configuration (`WithOrder`, `WithSeparator`, `WithTitle`,
  `WithEnding`, `WithBypass`, `WithSurname`, `WithMono`)
- `Name`, `FirstName`, and `LastName` structs with capitalization and
  initials support
- `FullName` component with builder-style setters and JSON parsing
- Mononym support for single-word names
- `NameBuilder` for incremental name construction
- `TryParse` for parsing free-form text into structured names
- `NameIndex` for custom positional mapping of name parts
- Name formatting with token-based patterns (`Format`)
- Name abbreviation with `Flatten` and `Zip`
- Case transforms: upper, lower, camel, pascal, snake, hyphen, dot, toggle
- Serialization and deserialization (`Serialize`, `SerializeJSON`, `Deserialize`,
  `DeserializeJSON`)
- Validation with regex-based rules covering Latin, Cyrillic, and Greek alphabets
- Custom error types (`InputError`, `ValidationError`, `NotAllowedError`) with
  `errors.Is`/`errors.As` support
- Comprehensive test suite (255 tests)
- Testable examples for godoc
- DevContainer configuration for Go 1.21
- GitHub Actions CI workflow (Go 1.21, 1.22, stable)
- GitHub Actions release workflow (tag-triggered)
- GitHub issue templates (bug report, feature request)

[1.0.0]: https://github.com/ralflorent/namefully-go/releases/tag/v1.0.0
