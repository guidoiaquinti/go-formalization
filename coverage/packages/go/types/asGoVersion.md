# Independent review of `go/types.asGoVersion`

**Verdict: FAITHFUL**

The pinned method delegates to `go/version.Lang`, which accepts ASCII decimal components without redundant leading zeroes, optional lowercase prerelease text or a complete patch, and ignores a custom suffix after the first hyphen. The grammar theorem covers every modeled input and equates the scanner's two byte predicates to independent finite ASCII alphabets. Language assembly accounts for a missing minor component and the special spelling `go1`. [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/go/types/version.go) · [Pinned grammar](https://github.com/golang/go/blob/go1.27.0/src/internal/gover/gover.go) · [Lean model](../../../../lean/GoLean/Go/Types/AsGoVersion.lean)

The previous review found two scanner changes that passed the earlier proofs. One treated `{` as lowercase and produced `go1.27` for `go1.27{`. The other treated `:` as decimal and produced `go1:.0` for `go1:`. Both now fail the independent alphabet equivalences. The restored model and pinned Go helper passed all 13 fixed reviewer controls on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The controls also check major-only inputs, pre-release numbers, patch separation, large decimal components, and arbitrary bytes after a valid custom-suffix boundary. [Go comparison](../../../../difftest/go/types/as-go-version/check.go) · [Reviewer control](../../../../difftest/go/types/as-go-version/review/main.go)

The verdict covers output bytes and grammar decisions. Allocation and storage identity remain outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=asGoVersion
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/as-go-version/review
```

Evidence SHA-256: `ff8f01a0d4bc98cfd2fc36f087463e813b7baac4e0c012e02512e9cc588e7958`
