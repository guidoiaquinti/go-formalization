# Independent review of `maps.EqualFunc`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All four comparisons and five controls passed. The checked domain was 60,016 to 60,069 profiles per declaration.

Evidence SHA-256: `89dd5c39a58216461934a593b908a6ed7c998d564c3483a6c98a754e1d85d0b9`

## Current revalidation

Reviewed comparator argument order and early exit. The replay includes four nil-callback scenarios and a deterministic early rejection. Go 1.27.0 darwin/arm64 matched the model and oracle on 60,069 profiles. The registered reviewer control passed.

Previous fingerprint `8e2793e2a99e3bf2c192e10f8dca3f2bfd4b74f61dbf1e314af22118221c8701`.


## Current independent review

The success theorem and guarded exit equations agree with the source order. The control confirms a nil callback is untouched on unequal lengths and a missing key. Asymmetric callbacks expose argument reversal, and a false result stops subsequent calls.

The comparison passed 69 boundary cases and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0) on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/equality/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/equality/review/main.go
```

[Model](../../../lean/GoLean/Maps/Equality.lean) · [Comparison](../../../difftest/maps/equality/check.go) · [Reviewer control](../../../difftest/maps/equality/review/main.go)

The native control checks asymmetric callback argument order, nil callbacks on length mismatch and missing keys, and stopping at the first false callback. The Lean theorems characterize successful equality and the registered early exits. The exact comparison passed 60,069 cases on Go 1.27.0 darwin/arm64 using PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`, plus fixed fixtures. Dynamic interface comparison panics and callback mutation are outside the claim.

[Model](../../../lean/GoLean/Maps/Equality.lean) · [Comparison](../../../difftest/maps/equality/check.go) · [Control](../../../difftest/maps/equality/review/main.go)

Independent replay on Go 1.27.0 darwin/arm64 passed the compiled Lean comparison and the registered native control. The replay confirmed the unequal-length and absent-key guards with nil callbacks. The comparison also exercised a present-key nil callback and a multi-entry rejection with only one comparator call.

Previous evidence digest `4c65bc780bb66ab71d57f65a001ffdfb079ff834c1e080455b4c595a9a523e3e`.

Previous evidence digest `dcc699912a5d60f88f7358eb67aba4f4dbe1376b7c14fd6d6fad05c6b3464893`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=maps`. The verdict applies to the recorded scope.
