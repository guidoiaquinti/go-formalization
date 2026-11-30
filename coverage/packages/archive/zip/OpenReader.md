# Independent review of `archive/zip.OpenReader`

**Verdict: FAITHFUL**

A missing file forwards the open error. A malformed file forwards ErrFormat and returns no reader. The descriptor probe detected an intentionally open file and confirmed that 32 malformed calls leave no additional handles. The insecure sentinel preserves the initialized reader and file. Stat-failure behavior was inspected in the source, and the native fixture does not force an error after a successful open.

Pinned Go 1.27.0 and compiled Lean passed 113 fixed lifecycle cases on darwin/arm64. Nine independent literal controls passed and rejected nine altered outcomes. The registered theorem passed the scoped kernel audit.

Run the [review control](../../../../difftest/archive/zip/reader-constructors/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/reader-constructors/review`.

Evidence SHA-256: `4e208366a103fa2b1b08930a7e55042eaeb54560af2507b2442ffa36b67d774d`
