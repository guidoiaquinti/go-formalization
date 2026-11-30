# Independent review of `runtime.pageCache.allocN`

**Verdict: FAITHFUL**

Evidence SHA-256: `42eaf11ce19e558dd5e15da2949800aef8a1414dcd953c60c6feb344a7e7fb2e`

A two-page run with one scavenged page counts exactly 8192 bytes. Failure leaves both bitmaps unchanged. An all-free cache distinguishes request 65 from the masked shrinking behavior at 128 and zero. Request 128 consumes the whole mask while zero preserves both words.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,296 rows, including 1,296 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independent native and Lean literal rows passed and rejected nine altered observations.
