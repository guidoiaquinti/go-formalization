# Independent review of `go/types.Named.String`

**Verdict: FAITHFUL**

The pinned method delegates to `TypeString` with the default qualifier. The writer emits the stored package path and dot when the path is nonempty, then the type name. It selects ordered instance arguments before considering origin parameters. The origin writer groups consecutive parameters with the same constraint object; allowing nonadjacent repetitions and distinct constraints with equal text preserves the writer's grouping. The ordinary writer adds a space after commas. [Go 1.27.0 method](https://github.com/golang/go/blob/go1.27.0/src/go/types/named.go#L619) · [Named branch](https://github.com/golang/go/blob/go1.27.0/src/go/types/typestring.go#L286-L297) · [Argument and parameter formatting](https://github.com/golang/go/blob/go1.27.0/src/go/types/typestring.go#L392-L435)

The four theorems specify panic with no object, raw qualification and name bytes, placement and order of argument delimiters, and placement of a single constraint spelling per projected group. The claim projects groups and delegated type text. Deriving groups from constraint identities, recursive type writing, arbitrary qualifiers, and exact panic details remain outside the model. [Lean model](../../../../lean/GoLean/Go/Types/NamedString.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 466 deterministic profiles in `make diff TARGET=go/types PACKAGE=go/types SYMBOL=Named.String`. The independent control passed eight literal expectations against native Go and compiled Lean. It covers compiler-produced types with swapped argument order, a Unicode name and path, stored invalid UTF-8 bytes, a package with an empty path, nil and zero receivers, and repeated or distinct constraint objects sharing the same printed text. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/named-string/review` after building the exact target. [Reviewer control](../../../../difftest/go/types/named-string/review/main.go)

Four separate Lean mutations failed kernel checking. Dropping the qualification dot failed `plainName`. Reversing arguments or losing the space after argument separators failed `instanceArguments`. Repeating a group's constraint after every parameter name failed `genericParameters`. The independent controls distinguish all four changes.

Evidence SHA-256: `7fcae60e9c3a1289a90c59947a1e0219191205b80a9cbb6e3e1e7e999a8384a8`
