# Independent review of `math/big.Int.Xor`

**Verdict: FAITHFUL**

Both-negative operands cancel the infinite sign bits and give a nonnegative XOR of magnitudes minus one. Mixed signs retain a negative result. The theorem covers self-XOR and literal controls distinguish both sign paths.

The scope covers normalized nonnil signed magnitudes and feasible shifts and bit indices. The Lean model abstracts raw limbs and allocation behavior. Native verification checks receiver identity and separate operand preservation for successful writes, including aliased receiver profiles. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,584 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed across three native receiver profiles, alongside direct native checks of the applicable algebraic laws.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-bitwise/review
```

Evidence SHA-256: `6dbc8ebdf6b4ce2fd76adf3883957ba64057679162e5fbd56a1a435a096084ef`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f152b6f7aa658fbc6692b2ecbbd09eab1cd3b7b3d9b2bc463ab05ee519907c8f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e11feb66b0e3dcd3a37b14f029253676132f706965118aea137860e5dc5fb359`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3859cb7d1a3a7f4b2d2ec0e14454c2dc1c8ce157c6cacdd4b90be02420d80b89`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9db0ec1a5bff232fb2539264fecae3a205179caed1c348d99d73f1e162353bd7`.

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `26ea9e922ad79ed3fcd2f199c35086770beb1b6b43980817533d86fa19039079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8c093af9ba3ebf3bd18ec371dff0a180ff46508f63f5cf9de5a92b3f11bcfbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d1379cfcf26d27e998adfad6296cdd8ef2d3f6cf06a176349ff890cbf0169c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5140a27a8e91be97425176c61fb2e56703422ea0be6302c9f0bd00b386dfe89b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `add37b8995bf300f5d020f64cbde5f71f6acf4ca1bc5c7e5f45b50e5516852ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eaae527a65f4ab053f0c6d134244307b3b2b0313df68f930f24269e15860038`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c589094cb6acff5c4dbd308a9f53ddda5f49a67b44ab5e87c919e9115073936`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfe1313ec85bd64a6d79cfb0d64f1707040aaa83dc8e42fe681714a5cff8270c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a481a811f986b751a018e1a5fa25e3bbff7cc07ee8973c6fdd779541abdf987a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8bb9388fa8a1c56c2d20f3de1ea5d2c14555c2add12580b23cb80eec9f4aa73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08f067da723762cd0c6833acfd8efdcc880abb5c9c3041c45e0682ae4a536fec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f9c7b7abce7829307adb5ff17f2f25a5b4037deeaa4d8ef4337670bedf38afe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0960f309ee295230d676af0c0b23e136f3aec0144d2b7bc850e09a0e273fbb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc5d06f4651fa537d7ffe2f62795ae6f566fb90527a3910bb8f8f6b96353f6d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b61e8532b012406748f616c1f2f6b0930ba834cdd862c2f16e4789d9c7b850a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b7d83662cb1a023396ca6702086226ee1e7dc706074ffc924cae8b4e3e58b16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4de44b5f3ba393cce83e142e85a480822dc71362f78d8c8cc7ba78bdbeb3445`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `195ea9fc4d136e3dbaf7cee590185286b2274c87b03a8b0d154a29283bd805ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5004c652c6f070f9600455165600533262c53697f83c9995b1948997c8a75641`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82f06174b2543f10481f4938b0371774414f08eb2b96013486acac9dcfe230fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f201c1e426f85d418feb78f13137fd339f01d7ae9bb3a014732918d5a7f83cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f24f779cbb84185844a531087e1c0d5b230abf8b0d46c241127494984da4179a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfbe6eadff0fa32520da50797741f8f37295f31bd6aeb217e637e0c791d1b10b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `454ecb252b8b2511bab86ae92530471f770f3ea384f1e6d84f2115e333f91da7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1568b8e93377b4284c90fb9f8cde2630368ced90881a7de55fef863d5471fb6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dd88d29add8893fd6e835a60780dd38d1a00811447f5ae07febde05adf7bde4`.
