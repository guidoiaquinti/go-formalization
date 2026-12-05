# Independent review of `index/suffixarray.readSlice`

**Verdict: FAITHFUL**

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/ReadSlice.lean) · [Comparison](../../../../difftest/index/suffixarray/read-slice/check.go)

Evidence SHA-256: `3926be1c9b3670ec280db9d0c5549b2600ba266db8463e8c7146ea5d65b05579`

The review covers Go 1.27.0 successful reads of complete canonical chunks with room in the destination and entries that fit its signed representation. Go reads a ten-byte signed varint size header, then reads the indicated payload before looping over unsigned varints. The Lean model takes those header and payload slices, preserves the positive width advance, and represents each write by replacing the head of the remaining destination. The loop bound is the payload length because every successful varint consumes at least one byte. In this domain Go's larger scratch slice gives the same varint value and width because valid payloads end in a terminating byte. Reader failures, rejection behavior and mutable storage identity are outside the claim.

The empty theorem returns zero and preserves the destination. The singleton theorem checks the count and replacement for every terminal byte that fits the supplied bound. The general suffix theorem shows that the model preserves the slots beyond its return count. The Go overlay checks these conclusions directly and tests the larger multi-entry claim by comparing every output slot and the exact count with the generated input entries. It also confirms that the sentinel stays unread. Multi-entry count and order are tested by differential comparison.

On darwin/arm64, the Go and Lean comparisons agreed on 272 boundary cases and 60,000 samples across seeds 17, 2718 and 65537. The boundary corpus covers all 128 one-byte singleton values and empty chunks in both destination representations, plus width transitions and representation maxima.

The reviewer control starts with destination [11, 12, 13, 14, 15] and a complete chunk carrying 129, 4 and 0. Go returns three, leaves the sentinel unread, and fills the destination with [129, 4, 0, 14, 15]. Clearing the destination before decoding gives [129, 4, 0, 0, 0], so the suffix property rejects this mutant at two slots.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/read-slice/review
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/read-slice/check.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
