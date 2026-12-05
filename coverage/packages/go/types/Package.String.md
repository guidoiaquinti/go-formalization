# Independent review of `go/types.Package.String`

**Verdict: FAITHFUL**

The pinned method formats the name as raw bytes and quotes the path inside parentheses. The registered byte-framing equation fixes the prefix, punctuation and field order for arbitrary byte strings and uses the pinned Go quote model on the path. Separate equations cover nil and zero-value receivers. The independent control checks a malformed byte in the raw name and a path containing a newline, a quote and a malformed byte. It also checks the nil receiver panic. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/package.go#L81-L83)

The exact comparison passed 60,658 profiles on Go 1.27.0 darwin/arm64, including 658 fixed profiles and 20,000 each from PCG seed pairs (17, 0), (103, 0) and (2027, 0). Both independent native and Lean cases passed. Quoting the name in place of the path failed `byteFraming`; without the rejected proof, the altered model produced the quote of the malformed name instead of the quoted path on the independent row.

[Model](../../../../lean/GoLean/Go/Types/PackageString.lean) · [Comparison](../../../../difftest/go/types/package-string/check.go) · [Independent control](../../../../difftest/go/types/package-string/review/main.go)

Evidence SHA-256: `ec99ee248681e6b4cdd481d24796e6d0954781fb9ab1a7d2fed6f3dc40a934cb`
