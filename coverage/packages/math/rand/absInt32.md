# Independent review of `math/rand.absInt32`

**Verdict: FAITHFUL**

Evidence SHA-256: `2d50742eb592f6abd960311787f996111886f8e43fdfac211ece0b50f2f47277`

The pinned v1 declaration negates negative inputs in the signed 32-bit type and converts the resulting bits to an unsigned word. The Lean magnitude theorem covers every input bit pattern, including the minimum signed word, where the unsigned result is 2147483648.

The direct v1 comparison passed 60,009 profiles on Go 1.27.0 darwin/arm64. The run covered nine boundaries and 20,000 words per PCG seed 17, 2718, and 65537 on stream 0. The independent control uses a test-only package bridge to check five boundary cases. Saturating at the maximum signed word disagrees once and clearing the sign bit disagrees three times.

Run `make diff TARGET=math/rand PACKAGE=math/rand SYMBOL=absInt32`.
