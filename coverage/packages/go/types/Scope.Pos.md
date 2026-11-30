# Independent review of `go/types.Scope.Pos`

**Verdict: FAITHFUL**

Reviewed author commit `a667191` against pinned Go 1.27.0. Returns the stored start position. The native overlay checks source positions, object and parent identity, iteration and binding effects in ordinary eager scopes. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 1,330 fixed and 60,000 sampled cases (seeds 17, 2718 and 65537) on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations, including the Universe-parent case, position gaps and ends, early iteration stop, duplicate names and preservation of a preexisting parent. Lazy bindings, arbitrary index errors and concurrent mutation remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/scope-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/scope-meta/review`.
Evidence SHA-256: `6a6af230ce23a3bc7eb1353a5918b67cf9e320bfe057f9ac0f68b9be29d83a4c`

## Independent review, 2026-11-28

The stored start position is read unchanged and distinguished independently from the end. The pinned Go 1.27.0 overlay and compiled Lean agreed on 1,330 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The enhanced reviewer control passed six literal fixtures and rejected 16 wrong observations.

The preceding digest was `aee94b5af048c909d7a5eb04f285069e3cd6d58986e0409fa484a7fac98a41b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fd0f0c5bd644b1f4063281137dbb15fc3c789e6edbdd9dbedb07666133317f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebd15eee6ffe2b88f528e1e5534e9cff07fb4d265d94d14d6d7c239e650ea024`.
