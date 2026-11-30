# Independent review of `go/types.Alias.Rhs`

**Verdict: FAITHFUL**

Reviewed author commit `cbce4ca` against pinned Go 1.27.0. Returns the immediate RHS identity, including an intermediate alias or instantiated substitution. The native overlay checks the actual pointers and complete stored list order. Lean represents object and type identities as tokens. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean agree on all 1,287 fixtures in the finite registered domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations and distinguish nil metadata, immediate RHS versus terminal underlying type, declaration identity on instances, bound parameter indices and ordered arguments. General substitution, unresolved aliases and invalid binding remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/alias-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/alias-meta/review`.
Evidence SHA-256: `f70c7d32cfbf56fadc1872ccaf83626816780d518da3b4924a0ab2ea39bea05b`

## Independent review, 2026-11-28

The source returns the immediate right-hand side, including an intermediate alias or a substituted instance. The controls reject skipping the immediate alias or using the origin's right-hand side for an instance. The pinned native and Lean checks passed 1,287 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `5d8063fee58b5a0aadb8cf2c98d17b65d45d0eb5e8925668157b0fd1aca2e693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8bdd9e9c713e5905d0bbed3ee5326a60a2f263b7d2bd57f93a56543bd1c3c90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ce8f736e8e886d1e3f3439432c5a7d42de0cfce087d489dff9d7d558cbfa2c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f566506b85bd89780ce738fd2d8b8188fe925a43cd73e9d8d3902063998cb2ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `620d0b2b6f40597d2197e26ac8c3e3a5d44e00c495ebbe6cddb6a6aef4232ca0`.
