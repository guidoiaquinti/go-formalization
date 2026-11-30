# Independent review of `runtime.atomicHeadTailIndex.decHead`

**Verdict: FAITHFUL**

Evidence SHA-256: `1bdcbdd6011ab3454fd5ab81b9e54612f974181e405cab8716db48927c69f406`

The zero high half wraps to all ones without changing the tail. The direct overlay checks the returned and stored words together.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 60,288 receipts per declaration using seeds 17, 2718 and 65537. Three fixed controls rejected eleven altered observations. The modeled atomic observations are sequential. The scoped axiom audit found only permitted dependencies.
