# Independent review of `math/rand/v2.Uint64`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-word/check.go)

Evidence SHA-256: `ba251ba9c69c625fe87da9821a8602c2cc0dc2b32c2c00fd06feb9ddcf0dfdd2`

## Independent review, 2026-11-28

Go delegates to the current global Rand Uint64 method, which the Lean model proves by reduction. The overlay uses a serial injected source and captures exact bits, a single pull and callback failure. Clearing the high bit fails two controls. The comparison covers 1,152 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `312d06d87971440031c47b8a7708a3afdca27c3716293e5c00c0ede984b4ba1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62e8175d6d3349ec842d24bcd61a113ab4e0784d3231bf8b3d02370ce2f16dfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c0465598336ecc87d54dfcfbb1a6a4ff54b2d7bbb4cc21a76fceeb6768d6172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e839be209d65136bedb3e600994d2d1404dd74a8e25a61f30f2276349d766df2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9cd391b38be340980f984efe26233f9102bbde3716ccb7523d254984bd662a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `febd55f340cb6132c023a49e1192bbe792769c7d68b1dd877f608f15da0184ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d0809dc91d2631b23d8b6864c0b1d537dd4d2249d8690d0d54d98df67040c79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c3935c8b1e3e813f61621921befd6211b85761e0d10def5148df7f4c30af807`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e024646a8ee6badade54ff79a287fa243d45af265775efda746b8d0a309e69c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b2743e1d39bc01f9a6f61ecf3d6236b61a851a1fdc7d305d485f92f09740dee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b6f15094e1ea763dd6038fdb4f0fc74871d1b9d2aebde868d622810e5c64426`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e12dcf4f33f72e5300159e9cbb36364f9f4f64569dc020ae27d5ab54637670a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fb2e69bcdf82706feed6c9e34b1d13fe8b1cd51754be833767c662bab6a587e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8447a2b1ee025433dd327ad3e04adf514f34ba41595232382c5657036e9c380f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee9342e453e5d807a67ed9a197ba3e5bd5a991d09be590d37a75d7f2d1f76234`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7da4c58bf12e99ad422e44cbc8be979d6ad3fcde4a76d89d6d7787fc1cb48c0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `353979dd68bb9fc4c8894e7df25d2ee2251c2c9e9841d9a19f69fcea42cd80c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29e5bdd321dc7a6a0c1709e3fbb1459c8fddbb346b2997184149dd4b8f7444e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d9633ca5e2ae3b61f30daca856f89e15ebc1e5357c22e4cf97bc9ef276e2f5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2729367aff435f4ee4797dd87dcb4516f2c56ea6e97665c032178b322c0d5081`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba19839f58ff6e665528b6cfd9a528189686b470f28f9c8c7ae0d547dbaad05b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd88ca56a5c377b55884191688c8c39ccc54b5c1058d1a2181978608dc176d5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a9c0129a8b37196e46dd0624492e5d063dc5d63d2a90aabb29440fa146dc10a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a4780b23a58b6a4edfa3fb7556345668e4ebc793c53e3c6c21ff01bcb543357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `602a11a332c79178a1103c6121eb3d66792a55237769b2faa18d938614cbbfd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f822f1a6b195eaeef66660e61101e120e9081631b1e427ee6f748516297a2b42`.

Returns all 64 source bits unchanged. Direct native calls with a temporary serial test source verified one draw, exact source panic identity, and a nil source failure before drawing. The overlay restores the global source after the observation. All 61,152 author cases and 68 independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../difftest/math/rand/v2/global-word/check.go)

The review checks the delegated result and source effects on native 64-bit Go. Runtime generator output, concurrent mutation of the global source, and native 32-bit verification are outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
