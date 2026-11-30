# Independent review of `cmd/compile/internal/syntax.isHex`

**Verdict: FAITHFUL**

The predicate accepts a decimal digit and either case through F. G is outside the hex range.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the lexical oracle on 8,514 fixed and 60,000 generated rows using seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures reject nine mutants. The scoped kernel axiom audit passed. The scope covers portable numeric IDs, valid fast-table accesses, signed rune carriers and ordinary ASCII identifiers with at least two characters.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/token-helpers/review
```

Evidence SHA-256: `aceec8525258abe1a686afd4812ccaf3bfa8337ca7a038789668e880c642a398`

## Independent review, 2026-11-28

The source accepts ASCII decimal digits or folded letters from a through f. The fixture includes uppercase F and an excluded G. Always returning false fails three controls.

The pinned same-package Go overlay, lexical oracle and Lean matched 8,514 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. Seven reviewer fixtures passed.

The preceding digest was `73665adafe36d7fabb3cfd33220d5d7b0ea6f45d305d2de83f08b3cdd921a81e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `595be1aabe12cf344b451979b7270d36a325ef166a3bf0fb81f8047b1466a03d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58c260f1b98e994ac0be89e1470192f6fd7dc960929c6a3272a9f3883e63e573`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73e3889a32d20ca51ea61086d32f9f69e02a38528032054f9c7343c61f122f68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8cf7f616d3d562d95561ac9f19818e2aac5556e5f9b31eb407d39c031fce405`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `597b3b3c09adc5fcf7d477c26d28842b764acf8834206febd2220e77358a853e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f3ec9d21943ba5bd43e2a08a832f060a37364c36f4ac906bc0ec5740b73f2bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6133c1cd52325f54c43a3d6ec0de848ff4a254f63b650e290a8f3a7318db423`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca72cece330f1fcbef7f9b2a9aaaa5b73cb5eedf31492b6dea0711dca54ce810`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10502f49acd872771e6f700240571403929e75ebac88a6dce6f39c28c643614f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5b6aa365f9379df17c7a3a88f9f29d4c6add6516c9ceda5e250983d14c1ae86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bfb945b2cadeb078f27a4d2720e39c68b8e113ddb00021579b36dfca9e4722a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `029448447c5abc3fadb8b5da045623972f5956c4166efb7c2af13bebb988ce6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64a23269ce5cbdef2875e636ee0758a203a66517669c19fa1c64155c9ef6b527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `099803e6c6bf0a6e54a0f06ec93379ddabeea1eb4fff64ea2580868b7618dc5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e8348fa9024eaf8b938c45c7687638ccd68e3e6cecebecfcaff5c7c0e7237d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5ead052a6e6f24ee26ef04af02b4b479a028ecd59e9b5496fc320ef7a1f0ca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2fc27bfa71966489d84c885e28500cb89cf95e102bd4983af774ac15561a3c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb17680f6e384f165d38f4ce314ef4951ab0760aa6044f1aede8ea969850b757`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
