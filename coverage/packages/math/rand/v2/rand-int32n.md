# Independent review of `math/rand/v2.Rand.Int32N`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/bounded/check.go)

Evidence SHA-256: `c12a83c6a8a007f0d79986b304639fe3b0b5d917384859c1e57fa6b3358d3428`

## Independent review, 2026-11-28

The Go receiver rejects nonpositive int32 values before converting the accepted bound to uint64 and calling the reduction. Lean narrows to 32 bits, tests the sign and zero, and proves the zero panic without drawing. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish accepting the first rejected draw, retrying a draw exactly on threshold, and miscounting a source panic. They also distinguish failing to validate a zero bound before pulling the source.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `e93958014a5003758a666920bec31fa3a5efaa76d113f64c3969d5ecbe6b297f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52f519246306b2e3e986785a5f5eca9bccd9170703ed9f7c5103c6a592b76b0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `046a74b41f7181b69be4740c0219ab7f65a044a488c742126f70d5c6b46e43d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aa9b7a7060dd905244ec589e47d2f931990a72f6a09fb6331ef1ab530238370`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b946961161eb1ba2ce3508eab5f6254d4ef4555c2ec16b51b36c1e17ef090253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a779b80e5843778d90868f99463825d662639752060f0fe7320c4ccfcc6aeba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c6d9e4d7157b2a810fe1da67553acceb6f81a359c103ee2056a023d6ee31c4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a728cd79d9866a9aeace182acaab10e30d8b372ef948bc63ac307f718aed14a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f78cc23a218d09ccd2b79e20ad41eb38e18393f072bef16f665ca5fbb5f043b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46a4b0cf68dc59b0cb325f25eadb86387efb74463077b2e29333bfcab791c23e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f1887fd234471d2ed5736715941efa879c8db98ca643784d5247510cf040ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b4d11fbbedb72f92066238ec614bc18df0d7adf58e6c4e546186f82a58e5f53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffdd94192c8c9d979f74c6502c95dcf47aa62b53b66e83baed43c5b536d2f2b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04386d0054369b4d48c8af56cf1faed4813696ae6e0e688f6a68a8757e2655dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a290c508c685a8dcf4e6e89b4c8fb148f7415367ea62affc660ea1df53b9c11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e82627bb563eb76db625a6df37ae266bf5c62c30fdc695882e7e5f3058cc812d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1de2027dc73faa070b5a355d54001faa1581131b43360776ac9160e4edb3a876`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a632bc3f7097ed2afc182a7129d27dbc03a09e55e11ac1ce5bbcf8a5e9587b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3f93243c58f1496327bed17eb2562c810ab8b0db1e429109e74e6eadfb1ad42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ac6ca6759294b3ac6001760b3199fededda35e57d14974ac388829c3d192e47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4055f10bdba29f363442d1f9bd2616a7e5c336fc76fb20226b8d389a924df02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `576526167a1cb44e56e4830a9af5997eb65a075e8a8c90ff46642ffa36e0fad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93506a9a527a2cf4f20795c30a0613847f0303511d06df0b2f1e1976e537faf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfad5bf50ea44be272c8fdc5e9128cd9b491b6bb9052d6c39ac379e36153e2af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef933d5190e321f60f507f058dbc097cd24acb3c9150be1b890f80a786cba76d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e3636b797ec55465189d8657fcce0f146f9307112f019adc16795bd7adf252d`.

Signed zero and negative bounds introduced by native 32-bit conversion panic before any pull. Positive inputs retain the exact retry and scale behavior. Pinned Go, Lean and an independent big-integer oracle agreed on 61,536 author cases per native instantiation at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../difftest/math/rand/v2/bounded/check.go)

Eight independent native and Lean fixtures passed. The shared control rejects skipping rejection, rejecting at equality, undercounting the exhausting draw, and treating checked zero as a valid one-draw bound. The review used native 64-bit Go. [Reviewer control](../../../../difftest/math/rand/v2/bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
