# Independent review of `reflect.fnv1`

**Verdict: FAITHFUL**

The pinned implementation starts with the supplied uint32 state and processes the variadic bytes in order. It multiplies the current state by 16,777,619 with uint32 wraparound, then XORs the zero-extended byte. The empty and cons theorems characterize the entire fold by induction on the byte list. The append theorem additionally establishes that splitting the input into consecutive chunks preserves the final hash. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L1451) · [Lean model](../../../lean/GoLean/Reflect/FNV1.lean)

On Darwin/arm64 with Go 1.27.0 and Lean 4.35.0, `make diff TARGET=reflect PACKAGE=reflect SYMBOL=fnv1` passed 61,290 direct Go–Lean profiles. The 1,290 deterministic profiles cover empty inputs, every possible single byte, and a three-byte input across five seeds. The PCG pairs (17,0), (103,0), and (2027,0) add 20,000 profiles each with byte-list lengths from 0 through 32 and sampled initial uint32 states. The Lean equations apply to every finite byte list. Native inputs longer than 32 bytes remain unsampled. [Comparison](../../../difftest/reflect/fnv1/check.go)

`GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/fnv1/review` passed five fixed-output checks against the exact private Go function. The XOR-before-multiplication, sign-extension, and reverse-order substitutions disagreed with four, four, and three expected outputs respectively. Repeating each change separately in the Lean implementation made `fnv1_cons` fail to compile. The fixed pair of reversed two-byte inputs checks ordering while exercising overflow from the maximum uint32 state. [Control](../../../difftest/reflect/fnv1/review/main.go) · [Fixture](../../../difftest/reflect/fnv1/review/testdata/review_test.go)

Evidence SHA-256: `df431aecdfdd62ec2e2fa080d20f98a7ec519fb59d4f2469adc1992691ea2e10`
