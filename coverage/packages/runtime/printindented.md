# Independent review of `runtime.printindented`

**Verdict: FAITHFUL**

The pinned source finds each line-feed byte, writes through that byte, emits one horizontal tab and continues with the remaining suffix. The final suffix is written unchanged. The Lean empty, line-feed and ordinary-byte equations characterize every input, and the append theorem proves that dividing the input into chunks preserves the bytes emitted in sequence. Both agree on consecutive and final line feeds. The claim covers emitted bytes with sufficient destination capacity. Output routing, truncation and panic-time logging are outside scope.

The scoped comparison calls the exact declaration through a runtime buffer bridge. It covers 60,265 deterministic and seeded inputs, including all 256 one-byte strings, nine fixed witnesses and three groups of 20,000 strings from PCG seed pairs `(17,0)`, `(103,0)` and `(2027,0)`. The lead ran the exact differential on the integrated tree.

The independent reviewer control checks seven literal byte sequences and all twelve splits of a mixed sequence with CRLF, consecutive line feeds, existing tabs, NUL and malformed UTF-8. It also checks a 64-line-feed input. Dropping the tab after a terminal line feed failed four cases, indenting only the first line feed failed three, and replacing invalid UTF-8 failed two.

Run `make diff TARGET=runtime PACKAGE=runtime SYMBOL=printindented` and `go run difftest/runtime/print-indented/review/main.go`.

Evidence SHA-256: `66235abb653f3f5e1156bb767ccbd19b7b5b1dae7afac2f570055c35d26a4131`
