# Independent review of `go/types.Pointer.String`

**Verdict: FAITHFUL**

The pointer printer places the asterisk before its recursively formatted base. The control checks a pointer to a slice.

Pinned Go 1.27.0 and compiled Lean passed 60,000 generated cases per method on darwin/arm64, with 20,000 per seed for 17, 2718 and 65537, plus nine shared fixed cases. The independent control passed nine literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope is the registered constructor-built acyclic combinations and default qualifier. [Independent control](../../../../difftest/go/types/composite-strings/review/main.go)

Run the control with `go run ./difftest/go/types/composite-strings/review`.

Evidence SHA-256: `301cc83bcc68e5307937f943558cba6b16ad3cfd442cb19dc50a39e1491e8312`

## Independent review, 2026-11-28

The writer emits the asterisk before the recursively rendered base. Moving it inside the slice spelling fails the pointer-to-slice control. The comparison passed on darwin/arm64 with Go 1.27.0, covering 60,000 sampled rows for this declaration at seeds 17, 2718 and 65537. The group also passed nine literal cases and its nine altered outcomes were rejected.

The preceding digest was `56f0a1cec24d846a4825b3b4b9f52705b1bfd5a9fe6921cee44d76d7e69d3f4c`.
