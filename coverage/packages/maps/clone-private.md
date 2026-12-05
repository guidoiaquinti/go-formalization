# Independent review of `maps.clone`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All four comparisons and five controls passed. The checked domain was 60,016 to 60,069 profiles per declaration.

Evidence SHA-256: `176d67c349ac92d48a0a6c4e203721a47e76a8de81aa2207b7880d2f6be5c95e`

## Current revalidation

Reviewed the private helper via a direct package overlay. Controls checked named type, independent storage and typed-nil behavior. Go 1.27.0 darwin/arm64 matched the model and oracle on 60,016 profiles. The registered reviewer control passed.

Previous fingerprint `4cf43967d3904a1add772e835ebe73cba590ad9bd9db437d0f3be62dd307f952`.


## Current independent review

The theorem specifies preservation of all entries on a present carrier and the typed-nil panic branch. The private overlay confirmed type and independent storage for three named map cases with zero, three and 1,024 entries and checked the typed-nil panic. The concrete carrier behavior is checked natively.

The comparison passed 16 boundary cases and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0) on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/clone-delete/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/clone-delete/review-private/main.go
```

[Model](../../../lean/GoLean/Maps/CloneDelete.lean) · [Comparison](../../../difftest/maps/clone-delete/check.go) · [Reviewer control](../../../difftest/maps/clone-delete/review-private/main.go)

The private linkname entry preserves the dynamic map type while replacing the interface data with the runtime clone. A typed nil reaches the runtime map dereference and panics. The Lean equations preserve entries for a present map and encode that panic for nil. Treating nil as a successful empty clone or dropping a real entry breaks the corresponding theorem. The native control calls the private declaration through an overlay and checks typed nil plus maps with zero, three, and 1,024 entries. It checks the original named type, exact contents, and independent writes and deletions. [Pinned declaration](https://github.com/golang/go/blob/go1.27.0/src/maps/maps.go#L42-L46) · [Runtime bridge](https://github.com/golang/go/blob/go1.27.0/src/runtime/map.go#L320-L329) · [Native implementation](https://github.com/golang/go/blob/go1.27.0/src/internal/runtime/maps/map.go#L805-L838) · [Lean model](../../../lean/GoLean/Maps/CloneDelete.lean)

The comparison ran 60,016 typed-map profiles on Go 1.27.0 on darwin/arm64, including 16 boundary cases and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. Lean abstracts map type and storage identity, which the Go controls observe directly. Inputs use named integer maps and typed nil maps. Runtime storage layout and panic payload are outside scope. [Comparison](../../../difftest/maps/clone-delete/check.go) · [Reviewer control](../../../difftest/maps/clone-delete/review-private/main.go)

```sh
make diff TARGET=maps PACKAGE=maps SYMBOL=clone
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/maps/clone-delete/review-private
```

Independent replay on Go 1.27.0 darwin/arm64 passed the compiled Lean comparison and the registered native control. The replay confirmed typed nil panic and separate storage for named maps with zero, three, and 1,024 entries. The entry and panic theorems use an abstract carrier, and the same-package Go control checks the concrete type and storage identity.

Previous evidence digest `f22f3cdfb77d670692152a358c0f0655fc7f0598eb9a032f3dddc957e830f778`.

Previous evidence digest `cdd65afbb0ecada7b36e64a9b150f035b229c4866026db14ccb1d2e3ea1ccf66`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=maps`. The verdict applies to the recorded scope.
