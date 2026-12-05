# Independent review of `reflect.rtype.Bits`

**Verdict: FAITHFUL**

The pinned source handles a nil receiver first, then accepts the contiguous arithmetic kind range from Int through Complex128 and returns eight times the stored byte size. The Lean theorems characterize that range and both failure branches, preserving the descriptor's display name for non-arithmetic kinds. Descriptor layouts and invalid nonnil descriptors are outside scope. Genuine arithmetic descriptors have bounded sizes, so the source's native int conversion and multiplication do not overflow in scope.

The exact author comparison covers 32 native descriptors, including every arithmetic kind, five named numeric types, all publicly inhabited non-arithmetic kinds and the nil receiver via the package test bridge. The lead ran the exact differential on the integrated tree.

The independent Go control checked nine cases, including platform-sized integer widths, named complex values, non-arithmetic composite types of the same size as a complex value and the nil receiver. Returning a byte count failed six controls. Returning only the real component's width failed two. Skipping the kind check failed both composite types.

Run `make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Bits` and `go run difftest/reflect/type-bits/review/main.go`.

Evidence SHA-256: `ef871f394a7f1c6a43fa927ef62384ddf2e6694acbbef06a9e8df90ee44992fe`
