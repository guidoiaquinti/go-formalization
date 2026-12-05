# Independent review of `go/types.Named.stateHas`

**Verdict: FAITHFUL**

The pinned method loads the 32-bit state once and reports whether the mask and the loaded state share a set bit. The Lean theorem characterizes the result by existence of a common bit for every pair of words. The zero-mask theorem fixes the empty query. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/named.go#L293-L296) · [Lean model](../../../../lean/GoLean/Go/Types/NamedStateHas.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 53,112 profiles. The corpus exhausts combinations of the declared flag subsets and single bits, includes 64 queries against genuine constructor and underlying-type states, and adds 17,000 inputs per PCG seed pair (17,0), (103,0), (2027,0). Seven independent controls distinguish any overlap from a full-mask test and from a simple nonzero test, including the highest bit. Kernel checking rejects changing intersection to union or requiring every masked bit. The model takes one loaded snapshot. Nil receivers, concurrent state transitions, and type initialization are outside scope. [Comparison](../../../../difftest/go/types/named-state-has/check.go) · [Reviewer control](../../../../difftest/go/types/named-state-has/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Named.stateHas
```

Evidence SHA-256: `3a748690244f2fa04abe04247b90251c849af46977cde80e4cdf2d2f3b0e4abd`
