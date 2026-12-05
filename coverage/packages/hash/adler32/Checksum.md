# Independent review of `hash/adler32.Checksum`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=hash/adler32` passed three comparisons and three reviewer controls on Go 1.27.0, darwin/arm64. The source delegates to the same update recurrence starting at word one. The review additionally compared a Go-only weighted-sum reference on 520 profiles with input lengths up to 16,700.

Evidence SHA-256: `09b0cfd56ed3700f2744f4d5cef37c14d26716d98fb83d5b7eb7c029e3d1bd02`

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Previous evidence digest `acef2fdfb28666a2755e92f858a5b24a253acc25852f5e631a7f67aee9c874b3`.

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked arbitrary raw words and chunk and unroll boundaries against the recurrence and the exact native entry point. Lean rejected increasing the chunk size from 5,552 to 5,553 at the high-lane bound.


The theorem specializes the recurrence equivalence to starting word one, so it fixes the checksum on every finite input, including empty input. The pinned loop’s four-byte unroll agrees with the byte fold. The Lean bound covers up to 5,552 bytes even when both input lanes are 65,535. Neither accumulator wraps, and modular reduction commutes with the fold, so recomposing chunks gives the same result as per-byte reduction. Increasing the modeled chunk size to 5,553 caused the kernel to reject the accumulator-bound proof. [Model](../../../../lean/GoLean/Hash/Adler32/Update.lean)

On pinned Go 1.27.0, darwin/arm64, all 51,281 profiles for this declaration passed, including 281 fixed profiles and 17,000 per PCG seed 17, 103 and 2027, stream 0. The independent Go control checks raw starting lanes, unroll and chunk boundaries, input preservation and nil receiver behavior. Concrete addresses and panic payload are outside scope. [Comparison](../../../../difftest/hash/adler32/update/check.go) · [Control](../../../../difftest/hash/adler32/update/review/main.go)

Run `make diff TARGET=hash/adler32 PACKAGE=hash/adler32 SYMBOL=Checksum`.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `a5fd4b120f724d775e72902f989a78554d0c6a214e49c5f259dba9f9052234eb`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
