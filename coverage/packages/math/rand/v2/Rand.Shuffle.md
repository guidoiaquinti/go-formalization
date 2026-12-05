# Independent review of `math/rand/v2.Rand.Shuffle`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Shuffle.lean) · [Comparison](../../../../../difftest/math/rand/v2/shuffle/check.go)

Evidence SHA-256: `86e71b1171724c45efc1cefa10b6b81c69ce045bd9e3f329dc2afbbe4e0eaa45`

## Independent review, 2026-11-28

Go checks a negative size before drawing, visits indices in descending order, draws within each index-plus-one bound, and invokes the swap after that draw. Lean preserves the exact prefix and pull count on finite scripted failures, and proves zero work for size zero. The 5,760 fixed cases and 60,000 samples check callbacks and count. The controls reject changing visit order, ignoring an interrupted callback and checking a nil callback before the draw.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `cd59090c212fb45883f22f23c96c3baee0484cec5737204acbe1674c500debaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e13570c2cecb46455d237b18a3ff17b74cce87789888b634f3b675428ced9834`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18b5c9746ad5c94bfadc605d93bde821bbdd97ef7d15ecab200fec179b8f0c4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e049fb9b3a2c986d67b9a9baf106c02cb3d9415cd2f716bbfa0ca9fe7022d91a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c7f35eec6a113445a1241a2f6c37c26574b5c31d47e9a4103d1b3109fea953b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5a8f0ebf085c906ae45afb0149a73d28240050fafa173a70b38b190fd5ea4ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec5fe03aaef0ba2070f01dd934a530caea33c1b135685995d96ce1a738468180`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00349e938f0d69a6b7f703c61f218dc72b468232b51ce06e44fbfe104c8b65e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76eb2e746cdb8d1710463f0c6e3a001bab370a43bba72983d95210e7ea2457a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bf50e07593a4ecc5095c7060590608bdf5d77341e36107e1489669fdcd52a9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `406134934da4c82763cedc2981182733c9f779e24b8960fafc605f82fb94c2b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4851f0c4ad410a5c8e7fbf6a463fce44ff93510c831c6dfb997d0a670898823e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8ea052b69fa984a6fc2b62920e1d2c17714f32d740828cd6f477f7b6e9496e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `858801013c3ca27ca5c74560c31df3ca0a63836f2aaf9b3adcefc840ab528251`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da92be40ba1e886b07deda25a26babd366cbbf77147a9a991d015be7d3974cbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8784b51325d8cc2b810848512f155a20083a9e442ce28dbbf026b20bab4e985a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `636a0ce2971b1a33c97128298d7e290c5fc11e9ec3f585b0b5080e53196c083e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f01bec52468ef4a9c679d4a721d79a12dd682b6c9057c85a36e49c74da1fad2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a171d6cbfaefcb4ffc9781d962aca5cdc81b0cf48076e04cf603dc77a8a0ce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `093c820a06337544877f2da0b424721c2fc581e6465705b5d9cfffde15d109a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `024cbc1f91c677b7dfe703ef714b60378a372a30d8fb93009d88f11feca45687`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f140ac62e0e6c0a6119ec752a33d7f11532ea572fc0de6de03e29b60dc7e14ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26a1a8f7849d4faeb2c802bfe313b66c8e7234bd2405a3a1fcc7e49da0def893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `571a6041656184a8d07f43e40af0c92236ab8acfe5d9046a3c62657a7aebfa1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f180f6e63da1b48f98540e8fb0f25f0f3d9e631ba4949624970b8ec4c06d40eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `546c25534dc78cc38a9329ba607a7b7651673fccb29c72a7c65ffcf4d99a48e6`.

Visits indices from n−1 down to one, retaining each prior invocation and consuming rejected words before invoking the next swap. The callback panic retains its exact payload and attempted arguments, stops further draws, and occurs after any source rejection retries. A nil callback is unused for zero and one elements and can only panic after drawing for a larger input. All 65,760 author cases passed, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/Shuffle.lean) · [Comparison](../../../../difftest/math/rand/v2/shuffle/check.go)

Eight independent native and Lean cases passed, with six altered observations rejected. The fixed bound-three draw rejects an initial zero and accepts a low product exactly at the rejection threshold. The scope uses feasible native lengths and deterministic sources and callbacks. [Reviewer control](../../../../difftest/math/rand/v2/shuffle/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
