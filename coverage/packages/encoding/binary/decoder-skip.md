# Independent review of `encoding/binary.decoder.skip`

**Verdict: FAITHFUL**

## Current revalidation

The proof advances by the reflected width, including the unsupported minus-one result, without accessing the backing. Native controls exercise offset boundaries. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `80816ef9cd922d86a8ce66af0dc53a7f8f2b30e4895d4b0b137ea391f63894d5`

The equations fix the wrapped native cursor from the reflected layout size. The encoder clears exactly the accepted interval while preserving the original prefix and tail. An invalid interval does not clear backing bytes. The replay passed 63,840 profiles per method and all ten reviewer controls.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderSkip.lean) · [Comparison](../../../../difftest/encoding/binary/coder-skip/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-skip/review/main.go)

Previous evidence digest `f828107d45a737fd53da42361228a007fa47c54e7c1256db27568a0533efe13f`.

## Previous HOLLOW verdict

The theorem fixes the minus-one adjustment for unsupported layouts. It does not fix addition and native-width wrap for a supported layout. Returning the input offset on every supported layout preserves the theorem. The native control instead advances from offset 2 to 4 for a two-byte span and wraps at the signed maximum.

On Go 1.27.0 darwin/arm64 the comparison and control passed 3,840 boundary profiles and 60,000 seeded profiles per method, plus ten control fixtures. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderSkip.lean) · [Comparison](../../../../difftest/encoding/binary/coder-skip/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-skip/review/main.go)

Previous evidence digest `e6cfbb10478c8c23a1936df850288d444fd27c85fe75d1f9f0adca7391ec81f8`.

Previous evidence digest `6bfc84ccfe85805871110cd6e0bac2a0d2466e58eeafebc0cdcd58033a8d44e7`.
