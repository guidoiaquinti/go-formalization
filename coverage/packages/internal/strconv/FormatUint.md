# Independent review of `internal/strconv.FormatUint`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Strconv/IntegerFormat.lean) · [Comparison](../../../../difftest/strconv/integer-format/check.go)

Evidence SHA-256: `faeffb93ab8d47a8c9d6f12998a6c2b0c6d268e2c4a01900ce0f1a29f38a89de`

Independent revalidation checked the general internal theorem against the pinned source. All 64,382 direct native observations and the registered reviewer control passed on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537.

## Independent review, 2026-11-28

The literal base-36 fixture rejects uppercase digits. The broad radix comparison includes the specialized decimal and power-of-two cases. The differential compared 4,382 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or forwarding relation. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `23868ff3d67bd9cc4110e9f8f3dfa3418b72a34dbc5890564591ccac35f8f5fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f258b727988bdb79def45e0eb55defa55b4de85f89b489b1d4afe3d27ff45440`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd708ae67c72626a67b4ea6f4727d090824eb3d7d114d03023a4a30c59c4a179`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `021b8f67b4d3641e7d827b0fec0c501913de010bad583933a7a2598dfdf1a412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02e58e42d8eea8e29cdb695894aa2764908b81b174766eeff7aba6b766ab4c8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b083fe4ccee3939ddbb76fa7172dd1f4b46c12da4c4ae2f6350b342df86d57c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ac0191cb1332e2d1e4059c9f9c67042f945e2a27918cbb28c70c125e72c51ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e92445f99477addc3f6f9185d126e5a51f210a2f759978dfc58b0cc2b908f8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82229bac21c99827e458f109f7eb4a20ffced6c36399a0bcbc8de845900f1af7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `287fc25c3be03949652145d6062023b552637bc5688fa0ea81f859dcac6937e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3837e267ce8d2450ad7775e5ca5694cdc314310bc6a16715821fc6638f85f68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1907c27f98571b53a704d7de165ab08bed0661c61ae0adb43f02325ec65ab287`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5533a7ba295b6bcb9b2e5fbabb8fa042dce00239433cc5b1f8942f5254dab802`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58aaab937e3961a6f653104eea63c4f97b5d2d6c41a672a8cebd8b156afaaea0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d782d1c062eb5a0abe3c1cbb7af2fcb73d9e8d51b5f7cec5c71cd6426c358889`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6b93a0baea251dff66d764b352a3cbbb12f4a8c0e80de6ca17795d80f5f8681`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11d92889f7306a6598b772c02685aaf6f85b2ab7c2feb41a986b3803d1935ff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbc61dfff61df3dc27a52fe8b6b8e8511c2f0c1243c2843eaf9d9c9d8d887a6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e21c2c67389fd5f6bc8c3a27b0b945b4a06c8fcb60b61bad66391bde08304c2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e24225f99d28ed7cc334647464cf4a446142219c050efcb1495f620142b79f89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77d18c749c81fa66949cc7edfac252dcf35a602c8cd44c9fa221217d6b30f3d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd7f929edc4d6f991722b0f8f5ad3e5b101703ab4f4e412b43218f3768e61ef2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16353c9ee1bd36349c5b52e3f59667d2d349ca10c820a6711571fa7e5d653e82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `536e24896d0bd0fb5e8df5b13e5dd116d17282552ac9e47baa4598fff54c5bbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dad98692d7a5f15d214e1c06cfd788f3adcdcc60cdeb5fa046c539a540b3039`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `196afd05d6a727e532d8078b9babe88cdf0d121c04a0c426ac5c13ee6a1d63ee`.

I reviewed evidence commit `148f1ba` against Go 1.27.0 `src/internal/strconv/itoa.go`. The internal source uses specialized decimal and power-of-two paths. The byte-level model yields equivalent unsigned digits using quotient and remainder. The fixed base-36 example rejects uppercase, and native comparisons check the exact invalid-base panic text. Lean represents that panic as a flag.

Pinned native Go, Lean and the independent radix and buffer oracles agreed on 4,382 fixed rows and 20,000 rows per seed for 17, 2718 and 65537 on darwin/arm64. I replayed `go run ./difftest/strconv/integer-format` and five independent rows with `go run ./difftest/strconv/integer-format/review`. The group rejects twelve deliberately wrong observations across the two packages. Scope covers ordinary slice geometry and observable backing writes. Allocator-selected growth capacity and native 32-bit replay are outside this review. [Independent control](../../../../difftest/strconv/integer-format/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
