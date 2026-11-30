# Independent review of `math/big.Int.Bit`

**Verdict: FAITHFUL**

A nonnegative index observes the requested bit under infinite two’s-complement sign extension. Negative indices panic. The theorem checks the negative-index class, and a literal control checks bit 130 of -1.

The scope covers normalized nonnil signed magnitudes and feasible shifts and bit indices. The Lean model abstracts raw limbs and allocation behavior. Native verification checks receiver identity and separate operand preservation for successful writes, including aliased receiver profiles. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,584 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed across three native receiver profiles, alongside direct native checks of the applicable algebraic laws.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-bitwise/review
```

Evidence SHA-256: `3c918b8f24005e3b4046da65c1e28ed96f47c46228c6cec5f32ee648e1680649`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ca4a2bd35e9826637084ce697ac6287cc225f8b0420070434eb603c59615e078`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `01238218f4443c44a8e11c8fa584f0a335b6af9533634703bf2b995ebd8c2f6d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e070040a6148126f8c64ca2ade811c541c1dda4bae993be099da8804ccab024e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `41edf073dd615ef8df97f5b7c63f21b7c2ca797dd74f77e3f4dcbce71d375153`.

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `8f5158fb0fbaa38472eff7a458b53a47d5ad77a11855ba3e949c82f19910e384`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c389304d3483601d7ccce94eacee9b630f4498edba2b1d9ec67087801cd56cd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fea41f9b7f8232d484cf9170815555db68592f18704edbfa510da0b48950f39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `717eaebf92a18b74f40fd7e083d3cfe7d843f4d779cbff1827567cbe5a4db5c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4df4ebf3a7ac7fa1ca90166074b8b684d7712ef05af3d82340ff2a1bc424341e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bf778dc6ba0bb1e2d877557a12bf234e447fbed7fe723cf1f70f8abff9aa07d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efe27a1cb65c19771f4951333af4728b754f9e7c2831674ee78ad0e660d739ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df08caeb2be7f402178f98cb778ac3c66c3060bcd8b34f817c17a2d1ee23fba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `684e6d963854358531ad550acdeba952d085de3cbc16646883fef4a717953f34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3615464c8f1118ef89b62e501d091fb21848695dcf0e3b36581e0e27cf3d6399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `965ed08b00c84696632b6d41bea09f46e2917a027a0afef339985f060992345b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `167b1b64025c8bdea67a45713b4bd64dc76cb4b5c9b00a5832a01419d855a85b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff25b9797e75dcb7bd11ddd6c40979ea733b73674dd900ee01e512a2707e55ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91adaab3a6e842ecff54c08ab69cfedd5aade4a95bb02c9718e853b7c1fb7cbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `216e390283382fc6407d16a0f021ae86259fea13ab64e2d12cf0cd44cd8304c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21195e1f7c724e204aee2feda61b954cd6cb0c82b4bb98073ca43cbe37e7228b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44b1a8bf03a163eb3e7edb03a0fb5c703785073a62f726a7a2da86e4635785e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f959d978fa86a12e5eae3c1ed67dab44327f671f738254cb85c92881365e610f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a3c6496acbf756a97b9ece4d895f7fa6cd0e5f8204e98d4b04c26cdfc168eb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6769ceb9699bcde704c7134bdb00dc17b23d8fff6e83f00826d8560551a94e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc30887b80cd399ecbfa9c45914425220b4331ced6d21dd36899a6d15a465f0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `863bd00a4e0b60fd130b6b6a07c7e1f790832927fd2afb6f3a1672255e03ace7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c876b632fae093d8924c95716b945046016bc9364f9678f0690e21e057c20c94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13dcd0366de1a8ef65ed06f687ed0d66502c6a376553857d3e535577673d26b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdd22dee9cf97f0c131b45cfd2e874287156940dfc66bc7cd4948a50d5f2bba3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d498c8884a37b64e21c2e9f2bdef7ffd67a6e08f2ae869987a327b1e6645d81`.
