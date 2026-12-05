# Independent review of `cmp.isNaN`

**Verdict: FAITHFUL**

## Current revalidation

The proof characterizes both outcomes of self-comparison. All 102,782 native profiles and the independent bit-classification control passed. Replayed on Go 1.27.0 darwin/arm64.

Evidence SHA-256: `284cb85cc7b081f81b63ebb42bb4aa58650f5e8e41b8851dd8b8d71b11611f5d`

Independent revalidation on Go 1.27.0 darwin/arm64. The exact comparison passed 102,782 profiles and the in-package reviewer control. The review checked self-inequality and its interpretation over the tested native values. The samples used PCG seeds 17, 103 and 2027 on stream 0.


Pinned Go returns self-inequality. The model negates supplied self-equality, and its two theorems characterize the result when self-equality holds and fails. The Float32 and Float64 operand conversions in the executable exercise this branch. The native test checks the result against a reference classification using sign-cleared IEEE bit patterns. Nonfloating operands are represented by a reflexive comparison in Lean.

The exact command `make diff TARGET=cmp PACKAGE=cmp SYMBOL=isNaN` checks 102,782 profiles on Go 1.27.0 darwin/arm64, including 768 byte-based nonfloating cases, 14 IEEE boundary words, and both widths for 17,000 words per PCG seed (17,0), (103,0), (2027,0). The independent control `go run ./difftest/cmp/is-nan/review/main.go` checks six named-type calls. These include two negative NaN encodings, negative infinity, negative zero, a subnormal, and a string spelled NaN. The named floats distinguish a sign-sensitive shortcut, and negative infinity distinguishes classifying an all-ones exponent alone as NaN.

A Lean mutation that replaced self-inequality with self-equality failed both theorems. Kernel evidence is scoped to the supplied self-equality result. IEEE classification and Go type instantiation are exercised by the native comparisons.

I checked the pinned source against the model and registered theorem again and replayed all four comparisons and controls with `make diff TARGET=cmp` on Go 1.27.0, darwin/arm64. The verdict applies to the recorded scope.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `ab19b253d3376105142d0f69beaf8d83015f546e10e702dc48a3ce9bdfdec093`.

Independent revalidation confirmed the pinned comparison semantics, theorem projection and reviewer control after the unrelated FNV proof and control additions.
