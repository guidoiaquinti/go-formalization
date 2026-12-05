# Independent review of `time.unixTime`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/EpochUnits.lean) · [Comparison](../../../difftest/time/epoch-units/check.go)

Evidence SHA-256: `3db1189eff4c4c785b9b5a04708a9074598c93bac40f2398c09f406876943a19`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3faa4cb43df1c466a9cbe00ff945594b36f529eba75310b2a697f5eaff98add`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de48583ca57876270cabc9f25114d4cf14aa3e5194a5c210965cda5ce91abe15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d93b366fc6f7fbf76263d72e9e1684cd3cd422aa6ff58b15ca01ea5eb17731a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67de227f83d503397cf72cd1fba7f0a881e55b644f7bbf10d2bec834fe7f9bbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08f3c50d8375cce07eaaba627da715365e565aeb0521b0b2eda938e376454f64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62d5d2efce598e137c5357b3210fc9ab9d0e0b39cc8d7ecb034b55f53c3fed4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1bdcaca25cd1ef0b9f034d7f889cd610063571718be738ab189650372a0c719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29aade1972908fabb3ca4c58558e11ed30cb81e368ca42e7c952960403644fa1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c59d1d5e8d837c340df8b5ce417343e00b517236f1f18215f9c25669e9180e46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31b338e45024eef00ed951b4093f2bc5000efaa1812e48c09bdf975683d2a82d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18d1bd04c8c94ed0124de1d849f695c494542415103423011dc166516e38d198`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91c2d3c5b6022b3b5606d81ad3af27cd5f640e3b4f222c8fd03158df0153149a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0e4cdbbf78fef4c92691b4aab31ec254dc3ce3bf44518b78002adabf1ef554e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e72edb0e5919581087c519df1254692396353c60e4ed5c78188789557f8303d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45adc0ae4e7ab39ae466275e25fe35279c1e8e41fad347d36519fb5152484a9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b94b3a0a23db71d921b5ae105695b528de9b8afe016505c5aa9043cadb7a4b56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a6dfd4885d2d715b897bebefdaf69224558afca0ede41e66519a39757ca4f41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e08d4295b7b440a9fac68b85744347a713b4912c0974608aff96e26fa33ae99b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfbd63779e7218ef21aa284f2df31339b554c3bc4c06c8e62cb1c6b124f298d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1565ee507b0541bfaafa9ad0180f9cff52c701fc3d6c1155fa5dd150b7c54083`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea45fd9fcaf617adc6bced3737d1bc9c967929d6d58d5c2077941ed11c19f274`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7449fee90245ce2bf2fa2ae25d5bb61c8e57a5e10d6c0787b35e6667872fa95f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08ada5c998264f09bb485b512b25ef711d4026933b25864f15b492604da0e00d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `191b79e5e185db2b7a4c10680aff35d831298b0da8ea105097f0821539ff6806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac69cdb611d8cfae5095d07008564f755b427a0baf475092fcdd845c6e9034a3`.

I reviewed evidence commit `ff84bc7` against pinned Go 1.27.0 `src/time/time.go`. The private constructor converts signed int32 nanoseconds to uint64, adds the Unix-to-internal second offset modulo 64 bits, and stores the native Local pointer. The control distinguishes sign extension from zero extension and tests extreme seconds.

Pinned Go and Lean agreed on 2,560 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/time/epoch-units`. Five independent native and Lean rows passed with `go run ./difftest/time/epoch-units/review` and detected eleven wrong outcomes across the group. The scoped kernel audit passed. Raw words outside public representable ranges describe the pinned implementation. Lean tracks time words and native comparison observes the exact Local location pointer. [Independent control](../../../difftest/time/epoch-units/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The constructor converts the signed int32 nanosecond argument to its unsigned word, adds the epoch offset and stores the native Local pointer. Independent fixtures include negative raw nanoseconds. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,560 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `dbb2a151a35112dc3727012de4452229c732a60e24e0e4f2ea5cff90fe1e80b7`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
