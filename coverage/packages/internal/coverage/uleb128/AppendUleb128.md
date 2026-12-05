# Independent review of `internal/coverage/uleb128.AppendUleb128`

**Verdict: FAITHFUL**

## Current revalidation

I checked the pinned Go loop against all four registered Lean theorems. Masking and shifting the unsigned word agree with remainder and division by 128. Prefix preservation and round-trip alone would allow an extra zero digit, but the canonical theorem excludes a zero quotient after a continuation byte. The uniqueness theorem fixes the full suffix for every unsigned input.

The exact replay passed 51,285 Go and Lean profiles on Go 1.27.0, darwin/arm64. The six native controls passed, and the control rejected the overlong zero encoding `e1008000` even though it decoded to zero and consumed every suffix byte. The canonical output was `e10000`.

Evidence SHA-256: `cd44a4207ea26245669aaa05a48f0079991a61bb4dacabd27b11e7e974efc957`

Independent revalidation passed 51,285 profiles and all six reviewer boundaries on Go 1.27.0 darwin/arm64. The samples used PCG seeds 17, 103 and 2027 on stream 0. A native mutant that appended an extra zero group still decoded to the same value, but failed the exact byte comparison.

## Earlier revalidation

The canonical-encoding and prefix theorems retain their scope. The pinned Go 1.27.0 darwin/arm64 comparison passed 51,285 profiles and all six reviewer controls.

Previous evidence digest `1645266068f89c815fcafc108bf43277026b1a70fb6b8029489eca141b132ea9`.


## Earlier revalidation

Pinned Go 1.27.0 darwin/arm64. The canonical-encoding theorem and round-trip agree with the pinned seven-bit loop. The comparison passed 51,285 profiles and all six controls. The control rejected a noncanonical encoding that still round-tripped.

Previous evidence digest `aa6e2f4890c939c02037cd587de3e54b34aac47ce752113586a2c876180a575a`.


The pinned Go loop appends the low seven bits, advances to the unsigned quotient, and sets the continuation bit exactly when that quotient is nonzero. The Lean model represents the mask and shift by remainder and division by 128. Its registered theorems establish prefix preservation, round-trip, and canonical structure of the appended bytes. Canonical structure requires a terminal byte below 128, continuation bytes in 128–255, and a nonzero quotient after each continuation byte. The uniqueness theorem fixes the exact byte sequence from this structure and the decoded value. The proof covers natural values, including all native unsigned words. Allocation and backing storage identity are outside scope. [Model](../../../../../lean/GoLean/Internal/Coverage/Uleb128.lean)

On pinned Go 1.27.0, darwin/arm64, the exact in-package comparison passed all 51,285 profiles with a native 64-bit `uint`. It covers 285 fixed profiles, including all values below 256 and the seven-bit boundaries up to the top bit, and 17,000 samples per PCG pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The fixture checks the emitted bytes against `encoding/binary.AppendUvarint`, verifies prefix preservation, and replays decoding with full suffix consumption. [Comparison](../../../../../difftest/internal/coverage/uleb128/append/check.go)

The independent control passed six cases with an existing `e100` prefix. A source overlay changed the final byte into a continuation byte followed by zero. The mutant still passed the round-trip check but produced `e1008000` for zero, whereas the canonical result is `e10000`. The control requires this exact failure witness. [Reviewer control](controls/AppendUleb128/main.go)

```sh
make diff TARGET=internal/coverage/uleb128 PACKAGE=internal/coverage/uleb128 SYMBOL=AppendUleb128
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/internal/coverage/uleb128/controls/AppendUleb128/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `541256523c78ddba7066e968ea3839032ab2ce25d42a2817fb897f3cc10947c1`.
