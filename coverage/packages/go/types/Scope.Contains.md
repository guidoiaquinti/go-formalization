# Independent review of `go/types.Scope.Contains`

**Verdict: FAITHFUL**

Reviewed author commit `a667191` against pinned Go 1.27.0. Reports containment in the half-open stored extent, excluding its end. The native overlay checks source positions, object and parent identity, iteration and binding effects in ordinary eager scopes. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 1,330 fixed and 60,000 sampled cases (seeds 17, 2718 and 65537) on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations, including the Universe-parent case, position gaps and ends, early iteration stop, duplicate names and preservation of a preexisting parent. Lazy bindings, arbitrary index errors and concurrent mutation remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/scope-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/scope-meta/review`.
Evidence SHA-256: `79d7b73d7685b1b1436e7230eeaddb4a2e0798aacd4fcde2fdbaffa731085a14`

## Independent review, 2026-11-28

Containment uses the half-open interval and excludes the exact endpoint. The pinned Go 1.27.0 overlay and compiled Lean agreed on 1,330 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The enhanced reviewer control passed six literal fixtures and rejected 16 wrong observations.

The preceding digest was `4f91f4d178d8ee2e66bc279b243972a904613353bd60b79ef54e58cd47c109f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47526dbb3fc4d5984cb5824a6e015b6efaace3a45ad43163b7923038c4568862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67012e23245182d8a8e7826e23abc86151fd51e4741674004976ea1da6365c73`.
