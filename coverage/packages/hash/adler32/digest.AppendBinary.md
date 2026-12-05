# Independent review of `hash/adler32.digest.AppendBinary`

**Verdict: FAITHFUL**

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Evidence SHA-256: `28523e454ab4728e04580dc26c95eb2f52c9ac0e4beb71538208107d0f52981f`

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked exact bytes, staged backing writes, and the nil receiver panic after the header append. Lean rejected suppressing an in-place header.


The pinned source appends the state header, reads the receiver word, then appends that word in big-endian order. The layout theorem covers all modeled words and compares the shifts and masks with base-256 digits. It fixes the returned bytes, original backing bytes, and reuse decision for full capacity, room for only the header, and insufficient room for either append. The nil-receiver theorem preserves the header write precisely when the original array has room for it. The model projects capacity as the length of the backing list and excludes allocator growth sizes and panic payloads. [Model](../../../../lean/GoLean/Hash/Adler32/Binary.lean)

The pinned comparison passed 51,012 profiles on Go 1.27.0, darwin/arm64. The 12 fixed cases cover both receiver states and six capacity classes. The remaining cases use PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`, 17,000 per pair. The reviewer control verifies full reuse and the original header after both growth and nil panic. For a one-byte prefix `ff`, capacity five, and digest word `0102feff`, the original array must contain `ff61646c01` even though the word requires a new array. A Lean mutation that discarded that original write on growth failed the general layout proof. [Comparison](../../../../difftest/hash/adler32/binary/check.go) · [Reviewer control](../../../../difftest/hash/adler32/binary/review/main.go)

```sh
make diff TARGET=hash/adler32 PACKAGE=hash/adler32 SYMBOL=digest.AppendBinary
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `1655642f7a29bc49b730fd1a1df8ed2e5024664f729d21f3cca306593a1d0378`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
