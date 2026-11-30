# Independent review of `go/types.Named.Methods`

**Verdict: FAITHFUL**

Evidence SHA-256: `51a8386b208c7dc1d2b578cdc7b4900daf84b457a91b6b3e71c8fcce1f5feb50`

Reviewed pinned Go 1.27.0 `src/go/types/iter.go:60`. Walks valid method indices in order and stops as soon as the callback declines. The literal instance traces verify the slot count, instantiation context, completion flag and receipt after each early exit. A later iteration reuses the exact lazy method pointer.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/named-methods` matched 28,806 ordinary rows and 1,029 instantiated three-operation traces. The independent control passed eight ordinary and four instantiated literal cases against pinned Go and compiled Lean, rejecting twelve alternatives. The additional native probe followed early stop through full iteration and compared exact cached pointers and substituted signatures. [Independent control](../../../../difftest/go/types/named-methods/review/main.go)
