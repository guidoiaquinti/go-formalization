# Independent review of `math/big.Int.SetBit`

**Verdict: FAITHFUL**

The source updates the requested bit in the infinite two’s-complement representation. Negative indices reject before invalid bit values. The theorems distinguish both error classes, and controls exercise high-bit clearing on negative numbers and exact diagnostics. Backing mutation after an invalid-value panic is outside scope.

The scope covers normalized nonnil signed magnitudes and feasible shifts and bit indices. The Lean model abstracts raw limbs and allocation behavior. Native verification checks receiver identity and separate operand preservation for successful writes, including aliased receiver profiles. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,584 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed across three native receiver profiles, alongside direct native checks of the applicable algebraic laws.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-bitwise/review
```

Evidence SHA-256: `bfaeea91a230667eab40971030e03f00de2146653d9887da731c48b4285ad0b2`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `882024d11fc232f9de6fe8c19e248044b198267781c206a128e89989fb17e569`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `464220d6d85fc09ef1f0496195678a213bc50334bcd3234064027746edaddc96`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `af12eaf28db402229a5695ea3ea29d18981a94b3948b80ec8de7ced5a2d0d0a3`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `de178ad8b0de05093a2327f98b9dabb4a618e09ee77dcb667cd2a8501bfb3396`.

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `83a965263ebadff577ef0017e40306bf1e9e5efb2d25c6c3cdefb9db23c2fe89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25df6d99cd47ac14d8aa38986e42c3368cc25ade919cba39d72837fcd6f71379`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54cb8beca9d3d1a67e5ecfae19f0a36eca99d09bc9b0f8e01aab5a5928048b0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea9c5f5a3d3332de7daeb6ab4c7b2d12cfcd52bc9e0e339cda39d59dcc1b4c9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6e8c1f5623de7a5fb5f1a85fce8569d43e6c4da5c90ad38035e9d7bedcb85b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `252bdefd3f9cf216450bad8a30adb7b3abaecd588cf7c17d8957f13e1dd75b7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9097dc0b754841519f28cd24568472d0fb041a46af637088d9d15faa41bde13e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `471c8892c50f0508b0b755f0a386acffc2dcb586ab266bf87790a6a62f512c70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb48478eaf02c8b54381149203665e846e8e1dea748112902196dba09ab3859e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0070a4a8d4852d2479c58c83fcfda8e722a1cfb04ec9578ae006e67b5a48ac4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9173800d9c87e1841f39195f9529b74aeee2c7b4a3c8a9ebcb362e4f05fc8f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b99a66c980b9b26aa2ca70c431cc525fdd85252c91433bbfded248921fbacdd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3c1993a62f1ffbd895aecaf7d32d7b34228ff6f11331ec818bd59f3ba35b295`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b89018a45367a34ade295b88c8d0ceb1e7ba7da4d68ebaf3058f379c7c90206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18d6e25a736acc55e7a6119c4f532902de888c462de4a38de73836f95333fa6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97e36e86fbe75fa272ff0a4130f9092457eb77fc111d42ef555fbc82a9f7e168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c2ecee2f3c7a7b5156713be558908c06b4014b097ab77d234add9d58555f936`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9d3bab469394910d6676d51b5668ab22674e61cf45e8033831f073454d21bab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1714147da1b9acc60fd6430a94dcf53c5443cb758caab4b4212c110fcf68c435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b221f7ba9e4ec135962d29f73e9f7bd079bb233a49f26a4a10b7038ec85d9f08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8f0ed62e653d49867a56eea819dae57361fe4f52e34398c454cb13b90cfec57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4a51484d29076865eb43ed80f9cd7413b4afe933a9df2c4f898d13f80621ac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc91719c1469c82a7793617ad51c3d59020603a06f89f15127802132edddbeeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfad4b2c741d0942d1b8909b8b66262b51501ef764a6609b3fc3906a17e9add5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72476672ae072d571867ad7626f43e16a84487b6489ce95535b0a0f7c9826949`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe01f7b7f32703948d20679fe8d7fea898932a70991802ede863b27b8fe6736`.
