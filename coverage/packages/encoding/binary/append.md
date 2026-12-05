# Independent review of `encoding/binary.Append`

**Verdict: FAITHFUL**

## Current revalidation

The model distinguishes exact-fit reuse from growth and preserves visible prefix bytes, nilness and the old backing on disjoint inputs. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `a67a948f907a7f8365b621dae3381d832c0d348572ae24a3570f754743b0ffeb`

Checked preflight and grow semantics. The equation specifies the exact returned visible bytes, nilness, and original backing for both reuse and allocation. Input and output have disjoint storage.

Pinned Go 1.27.0 on darwin/arm64 agreed with the compiled model and oracle on 68,644 cases. Sampled cases used seeds 17, 2718, and 65537. The registered reviewer control passed.

## Previous HOLLOW review

The sole equation fixes old backing only for unsupported input. Returning the input unchanged on every successful append would satisfy it. The control checks that appending little-endian 0xabcd produces 205,171 on both reuse and growth.

Pinned Go 1.27.0 darwin/arm64 comparison passed 68,644 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 10 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/PublicBuffer.lean) · [Comparison](../../../../difftest/encoding/binary/public-buffer/check.go) · [Reviewer control](../../../../difftest/encoding/binary/public-buffer/review/main.go)

Previous evidence digest `8d62368fb7b06c926dc3e3c8aad0fe82b4251a24d8e0d35aff5df239c67dbb8d`.

Previous evidence digest `8947e947236c9de0854d763ae9a865d16a38a6856ae352c811c3d52c8088473e`.
