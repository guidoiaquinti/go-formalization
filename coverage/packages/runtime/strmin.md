# Independent review of `runtime.strmin`

**Verdict: FAITHFUL**

Evidence SHA-256: `dcbca12a1b0cfecb19e0e64fc9fea6b849c4f245a03bd578789583bb935bd40a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `229f36bf61f6da81674ed2a2782075a4b251cdf42790b9101dc4d9b90e28b6c9`.

The pinned source returns the lexicographically smaller byte string and retains the first operand on equality. The literal control covers proper prefixes, malformed high bytes and empty values. The same-package fixture also checks operand backing for nonempty results, including distinct storage with equal text.

I independently replayed 196 fixed and 60,000 sampled pairs at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. Eight fixed fixtures distinguished six altered results.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/string-order/review/main.go`.
