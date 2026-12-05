# Independent review of `maps.All`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All four comparisons and five controls passed. The checked domain was 60,016 to 60,069 profiles per declaration.

Evidence SHA-256: `a797ccd14c057d258195bd39c332a8dbce6ef98866c6e9e2a611987337243adf`

## Current revalidation

Reviewed the stopped prefix for a permissible map order. Native controls checked live capture and reuse between invocations. Go 1.27.0 darwin/arm64 matched the model and oracle on 60,016 profiles. The registered reviewer control passed.

Previous fingerprint `6b6d9d45e122a92553ff44a4a80deca5c9b662da7354b51a01ae61dae96eda5d`.


## Current independent review

The prefix and length theorems characterize one permissible traversal through the first false callback. The control checks key-to-value association in the observed order and exactly two calls when the second callback returns false.

The comparison passed 16 boundary cases and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0) on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/iterate/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/iterate/review/main.go
```

[Model](../../../lean/GoLean/Maps/Iterate.lean) · [Comparison](../../../difftest/maps/iterate/check.go) · [Reviewer control](../../../difftest/maps/iterate/review/main.go)

The pinned closure ranges over the captured map when invoked and returns immediately after a false yield. The Lean theorems characterize the stopped length, exact prefix contents, and full traversal. Repeating the first entry instead of continuing a stopped traversal fails the prefix theorem. The native control checks key-to-value association, absence of repeated keys, and exact counts after stopping on the first or second callback. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/maps/iter.go#L11-L19) · [Lean model](../../../lean/GoLean/Maps/Iterate.lean)

The comparison ran 60,016 cases, including 16 boundary cases and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` on Go 1.27.0 on darwin/arm64. The native control constructs the closure, rebinds the caller's map variable, mutates the captured map before invocation, and reuses the closure across further mutations and clearing. Lean describes one invocation in an unspecified permissible order. The claim excludes mutation during iteration. [Comparison](../../../difftest/maps/iterate/check.go) · [Reviewer control](../../../difftest/maps/iterate/review/main.go)

```sh
make diff TARGET=maps PACKAGE=maps SYMBOL=All
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/maps/iterate/review
```

Independent replay on Go 1.27.0 darwin/arm64 passed the compiled Lean comparison and the registered native control. The replay confirmed that the callback returning false on the second pair ends traversal after exactly two calls. The comparison checked each yielded key against its associated value for the observed range order.

Previous evidence digest `c781dec1e82d760df51c5d1fb2da32db3eef1e885c7643e9cc05fcb3307a4a78`.

Previous evidence digest `87f933fe68794cc66e540b2d3827b2c69e4d4fb272ffaf99ce9518373629b39b`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=maps`. The verdict applies to the recorded scope.
