# Independent review of `math/big.NewFloat`

**Verdict: FAITHFUL**

Evidence SHA-256: `5ec4bebb0175251ceb723782802623bf4f3870e5a36d01393816babb70d2a089`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `845c5c6c800262b0e21a2051507b79cf2017fcf5f71a36efc048ce53db661552`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `359d719f42165e55c2f5c678c021247067a87750ed448168b5fdec2af64acdb0`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2f3eb6119a1fe57a605e2a156532698c6637f60687d266808937a8d30d4404c5`.

I independently replayed 1,980 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `a24a294273cb4bdddf55e06b79960972a94d1cfe2c775e98c429bf436440d487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aea6869d81acb7687a724379644c1591fafda1e1ab43bb6d277fca5a06b2c33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `885c1dd64b6ee4e390cf9665a4e13fa00b5f1299df1b7a13b95885e40df45a82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9145376a4123edae11017e46eec97fefe011a70655b2363b297e26cb8fd55792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c573be7e32333e3a8a5bdf28520212bf41a9d3d77fd361ec656898f4b7596b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `179ac8c4995d729cfd93fa65c5276d00567ccd432a92816acab16f1669d0f593`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d842cbb3ab64e311e1d87bcaf8f58263c303f6a9546eef3bb670db27b1831e36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c80e7dfcbbd499816cbbdc8cb5844159e3d2e7e05c3e4946c93511a36e2496c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `713ba09011268296c947f75fb69a69069cdad173b9b3858b07b08fc73fa7bba6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ca82ee86ae3e3b10147f6781476de72e9323b7dad97b867b9fd11bfaf0d57fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f158f26ef24bad3a57262a235d134fcd3b1611f7db038c6f1ad22a427668a4d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f62c550a73d9d23b703d40f9116a709636f617cab7ef1fa72a13998108ad566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72feef03410478bdbb59204a280d1a30a576e0b1e95aecc2f594c023d22fe7bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `914aa1a0f48f5ed0e4b218eb327b62dcadead20aec3955782ba0597be3053c3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `357cfcb3d7975eaae538b1e1cd10628871fcbc65b8a6f109367f717ffc757aee`.

Constructs a Float with precision 53 and nearest-even mode from a binary64 input, or raises the named ErrNaN for NaN. I checked the precision defaults and clamp, unsigned versus signed integer interpretation, and signed binary64 cases. SetFloat64 initializes default precision before raising ErrNaN, preserving the previous form, sign, mode, and accuracy. NewFloat reports its own NaN message. The error method returns the raw message.

Pinned Go 1.27.0 and compiled Lean agree on 1,980 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise the precision ceiling, signed zero, the smallest negative binary64 subnormal, minimum int64, the initial precision of a 65-bit integer, and NaN error and receiver state. The reviewer checks reject a changed result for each declaration. The claim covers valid states and bounded input magnitudes. The native host width determines whether the precision request can exceed the clamp ceiling. Backing allocation and malformed receivers are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-construct/review
```

Evidence SHA-256: `Evidence SHA-256: `fcac9ef00cc377b73bb3cf3dde9b54cf6140e6617f477ae01f7b087ee95792d9``
