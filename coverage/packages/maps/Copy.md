# Independent review of `maps.Copy`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All four comparisons and five controls passed. The checked domain was 60,016 to 60,069 profiles per declaration.

Evidence SHA-256: `00219d97cd343201bf94ef1d4869843b2196b19b6853bb7e87c50d2d3da180a7`

## Current revalidation

Reviewed overwrite, preservation of untouched destination keys, and nil-destination behavior on the first assignment. Go 1.27.0 darwin/arm64 matched the model and oracle on 60,016 profiles. The registered reviewer control passed.

Previous fingerprint `99a4ebaa67883c186d0c859cf234ec6459b63d3c221f4032f470530da1eaac0d`.


## Current independent review

The ordered assignment and empty-source equations preserve destination-only entries and distinguish an empty copy from the first assignment to a nil map. The registered control checks the overwritten key, untouched keys and original source.

The comparison passed 16 boundary cases and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0) on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/write/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/write/review/main.go
```

[Model](../../../lean/GoLean/Maps/Write.lean) · [Comparison](../../../difftest/maps/write/check.go) · [Reviewer control](../../../difftest/maps/write/review/main.go)

The pinned loop assigns each source value to its destination key. The Lean equations characterize empty, nonempty, and nil-destination cases. The shared write model preserves other entries when replacing a key. Clearing the destination before a nonempty copy fails the step theorem. The native control checks overwritten and untouched destination entries, verifies the source stays intact, and distinguishes an empty source from a first write into nil. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/maps/maps.go#L62-L66) · [Lean model](../../../lean/GoLean/Maps/Write.lean)

The comparison ran 60,016 cases for this declaration, including 16 boundary cases and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` on Go 1.27.0 on darwin/arm64. The claim covers integer maps, distinct source and destination maps, and a sequential scripted producer. The model abstracts allocation details and panic payload. [Comparison](../../../difftest/maps/write/check.go) · [Reviewer control](../../../difftest/maps/write/review/main.go)

```sh
make diff TARGET=maps PACKAGE=maps SYMBOL=Copy
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/maps/write/review
```

Independent replay on Go 1.27.0 darwin/arm64 passed the compiled Lean comparison and the registered native control. The replay confirmed the overwrite of key 1 with zero, retention of destination-only key 2, and a panic on the first write to nil. Clearing the destination would lose key 2.

Previous evidence digest `eaa55fa380c486db26185166bad2229bad100fa0d796deee0bd2affc7dd2d195`.

Previous evidence digest `e6c0315c4e0709932ba4e0e5455361072f24e74e0410bf133340f12667700127`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=maps`. The verdict applies to the recorded scope.
