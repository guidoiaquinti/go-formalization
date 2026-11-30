# Independent review of `go/types.Scope.Names`

**Verdict: FAITHFUL**

Reviewed author commit `a667191` against pinned Go 1.27.0. Returns lexicographically sorted local names, one entry per stored binding. The native overlay checks source positions, object and parent identity, iteration and binding effects in ordinary eager scopes. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 1,330 fixed and 60,000 sampled cases (seeds 17, 2718 and 65537) on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations, including the Universe-parent case, position gaps and ends, early iteration stop, duplicate names and preservation of a preexisting parent. Lazy bindings, arbitrary index errors and concurrent mutation remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/scope-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/scope-meta/review`.
Evidence SHA-256: `e8b52b878f1d3b657069a7a7ff6abd69af5d9d89af907119f6031909ec3c62bd`

## Independent review, 2026-11-28

The names are sorted by string order, and an empty scope yields a nonnil empty list. The pinned Go 1.27.0 overlay and compiled Lean agreed on 1,330 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The enhanced reviewer control passed six literal fixtures and rejected 16 wrong observations.

The preceding digest was `cab2c5dcfa46c6e24db6324fb17189f115f0e961c66a88507de17664318e4751`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79c983f1774b6655cbaf534b1b1dce5853a46c3a9123529d30b3d3a9044fa713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0790b4df423d71591a38202ad58b8fccae672f1992ef21f3c47a6968979417fa`.
