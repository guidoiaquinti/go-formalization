# Independent review of `go/types.Named.methodIndex`

**Verdict: FAITHFUL**

Evidence SHA-256: `a77af265fa1871a004a0260947ab47616b61d6d9feb2785265e9dba4e8de6a43`

Reviewed pinned Go 1.27.0 `src/go/types/named.go:566`. Rejects the blank query before searching. The exact and simple-fold branches return the first match in stored order. Literal witnesses cover Kelvin folding, exact case, and the stored blank case.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/named-methods` matched 28,806 ordinary rows and 1,029 instantiated three-operation traces. The independent control passed eight ordinary and four instantiated literal cases against pinned Go and compiled Lean, rejecting twelve alternatives. The additional native probe followed early stop through full iteration and compared exact cached pointers and substituted signatures. [Independent control](../../../../difftest/go/types/named-methods/review/main.go)
