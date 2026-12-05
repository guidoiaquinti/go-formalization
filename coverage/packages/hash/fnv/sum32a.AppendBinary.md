# Independent review of `hash/fnv.sum32a.AppendBinary`

**Verdict: FAITHFUL**

The pinned method appends the variant marker followed by the accumulator bytes to the supplied prefix. The frame theorem proves the marker, length, and success. The payload theorem identifies the appended accumulator as fixed-width base-256 digits in descending place order. Native comparisons exercise the exact bytes. [Model](../../../../lean/GoLean/Hash/Fnv/Marshal.lean)

The scoped differential passed 50,006 profiles per variant on Go 1.27.0 darwin/arm64, with five boundary states and 16,667 profiles each for PCG pairs (17,18), (103,104), and (2027,2028). The native overlay installs literal accumulator values and checks fixed wire bytes directly. Its six vectors rejected a wrong marker, reversed bytes, and dropped prefixes each six times, and swapped limbs twice. [Comparison](../../../../difftest/hash/fnv/marshal/check.go) · [Control](../../../../difftest/hash/fnv/marshal/review/main.go)

Replay with `make diff TARGET=hash/fnv PACKAGE=hash/fnv SYMBOL=sum32a.AppendBinary` or run the control via `go run ./difftest/hash/fnv/marshal/review`.

Evidence SHA-256: `686ba71a064d897c2bc1042130df2f675542096f3ba28fbc669381a3fd3d4dc0`

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
