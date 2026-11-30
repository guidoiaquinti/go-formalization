# Independent review of `cmd/compile/internal/abi.ABIParamResultInfo.OutRegistersUsed`

**Verdict: FAITHFUL**

Reviewed author commit `43af242` against pinned Go 1.27.0. Input and output counts differ in the literal fixtures, detecting an accidental read of the input count. The scoped Lean equation passed the kernel axiom audit.

Pinned Go and Lean agree on 1,620 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Three independent literal fixtures reject fifteen incorrect observations across the twelve declarations. The scope covers initialized and bounded metadata, assigned offsets and the registered alignments.

Run the [reviewer control](../../../../../../difftest/cmd/compile/abi-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/abi-metadata/review`.
Evidence SHA-256: `2c31791cedc1c29697e9ae2631fba4e5ed0dd33a0ca6e21900a4723bdfe45231`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ae37496046c1c476b53557e10f1b46ac1a686c328891af9bba88671963fc4544`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `27addd8d361ca238bf6f94380c3b592c680a11bf60cec4d8b349806dcc06da52`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2c420d75f2d1f32dbfe95c475dc4871b2c988583f5b6d6aff2035c331497be06`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `48419a7cc90cbaefa4554d68fac72d2346928372a3724ea18c90fc5705bb77a2`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `38347d2d4749975d244eee09c7f7369cf38a020846c4a5b89ce997a7fd56e8e9`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c2e34ffa169f18246dcd7838cc0b36a4cedd05f997babae897dc62ef03a5a9ef`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `bcbd7a49450a3601f8ffc0bbae8ffc44f468d906d4eafef0b7bfd5e27e5027a2`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3183b66c0b1b5818461f5aefeb04fd8066a4c60c2363aaa53debf98d290ac653`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `68f17196b828bd7211749c17cae57060c57465e019658ec94aa858f6ab419e7b`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `1a7450adf8fd53eefe281e831c966c72da90141e8403494e2c77d1c088f7c5dc`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0c9cc1034950b880fd8af5b5b33e5c2a181d9afa9187391d9152f0caf32f00d1`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `c749790cd72a4a17a8c2d7b26d8ac92a6370cea33dae2b046c8cfba1ec224e80`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `d089509d5e23e2bc18d85c49615fe69e83385564449e1176d6273abb10c501c0`.

The result is the stored output register count, with the input count independent.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 1,620 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed inputs and rejected 15 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4540c1c1e0993c28aace4eec77b26d4900c02a5c9a390a943c676a895a215cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abb297834fa163e9b64f50a78fb97897cc84196692cd7edd830b5a01e82e9f94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64d29f3f8f222213f842136a6afbd8875adf42518d166ae1e21816a05ca48457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f50ed55ca365292eb5b87c981418bd5ffdd99bde69d054e1d1a0fe3c6f0dce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `328f50080109126bee463d658f0842e102efd6dbc9748b953f87822f1064b071`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f703dc85bf70c623954b5828e4987b00a0548f95b74c7ab9e339dfd0219cdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b6b92b3eca2aab982b7f6c7236b385a7b2e75fdb5ea4edfc7550748dc8091e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19af5e15526d061c2df6451812df1e45ebfefceb43007168dcb9430cc231b21e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf6a0f57b3a4ee545c4e4693a5d28b43dc66a7b8e50197a9af94337c2177e187`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9b658e37be84ce22d4d873eb79d1cd32ca6b666baa0261ccb7d1a0027bc6276`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a701f9f70ad4a15323d0c827beb16ef39429a05d333fe85e36bf62a8abfcae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dda0a5e0494308f4095abce8936d0feb67c57e051fd8d3e6b097825d76b2b92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee80f4bda25e9ebab16bd501b364e8cca01daf3f34448d3265b822cfea6ac52c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c70fe3d32eb57615e5523287f271f1f863d81a90cf58541c27d84bc8c905d76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21c8cab0257c102150480d25dc5f171017eb2af9a4315cf7de49b3a577402778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b422ab8698103f88ce00838a32c284ffcab44f1d96752bd51cfdb3f9f08bd455`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c6e8cb032b5b576a79f7c01c6bc62787a8e8708ea741ec9f54c9148d387a7c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8789510d0fbeace0b9b6002cb2957ed9d6b7ab71f757e3cb613ec612de76b53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27be694048857a19ae0df14f9e0422260dc703a771145c951b892640db3e1a05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f496ef0a758f6e22a8066fa75ef9e2926f9f004e718c8d94e30de94aa83d78dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77597fb0459e286b63caaa1e968c8bef061bf6d7e6cfe2bfa105292e55a25edf`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
