# Independent review of `go/types.Slice.String`

**Verdict: FAITHFUL**

The slice printer writes empty brackets before its element. The control checks nesting and the qualified spelling of unsafe.Pointer.

Pinned Go 1.27.0 and compiled Lean passed 60,000 generated cases per method on darwin/arm64, with 20,000 per seed for 17, 2718 and 65537, plus nine shared fixed cases. The independent control passed nine literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope is the registered constructor-built acyclic combinations and default qualifier. [Independent control](../../../../difftest/go/types/composite-strings/review/main.go)

Run the control with `go run ./difftest/go/types/composite-strings/review`.

Evidence SHA-256: `2aa386e2eb03ca96a3a7c0bcf56df1dfcf53faff19fd07a4b620935af2d7abe1`

## Independent review, 2026-11-28

The writer emits empty brackets before its element. Dropping the unsafe qualification within the element fails the nested slice control. The comparison passed on darwin/arm64 with Go 1.27.0, covering 60,000 sampled rows for this declaration at seeds 17, 2718 and 65537. The group also passed nine literal cases and its nine altered outcomes were rejected.

The preceding digest was `922e25b9a693e578011e222820ec6f56092971e2e3549df03d5dd478325c9c48`.
