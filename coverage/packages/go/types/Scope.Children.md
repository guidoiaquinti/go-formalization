# Independent review of `go/types.Scope.Children`

**Verdict: FAITHFUL**

Reviewed author commit `a667191` against pinned Go 1.27.0. Yields direct child identities in creation order and stops when the callback declines continuation. The native overlay checks source positions, object and parent identity, iteration and binding effects in ordinary eager scopes. The revised theorem in `f93604d` witnesses stopping after the first child when at least two exist, and passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 1,330 fixed and 60,000 sampled cases (seeds 17, 2718 and 65537) on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations, including the Universe-parent case, position gaps and ends, early iteration stop, duplicate names and preservation of a preexisting parent. Lazy bindings, arbitrary index errors and concurrent mutation remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/scope-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/scope-meta/review`.
Evidence SHA-256: `011e0497f878a81d8234eaaf4631783c39c8db566bb478cea95f1bec8f470e49`

## Independent review, 2026-11-28

Iteration respects immediate-child insertion order and stops at the caller's first rejection. The pinned Go 1.27.0 overlay and compiled Lean agreed on 1,330 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The enhanced reviewer control passed six literal fixtures and rejected 16 wrong observations.

The preceding digest was `320b061b4a9ee6d032e98a77960a96ef7b166881fb9647ac39f9a154c509f371`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f192523ae5575c8ad9b83b4643bdc0c3301a60cd6f5f9ae7d068a9691012c83b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a46bec83f3eddf99448112cfaf9522a51d784838e13c86942c1d9f90adc82c7`.
