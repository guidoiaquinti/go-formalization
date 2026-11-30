# Independent review of `go/types.Scope.NumChildren`

**Verdict: FAITHFUL**

Reviewed author commit `a667191` against pinned Go 1.27.0. Returns the number of direct children in the stored tree. The native overlay checks source positions, object and parent identity, iteration and binding effects in ordinary eager scopes. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 1,330 fixed and 60,000 sampled cases (seeds 17, 2718 and 65537) on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations, including the Universe-parent case, position gaps and ends, early iteration stop, duplicate names and preservation of a preexisting parent. Lazy bindings, arbitrary index errors and concurrent mutation remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/scope-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/scope-meta/review`.
Evidence SHA-256: `069ee78798f12bf1a21f2be51de7033e7065b108123b8a2770eef57240f725bd`

## Independent review, 2026-11-28

The child count excludes grandchildren. The pinned Go 1.27.0 overlay and compiled Lean agreed on 1,330 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The enhanced reviewer control passed six literal fixtures and rejected 16 wrong observations.

The preceding digest was `ecf22c3a1274578c3eb4eea1f4f0e2bb40f946e4ef847cd06dc1d7a7278dd253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d42bc18e88f50b8b2104329c9ac83f97236922cfb9c1835c41774b1daf5fac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `002043e6482db619242e0a751b5e923bd461525e1f52cb6b546b39cd9db56894`.
