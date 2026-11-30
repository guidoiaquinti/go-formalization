# Independent review of `math/big.Rat.Abs`

**Verdict: FAITHFUL**

Reviewed author tip `09487a4` against Go 1.27.0 `src/math/big/rat.go`. Copies the rational, clears the numerator sign and initializes the effective denominator if needed.

Pinned Go, the independent Euclidean-reduction oracle and Lean matched 600 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal rows passed. Together they rejected nine mutations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-arithmetic/review` after building `godiff-big-rat-arithmetic`.

Scope covers canonical nonnil rationals, including uninitialized zero and receiver/operand aliasing. Native checks result pointer identity, distinct operands, denominator initialization and the preflight division-by-zero panic. Limb and allocator implementation details are abstracted.

Evidence SHA-256: `8289a9cc21f236395e9348ca09ced96ac6e58cf0a50ced2e2622607557f43430`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1cbbe7ca9fbb1ce5b9b812ab2c3402db1e81e1dfbee70f2eb2151536f728e035`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `dcc11f84670c2058262ad03aff3b04f96e26117a7004075136ba1ed553108f81`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fa613fa1740abf1fb2c75f6b92827fc3d869b06a20e7453abe047b578378a21a`.

I independently replayed 600 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `52f2edf5ba40cd98c6ab69cd7c4760d8cfbb770ed993b64a05ee8758ac4bdf5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93ecef2469ea9d2e431ccea4ce27e66a79491cd1493492921804240cef4104f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f1e41594adfd0890efea9c618d401edf2fd47c8f1d2e3d8460141e1be2f722d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1037abe806b41b4a36b3aec62f329d9bf99765c7cceb3d66d7c0fd85a6475ae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b5d3c53e19cb749d5deb416833cd34eb6cc739aae545377d15f84cc9ec55394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04ace97f3a02e8895a3a15b39e80e76b66eafeef058254b59084fbfb2ee1211f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ece15b368e03a220c1f71af1614fd4894c0fdf2b681c2340998c3714353ace5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a60f7b85dc3c23e1fbc6d63862bb943b17fb18e170cd4205d626a50ccd03d75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e091c20ed75de529b1ff1048c2322d29a1a25019acbac2dfc6f49fefea1a8e52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c1af31ab6b4f34ca4d0f00363fd4642ec0281eed48c4a26aa6cbe88eb160ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3c4027c821f4b5d6a16d1185a39b76fda8fc9f3ac7b2a618b8dbf367eee0cdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e890da96c10e78bd916a4d1b491ed252bbb52effbcda8d68c2535667038ee09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f2075a4f0570c119b3374e63fc3e3c83183a1df4e17feeee25d4e4e0419b35c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ae8c13510ed473036aa63341c576f7c5a0ac26d96ad09b6b3bce3989923a5e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f110c4f38a6b520f15fcee44c877785c24fde6353be6f85d1add5ebde23a037`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3084dfd14319136d14745ff1dc1d7604eb2c26e05d8c08594567dd7661fc426`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b54c2f3edf90dd7836a06dec2f00f616462e5ff915735fcc2ea2ee8642c9902d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0262973b7a98a29742b49acf54f7c37bf2ba50a6bd8a1cbfafbb920e4000eb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1e4bfbd47d3c8b9a1f320fa19e1910ef42d5bb26b81739d314aac44f46f0c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8635b7f5d2e59ec69b1c721ae45edae4726f5110ed13df85778d4a7ede784ced`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bba87edfc62b5111c7594706bbddebf27389b4b9ce76e5d647dc7f85379fcef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcb358645ebf564395cb1e3a35cade72d0d1d853518392b7a858e2b54eef3a26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40f6125dd04811e9669fba912439c620eafd956931d628d0cb73348e81edf063`.
