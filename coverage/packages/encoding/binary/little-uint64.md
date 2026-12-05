# Independent review of `encoding/binary.littleEndian.Uint64`

**Verdict: FAITHFUL**

## Current revalidation

The proof reads exactly the first 8 bytes in little-endian order, ignores the suffix and distinguishes a short input. The native control checks asymmetric words and length boundaries. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `cf9138a2e4e79fe70b32d33126d37835b6fb6a44c6e9985c99cae5eaabef842b`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `8e8ff5ad07141df7e33fdc00b091cae8b6bc09a226b62c5935f5dc02dce33b64`.


The independent review checked the exact positional weights against the disjoint bit lanes in the pinned source. The success equation covers every leading byte value and arbitrary trailing bytes. The separate short-input proof covers all shorter views. The bit-position Go oracle checks the value and runtime panic category.

The pinned Go 1.27.0 darwin/arm64 comparison passed 68,100 boundary cases and 60,000 seeded cases. All nine independent native and model fixtures passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/EndianRead.lean) · [Comparison](../../../../difftest/encoding/binary/endian-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-read/review/main.go)

Previous evidence digest `18548991af0be7288505946b81c15d9b582714d9ee9539bcc49840800d4acb2c`.

## Previous HOLLOW verdict

The short-view and prefix-only equations hold for a getter that decodes the chosen prefix in the opposite endian order. They establish the bounds failure and suffix independence but do not determine the decoded word on a successful input. An input of `[1, 0, …]` with 8 bytes separates the two orders. The driver tests that semantic result, but the registered theorem list still needs an exact success equation.

The pinned Go 1.27.0 darwin/arm64 replay passed 68,100 boundary cases and 20,000 cases at each seed 17, 2718, and 65537. The comparison checks exact word values against a separate bit-position oracle. All nine independent native and model fixtures passed, including short inputs and unequal byte patterns. [Model](../../../../lean/GoLean/Encoding/Binary/EndianRead.lean) · [Comparison](../../../../difftest/encoding/binary/endian-read/check.go) · [Reviewer control](../../../../difftest/encoding/binary/endian-read/review/main.go)

Previous reviewed evidence digest `d5488ccc7d24a01b74b8617f89985b654c577ee70ed83a83035b3582c4ca4d25`.

Previous evidence digest `2cd51db002b63a1d32314113ee83f3e2cbdc772785c163a9ebb1c88fbe215cd0`.
