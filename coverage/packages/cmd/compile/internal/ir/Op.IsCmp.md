# Independent review of `cmd/compile/internal/ir.Op.IsCmp`

**Verdict: FAITHFUL**

Evidence SHA-256: `e39ec6bfcb703f2261e963a5bba106b9dab4c5b911e0b2d30fc16574b3c7441a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6d1a5f42a70fe768d7bc058083f1cba41bb612d3a336ae841d9a589d88810a5b`.

I independently replayed 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `ef957576769803e49c2afdafc726237833fc5e515031276367760ce3a611c4de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb48799c486a9e59b32eefa5562f4ad53e60be652cfd96d5059553795cf14efb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc00d92310b9dc8e9c3ef0dffe3142f4ed0b2c643795668b4bc86ca7ad11589d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `607df8e3d3cf0e892f47c6cf136f9e12303fdca07adac15ef81e29074114bc73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20fb2f7fc06225a504c0facb4659e6e4a2fac8780717405fba1ea56543645682`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dcf9327d21e5aa7c5373376b0ab8b3faffc829b458aced800884a479da6e863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd5063f5adb0dcadd8f58733d25c5e1368ef266fe26c3d1952f57e1f9e97e380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dca0a3a534733dea52937a5c394d0566799b4b0b1cad91044a055276f2673b0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9c92b30db5d1c3970bd23817543501d576aa48d79fe583b72e107fe36c9b97f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d98bb16026931e7820e754f3753b66742f5ba63646569e71870388f6953e0c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a37a64e483e8cd18d01325c9f7d35d302505bff689d07a03200b10a8957eec2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a76d3883b71a9c4dbfcb02f9343ebff2c5a3300eb58eceb2cbfb99c2b5a5399a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e96573c8688f0e62422ac740b6e6deca493310f9f8cbcbd1b21606edf5586cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `329b9a57c0d5333a3eb9bc3f4b269903bc1faed313f9ee964cb0799b4c2e4fe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75c50b9ebd9e56a2b8cf34e615f53f06010c3877fcd9d905fefcd6c7a63ff721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bdecb8d6adb3d97496d3537747f99534705da6b437cb79ceffe519374732a3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71b376236e724be0a10524d3a0bb665b06ce382e38bc0cc31db8b97c8eb898e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eafca0a8146556b54402b7668643dd3adc1e86d3079d08190b904624806ea9cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f719766c2dc3aaf3adcacc0e5cfce25d77a461404a2eb333cd6865dbda6a8f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bd996d47e06d60f4e9813bd4345ddc37517c4f3784a7871a8a2c26ec5b583ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27a25ce11d92e626a7049c645d7fe095c114b1be089715471ee39f15e35c778e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6c5b9bd20424ad13de5fbdf292fca90e463e5ed1a603321e054aaedf2b822e7`.

The six comparison codes match the pinned switch. The controls distinguish equality from dereference and arithmetic.

I inspected Go 1.27.0's pinned compiler enum tables and functions and replayed `go run ./difftest/cmd/compile/ir-enums` on darwin/arm64. Pinned Go and Lean agreed on all 4,096 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/ir-enums/review` checks 11 fixed cases and rejects seven output mutants across the batch. The scope is ordinary operation and class metadata, valid Unicode scalar verbs, and valid slicing-operation codes for IsSlice3.
