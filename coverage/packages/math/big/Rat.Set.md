# Independent review of `math/big.Rat.Set`

**Verdict: FAITHFUL**

Reviewed author tip `09487a4` against Go 1.27.0 `src/math/big/rat.go`. Copies the exact numerator and denominator, and initializes denominator one for uninitialized zero even when the receiver is the operand. The author also checks independent component storage after source mutation.

Pinned Go, the independent Euclidean-reduction oracle and Lean matched 600 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal rows passed. Together they rejected nine mutations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-arithmetic/review` after building `godiff-big-rat-arithmetic`.

Scope covers canonical nonnil rationals, including uninitialized zero and receiver/operand aliasing. Native checks result pointer identity, distinct operands, denominator initialization and the preflight division-by-zero panic. Limb and allocator implementation details are abstracted.

Evidence SHA-256: `d3afc782f7c6d4f85ad270c4daceccca65012766fec55ca36c03c3957900a6a9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cf81f88f9ccdc31483e4689b9da74b0dbf31d176044f5162c9615aa7c6400257`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3c5c8f7aedd48e9d5be15de71b2aeeee03396c2f2bb86ab5d3b8630df8c56129`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1ec80ef48a1821067cbcac49d7aee23b44ae00203d47180559eec31c75df3ad8`.

I independently replayed 600 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `a0c86b27d5dc2e956319ac2b54371669acc875a810fd63342d84d3e0aa215122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bac44a02516aeba88a538ea94a7668d15f19fe0eef23bfb0afbb1ff45c9d48ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28b04aedf7a27245f81decfd1224e8befc5f5c398904012240f057c95f6b28c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6309584296062f4575e281569c2892251cf61a8c5d08d3ae1fb0cdac2b7a8ebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e26067476a437af797bd6edccf206ca52bf9270c13650359c12e5d25f95c1d54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0d18b08951dd55d30004bb82c7f5b7772a8404b0f5e70dad605855b56525d29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33cc6603b6dd87835689fbaf9ccbcb1d36c7cff90fd1a10758f5d93753f9c7ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1ecbb23611f4d81790d91ecb43d37ad133e33622907af5b61d225480f037383`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8ac1a04c61f95e53d8a487a3e0e7565d43a68f7ff8b27165c6b68d8ffd1545a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e742e739a2fd3ccf2cdb68c037e38a5541502378d06f5aafcc35ba8f5b3b368c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbea4777c8459806245ce430d17dde7ce08b8b604b59ec91280458ab32625c8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7170c40c05e00aeaa7e9627e97a0242dfd2e7d0ccf2d28f6410c92f97e4a142e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c0325763acfc43e3694c1622bd7e98dcb61fa4d4376fc8857ab6451b217ec8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01e88408eaf744eefa01625336cf7eec6377f5980c62c92cfa364ac4a922f932`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a8908fd5203be48ba6ef3ec0ee15d24a6115be5ca507399cd3de6227a6082a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c173b7fc1f298712d9380e180e1e877523cbd3fa12d23159047a4b9e94c41b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e76e975dcabad1bb9922b9dd1ca97ae9e3fbd4ede6b446e010353de9723aaee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28dcd5cff11c1ffdefa0ab250015acc43f4f95a850f89f05d8096b82aa193162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0307a8251fb292f53cb95555e7b9ddc6cf4237017f53a71381c5f1ee25d4abb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ad6779e69028286f8000d5989bc215d121193faddd0c556a1d9728a16e6bf88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `451817f70a2e7af5f417583392161e2e881e21055f928f3fa6c33205e893f002`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5fab4700648dd59426358310ce0f846d2d864dd555fc72ae7caa24ac8d5444a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7310c0d626cdd25e34ef33ed20256d06520e4c86f02f38c535450e533a783ebb`.
