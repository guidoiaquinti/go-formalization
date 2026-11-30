# Independent review of `go/types.Named.Method`

**Verdict: FAITHFUL**

Evidence SHA-256: `57263c5a0affdb93b148b2fba71f0446fea2968077a0eac9f1d84c572e4d55af`

Reviewed pinned Go 1.27.0 `src/go/types/named.go:433`. On the supported generic instances, each valid direct selection expands only its own slot and repeated selection returns the exact same Func pointer. The literal traces cover out-of-order index demand, receiver-pointer retention, scalar and slice substitution, unchanged fixed bool signatures, and context release precisely when the final slot is populated. The projection covers the recorded parsed fixtures and valid indices without concurrent mutation.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/named-methods` matched 28,806 ordinary rows and 1,029 instantiated three-operation traces. The independent control passed eight ordinary and four instantiated literal cases against pinned Go and compiled Lean, rejecting twelve alternatives. The additional native probe followed early stop through full iteration and compared exact cached pointers and substituted signatures. [Independent control](../../../../difftest/go/types/named-methods/review/main.go)
