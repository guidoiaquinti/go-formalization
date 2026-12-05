# Independent review of `cmp.Compare`

**Verdict: FAITHFUL**

## Current revalidation

The three-way result agrees with strict precedence in both directions. The review replay passed 138,352 boundary calls and 280,000 calls for each seed 17, 2718, and 65537. Ten controls checked incorrect expectations, including NaN placement and signed zeros. Replayed on Go 1.27.0 darwin/arm64.

Evidence SHA-256: `f3e18686ea0ab1714087d9886dd83e4ea2f36758c75615332064b8e36512661d`

Independent revalidation on Go 1.27.0 darwin/arm64. The exact comparison passed 978,352 profiles, using PCG seeds 17, 2718 and 65537. All ten control cases passed. The review checked the three-way result and NaN ordering.


The pinned implementation checks whether either argument is NaN before making either ordinary ordering comparison. The model preserves that branch order, and its theorem relates all three return values to strict precedence in both directions. The asymmetry hypothesis holds for the ordinary order on the supported operand representations. The model uses Lean’s floating-point operations and a byte-wise string order. Those operand comparisons and their input representation are in the differential scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/cmp/cmp.go#L32-L64) · [Lean model](../../../lean/GoLean/Cmp/Compare.lean)

On Darwin arm64, `make diff TARGET=cmp PACKAGE=cmp SYMBOL=Compare` covers 138,352 deterministic calls and 280,000 additional calls per seed 17, 2718 and 65537. The independent paired control checks ten concrete inputs, including NaNs of different signs and payloads, NaN and infinity in both operand directions, both signed-zero directions, a minimum positive subnormal, high byte and proper prefix comparisons on a named string type, and high-bit `uint64` comparison against zero. The fixtures reject incorrect expectations from ignoring NaNs, comparing NaN representations, distinguishing signed zeros, flushing subnormals, treating string bytes or unsigned integers as signed, and ignoring prefix length. The Lean kernel rejected changing the result from +1 to 0 when only the right operand is NaN. [Comparison](../../../difftest/cmp/compare/check.go) · [Reviewer control](../../../difftest/cmp/compare/review/main.go)

I checked the pinned source against the model and registered theorem again and replayed all four comparisons and controls with `make diff TARGET=cmp` on Go 1.27.0, darwin/arm64. The verdict applies to the recorded scope.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `e816b77b12a317cfb30223173b4d7eb2adc77949017032f9a11ab6f9f32999a3`.

Independent revalidation confirmed the pinned comparison semantics, theorem projection and reviewer control after the unrelated FNV proof and control additions.
