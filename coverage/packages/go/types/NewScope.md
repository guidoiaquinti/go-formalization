# Independent review of `go/types.NewScope`

**Verdict: FAITHFUL**

Reviewed author commit `a667191` against pinned Go 1.27.0. Creates an empty scope with the selected parent and extent. Appends to an ordinary parent and stores its one-based child number, without appending to Universe. The native overlay checks source positions, object and parent identity, iteration and binding effects in ordinary eager scopes. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 1,330 fixed and 60,000 sampled cases (seeds 17, 2718 and 65537) on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations, including the Universe-parent case, position gaps and ends, early iteration stop, duplicate names and preservation of a preexisting parent. Lazy bindings, arbitrary index errors and concurrent mutation remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/scope-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/scope-meta/review`.
Evidence SHA-256: `9e421050ed77b11b967a8375cd2dca58036594d1408bbe39b2bacacea49919c6`

## Independent review, 2026-11-28

File and nested scopes preserve extent, comments and child ordinals, and the Universe parent does not receive a new child. The pinned Go 1.27.0 overlay and compiled Lean agreed on 1,330 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The enhanced reviewer control passed six literal fixtures and rejected 16 wrong observations.

The preceding digest was `cc992eb868c9c26ea2e6f4e0fd27fd5c0d406f087b4c9c653fb338c9dbce0528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14636042eb64aa005faae4893b923c621ec6c9faf702efdfa6d1e523e8305ff5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b319c745febe4d576fefaea1602f64e28f05dbd9094ac740dd234fefc3dc1eb6`.
