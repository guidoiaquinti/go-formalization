# Independent review of `net/netip.AddrPort.MarshalBinary`

**Verdict: FAITHFUL**

Evidence SHA-256: `706deac604fe40d7e560959e6b2a414af757a0ab5c597e74fcaba63423fdf654`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ea0c295f56afe5d3d8058447c81b0402580f6bff79dcc1fce19d07c4cce2457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01b91073c7ddaa6eb6c4a9a3347e38ba3d15887458060362d56488bdb8595436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `786dbd62f2ec3fa88fd2b3e8d872099dacb3544ae9c821b25c021dc4f32993fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b83535b4da601077185f6e09eb751a44f5f6d4bc4f46fb3badc3ee08cee5ae7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59061903ccd72db1867d2be792f7a1fbb1af55ef1ae8857fd8c1cee326ba3c75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b246d49cd9b9f34970146aaefe563086203f96be843bbd15339058610c1a0737`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a5446c9c3d023d47edc2fe78eec3ed28b0763fc7532bc11b79be26f564d6268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f69d1a0f8af6528c498a146beb25eb8ba0017343ccac7bf5c7a085f58770f919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb127b5c666ae85bb48df459dff0beec8c3a93387d6a12688a15ebec3c7f69ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7977a30677695746182c2477c56994e43e6d34b984f72c7a2dc40a50daebf9f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69d2e352f4e0c8e6898bc2716036acdf5ec3652619e1140adbbfd1032ea43a44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de6e71201460c32b9ed47d7e533404ba02c2444423133ae3e189af2d87f5a692`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6751a25489735549cff27d8782783ba5f3b3e8dc246ff24cff069dc23beaea43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e997fed97e79eda88e07d67d004c45e62584018c1de24a7cce6be7534450ca26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cb9e40922398269b6adca8668c2d42c3f3f10d824034437a2b467106fb70441`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c60ca6ad877a502431fbfe5ae908f4a4fcd41d8d84d8e15189e7404de06b97e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `588493b9c79891b4128202b2b3b0c66ef847349ef6afd03fed9f03a678b676b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c985ab0ab1787f99a732907c8ac4fad6ed8165c9cb6ac5e4a9e6c199d96ade68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `835c9310997cbe6f6947c16bb12a37241fd2c25da3d2d404bdfb6cfe293dac09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa24da848a0113340a93cc0930f6ca5211d62e3f0a5c6d7b1db9df5e332c7ce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b29ad7c3836126d5eb8a4695d7960d7d0333ba851b87aa9fcb07f8ade0832c48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `152c5d8ace84421899556607b115a966a5958af53b0898094454a51a12cf6805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7d43ad1c8ab088e1179fd06dc9817202b618372a8ab57faa3a4493ef20eed1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e118001538e70f2d622649fd5b7fc882b6ecef307e51dc1b3644d2736617c2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ae1e1ce0f3435c4a24a01add0203b14c0447691808f01abaeeacb98ea45320f`.

I checked evidence commit `b9ade71` against Go 1.27.0 `net/netip/netip.go`. The port follows the encoded address as a little-endian uint16. The 0x1234 fixture must end in bytes 52,18 and rejects writing the reversed order.

I ran `go run ./difftest/net/netip/binary-codec` on darwin/arm64 and reproduced 2,502 boundaries and 20,000 cases each for seeds 17, 2718, and 65537 against pinned native Go, the native oracle, and compiled Lean. Three independent literal rows also passed each declaration with `go run ./difftest/net/netip/binary-codec/review`. They distinguish staged append writes, size and exact wire bytes, little-endian tails, zone ownership, invalid prefix widths, and atomic decode failures. The scope covers reachable address states, nonnil decode receivers, valid append geometry, and disjoint source and destination. Exact growth capacity and resource-dependent allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/binary-codec/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source reserves address size plus two, then delegates to the little-endian append. Reversing the port bytes failed the literal control. The differential replay agreed on 2,502 fixed cases and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `c82f3d887a0dec54683ab13ab69ea198b5c51b1e265c180643d5e251edbb2e38`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
