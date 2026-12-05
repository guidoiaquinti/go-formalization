# Independent review of `slices.AppendSeq`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/AppendCollect.lean) · [Comparison](../../../difftest/slices/append-collect/check.go)

Evidence SHA-256: `6085bb7d4983b89929d5d42a862e38032c31aac8886630d372cdfc246907eaaf`

## Independent review, 2026-11-28

The source appends each producer value immediately, preserving writes into spare backing even if the producer later panics. The added buffered-append mutant leaves the original spare cell untouched and fails the fixed panic fixture. The native and Lean differential passed 12 boundaries and 60,000 generated cases. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `d08ceb64dc908960105224b717d2383a118216bea4e003489f10a22967f69b23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fedbc9e5fc2917d1e057705afc4ded7a93a2b952bcf9364a099b83fcf87c2cdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc543a250a52b22def12c9b7e6ce2200f5f77a855b4043240e316151e94aeaa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6b2b6cc1dcbdcb57aa1138d92f7bc3fdcb06fbc7ff7bb1816f3708cfb6e2acd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8f9791133382e907771cde82c4b40baec0db3e0c045eb2837b024eafa01fe31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `658c1eefc84cc2d28947ad1e6bb19f0a12bc4257a1ef22f67d492ad07046bdf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cc8ee20552d7ce92d8d7ef04b4622a85476ccc64043ebeae778e25c558147e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ef9bf7e072bcd1b1cdad946493af9cf02882010505b906012386a04b9acf404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cf3cf7b60ba11f39956f491879be4a163ed98e809166285a26f0bfeaf3f921b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5aaeb5054f5bc2c370697dfc147e2ef2c8fca216437b5c593765443ba3bf3fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cfa113fcc91b23fc17b0d1cb4f46e63838d4e9ef03b2e55d69a9c8284635a5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82b00268710831bf9ae5c60f4b62abb305e9cd707d0df0a0bef7fd0487a16d09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71fe2426675bf22bb77ebe2d053be300cca1cf37e909bfbda3320a2d031e308f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b1fa1221e92448031f76dbce04b3fde288d3c51ae747f98f974e42c1d74b7af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9e56ac08b605e6ca853c515508b9fbc9a9b8ddbaf8b60d451910715f14b9496`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08275ce113acf4e41bf57f79f596b84dae9839aeaf04541afa198078495ebd44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd7693b7058d926fd6c8068e944b355314d69a5d642c73fc0fdc3231fb6b899`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8db958ce560fc82b09690873d98e5f7cd45b376949fdf805e7c934fa1bd6d144`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5111c41c554f2a112001ac524903558584ed46d0d38244415bebc731e151808b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ba4cafd158f6cb774717aa04512264ed15f3ddb67e3014f6dd0abf29cd93009`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ef3b9ccfb7604cd8eafa5034bbcb133b5939f7f39c41fb7f8e8ce932d7f11ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `284ed5706cd2f8671b169f94f85ffe3aae65989402dd90a9336cfa4f1d44501b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11fedecf0c40b4fe0c2dbf4d9879d2023e88fb290bd8a5685f4904507c559e9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d579df11a652df1f3810c3bb609a8df07a960ab675decceba1737049da3fe5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3690f88d46f2bee005f523ae778f37497e5ec95e029a68f288908bafc6cdf468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82058495993f2fb7351b5d85a8f61ed4c9b128e47b1a2d5f17abf2bc96eded8c`.

Reviewed 4c5474f against Go 1.27.0. AppendSeq appends and acknowledges every value as the producer yields it. With no values it preserves the original slice nilness. On growth, completed in-place writes to the original spare slots remain visible. The producer panic propagates with the original payload.

The shared control passes five explicit model rows and native checks on named string slices. It tests nil and nonnil emptiness, backing reuse versus growth, acknowledgment, exact panic identity, and original backing after panic. Deferring all writes until producer completion would leave the old spare untouched in the panic fixture.

The complete independent replay passed 12 boundaries and 60,000 samples with seeds 17, 2718 and 65537. Exact capacity of newly allocated storage and dynamic reentrant producer behavior remain outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/slices/append-collect/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
