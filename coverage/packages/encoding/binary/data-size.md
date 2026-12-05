# Independent review of `encoding/binary.dataSize`

**Verdict: FAITHFUL**

## Current revalidation

The model multiplies supported element width by reflected value length and reports unsupported layouts. The comparison observes size results within the modeled layouts. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `99ebcf58815dd0e876e03e0018f5efd6ee08a6e05edcabf952d5b2ae3e2281e8`

The type contributions give exact scalar widths, fixed-size recursion through arrays and structs, and failure on unsupported nested shapes. They also characterize reflected slice sizes and the public Size pointer branch. Mutating uint32 to eight bytes or accepting an unsupported zero-length array fails the proofs. The replay passed 61,814 layouts and ten reviewer controls.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/ReflectSize.lean) · [Comparison](../../../../difftest/encoding/binary/reflect-size/check.go) · [Reviewer control](../../../../difftest/encoding/binary/reflect-size/review/main.go)

Previous evidence digest `1ed1b8ad3d7c3a32006f66de00f63cee34861d7acf9ec126e2bde94c120f22d7`.

## Previous HOLLOW verdict

The slice equation fixes multiplication relative to typeSize but leaves element widths and nonslice cases unconstrained. The control requires a packed structure of width eleven and a three-element slice of total width 33.

Pinned Go 1.27.0 darwin/arm64 comparison passed 61,814 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 10 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/ReflectSize.lean) · [Comparison](../../../../difftest/encoding/binary/reflect-size/check.go) · [Reviewer control](../../../../difftest/encoding/binary/reflect-size/review/main.go)

Previous evidence digest `76a067279a651b8c73f972f0998a959161446335fc1bcb42bcfdd4779de18e2c`.

Previous evidence digest `f760a3174d985fb7091fa36957e65234208a62cbb4fc840d836319c67c2b0344`.
