# Independent review of `runtime.strmax`

**Verdict: FAITHFUL**

Evidence SHA-256: `723003be22466a616ff761f4959984e7f412978be5cdb0ee2329475168db6f9a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7baab59d6a2ace392d5f0a33b0374b39da24ba36e985a68b3cf31ef4675c9c88`.

The pinned source returns the lexicographically larger byte string and retains the first operand on equality. The literal control covers proper prefixes, malformed high bytes and empty values. The same-package fixture also checks operand backing for nonempty results, including distinct storage with equal text.

I independently replayed 196 fixed and 60,000 sampled pairs at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. Eight fixed fixtures distinguished six altered results.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/string-order/review/main.go`.
