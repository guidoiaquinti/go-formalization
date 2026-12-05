# Independent review of `index/suffixarray.Index.Read`

**Verdict: FAITHFUL**

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/IndexRead.lean) · [Comparison](../../../../difftest/index/suffixarray/index-read/check.go)

Evidence SHA-256: `264a1aa505b11c5ed88ae167e0333842e3891a5639b9da38b90555481d1ef42b`

The review covers complete canonical index streams whose decoded size and doubled size fit a native int. Go reads the ten-byte signed-varint length, chooses whether to resize or reallocate both buffers, reads the declared text, and advances the remaining suffix slice after each chunk. The Lean model follows the same ordering and delegates each chunk to the verified `readSlice` model. Every nonempty canonical chunk fills at least one slot, so the declared size bounds recursion. The model represents the decision to reuse and the resulting width without modeling allocator storage. Go's receiver has consistent data and suffix capacities and at most one active representation in the tested domain. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/index/suffixarray/suffixarray.go#L160-L210)

The allocation and reuse theorems quantify over the result and compare the size to the capacity and representation threshold. The fixture computes the expected admissible size interval using half the capacity rounded up and tests the resulting capacity and both backing identities wherever storage is observable. Zero-size cases exercise the empty-result theorem. The Go and Lean comparison also checks all text bytes, every suffix offset, the active width and how many bytes remain unread. Chunk errors, IO callback behavior, and partial receiver state after failure are outside the claim.

Go 1.27.0 darwin/arm64 and Lean agreed on 329 boundary cases, including two streams with a full 16 KiB chunk, plus 60,000 samples across seeds 17, 2718 and 65537. The overlay temporarily lowers the threshold to exercise the wide representation with small fixtures.

The independent control reads the literal text `aba` with suffix offsets [2, 0, 1] across two chunks and confirms the two sentinel bytes remain unread. At input size three with capacity six, pinned Go reuses both buffers at their old capacities of six. An inclusive shrink rule at that boundary is emulated by forcing the fresh-allocation branch. It produces capacity three and loses both backing aliases, despite decoding the same index.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/index-read/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/index-read/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
