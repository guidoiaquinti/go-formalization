# Independent review of `maps.Equal`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All four comparisons and five controls passed. The checked domain was 60,016 to 60,069 profiles per declaration.

Evidence SHA-256: `1c3e0ada7624a4abad318124321ced41993619f9e28ab179ec0f1c90eea0df0b`

## Current revalidation

Reviewed length, key-presence and value-equality guards, including nonreflexive NaN keys and values. Go 1.27.0 darwin/arm64 matched the model and oracle on 60,064 profiles. The registered reviewer control passed.

Previous fingerprint `e1003f25030d7ce7f209c567666a46b594be332164f947f148f106787b93d288`.


## Current independent review

The theorem requires presence for every left key and a successful value comparison. The nil/empty and missing-zero-key cases distinguish comparing lookup values without checking presence. The same-map NaN control distinguishes a reflexive shortcut.

The comparison passed 64 boundary cases and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0) on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/equality/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/equality/review/main.go
```

[Model](../../../lean/GoLean/Maps/Equality.lean) · [Comparison](../../../difftest/maps/equality/check.go) · [Reviewer control](../../../difftest/maps/equality/review/main.go)

Key presence distinguishes an absent zero-value key from a present key; NaN keys and values remain nonreflexive even across a map compared with itself. The Lean theorems characterize successful equality and the registered early exits. The exact comparison passed 60,064 cases on Go 1.27.0 darwin/arm64 using PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`, plus fixed fixtures. Dynamic interface comparison panics and callback mutation are outside the claim.

[Model](../../../lean/GoLean/Maps/Equality.lean) · [Comparison](../../../difftest/maps/equality/check.go) · [Control](../../../difftest/maps/equality/review/main.go)

Independent replay on Go 1.27.0 darwin/arm64 passed the compiled Lean comparison and the registered native control. The replay also confirmed the missing-zero-key and same-map NaN negative controls. These catch a lookup that ignores presence and a shortcut that assumes reflexivity.

Previous evidence digest `c49c2624d269bf1b4ad939034df170747159f382bd73138134dbfd02b435ffe0`.

Previous evidence digest `585cd3728784c9532709afd8bd827c7a40b6be98c490003970297a5339b4d274`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=maps`. The verdict applies to the recorded scope.
