# Independent review of `go/types.Array.String`

**Verdict: FAITHFUL**

The wrapper prints a bracketed decimal length before the recursively formatted element. The literal control includes the largest registered length with a slice element.

Pinned Go 1.27.0 and compiled Lean passed 60,000 generated cases per method on darwin/arm64, with 20,000 per seed for 17, 2718 and 65537, plus nine shared fixed cases. The independent control passed nine literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope is the registered constructor-built acyclic combinations and default qualifier. [Independent control](../../../../difftest/go/types/composite-strings/review/main.go)

Run the control with `go run ./difftest/go/types/composite-strings/review`.

Evidence SHA-256: `e47747186a105795b1f92d3fdf6d9fb1358d6aced754acc6a1f9276076620898`

## Independent review, 2026-11-28

The shared TypeString writer emits the array length before rendering its element. An omitted length fails the maximum modeled length fixture. The comparison passed on darwin/arm64 with Go 1.27.0, covering 60,000 sampled rows for this declaration at seeds 17, 2718 and 65537. The group also passed nine literal cases and its nine altered outcomes were rejected.

The preceding digest was `1ba4222e9bd19709ed322aadc3ffd889507bacc3288060b78dbd1c4fe68c0391`.
