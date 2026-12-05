# Independent review of `maps.Keys`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All four comparisons and five controls passed. The checked domain was 60,016 to 60,069 profiles per declaration.

Evidence SHA-256: `a3418db4bafc72a2d68aa5184940f5b1ca2139ea34cd53bf7f20aca4f9c342cf`

## Current revalidation

Reviewed the key projection and the boundary where the callback stops. Native controls checked reuse and live capture. Go 1.27.0 darwin/arm64 matched the model and oracle on 60,016 profiles. The registered reviewer control passed.

Previous fingerprint `c87d5a5bce41796e5632ff6764006b634896b713548ffc6b399a6fd5b230651c`.


## Current independent review

The theorem projects keys from the traversed prefix. The control checks live capture after changing the captured map and validates membership, uniqueness and early stop on repeated invocations.

The comparison passed 16 boundary cases and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0) on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/iterate/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/iterate/review/main.go
```

[Model](../../../lean/GoLean/Maps/Iterate.lean) · [Comparison](../../../difftest/maps/iterate/check.go) · [Reviewer control](../../../difftest/maps/iterate/review/main.go)

The pinned closure ranges over the captured map and passes each key to yield. The Lean projection theorem specifies the exact keys of the chosen traversal prefix. Dropping the first emitted key fails the projection theorem. The native control checks the key multiset on full traversals and validates membership, uniqueness, and callback counts when stopped early. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/maps/iter.go#L24-L32) · [Lean model](../../../lean/GoLean/Maps/Iterate.lean)

The comparison ran 60,016 cases, including 16 boundary cases and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` on Go 1.27.0 on darwin/arm64. The native control constructs the closure, rebinds the caller's map variable, mutates the captured map before invocation, and reuses the closure across further mutations and clearing. Lean describes one invocation in an unspecified permissible order. The claim excludes mutation during iteration. [Comparison](../../../difftest/maps/iterate/check.go) · [Reviewer control](../../../difftest/maps/iterate/review/main.go)

```sh
make diff TARGET=maps PACKAGE=maps SYMBOL=Keys
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/maps/iterate/review
```

Independent replay on Go 1.27.0 darwin/arm64 passed the compiled Lean comparison and the registered native control. The replay confirmed that an iterator reused after map mutation yields keys from the captured map and stops on the callback returning false. The projection commutes with taking the yielded prefix.

Previous evidence digest `6193fd4696ef6767f9363586acc6ef09b57fa4c0cf8aa588c92663d04f3c8019`.

Previous evidence digest `eab1a292abca14dbe93ed0ff34e68c5dd8c0b250f672149240f4571f087e4412`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=maps`. The verdict applies to the recorded scope.
