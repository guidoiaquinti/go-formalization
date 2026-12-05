# Independent review of `hash/adler32.digest.Write`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=hash/adler32` passed three comparisons and three reviewer controls on Go 1.27.0, darwin/arm64. The registered equation covers the starting word, updated word, and full byte count. Native Go also checks nil-receiver panic, nil error and preserved input. The review additionally compared a weighted-sum reference on 520 profiles, including raw noncanonical words.

Evidence SHA-256: `07c7d69f30d0d1bf74a4f56113f8170239fa38fc685534a2f176b188054e1982`

## Current revalidation

The independent review rechecked the pinned initial and nil-receiver behavior, big-endian wire format and mutation order, and chunked checksum reduction. Three pinned comparisons and three controls passed, covering 51,264 receiver profiles, 51,012 binary and allocation profiles, and 51,281 update profiles.

Previous evidence digest `45bcc7cea873c8b84ff37e57eca7f2a2781a9a8da97220c493407a2af4f5ee1e`.

Independent revalidation on Go 1.27.0, Darwin arm64. The review checked arbitrary raw words and chunk and unroll boundaries against the recurrence and the exact native entry point. Lean rejected increasing the chunk size from 5,552 to 5,553 at the high-lane bound.


The theorem applies the independent recurrence to a present receiver and specifies the full input length. The nil equation gives the panic branch, and the native fixture observes the nil error and preserved input bytes. The pinned loop’s four-byte unroll agrees with the byte fold. The Lean bound covers up to 5,552 bytes even when both input lanes are 65,535. Neither accumulator wraps, and modular reduction commutes with the fold, so recomposing chunks gives the same result as per-byte reduction. Increasing the modeled chunk size to 5,553 caused the kernel to reject the accumulator-bound proof. [Model](../../../../lean/GoLean/Hash/Adler32/Update.lean)

On pinned Go 1.27.0, darwin/arm64, all 51,281 profiles for this declaration passed, including 281 fixed profiles and 17,000 per PCG seed 17, 103 and 2027, stream 0. The independent Go control checks raw starting lanes, unroll and chunk boundaries, input preservation and nil receiver behavior. Concrete addresses and panic payload are outside scope. [Comparison](../../../../difftest/hash/adler32/update/check.go) · [Control](../../../../difftest/hash/adler32/update/review/main.go)

Run `make diff TARGET=hash/adler32 PACKAGE=hash/adler32 SYMBOL=digest.Write`.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `ac982dad2c59c629ab5db5521bb1ecbaefe54caee5108721218d972ed9c54650`.

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.
