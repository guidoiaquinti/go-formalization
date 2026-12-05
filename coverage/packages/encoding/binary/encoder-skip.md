# Independent review of `encoding/binary.encoder.skip`

**Verdict: FAITHFUL**

## Current revalidation

The proof clears the selected capacity-bounded region before advancing, and preserves state if that slice is invalid. The native control distinguishes length from capacity. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `92393e0ae84258b1a68b87435b28cba1659b9f90761662af0ade619a97db33db`

The equations fix the wrapped native cursor from the reflected layout size. The encoder clears exactly the accepted interval while preserving the original prefix and tail. An invalid interval does not clear backing bytes. The replay passed 63,840 profiles per method and all ten reviewer controls.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderSkip.lean) · [Comparison](../../../../difftest/encoding/binary/coder-skip/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-skip/review/main.go)

Previous evidence digest `0267da8d94719d7d5b315c07870778353a8e38c243e15e3881dcb37abb5bea30`.

## Previous HOLLOW verdict

The theorem fixes failure on invalid slice bounds. It does not fix the advance or clear on a valid span. Returning the original backing unchanged on every successful call preserves the theorem. The native control clears bytes 2 and 3 of [1, 2, 3, 4, 5], leaves the outer bytes alone, and advances to offset 4.

On Go 1.27.0 darwin/arm64 the comparison and control passed 3,840 boundary profiles and 60,000 seeded profiles per method, plus ten control fixtures. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderSkip.lean) · [Comparison](../../../../difftest/encoding/binary/coder-skip/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-skip/review/main.go)

Previous evidence digest `70126cfa1435c86afc26ba0cd409994b6bb1648afe4c02e0af21461737240dae`.

Previous evidence digest `dbd7fc6cfddc8d5c0c0fddeeed635d66fe598da229d35026e7bd5755d66a9a46`.
