# Independent review of `go/constant.i64tor`

**Verdict: FAITHFUL**

Reviewed author commit `342afee` against Go 1.27.0 `src/go/constant/value.go:273–283`. Converts the full signed word to an exact fresh rational with denominator one.

Pinned Go and Lean matched 140 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal cases matched both. The control detected treating the input as unsigned in 2 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/numeric-conversions/review` after building `godiff-go-constant-numeric-conversions`.

Lean represents exact values, float precision and opaque identity. Native checks actual fresh allocation, rounding mode, zero sign and interface identity. Integer-to-rational conversion uses a nonnil initialized source.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericConversions.lean) · [Comparison](../../../../difftest/go/constant/numeric-conversions/check.go)

Evidence SHA-256: `856ee095ed98a1cd45df91260c74bb9e3439918ae958378fbc1849224f93458c`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `2d7243462de855425267d4691822c342720de5509c5b945a8f5c1743f19f5c9b`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `4a814a2a5f83e6bd468e5f8e6884425c957a42c27a0f8cd125743c3065bdf3f1`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `da1c116ef609ba1f84b170e5336faf9fd741bf24995338490bce937f4be5b158`.

The helper calls SetInt64 on a fresh rational. Lean records the exact numerator over one, and the Go overlay checks both the fraction and fresh allocation.

The current replay passed 140 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Interpreting the input as unsigned failed two controls.

Previous fingerprint `0fa9d398b62847b3ee4a4e34a4b883bb5f56284af18aea3d5d2a16202a69623d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a23956ad899c537eb7d0c44773a8c4b4bf1245e5eeb43f481146b34ae5603a00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40d7c0588753a0a46344d34f29ed2ea7eb9414b7e1d87e3ecd7fddc8e02d924b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba35100d9a0d6468d292ae1177eb93aa429ce49894f94d30f8f39ed638a54eca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d50ed3e2a17c0138dc824071643c7eddce1bd4443eb365b6e7e12a639ec278e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4a2d85cba7e0b08b21af5452224bdfbb35d3877866a778f6784a5faf8ddc05a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab5ef2ce1002b277136a6885714312480312622f08b36a255a42e416d40ddaa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2c60aba0f02cc0951e5df7a7a4f0412318d98e1461a3ff806de06188a385177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `552c8d2ab9a77605fcf8c26db6bab1cd58df805d5bc9de020875a2b7c3f4d6fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef39a3f53fa957d0a016927075961ec725be11738fa001dff4be62f974ad02e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e559eeed5fdab32bd358065f1a165406e4b54026aecea43c5b5cbbc78409683`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe0951253ebd1c66e2a878a8295fd82c7f74cff04993e417b08cd02d84129b6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d43649a60a5b86498175a0da7762e7a966f895b03c3d80df32f9f2ee70f0b88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f111f4e66e1197607a4a554a9d9e609b14a0b6e54620df93a8a60d6a3bed525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3ee7573411099290adeff6ddf32068bddd33a6fa359702642f259086b6c0b34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb18f503e5d2e9da99e6ec14f6ab69ed77fc783fcbd8625cf09b193766415744`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a194454f84980189acbff8a5087dc63605d20937fe9afb3a3025f882b4a7a51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78d00671f7390b2e37994b6cb7a005124dc99ed40bd4b460b0dd8fffbd41e88c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1385f28ff79b1f71f2c8eb84f7dd501d49a19fbd4513f05b7a876360a14c8854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe15187032df88465e292e6e834e733654b6e6a91b123207896352b90e8ce042`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64d75ce3e839944998539c4ca9bdde95496832aa2ef992f3460827d4821b4340`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa405efebfdb98c91b6633c4d26eca5fe9a1f6f71ca5f6d149541f07813badec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53e2e21cd3c24b86fd63b685debf94284228088abb786550013a3dc6920912b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9dda3db25eb51d5210a03adbe7ce2073025660fe60163454990fdabeb61ee16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efe41121694f89ccb2c7683dca5eec48df7be419b52679ba69028a4f8703bc88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b79e4bf8ecb979c1c65c82b1bec0b64e022aee2173faa08966035665af96779e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
