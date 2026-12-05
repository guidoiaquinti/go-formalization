# Independent review of `hash/adler32.digest.Clone`

**Verdict: FAITHFUL**

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Evidence SHA-256: `4d098ae0e2905b5db10fed8e274be4ff25797e8e2806935cccbbf57b21a0ff8e`

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked allocation identity and mutation independence, including an asymmetric raw state and the nil panic.


The pinned method reads the receiver word, copies it into a fresh object, and returns it with nil error. The model assigns a new slot after the store of live digests. The equations establish the nil panic and the copied word at the appended slot. The independence theorem proves that changing the copied slot preserves the original digest for every valid source slot and replacement word. Concrete addresses, allocator behavior, and panic payloads are outside scope. [Model](../../../../lean/GoLean/Hash/Adler32/Binary.lean)

All 51,012 profiles passed on Go 1.27.0, darwin/arm64, with 12 fixed profiles and 17,000 per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The native fixture checks concrete type, different addresses, copied word, and the original word after changing the clone. The reviewer control resets a clone of digest `0102feff` and checks that the original remains `0102feff`. A Lean mutation reporting identity zero for every allocation failed the clone layout proof. [Comparison](../../../../difftest/hash/adler32/binary/check.go) · [Reviewer control](../../../../difftest/hash/adler32/binary/review/main.go)

```sh
make diff TARGET=hash/adler32 PACKAGE=hash/adler32 SYMBOL=digest.Clone
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `c801262c899ac69b48a3dd39e245fc53b9686261e0f61a40c578d0c2a9ebf0b9`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
