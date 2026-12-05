# Independent review of `hash/adler32.New`

**Verdict: FAITHFUL**

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Evidence SHA-256: `488072e40987b16b117eaf29b1943f0226d714a3d61f60413c175855580546a1`

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked the exact initial word, dynamic type, and independence of two live digest allocations.


The pinned constructor allocates a zeroed digest and calls Reset. The model records the resulting word one in an appended slot for every prior store. A second allocation uses the next slot, and the independence theorem proves that changing the first value preserves the second. Concrete addresses and allocator behavior are outside scope. [Model](../../../../lean/GoLean/Hash/Adler32/Binary.lean)

The shared comparison passed all 51,012 profiles on Go 1.27.0, darwin/arm64, with 12 fixed profiles and 17,000 per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. Each row checks two fresh concrete digest pointers, both initial words, and independence after changing the first digest. The reviewer control writes a byte to one digest and checks that the other remains initialized to one. A Lean mutation reporting identity zero for every allocation failed the constructor's layout proof. [Comparison](../../../../difftest/hash/adler32/binary/check.go) · [Reviewer control](../../../../difftest/hash/adler32/binary/review/main.go)

```sh
make diff TARGET=hash/adler32 PACKAGE=hash/adler32 SYMBOL=New
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `43b5efd796f292c7c18886a96d00efc08a79d0a630a6241df69659128f37e431`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
