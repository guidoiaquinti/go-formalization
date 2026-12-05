# Independent review of `container/ring.Ring.Len`

**Verdict: FAITHFUL**

## Current revalidation

The independent reviewer checked nil handling, initialization of both links, and traversal from an arbitrary ring member. The exact replay passed 51,541 cases on Go 1.27.0 darwin/arm64. The registered control passed on the pinned source. A source mutation that returned one early for a fresh receiver failed that control because the raw next and prev links remained nil. The PCG samples used (17,0), (103,0), and (2027,0).

Evidence SHA-256: `ed25a78b51fa7e5c0a9a936758012fee851501838743cb0466fbd7c8d7642d0f`

The pinned source returns zero for nil. For other receivers, `Next` initializes both links on first use and the loop starts at one, counts each subsequent node once, and stops on reaching the receiver. The Lean theorem for initialized rings counts the tail plus the receiver and preserves the projected traversal. Its zero-value theorem requires a transition to a linked singleton. The claim assumes valid rings and a length representable in a Go int.

On Go 1.27.0 darwin/arm64, `make diff TARGET=container/ring PACKAGE=container/ring SYMBOL=Ring.Len` passed 51,541 cases, including all starting positions for sizes 1 through 32 and 17,000 trials each for PCG seeds (17,0), (103,0), and (2027,0). The additional control inspects both raw links before and after the first call on a fresh node with a nonnil Value and checks length and receiver preservation from a non-root member of a spliced five-node ring. Run `go run ./coverage/packages/container/ring/controls/Len/main.go`.

A count-only mutant that returned one while preserving the uninitialized shape failed `ringLen_uninitialized` at kernel checking. In the native control, the same mutation would leave two nil links where two receiver addresses are required. The model projects away addresses and excludes malformed and concurrent graphs.

An independent reviewer replayed all four registered comparisons (307,536 total profiles) and all eight reviewer controls on Go 1.27.0, darwin/arm64. All passed.

I rechecked the pinned source, theorem and native evidence after the Link and Unlink proof change. The four registered comparisons passed 307,536 total profiles and all eight reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `9d28928737a884661263257f9eab6d27c5ec27d0c4daff947338cd167deb7ba9`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
