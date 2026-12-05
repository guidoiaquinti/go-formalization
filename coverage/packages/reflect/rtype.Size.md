# Independent review of `reflect.rtype.Size`

**Verdict: FAITHFUL**

The pinned source forwards the ABI descriptor's size as a native `uintptr`. The two Lean theorems identify the original unsigned word at any modeled width and establish that the descriptor's alignment does not affect the result. The native bridge projects the stored size and alignment from genuine descriptors. Nil types and descriptor layout are outside scope.

The exact author comparison covers 41 deterministic type descriptors with a compiler-derived size oracle. It includes a real pointer-free array descriptor whose size exceeds the maximum signed int, plus a maximum-length array descriptor with zero-size elements. These cases construct only descriptors.

The independent Go control passed eight cases on darwin/arm64. It checks aggregate padding, distinct alignments for an equal-size byte array and integer, three pointer-free array sizes immediately below, at or above the native signed boundary, and a maximum-length array descriptor with zero-size aligned elements. Substituting alignment for size failed seven controls, and interpreting the result as a signed native word failed two. No large array storage or values were created.

Run `make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Size` and `go run difftest/reflect/type-size/review/main.go`.

Evidence SHA-256: `cfb7fa7120582dbd3c76609bceb85639c98e8f027ddaf4963938c3355b07eefd`
