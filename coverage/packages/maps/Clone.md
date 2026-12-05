# Independent review of `maps.Clone`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All four comparisons and five controls passed. The checked domain was 60,016 to 60,069 profiles per declaration.

Evidence SHA-256: `7e20c332c7ea92e0bed74ee846826b02f360bce47aee575e0286012525b76f48`

## Current revalidation

Reviewed preservation of nil and shallow value sharing. Native controls checked map-storage independence. Go 1.27.0 darwin/arm64 matched the model and oracle on 60,016 profiles. The registered reviewer control passed.

Previous fingerprint `1753b6abcbf14c60e9b7811a60be66f0e58d9fab64345a5ba7d9256abcdde835`.


## Current independent review

The theorem preserves nilness and all entries and marks nonnil results fresh. The control checks independent destination replacement and deletion, alongside observable sharing of slice and pointer referents. Native controls establish the carrier behavior abstracted by the model.

The comparison passed 16 boundary cases and 20,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0) on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/clone-delete/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/maps/clone-delete/review/main.go
```

[Model](../../../lean/GoLean/Maps/CloneDelete.lean) · [Comparison](../../../difftest/maps/clone-delete/check.go) · [Reviewer control](../../../difftest/maps/clone-delete/review/main.go)

The pinned wrapper returns nil for a nil input and delegates other maps to the runtime clone, which copies map storage and assigns entry values shallowly. The Lean equations preserve entries and set the fresh-map flag for every nonnil input. Removing that flag fails the nonnil theorem. The native control distinguishes independent map slots from shared pointer and slice values, and checks both nil and independently writable empty clones. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/maps/maps.go#L45-L53) · [Lean model](../../../lean/GoLean/Maps/CloneDelete.lean)

The comparison ran 60,016 cases for this declaration, including 16 boundary cases and 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` on Go 1.27.0 on darwin/arm64. Lean abstracts storage and reference identity. The comparison uses integer maps, and the native control separately observes pointer and slice sharing. [Comparison](../../../difftest/maps/clone-delete/check.go) · [Reviewer control](../../../difftest/maps/clone-delete/review/main.go)

```sh
make diff TARGET=maps PACKAGE=maps SYMBOL=Clone
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/maps/clone-delete/review
```

Independent replay on Go 1.27.0 darwin/arm64 passed the compiled Lean comparison and the registered native control. The replay confirmed that replacing and deleting entries in the result leaves the source map unchanged, while mutation through the copied slice and pointer affects the referenced data. The Lean Boolean marks the fresh-allocation branch, and native checks establish the observable identity behavior.

Previous evidence digest `1209b88ca8fd40e91975ab0478ec2d14f9d0082b07f46bb7df4382fd9dd5262f`.

Previous evidence digest `fd836c6b278e4d4e5acc1c049bc97ebfa2564282ba9d88950af694b91a898648`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=maps`. The verdict applies to the recorded scope.
