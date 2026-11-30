# Independent review of `go/types.Scope.Lookup`

**Verdict: FAITHFUL**

Reviewed author commit `a667191` against pinned Go 1.27.0. Returns the exact local binding for the name or nil if missing. The native overlay checks source positions, object and parent identity, iteration and binding effects in ordinary eager scopes. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 1,330 fixed and 60,000 sampled cases (seeds 17, 2718 and 65537) on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations, including the Universe-parent case, position gaps and ends, early iteration stop, duplicate names and preservation of a preexisting parent. Lazy bindings, arbitrary index errors and concurrent mutation remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/scope-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/scope-meta/review`.
Evidence SHA-256: `06f60387565342a6bdcad46b789759f7c120c161e24aaabfef1e810499008cd4`

## Independent review, 2026-11-28

Lookup is local to the scope and distinguishes absence from the original inserted object's identity. The pinned Go 1.27.0 overlay and compiled Lean agreed on 1,330 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The enhanced reviewer control passed six literal fixtures and rejected 16 wrong observations.

The preceding digest was `b3b39b3b7d9cf87a47fab4343741b165aa7f16e021847f72fc8c6ec1c810a39f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56440b3e08d22297f50adcc1cff9ee178d20401e240b4bd3d86721f90c8e7cc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a17d7cfaf5e965c1893bd4795af2a7684d378dac88d069941f153806e5493b3`.
