# Independent review of `maps.Collect`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All four comparisons and five controls passed. The checked domain was 60,016 to 60,069 profiles per declaration.

Evidence SHA-256: `3bda5c79ce3f0dc259ca9e61796de2cb6df4871a9114a1723cf404370aabb3aa`

## Current revalidation

Reviewed allocation of an empty map for empty input and last-write behavior for duplicate keys. Go 1.27.0 darwin/arm64 matched the model and oracle on 60,016 profiles. The registered reviewer control passed.

Previous fingerprint `2d2712ec989399b7cf0e4b57ae9ab714cad52f1ff086381e716e736b7629e61c`.


## Current independent review

The theorem delegates to insertion on a fresh nonnil empty carrier. The registered control distinguishes nil or shared empty output, confirms overwrite order, and checks propagation of producer panic.

The comparison passed 16 boundary cases and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0) on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/write/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/write/review/main.go
```

[Model](../../../lean/GoLean/Maps/Write.lean) · [Comparison](../../../difftest/maps/write/check.go) · [Reviewer control](../../../difftest/maps/write/review/main.go)

The pinned function creates a fresh map and delegates insertion before returning. The Lean equations require a nonnil empty map, retain the last value at a repeated key, and forward the modeled producer outcome. Clearing the producer failure flag breaks the delegation theorem. The native control checks independent empty results, overwrite order, and propagation of a producer panic without a returned map. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/maps/iter.go#L56-L62) · [Lean model](../../../lean/GoLean/Maps/Write.lean)

The comparison ran 60,016 cases for this declaration, including 16 boundary cases and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` on Go 1.27.0 on darwin/arm64. The claim covers integer maps, distinct source and destination maps, and a sequential scripted producer. The model abstracts allocation details and panic payload. [Comparison](../../../difftest/maps/write/check.go) · [Reviewer control](../../../difftest/maps/write/review/main.go)

```sh
make diff TARGET=maps PACKAGE=maps SYMBOL=Collect
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/maps/write/review
```

Independent replay on Go 1.27.0 darwin/arm64 passed the compiled Lean comparison and the registered native control. The replay confirmed that two empty collections are independently writable and that the exact producer panic reaches the caller before any map is returned. The recursive insertion equations also preserve the panic flag at the end of the scripted entries.

Previous evidence digest `d415cf19085b3f5c0c903650ccf60f71046e4ae5d7f516ccd0f4ef5ae6d06927`.

Previous evidence digest `47efe87dd407569bd5e24c43cbfba923359c860b5a2e9115c266de6812d6bb06`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=maps`. The verdict applies to the recorded scope.
