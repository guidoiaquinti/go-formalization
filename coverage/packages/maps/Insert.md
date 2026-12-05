# Independent review of `maps.Insert`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All four comparisons and five controls passed. The checked domain was 60,016 to 60,069 profiles per declaration.

Evidence SHA-256: `c622f04391bd55426c5493ec224754caa960c617754e697ba8ff769ad74ee1d3`

## Current revalidation

Reviewed ordered assignments, last-write behavior on duplicate keys, and partial effects before producer panic. Go 1.27.0 darwin/arm64 matched the model and oracle on 60,016 profiles. The registered reviewer control passed.

Previous fingerprint `865187080e8d7c8429ca8f65baabfdcd344238395edc40f83b71a52bc98bc530`.


## Current independent review

The insertion equations preserve writes before producer failure and replace earlier values at repeated keys. The registered control checks the retained destination-only key and exact producer panic, plus the first write to a nil map.

The comparison passed 16 boundary cases and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0) on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/write/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/write/review/main.go
```

[Model](../../../lean/GoLean/Maps/Write.lean) · [Comparison](../../../difftest/maps/write/check.go) · [Reviewer control](../../../difftest/maps/write/review/main.go)

The pinned loop assigns each yielded pair before requesting the next pair. The Lean step and terminal equations account for writes before producer panic, and the overwrite theorem fixes the final value at a repeated key. Skipping writes in a script that will panic fails the step theorem. The native control checks retained writes and preservation of destination-only keys after the exact producer panic, and observes the nil-destination panic before the first yield returns. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/maps/iter.go#L50-L54) · [Lean model](../../../lean/GoLean/Maps/Write.lean)

The comparison ran 60,016 cases for this declaration, including 16 boundary cases and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` on Go 1.27.0 on darwin/arm64. The claim covers integer maps, distinct source and destination maps, and a sequential scripted producer. The model abstracts allocation details and panic payload. [Comparison](../../../difftest/maps/write/check.go) · [Reviewer control](../../../difftest/maps/write/review/main.go)

```sh
make diff TARGET=maps PACKAGE=maps SYMBOL=Insert
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/maps/write/review
```

Independent replay on Go 1.27.0 darwin/arm64 passed the compiled Lean comparison and the registered native control. The replay confirmed that a scripted producer which writes key 1 twice and then panics leaves the last value at key 1 and preserves destination-only key 2. Buffering until normal completion would lose the partial writes.

Previous evidence digest `813667e8b6aed4555d8075397f1b4eb3b60f923a84610380012ff9aa56468ca8`.

Previous evidence digest `e1d51c8a5937778029124be7c08bde45454b6e36cbba1109405bbebb79619037`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=maps`. The verdict applies to the recorded scope.
