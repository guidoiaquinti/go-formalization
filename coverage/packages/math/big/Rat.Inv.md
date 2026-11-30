# Independent review of `math/big.Rat.Inv`

**Verdict: FAITHFUL**

Reviewed author tip `09487a4` against Go 1.27.0 `src/math/big/rat.go`. Checks the numerator before touching the destination, then swaps magnitude and denominator and retains sign. The zero fixture distinguishes an exact panic with unchanged destination.

Pinned Go, the independent Euclidean-reduction oracle and Lean matched 600 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal rows passed. Together they rejected nine mutations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-arithmetic/review` after building `godiff-big-rat-arithmetic`.

Scope covers canonical nonnil rationals, including uninitialized zero and receiver/operand aliasing. Native checks result pointer identity, distinct operands, denominator initialization and the preflight division-by-zero panic. Limb and allocator implementation details are abstracted.

Evidence SHA-256: `ada325b3a147688451095c3daf219b189dab55d7fba72178da8a67f37ebd1381`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4bdf72c2445680d0427eee4c5b877c40a14321be864a9a7a8a134db5febf988b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9f3698eefe5ae5b9419907c151222eb6218e95815f82a69ae83d043057960185`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2000ebc3595123bcd87763eb3058c89f9cbcc7c3b7fb408911da8f73c0897bd7`.

I independently replayed 600 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `83a6facd12bc007b1d72ed48c5066b00e2626c0d84c88134bd1acdd36831869a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6b82be7ceb7c9bce10589ead6be0b0cefddf507bd2a9e76c2692e4ee6c701ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cee60fe4fff5641deaff642d21726713b552744fdcfde7e7459c30238196adf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d940ee9be115a9ddfa50e055273dc7972932ad868002f0fb97b2067615d3a618`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7954fc95b2c99c6b0505862591bad61c2f7569bb8bd8db2712dc20f552f09e4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1109a203ffe6c71bcb4845cb0c025c009679a16e86bbf1c79d092f487949cd76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c8037b5fc25254a580231b81e396cad816a94d7cf54f73e35cd4151185bfa12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `862210397316ec312fbf92abfbe5fe04715d640549c79c10ff8e43df5082a1fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `053f99763bf210b68ad557d82c3d7ba12cff2c8ac7f959f39e974f24fff2ef03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e60a8f1adac570041c522041a026142b4528b4d296f67cecf14cfea29bda658`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a46ce87dc2b49329211564a56f9d2896929fc12935c16f00790b135ad1f694dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1c9cbf5bce6b3bcc90c631cafddcb4153b4350c27a7461b5c7d7fcc4e30143a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0531715e36c3c74a22d34bff137a6e2a0e10e2a306b30e950c6e64d96d95bba5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1dde7fd03c74b537d3c7c1d5168746adab53db8b57086a2f3bdd8ecc152cd6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f59802f9dc38a1af93270f8339f47220d2398bd6191155eef79587f69ab54a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccd2dbfd6389be02dcbb6606fee792e1a24829a06e173755dd7d5d22f54a11cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `631223ec075f5e2f73b6b1913bf3a71474a46d3387e37326234ef5e2a5e7f239`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55f7df6a6e717b1f0658d274bd2e94d3b1b23e4c5b4fcfbb52af1aa73336890d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb56f8a71a5ea17f60315c47717d19b36ab9db9e7cb0761421e1f109903254bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d5e27044bf5bbf1fd0189c7336f21bc24603612d1cdb1d66883615081d786e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c5e9a92b3acee0cd3ebca8ac29fceee04c814051eee8a28b84b424dbb02011f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `934e82daaa0a6fe4e0d4bc83fee94aa3bafc623277d0b22a4b73017cd753eb4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70e3d38916e4677fb919cc4fbc8d68512b88c9c1eac89b55cede2b5d35b92125`.
