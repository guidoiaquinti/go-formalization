# Independent review of `cmp.Or`

**Verdict: FAITHFUL**

## Current revalidation

The specification selects the head of the nonzero subsequence with the declared zero as fallback. The 51,261 profiles and three independent controls passed, including typed zero and argument selection. Replayed on Go 1.27.0 darwin/arm64.

Evidence SHA-256: `99bef4adbf4e79b8ea64c74a74a0f92aa9c4b56a9c59edeb621f6fa5a660f47b`

Independent revalidation on Go 1.27.0 darwin/arm64. The exact comparison passed 51,261 profiles, and all three control cases passed. The review checked first-nonzero selection and the all-zero result. The samples used PCG seeds 17, 103 and 2027 on stream 0.


The pinned source declares the zero of the instantiated type, scans from left to right, and returns the first value that differs from zero. It returns the declared zero if the scan ends. The Lean model mirrors the scan, and the theorem identifies its result with the head of the nonzero subsequence, defaulting to the typed zero. Its premise supplies the zero predicate. The tested type conversions and native equality operations provide differential evidence at the projected boundary.

The exact command `make diff TARGET=cmp PACKAGE=cmp SYMBOL=Or` checks 51,261 profiles on Go 1.27.0 darwin/arm64. The domain includes nil and empty inputs, every length-eight zero pattern, 17,000 lists per PCG seed (17,0), (103,0), (2027,0), and float and interface probes. The independent control `go run ./difftest/cmp/or/review/main.go` checks that all-negative-zero arguments return canonical positive zero, that a nonzero comparable array wins over a later nonzero array, and that selection preserves the payload of a NaN in a complex value.

A Lean mutation that returned the first argument when it was zero failed the filter-head theorem. The array control distinguishes selection of the last nonzero argument, and the all-zero control distinguishes return of an input zero carrying the sign bit. The theorem abstracts Go equality and its primitive mechanics.

I checked the pinned source against the model and registered theorem again and replayed all four comparisons and controls with `make diff TARGET=cmp` on Go 1.27.0, darwin/arm64. The verdict applies to the recorded scope.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `731d4c2762eb98886536087d57b2738948ba229e418b9594c9d2b1e28674f22f`.

Independent revalidation confirmed the pinned comparison semantics, theorem projection and reviewer control after the unrelated FNV proof and control additions.
