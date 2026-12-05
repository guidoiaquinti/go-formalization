# Independent review of `math/rand/v2.Rand.uint32n`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/bounded/check.go)

Evidence SHA-256: `c289a2f3d0c2bb5081514b8dca52fc1738f906f2a6fee5e349a902245f417ca2`

## Independent review, 2026-11-28

Go uses a uint32 mask for a power-of-two bound. For other bounds, its two 32-bit partial products and add-with-carry yield the same 96-bit product as the Lean natural-number model, where the low 64 bits decide rejection. The direct overlay checks width truncation, including the private zero-bound behavior. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish accepting the first rejected draw, retrying a draw exactly on threshold, and miscounting a source panic.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `aa2c20287db868660aa509a139880748e0d688ee7013ad0663817e816fff6b8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c26018b96c326f666799364b45b32cdc690fe6b09f16e7fe5ff6c390b9e6baa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `559a98690e23456063750e2d74002830ca52b3c230b8c04a4ad3a84c6438dfce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a5a8b9613f8404d41d0195dc206a55cc127f955c9d432bf1b1e18298a0af0b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b2651dc5fe589e75c50cae3b8c775b2cf697ede2a41b0bc5c80527ee3f203f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1167555ac441b61bace91fb0f88ecdcd0917f246e1983f97823d391329849c54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81b324905d86c953e4db46c1768f180cee0ebf381c0321c9938dd5bb587cd2be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `282bf775195b86f3b909a10d1774c889ee1cc7e78c233f00cb5b738eb72a1420`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0135af5794ca9eaf6c7f1b4ef722a6b987e327810d4e5c197aecb1e00f924bcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `870080f6a5c8ee7f162dbae17b61f7c17a74a774d4122e0977c54c7f8d90d75a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6073db146c1b2826d5ada1fd535fb423eb1c11a382f6c27cf48e0aa7ef7a18ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f06b63bddac0eb393262d16ef1ffde8d00dfa2063570139c994b57d5fa1be1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a477f8f2d46f07b4b22286158d3b92cf77b7eef8b8658444cde8da04c269d1f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b8d035f670b55d07e8b76f4b941beb66680347651f89aa3bbdd1a20d8867ea6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fff95ffedf34d81468aa366dac62b27f3253ec14db5f44a575c5e84cc09647d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9731ffacdea8c3f0721784f3c909461d510dc49d4e3bb2bd5ea7b3d724d7213e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `974304668f1ab58a2b591606f959185182a75292c885312d79a422197a538a12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9874520f865e20959421bd7df0518b716459be01c046365f1afa0a875fc7bc3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f46bbeb368ed82e3b8fca52b3a81337f755b510b32b6572084fb2169405a40a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4b897fd622f9eab3aa1256623724671d6b2f92938b129ea154d55d166019d5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b974a5d8d01bac808f67db297fefab96f29768e015572f2159c04ea6b5cb22aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57d888056e78257b9103e09550bcbe242f60a7c415265a790cd98bc6728e5466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1d95d5694549a28dff0f2a4f80ac34dc5a4ce0bea44bae2291e002eaf835764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22d883f208dc60085d886e2219ca0d90e939875eb434a065cb23257616db04ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b07c1334b13c72026980299c757d5437239c07662e8bd2933059e4245cdf30fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01880dca42887a86f49716b3656aafe210409c949d369ecd6a093002f1dcb3f1`.

The private helper uses the low 32-bit mask at power-of-two bounds, including a wrapped mask at zero. Combining the two 32-bit products is equivalent to the full 64-bit numerator. The comparison uses an independent full-product oracle. Pinned Go, Lean and an independent big-integer oracle agreed on 61,536 author cases per native instantiation at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../difftest/math/rand/v2/bounded/check.go)

Eight independent native and Lean fixtures passed. The shared control rejects skipping rejection, rejecting at equality, undercounting the exhausting draw, and treating checked zero as a valid one-draw bound. The review used native 64-bit Go. [Reviewer control](../../../../difftest/math/rand/v2/bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
