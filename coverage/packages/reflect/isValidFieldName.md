# Independent review of `reflect.isValidFieldName`

**Verdict: FAITHFUL**

Evidence SHA-256: `823dc7533a98bdfa3b40bd0fda813ea72919afcdde0c866b1a74a9dbf2d64373`

The pinned helper requires a nonempty name and decodes each rune with Go's
string range. An initial rune must be a letter or underscore. Subsequent
runes may also be Unicode decimal digits. The helper applies no Go keyword
filter. The Lean model reuses the same pinned rune grammar and UTF-8
decoder as `go/types.isValidName`, with explicit empty rejection. Its
theorems cover the empty input, agreement with that grammar for nonempty
input, digit position, and acceptance of a keyword. The rule here concerns
this lexical predicate. Other conditions for creating a struct type are
outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L2181-L2203) · [Lean model](../../../lean/GoLean/Reflect/ValidFieldName.lean)

The differential calls the exact private helper and independently derives
expected results using `token.IsIdentifier` or `token.Lookup(...).IsKeyword`.
The check covers 512 raw byte-position rows, 4,096 fragment combinations,
and 17,000 cases per PCG pair (17,512), (103,512), and (2027,512).
The full comparison passed 55,608 profiles on Go 1.27.0 darwin/arm64.
The exhaustive byte positions and fragment combinations exercise all
four theorem cases. Wider Unicode remains sampled.
[Comparison](../../../difftest/reflect/valid-field-name/check.go)

The independent reviewer control uses 22 named boundary cases, including
a supplementary-plane letter, nondecimal numbers, a combining mark,
valid replacement characters, and malformed bytes. It asserts these
mismatch counts.

| Implementation | Mismatches |
| --- | ---: |
| Pinned helper | 0 |
| Reject keyword spellings | 2 |
| Accept a digit in the initial position | 2 |
| Reject trailing decimal digits | 3 |
| Restrict letters to ASCII | 3 |
| Admit all Unicode number categories after the first rune | 2 |
| Drop malformed bytes before validation | 2 |
| Accept the empty string | 1 |

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=isValidFieldName
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/valid-field-name/control
```

[Runnable reviewer control](../../../difftest/reflect/valid-field-name/control/main.go) · [Control fixtures](../../../difftest/reflect/valid-field-name/control/testdata/control_test.go)
