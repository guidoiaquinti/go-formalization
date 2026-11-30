# Independent review of `cmd/compile/internal/syntax.contains`

**Verdict: FAITHFUL**

Membership selects the original token bit. The control rejects masked shift counts by contrasting bit 63 and a shift by 64.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the lexical oracle on 8,514 fixed and 60,000 generated rows using seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures reject nine mutants. The scoped kernel axiom audit passed. The scope covers portable numeric IDs, valid fast-table accesses, signed rune carriers and ordinary ASCII identifiers with at least two characters.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/token-helpers/review
```

Evidence SHA-256: `67799e6b48697f5cb33eda2198f6d2ef4ba1fa7a0cc604338f1eb024bd05d2d0`

## Independent review, 2026-11-28

The constant-width mask shift tests the token's bit. A token index beyond bit 63 contributes zero. Reducing the index modulo 64 fails the fixture for token 64.

The pinned same-package Go overlay, lexical oracle and Lean matched 8,514 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. Seven reviewer fixtures passed.

The preceding digest was `31700ad70cfacc5d0c3ba36d37571693b4154d69fb1f64a4d038b19a8ce6bf76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9ec3eb687668fe746f39d85d54025c9b1a852eaa39f2cd1a34471e71e318a04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e010f009f7b6d4cb590c3f6bc2c67d95db2f1d702f71954a6695d921c61b60a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59f138434cc5e0c60cce99c78b2a4e296f65b7398baa1e660ef94c2258f5d193`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `477a4530ceea05ca237f1250c7e782a0c5be93c788e5c07cb0d64d93bbff700f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `607baad1606a03c34cd13bb0596e279a047b48ebdf4012628f3a6349c7b7df1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a94202922cc6322d3805fc42dcaa87543ccd6fbd24054f55952979fdcd15d7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `872e90d71df60c9aa69ef5bc524ed36318e37903742c60855dae52d12f0da6e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1ca7bf57ea649be344a184bb805c6a1f5808efa4a8c7025ea5b0de64bb9c087`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bc9a3162a1f0fd41ba4f3b4107e42419e324d1bc93368d28271a0e97feaac15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86a157528a71b0f4187ba5cfb3495c62d55747fe683b506adb31c708a37a1ef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8485ee62fc512dfa30c4ba1d5139755ed30abbf2af788d3e6d4a5b56dd153c0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dc67bf4b9f79ac406940e8c85909b24d26204d0987005353cbee39c368bf192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34de0b4ee389890ee46c117315f9508ae8c965865f33903080346089514d17ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b73b1f420c1eb402c58ea7c759228ff80f4e237fbbdd762a35bebf6dc901e3f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6afeaffc83f266b4cc57405a9dc0be86f6fd00d31cd78bd2158a4a57e81bbc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f9546e799d88f9f06abd79551378ce16b608d8ca6bc86a51c9012ad16b22435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16c7f807d9fbc78b1c26a1714fd25feca8573ec8765e02de89fde803bd0cba19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1884f99c32e701ab11a9e745399fb7a7bc8a6a4231c26f5f3ab8cb4850388c13`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
