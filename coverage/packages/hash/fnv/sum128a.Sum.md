# Independent review of `hash/fnv.sum128a.Sum`

**Verdict: FAITHFUL**

The pinned implementation appends 16 bytes from the accumulator in big-endian order. For 128-bit state, the first limb contributes the first eight suffix bytes. The shape theorem proves prefix and result length. The payload theorem identifies the appended bytes as base-256 digits in descending place order. Neither theorem assumes a concrete backing array.

The exact differential passed 50,006 profiles for this declaration on Go 1.27.0 darwin/arm64, with five boundary states and 16,667 profiles each for PCG pairs (17,18), (103,104), and (2027,2028). The independent overlay installs literal accumulator values directly and compares fixed wire bytes and a nonempty prefix. The six cases rejected reversed bytes and a discarded prefix. The two 128-bit cases also rejected swapped limbs.

The Lean kernel rejected reversing suffix byte order. It also rejected swapping the two modeled limbs.

Replay with `make diff TARGET=hash/fnv PACKAGE=hash/fnv SYMBOL=sum128a.Sum` or run the control via `go run ./difftest/hash/fnv/sum/review`.

Evidence SHA-256: `420e690034663fa30728058d915b0d24ab520332f86bf1daa8de077bad6f2b33`

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
