# Independent review of `go/types.Context.instanceHash`

**Verdict: FAITHFUL**

The repaired exact theorem reconstructs the output and entire final context from an independent fragment specification. It models the initial origin allocation, nested reference allocation and reuse, and ordered argument rendering. Its normalizer specifies the substitution of U+0020 with U+0023 and preserves every other character. Separate theorems distinguish the context and origin assertions. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/context.go#L68-L89) · [Lean model](../../../../lean/GoLean/Go/Types/ContextInstanceHash.lean)

The differential check passed all 7,539 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The reviewer control made two calls on a preseeded context, checking the literal hash, the exact ID map, and reuse without an argument list. A substitution of `!` for `#` now breaks the normalization equivalence. Returning the incoming context from a reference branch now breaks the renderer equivalence. Both mutations previously preserved the registered proofs and failed the Go comparison. [Comparison](../../../../difftest/go/types/context-instance-hash/check.go) · [Reviewer control](../../../../difftest/go/types/context-instance-hash/review/main.go)

The model takes descriptor rendering fragments as inputs. Full type-writer grammar, malformed descriptors, concurrent allocation, and collision freedom are outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Context.instanceHash
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/context-instance-hash/review
```

Evidence SHA-256: `6daa05b52c72f754c1ebc78752b525aa19def49e0a98847abaca7982b2532b9e`
