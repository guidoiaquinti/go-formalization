# Independent review of `math/big.Rat.Sub`

**Verdict: FAITHFUL**

Reviewed author tip `09487a4` against Go 1.27.0 `src/math/big/rat.go`. Subtracts cross-scaled numerators and reduces, including cancellation to initialized zero.

Pinned Go, the independent Euclidean-reduction oracle and Lean matched 600 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal rows passed. Together they rejected nine mutations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-arithmetic/review` after building `godiff-big-rat-arithmetic`.

Scope covers canonical nonnil rationals, including uninitialized zero and receiver/operand aliasing. Native checks result pointer identity, distinct operands, denominator initialization and the preflight division-by-zero panic. Limb and allocator implementation details are abstracted.

Evidence SHA-256: `f84e8a691af6ff9f02cf3e2093fe81ffdd75ff579ba498ac5c16c4f1a60e1459`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `31ad44bcf6f5293b575a670a4cd658dcbd51c50b5080eb496ab7a76659a855a4`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bd046e0b2babdc6983a8f784784e4f980ff1127ae99ba2d79e1acf9bb6693b19`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ef783401dc89ae0743e40bf916d7a606d142d364e572e9e84c421f590879b123`.

I independently replayed 600 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `161a76a8735c8462cc55a4ea90524f2a166bb87b021cc6fb3da94681d6347ec4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81def143c23c66549be319bc6d73a25577239fe2b2cf84a9970399f917812544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3fcf0f40283e71df001efd21f5ccac7187e69733c7308cc4f8de2f4f0c296e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54ff83fd3d0eb3db1e7557d596dfe7941a976ef004204da6ff7dfdd2b2ce97b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b06f0f3fe49798ecd561769ce238c928ebcfd8d9379d27dc5b2168e4b39dc750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e1a615af57891a4e9d7616aeb0f34be4c1822bd389ea3197b5af8395ed133a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cfef42edf1c185b08e74689d358e0cc0889f4c57614149bd04eb638c2c55119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b9db4819214a7ffdc9a83c024ec428f8220cc9f64434df0f8457e5e1414461c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e94df9f2d9d51f3e0df81e0b94ea0ea39020cdc1707aee21387ebcb0efdb66d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bd0b98c411fcd191e865739678395b2c1d93adf1627786caac5b5d754409325`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dd5480436199b4fdcec899c6e69a42124e6d0c2276a08eb191451df7d7cf836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `854349b62faae5dbebfa7913747e027cec998dee5ef3c6e1f5214e584da02698`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8957279c68f9e241017a15b6d4d074ebadd7713177f8c273003fd8c6fb6aa407`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a68cf8c2764d70957a0394dd96792eeb9eb6a922496720c6d8bf9ee8e825167`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f16f90adc9f6486fa53dc8966f121c1398ccd37c2820771f103ac27827d0e90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa4f6e7bbac18c5292cc227e8781f3b80780711a3014dc6b9c9dac77a1cdaeb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26e263d76fab519df30a8501544f36372502acb9eebd55a41ea9d9e73ce9b130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f5ffb2a1edcb4c969c4e1162ea83ac63ac445ae15a9811a65270b05c1f00b14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bbdb2d20094f703b4ad4992e143f740c20062e1c788d2ce1d47ba0a4d6c495e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceec4e85a606c81c7d3ff3d4bd3411b109ff54b87a2427f3f7ae4defda12fcd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abbbd0c645341c9dda2c5875e935f0d1c7eb6abcc928080640964fef6e75c5d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccbbad65f4120d3904286ceebf0a0b9c5cb414fa30e9f50aa66d1b45a6837988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `224f7e5ff963e9fa79805754031c05340d341f96c3ad8f79e5243fd346939cd4`.
