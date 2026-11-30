# Independent review of `encoding/json/v2.newDuplicateNameError`

**Verdict: FAITHFUL**

Controls distinguish absent and empty names, retain a NUL token byte, and supply a manually escaped JSON name including a valid surrogate pair. Native requires the exact syntactic error type, original offset and duplicate-name sentinel.

Pinned Go 1.27.0 and compiled Lean agreed on 1,200 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Seven literal controls passed and rejected seven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/error-structures/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/error-structures/review`.

Evidence SHA-256: `a5c00bbddff267d4309ab8e40fab8d5ad8823a1707be7085a58666e7ff9b56d6`
