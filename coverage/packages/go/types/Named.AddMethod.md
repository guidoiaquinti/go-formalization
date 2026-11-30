# Independent review of `go/types.Named.AddMethod`

**Verdict: FAITHFUL**

Evidence SHA-256: `6cb00fc1152f4b15ed65615fcfe8f180c21b9aaaf63e5e33a8d21fbb3b7e2b63`

Reviewed pinned Go 1.27.0 `src/go/types/named.go:555`. Checks package identity and receiver instance state before any mutation. Distinct package objects with the same path are accepted. Nil versus empty package path is rejected. An exact nonblank duplicate leaves the list unchanged, repeated blanks append, and synthetic instances are rejected before mutation.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/named-methods` matched 28,806 ordinary rows and 1,029 instantiated three-operation traces. The independent control passed eight ordinary and four instantiated literal cases against pinned Go and compiled Lean, rejecting twelve alternatives. The additional native probe followed early stop through full iteration and compared exact cached pointers and substituted signatures. [Independent control](../../../../difftest/go/types/named-methods/review/main.go)
