# Independent review of `container/list.List.PushFrontList`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=container/list` passed all six comparisons and six reviewer controls on Go 1.27.0, darwin/arm64. The comparison passed 51,013 profiles per method, including bounded self-copy and nil-source initialization effects. A temporary copy of pinned Go traversing forward in PushFrontList failed the registered native order control.

Evidence SHA-256: `9f60e19ae6392353df53342ea2d2e48e4a1343497aa48059f3f83fd91582a9b9`

## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The independent replay passed all six distinct comparison programs and six controls. The review checked linked and uninitialized states, owner checks, neighbor writes, removal, and the original-length bound on self-copy.

Previous evidence digest `8c90976805686a6de0e9b9f158474d3daec0085914896467bdc3f49d5c552011`.


The pinned source initializes the destination, snapshots the original source length, and traverses backward while inserting fresh elements at the front. The Lean layout equations characterize each receiver and source branch, preserve the original element identities, and retain the full projected state of a distinct source. The copied segment has fresh identities indexed in final order and carries the original source payloads. The self-copy equation uses the original destination as the source, so newly inserted nodes never extend the copy count. [Model](../../../../lean/GoLean/Container/List/Copy.lean)

On pinned Go 1.27.0, darwin/arm64, the comparison passed all 51,013 profiles for this method, including 13 fixed profiles and 17,000 for each PCG seed 17, 103 and 2027, stream 1. The fixture checks actual pointer identities, exact payload order, source preservation, length and reciprocal links. The reviewer control checks self-copy, a distinct source and nil-source initialization, including a non-integer payload. Reusing the source nodes instead of fresh nodes in the Lean separate-source branch failed this method’s exact layout proof. [Comparison](../../../../difftest/container/list/list-copy/check.go) · [Control](../../../../difftest/container/list/list-copy/review/main.go)

Run `make diff TARGET=container/list PACKAGE=container/list SYMBOL=List.PushFrontList`. The claim covers projected valid and zero-value lists, with malformed graphs, concurrent mutation, allocation failure and panic payload outside the scope.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `fbc60f11bed1c3290c6686133bb0639e5511d69dd9c745a6cc8bd31e89a6af62`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
