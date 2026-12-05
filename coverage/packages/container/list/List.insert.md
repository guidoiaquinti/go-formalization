# Independent review of `container/list.List.insert`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 51,010 profiles per declaration. The splice theorems identify both reciprocal writes, ownership and returned element. The native control also verifies foreign and nil mark behavior.

Evidence SHA-256: `2725f3b29ce09d914410b190456a9c394d2f56f9145a634eb2031b86087e8858`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `4a24973636aec63584262a50ae18893c9ab979a3f92f46e930c74640a43fd355`.


The source first rewires the supplied element, then the anchor and successor, then assigns ownership and increments length. The Lean proof tracks both reciprocal updates and return identity and covers the anchor/successor alias in a singleton ring. The independent fixture inserts a preexisting element into an empty initialized list and checks identity, links and payload. Replacing the successor backlink write with the original anchor failed the splice theorem.

The exact scoped comparison exercises 51,010 profiles per declaration on Go 1.27.0 darwin/arm64, with ten boundaries and 17,000 trials each for PCG seeds (17,0), (103,0), and (2027,0). The scope assumes a valid initialized ring and representable length for the low-level splice. The Lean model abstracts fresh identity and native allocation. Independently ran the overlay control with `go run ./difftest/container/list/list-insertion/review`.

An independent reviewer confirmed that the registered theorems establish the scoped claim and replayed all six comparisons and six controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `872979ca9fbd8c0ddcca831d1dfc9e714b7c6f3e319ad263740948ea165f9e63`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
