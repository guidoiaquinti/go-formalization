# Independent review of `go/types.Scope.Innermost`

**Verdict: FAITHFUL**

Reviewed author commit `a667191` against pinned Go 1.27.0. Returns the deepest containing scope or nil. Package-parent scopes with no extent search their file-scope children. The native overlay checks source positions, object and parent identity, iteration and binding effects in ordinary eager scopes. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 1,330 fixed and 60,000 sampled cases (seeds 17, 2718 and 65537) on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations, including the Universe-parent case, position gaps and ends, early iteration stop, duplicate names and preservation of a preexisting parent. Lazy bindings, arbitrary index errors and concurrent mutation remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/scope-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/scope-meta/review`.
Evidence SHA-256: `51d6efcd5ca00a9e978bba67e560981fdf3af558ead7a2201dc656b0a7f52cec`

## Independent review, 2026-11-28

The deepest containing child wins, and a package scope with no extent still searches its file scopes. The pinned Go 1.27.0 overlay and compiled Lean agreed on 1,330 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The enhanced reviewer control passed six literal fixtures and rejected 16 wrong observations.

The preceding digest was `ee0da2f19af06a2bee5480312c65a12df8de02cf0110f69b7d7e3bac38c0b90b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6430e652c93966e66f4e2af2dc01dcdd657ca738c273c6ae5c3bae37ddfab7b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39aae5b159bc18410ac9f7f032e53be2f02fad9372f24a483cfadace6f3fe6f3`.
