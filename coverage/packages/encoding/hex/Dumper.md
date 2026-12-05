# Independent review of `encoding/hex.Dumper`

**Verdict: FAITHFUL**

## Current revalidation

The constructor proof retains writer identity, initializes zero state and performs no delegated writes. The native control checks fresh objects and initial fields. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `8da9e4c12792e55730f050917cc227d5c4a3724e8861d9c281b2858f6b2a602e`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `b87f522ee2958ccadf0cc4ca1905f9b990b91f16fdb27b0cd30ac054ed18d02d`.


The theorem fixes the exact delegate, fresh identity, zero counters, both arrays of 18 and 14 zero bytes, and the empty writer trace. The native comparator serializes these observations for nil, typed-nil and nonnil pointer-interface delegates, including inequality of two native allocations. All three classes and the constructor control passed.

The registered evidence passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Encoding/Hex/Dump.lean) · [Comparison](../../../../difftest/encoding/hex/dump/check.go) · [Reviewer control](../../../../difftest/encoding/hex/dump/review-constructor/main.go)

Previous evidence digest `c7aec7ee508c29f69d0142e247f3015d9f3691704fd5da2d5317638e2bbde56a`.

## Previous HOLLOW verdict

The pinned constructor stores the exact writer interface in a new zero-valued dumper and performs no I/O. The model projects writer identity and the initial offset, occupancy, right column and closed flag. The independent overlay checks the full concrete state and fresh pointer identity for nil, typed-nil and nonnil writers. Its writer panics if invoked. Changing the modeled initial offset from zero to one failed the initial-state theorem. Allocation and concrete scratch representation are checked in Go.

The shared comparison covers 51,018 stream and layout profiles and three constructor classes on Go 1.27.0 darwin/arm64. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0). The independent overlay passed via `go run ./difftest/encoding/hex/dump/review-constructor`.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The constructor theorem fixes the projected delegate and initial counters, occupancy, right column, and closed flag. The announced claim also requires fresh object identity, zeroed native scratch and no writer call, none of which participates in that theorem. The native comparison checks them directly. A reused object or a constructor with an unobserved callback could still satisfy the projection.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `bc4e0f1a8bd8fd3c81a19048906f95eb21b67d88cad59b7894d84278c63f31b6`.
