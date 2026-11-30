# Independent review of `math/big.Rat.Quo`

**Verdict: FAITHFUL**

Reviewed author tip `09487a4` against Go 1.27.0 `src/math/big/rat.go`. Checks the divisor numerator before mutation, divides with normalized sign and denominator, and returns the receiver. The zero divisor fixture uses an aliased uninitialized destination and rejects initializing it before panicking.

Pinned Go, the independent Euclidean-reduction oracle and Lean matched 600 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal rows passed. Together they rejected nine mutations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-arithmetic/review` after building `godiff-big-rat-arithmetic`.

Scope covers canonical nonnil rationals, including uninitialized zero and receiver/operand aliasing. Native checks result pointer identity, distinct operands, denominator initialization and the preflight division-by-zero panic. Limb and allocator implementation details are abstracted.

Evidence SHA-256: `8bf37d7e6f1bb1c58822d3ebf18f852feee82dc5e4100ab59e75ad561f7b75d8`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d57dfef1b28fe6c9d55bce1cc4f84313a6bdef7ce93a525a1776adfb84676177`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fa9f2610304e1ba80421cbdbcb8adeca2c14ea45bd179a41fe21e1b6b453e554`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d888c5f74767d89a5bd56978b86b371fee78531d83cfac0d00b2b02cb7c930a6`.

I independently replayed 600 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `04c2704125c8cd7c2ec8258b51d13137a28fae2180561364b4cfee078b3e2e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6a0e062a2fda2fbce2e6a3e5ad8a3fbc71a45e4b8f1d2d8edb061f461cee21c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81bf3596452f02a59295b9015b17ee29eed79e549a7bd2984c98b0569b555bd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0d08842ab7cf4b5216353fed77a606d1dcae4428620bfded18b700f8caf94a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9653c00173178a77d99483aec49c5d8fb026ef84e40493229ff2070b0dbff316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d755c714d783f886363c54139117f7fa70d5e5370fe7e9fd7af2511ccbd9d075`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e640ad8f2276d246c0a89c3faccfbcb37cbcc18c6e8ed7962bdc95a61bb5d0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94e0cbc628734b4ed5efc27a218692904122b0d163c145416d3f49e04d253087`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74e671f3ddad9f4de8e46e5fa8a51149a951e7eb0de6a527ac28cadcacf9b38e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac4407098e2aaeeb129b29d7fa7b9403910702165ce86606666613dd52cd05b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48f3c9fbae3864787a863b630be634361a3e4c33b40771e0cdb0d8f44e1bf6de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83808e714418c9f5bcfdf86f43da0c1f00886cf482557788c03be848663be5b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf16bb5ea2e9a011e756b63d82fd84c80873188fbd78c902bf144c5b4f98fc7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e52dfc4a8e3fdfe420f4f48f8ca842ff802f3e944235f6d61a49eec4cbce8e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5b7ef8b0f3fd72573a8d27e5df84bfacf323ab29c46ded2a7a6706ad52da545`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fc74b6686d0341e5b14fbbff3a246bd5f25c4b747928db0706ce020b79060e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f8569e2af2f14bd00690755659d38b48d20d09fe31b87f5f54081f94be89f79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a057f102bac0a9f49802e65f41aa665c7413908bb56f73f5bee53f573a757507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fa7099b657eba5beac246c044a5250c99f05758b6a5e4577c1822c77d88e3e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f09d206f7c00948664ebd7c956ca219a5bb4ce93798374bc7e9dbf53eaf1b71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1a3ebaad12bae58ca1a05b171f79de58094143587b82b865ac857dfcd730f58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d1ef45b3087762c7881ac8af67036ae151ca7080fb7770d89d85069b1d846d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67012adb1a24f75d4b6ccf2d88e49623e03f98d910a99214f2301ee253d33481`.
