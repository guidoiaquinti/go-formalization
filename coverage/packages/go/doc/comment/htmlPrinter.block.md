# Independent review of `go/doc/comment.htmlPrinter.block`

**Verdict: FAITHFUL**

Evidence SHA-256: `b98556058f3f9d99a7662bcefea4fd7e678fbcfcd41fb28b55f93d6aecc7fd3b`

The pinned printer computes the next expected number from each nonempty item number and emits a value attribute only for a mismatch. The independent specification computes the same expected value from the last preceding nonempty item and proves equality with the forward cursor throughout the list. The fallback theorem establishes the exact question-mark prefix and preserves tight state. Stalling the cursor or omitting the question mark fails the corresponding proof.

The scoped comparison passed 51,014 profiles on Go 1.27.0 darwin/arm64. The native reviewer control checked numbered-list jumps and tight-state reset. The in-scope block forms and helper projections are recorded in the package registry.

Run `make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=htmlPrinter.block`.
