# Independent review of `archive/zip.Writer.CreateRaw`

**Verdict: FAITHFUL**

Preparation failure leaves the original sizes, directory and output offset intact. After successful preparation the method saturates the legacy sizes and retains the appended header on validation or write failure. The literal controls distinguish the file and directory returns and confirm the partial output count. The native fixture also checks the same FileHeader pointer, raw marker, saved entry offset and attached writer state.

The pinned Go 1.27.0 same-package overlay and compiled Lean passed 1,220 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The independent review control passed 15 literal fixtures and rejected 15 altered receipts. The scoped kernel audit passed with the permitted axioms.

Run the [review control](../../../../difftest/archive/zip/raw-header/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/raw-header/review`.

Evidence SHA-256: `97dd4e11009a97ec3f578ddec4b557b6edcf688703cb463bfc3fbef69939ba9f`
