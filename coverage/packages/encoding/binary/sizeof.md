# Independent review of `encoding/binary.sizeof`

**Verdict: FAITHFUL**

## Current revalidation

The layout proof sums field widths without Go padding, multiplies array element widths and handles unsupported types and a nil reflect.Type within the stated scope. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `64a1172b972830e5fb1c6f09cd8d9e92dfb076e097fdc299ee93adfc4c0a98e4`

The type contributions give exact scalar widths, fixed-size recursion through arrays and structs, and failure on unsupported nested shapes. They also characterize reflected slice sizes and the public Size pointer branch. Mutating uint32 to eight bytes or accepting an unsupported zero-length array fails the proofs. The replay passed 61,814 layouts and ten reviewer controls.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/ReflectSize.lean) · [Comparison](../../../../difftest/encoding/binary/reflect-size/check.go) · [Reviewer control](../../../../difftest/encoding/binary/reflect-size/review/main.go)

Previous evidence digest `8d2985ba9b97da994224e3342f1875565ed73c4c0ad66910c5c3e477ba28facd`.

## Previous HOLLOW verdict

The equations fix nil, unsupported array elements, and struct addition conditional on the computed field widths. Adding one to every modeled scalar width would satisfy them. The control compares a packed structure of width eleven with its padded host representation.

Pinned Go 1.27.0 darwin/arm64 comparison passed 61,814 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 10 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/ReflectSize.lean) · [Comparison](../../../../difftest/encoding/binary/reflect-size/check.go) · [Reviewer control](../../../../difftest/encoding/binary/reflect-size/review/main.go)

Previous evidence digest `3790b7963f0ebbfe0c8c1f47285c134d43cad31027b5f9adff3e6b86225cf2d6`.

Previous evidence digest `6e6386c16b28e2b21ccda1f19711f9df4d7dcddae8283a45ba93ad0d7d433da7`.
