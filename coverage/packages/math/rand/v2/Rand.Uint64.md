# Independent review of `math/rand/v2.Rand.Uint64`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../../difftest/math/rand/v2/word/check.go)

Evidence SHA-256: `8321cc546fc37e6525ffa7fa51e0239a24a4e78daa7ff4507e5dc83456e691ce`

## Independent review, 2026-11-28

Go returns its source word without conversion or masking. Lean proves the exact unchanged word and the overlay also checks draw count and typed source panic. Clearing the high bit fails two controls. The comparison covers 1,536 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `8e32cc538465a9ed07e2de3d4e32aaed3385416697b42f6fb271fcd34db0a0c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `175f1b60fb5502e8a6d7e35441c72e017d62a182d32666af4f41f9b1fa0fe17a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fee608e635ddeee3b56f17789703e2485a605b1060c40284c55f916ad2d74bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51160308cf662fa4e0888477803dbff7e9d89d200cd823f331381e62f2efbb50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24785862a2d2445da9793fc0dce686948c8a743baa930a889cf126801cb2e7ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e0fc72e0e6fb16233c9425c30251ccb3478de4d657dc7a2f91c5a1d08cd17ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `538916f4cfb2c553febbd26d21315590432654b5a9e929311f6feb467207b58e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4780a75b2f0489fd0536716a602ac57c5808d20f8ed579ecf63d975ec6fff6e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d97629e618b07342f85ec0332005597356e07c3705a37250a2d4628f6b7336e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8470435e789e84df34a40aa395bbc9705890ea9043ebdd2e63c2e703d9bb895c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08aea55c51348946056a6903d4bc3249f1b05d178eda02b45180637aedb5b475`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a33fa674d61edec888716ce7aa9b71f0bc36a9d320763324f574638acc2c369f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `305c4cf096f1563d7e922deb624ffee9a475e8d1a6ae03ba581715ef7f352edd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48a82d55dae8164b916742a03ac097db88d6ae7387e8b6e291bacd3ed799199d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c20c525497a39496e90fdbb821119868ed304e9505e90464b7aebce154c23aa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef44e206fab3efff0703072c9dd0950c183a556c7811749f14c57e182176007`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15edc5823f9f2a5408fc79b87d77677518351879bcf9bf3c9af9b875d0af07f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44688a5dc02ee76d76a8bc615a6ccd58ca0790cf241e9aec57d3f607851a6d4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db2be6a5836503252105b1770bc4d87a09fabd29b72c245c1c81e2e411cca233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47c5f827b056f7bc4ba38168b4ec041fea9e5149b17767b35f933197d9186181`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54be32472ffa976d1031f4f184061767c0384a685370b2460805cc40e8dcebef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b23eb41bf17378f2f3833f5454a10665cf2cf5b85a026a4eef8f35756cee0406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5edd22d6a6183c208db228e6d83533dc63d0b82baf738fd202ccb0b0d87185a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8517dfb322a221dbd3ca845b660b10b4297855ada0d47312a1156a2a00af03ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15225e0cbd554cf84fe47671bffef197cb6ac9098fcdaf26c7d457289afc577b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5dd8bae0fd35b2f1844e11a37079e61d35b9977a7b3acd9721a1ae8a2a18819`.

One draw returns the source word unchanged, including all 64 positions. The native controls verified the identical source panic object after exactly one pull and nil dereference without a pull for nil source and receiver. All 61,536 author cases and 69 independent native and Lean cases passed. The author seeds were 17, 2718 and 65537. The reviewer control includes zero, all ones, and all 64 one-hot words. [Model](../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../difftest/math/rand/v2/word/check.go)

Native 32-bit execution and arbitrary callback effects are outside the review scope. [Reviewer control](../../../../difftest/math/rand/v2/word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
