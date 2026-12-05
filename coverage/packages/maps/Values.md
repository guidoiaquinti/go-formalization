# Independent review of `maps.Values`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All four comparisons and five controls passed. The checked domain was 60,016 to 60,069 profiles per declaration.

Evidence SHA-256: `ac64fd6f6ade88a9c1a650f9bbb765589edf188bc3529f616bbd646528f3cbee`

## Current revalidation

Reviewed the value projection, including repeated values, and the callback stop boundary. Go 1.27.0 darwin/arm64 matched the model and oracle on 60,016 profiles. The registered reviewer control passed.

Previous fingerprint `8391ca3ea256f225b4e8c655353a5ca5d46e4126f92df9329e079b09bf9f66ce`.


## Current independent review

The theorem projects the values of the traversal prefix and retains multiplicity. The registered control distinguishes an implementation that drops repeated values held by different keys.

The comparison passed 16 boundary cases and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0) on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/iterate/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/iterate/review/main.go
```

[Model](../../../lean/GoLean/Maps/Iterate.lean) · [Comparison](../../../difftest/maps/iterate/check.go) · [Reviewer control](../../../difftest/maps/iterate/review/main.go)

The pinned closure passes each value once per visited entry, so different keys can contribute the same value. The Lean projection theorem preserves values and multiplicity through the chosen traversal prefix. Dropping the first emitted value fails the projection theorem. The native control checks three identical values from distinct keys and verifies multiplicity bounds when stopped on the first or second callback. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/maps/iter.go#L37-L45) · [Lean model](../../../lean/GoLean/Maps/Iterate.lean)

The comparison ran 60,016 cases, including 16 boundary cases and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` on Go 1.27.0 on darwin/arm64. The native control constructs the closure, rebinds the caller's map variable, mutates the captured map before invocation, and reuses the closure across further mutations and clearing. Lean describes one invocation in an unspecified permissible order. The claim excludes mutation during iteration. [Comparison](../../../difftest/maps/iterate/check.go) · [Reviewer control](../../../difftest/maps/iterate/review/main.go)

```sh
make diff TARGET=maps PACKAGE=maps SYMBOL=Values
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/maps/iterate/review
```

Independent replay on Go 1.27.0 darwin/arm64 passed the compiled Lean comparison and the registered native control. The replay confirmed that three distinct keys with value -7 yield three occurrences when traversal runs to completion. The projected prefix retains those duplicate values.

Previous evidence digest `00bb90590bd900f42072ca29b8939d1990da2468af937626bd3080eca065bd3c`.

Previous evidence digest `3706690c17c5a2fb38919a5af60c69029fbfa3cc28140f30a42f4aca4d7e407a`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=maps`. The verdict applies to the recorded scope.
