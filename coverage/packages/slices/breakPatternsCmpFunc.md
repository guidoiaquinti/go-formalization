# Independent review of `slices.breakPatternsCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/BreakPatterns.lean) · [Comparison](../../../difftest/slices/break-patterns/check.go)

Evidence SHA-256: `1fec9bd74576fefddba0dcb7f604414fe1d41f507b8eb5a757aed93e4442d3a9`

## Independent review, 2026-11-28

The source uses the same length-seeded swaps without calling a comparator. The comparison supplies nil or panicking callbacks and observes backing writes through failure. The shared control rejects threshold, index reduction and preflight changes. The differential checks 14,822 boundaries and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `492e13fc0ec03ee827b3c25415ecd313afa70457609901e3acfbadfe9b2a07c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad20da2518f5a9b112cfc2a6acc773d42e0760e234f275fa339c5e86a381a171`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0c506c73fdf6aaa61dea36d7022d803137bf6c3a3483b72ecff4017813c0d64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaa0b709dcd94a6b498ca9b2552d0ca0756835d3070a8976ba1a92711178f394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c3dc02ea15e668d236ef96e9cb1df223201cad923b59b340b52bc9f47df68f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0cc5eda904ce7ea5c8838a19c5c0cc1ce38b27d4d176c9079bf217cb36396d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f21706dbb6c6f93dc711c5b63b87736ee4feee983c705e9079ca5927b26db9d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474c7c9df366eece3f17d5442e4819e091f3f0569eb0a140e027298586a783a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b5a2f646671172f7e5f3738f745eed9edb29b86d78d5ca75b0ec9b1d0db5670`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45fd892bf9d214d232129ca7fd44eb63c0f69f0f3b39f868521b37b0f688f6d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b49b9d45bfbf2d5ea48213cc257129670dbae42aaf07d8bbc37dd874f79fb918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a943b5fab8d56c06f211cc5c1b432f86e8cba8e840f3253ddd357d9dae863275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c7e3e3053afb44c0da1e9599afca23aab0296d049c206406ea74928d647faff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1335a640565b7fa53bd8826587a8bdb4b53cce96b9d0a65ce721f69d420d81f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `955063707be71c9fcd5ef4cdcca2649ca54bb6c8dcd461fcc186c30632bc4a9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd229a326f16ee05fe944c4d8c8952dc26b8d5cc6daa7d8454221cc17571ff11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6a90ea22c67339b34109b73543ef432d535aaac0cedb2d750d260ee107e379e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e51eb0112bb435c53adf3c5b8220a5135ab34bcf8cbf06264d9ad9df1ed8d563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ef515c3b66c5bf0a4fbf972e2030a4b41c92252f28d840ac0c953240a037390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f1475f2e2f814f0421c0991e3657b78067d3c53e09c1de0ebfc02b415c41c3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18e14974583ddc21b61265b892d9e2ce4de42d8025b437be8ce5648f6ade5be7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a5892566eec35c7df5fcec91b3a1e80b11c9d9f9c3fc1340ad3ba86d31e29da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d7d36e518caee5481a126364788faa8237bc24efaee220c3916a2c5d97204f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9feb9874748c464d2782364dc009f18e095e21d3e576518a33ed0ef188ca5b3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68d29986b8a5097b539e08881197cc58916b7583d1abf9951519786b4b25144d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f6f4ad7f820ea6e1cfbabdbb6e3bea05b165bf34662ccae932f52c238b56ee`.

I checked evidence commit `11886c1` against the pinned Go 1.27.0 helpers. The model skips ranges shorter than eight, seeds the same uint64 xorshift with the range size, narrows each generated value to native uint width, and selects an index using the next-power mask and one subtraction. On positive native lengths the mask fits in the signed index range. The three ascending swaps use the current backing throughout. The failing swap itself performs no stores, and later swaps are skipped. The comparator implementation never calls the comparator.

I ran `go run ./difftest/slices/break-patterns` on darwin/arm64 and reproduced 14,822 boundaries and 20,000 per seed 17, 2718, and 65537 against the pinned private Go overlay and compiled Lean. The independent `go run ./difftest/slices/break-patterns/review` added seven literal fixtures per declaration and detected three mutations. A strict greater-than-eight guard misses an observed length-eight permutation. Modulo at length nine produces `[0,1,5,3,6,7,4,2,8,9,10,11,12]` instead of `[0,1,5,7,4,2,6,3,8,9,10,11,12]` on this native profile. Atomic preflight loses the first completed swap on a panic at the second pair. The fixtures also cover spare backing, nil, empty, and a panic-on-call comparator. [Independent control](../../../difftest/slices/break-patterns/review/main.go)

The review covers valid backing geometry and the registered invalid ranges where intermediate signed arithmetic does not overflow. It classifies bounds panics without comparing exact index messages. Native 32-bit execution and concurrency are outside this replay.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
