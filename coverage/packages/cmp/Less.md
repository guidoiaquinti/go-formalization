# Independent review of `cmp.Less`

**Verdict: FAITHFUL**

## Current revalidation

The proof uses the IEEE fact that ordinary comparison with a NaN right operand is false. The 320,664 comparisons passed. Ten controls rejected ordinary less-than and non-strict comparison alternatives. Replayed on Go 1.27.0 darwin/arm64.

Evidence SHA-256: `d17b7bc375d73777c55a0be4f1538e7e064aaba375e9261b2d9507cee99f937a`

Independent revalidation on Go 1.27.0 darwin/arm64. The exact comparison passed 320,664 profiles, and all ten control cases passed. The review checked strict ordering and the NaN cases. The samples used PCG seeds 17, 103 and 2027 on stream 0.


The pinned source first checks whether the left operand is NaN and the right operand is not NaN, then falls back to native less-than. The Lean proof matches the strict precedence specification under the right-NaN unorderability premise. The premise follows from native IEEE comparison for floating types and is vacuous for the other ordered types. The executable checks comparison and representation behavior outside the abstract kernel proof.

The exact differential passed 320,664 comparisons on Go 1.27.0 darwin/arm64. The independent Go control adds ten fixed cases, including NaNs of different payloads and signs, both signed-zero directions, negative subnormal, and invalid UTF-8 bytes with prefix ordering. Removing the NaN branch would make the NaN versus negative infinity case false. Using non-strict native comparison would make the signed-zero case true. Run `go run ./difftest/cmp/less/review/main.go` to reproduce the controls.

I checked the pinned source against the model and registered theorem again and replayed all four comparisons and controls with `make diff TARGET=cmp` on Go 1.27.0, darwin/arm64. The verdict applies to the recorded scope.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `e08b59205acbc099503104164bcb4bb77ff7c456d1f3062109ba347641ae7783`.

Independent revalidation confirmed the pinned comparison semantics, theorem projection and reviewer control after the unrelated FNV proof and control additions.
