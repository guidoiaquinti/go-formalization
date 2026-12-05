# Independent review of `maps.DeleteFunc`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All four comparisons and five controls passed. The checked domain was 60,016 to 60,069 profiles per declaration.

Evidence SHA-256: `4d996d81d4e70b473a2550fb3149fded11bfc4435a5341ae9de35769bdb595d3`

## Current revalidation

Reviewed deletion under a pure predicate, retaining entries for which it returns false. Go 1.27.0 darwin/arm64 matched the model and oracle on 60,016 profiles. The registered reviewer control passed.

Previous fingerprint `5cdd45f0d158fa25034ad7b8fa007182fbd515e4254b26679afb4ff789859557`.


## Current independent review

The theorem retains exactly entries rejected by the pure predicate and preserves nilness. The control uses both key and value in the predicate and observes that an alias still sees the nonnil map after every entry is deleted.

The comparison passed 16 boundary cases and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0) on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/clone-delete/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/clone-delete/review/main.go
```

[Model](../../../lean/GoLean/Maps/CloneDelete.lean) · [Comparison](../../../difftest/maps/clone-delete/check.go) · [Reviewer control](../../../difftest/maps/clone-delete/review/main.go)

The pinned loop deletes each key whose predicate returns true. With integer keys and a pure predicate, the resulting contents are independent of iteration order. The Lean theorems characterize retained entries and preserve the map option even when every entry is removed. Returning nil after filtering to empty fails the nonnil equation. The native control checks a predicate that depends on both key and value, always-false and always-true predicates, nil input, and that an alias still sees the nonnil emptied map. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/maps/maps.go#L69-L75) · [Lean model](../../../lean/GoLean/Maps/CloneDelete.lean)

The comparison ran 60,016 cases for this declaration, including 16 boundary cases and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` on Go 1.27.0 on darwin/arm64. The model covers sequential integer maps and a pure normally returning predicate. Callback panic, mutation, and iteration order are outside scope. [Comparison](../../../difftest/maps/clone-delete/check.go) · [Reviewer control](../../../difftest/maps/clone-delete/review/main.go)

```sh
make diff TARGET=maps PACKAGE=maps SYMBOL=DeleteFunc
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/maps/clone-delete/review
```

Independent replay on Go 1.27.0 darwin/arm64 passed the compiled Lean comparison and the registered native control. The replay confirmed that deleting every entry leaves a nonnil map with its original alias identity. An implementation that replaces the map or negates the predicate would fail the native checks.

Previous evidence digest `dd39f5e1a87dff2618b2e4e261f039877dec154a9561c41f5760cb67dd530649`.

Previous evidence digest `42fd749392033ff6f3ce57f85c3e39bf08a91bab880684fe45112bf558419157`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=maps`. The verdict applies to the recorded scope.
