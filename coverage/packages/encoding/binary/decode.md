# Independent review of `encoding/binary.Decode`

**Verdict: FAITHFUL**

## Current revalidation

The scoped model accounts for the fast-path width check, supported reflective byte forms and preservation on preflight failure. Existing tiny slice cases exercise the tracked trailing-byte panic. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `bfc23f6ac063dcc3ecdfe2c3194bbdaa2a5c662faf2eb989e9da7454e0aa7ac4`

Checked the type and length preflight and subsequent codec effects. The equation gives the returned count and destination state, including completed updates on a bounds panic within the registered slice domain.

Pinned Go 1.27.0 on darwin/arm64 agreed with the compiled model and oracle on 68,644 cases. Sampled cases used seeds 17, 2718, and 65537. The registered reviewer control passed.

## Previous HOLLOW review

The sole equation preserves the destination of a recognized short input. It leaves successful values and partial writes on bounds panic unproved. The control distinguishes oversized bool and signed-byte input, which panic after two writes, from ordinary byte slices.

Pinned Go 1.27.0 darwin/arm64 comparison passed 68,644 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 10 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/PublicBuffer.lean) · [Comparison](../../../../difftest/encoding/binary/public-buffer/check.go) · [Reviewer control](../../../../difftest/encoding/binary/public-buffer/review/main.go)

Previous evidence digest `51330d8ca089c48581b8b6bf391aa97e5eb3ae89db875ad2cd7d5d4b49066234`.

Previous evidence digest `d6706fadd0d3d41227338bc3df05d8d1e3ea594f4bf9b2f03a736c8b5d3d9923`.
