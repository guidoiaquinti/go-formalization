# Independent review of `go/types.Scope.Child`

**Verdict: FAITHFUL**

Reviewed author commit `a667191` and corrected theorem commit `f93604d` against pinned Go 1.27.0. The corrected theorem selects the first child of a nonempty ordered list. The native fixture checks the first and third child by pointer identity, with a separate callback that stops after yielding the first. Out-of-range indices are outside scope.

The complete shared replay passed 1,330 fixed and 60,000 sampled rows using seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal fixtures and the scoped theorem audit passed.

Run the [reviewer control](../../../../difftest/go/types/scope-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/scope-meta/review`.
Evidence SHA-256: `6a34b501f2c2d6c0a0635ed66d96a399eb2e4cd7014473998cadbfbbb8f70bdf`

## Independent review, 2026-11-28

Zero-based selection returns the exact immediate child at that ordinal. The pinned Go 1.27.0 overlay and compiled Lean agreed on 1,330 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The enhanced reviewer control passed six literal fixtures and rejected 16 wrong observations.

The preceding digest was `decd98d14a6b91659ac87632debace119ed90c5c9870384f9a1354ef884b2795`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aaa2964e26d7421d5e89d4b479fad7f9ec0a0c791457cc47d5507a797962ddf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7682f772c5d70c8542990f41d61039e2a598fb6d4754ee396af22993d8e4eb39`.
