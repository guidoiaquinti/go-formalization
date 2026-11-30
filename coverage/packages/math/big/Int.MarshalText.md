# Independent review of `math/big.Int.MarshalText`

**Verdict: FAITHFUL**

Evidence SHA-256: `d1d474133eee2f6cd4769e68090ceb6bf2e5fc4bf9042e66cea50c0ad511e563`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `76666ee8a2d0c8289fbedc915bb1b241dba4467fb583be983b93a8cef95629ef`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `16ffaffed4e7613c4c12d219537c239625ed77f49066ac5e1843474ede482da8`.

I independently replayed 3,168 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `abd93e3ffc2635c7190904b364a2840b7dd7adcf89312f064ba4a9d3d8c130d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00dfc146e8260cf6447f89b1599e2fc487fbe94bd99876bd01aad6b18a11e3d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70e49380964abc73562c677ea97ed454643d9f4805d12911a7abab41df515640`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f18033a8870bd9a010b8c4ae43f4f1b24155e67a3e3a83f5c42f44f631cbdb89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7413b9cc9bf9bf3e035876d596397695927560df1c14ba3bec1338a2a0743cbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c2c7b51ab772dd3e54aca910c34617c3bc1d2957ceb0706a906496e260820db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9012582fdcd190412acbdbc1a1e1db0b979efb220b39e6e7cda116d26016965b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbb63e09cf2bf1af340e380f897d621098b86a7ddcdfeb0ccd3ab7f8a27127d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f59498ec170cb5c8512f600dde38e1812f7fc0c727bd015f5b57f914b4a916f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f42f36d08390eaf421803af17d3211be43854ee44737570c9b95f3347d2244f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7e2368011e91be1269ad86887b662d49b3fd63a5193fff67b40a1e5f367f98f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a442457752a286b6ffd0c4ddbc107dbfd54e87262df5f923a2c1b12ced0fbd7b`.

Returns the decimal representation or nil marker with a nil error. I checked the digit order and sign, radix validation before zero conversion, and the different nil paths of text and JSON. Append methods retain arbitrary prefix bytes, and native checks verify backing reuse when capacity is sufficient and spare-tail preservation.

Pinned Go 1.27.0 and compiled Lean agree on 3,168 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise radix 37 and 62 uppercase digits, negative text versus unsigned magnitude, invalid radix on zero and nil, JSON null versus literal nil text, and raw prefixes with and without enough capacity. The reviewer checks reject a changed result for each declaration. The claim covers canonical bounded integer values and the registered valid and invalid base range. Allocation growth policy remains outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-text/review
```

Evidence SHA-256: `Evidence SHA-256: `eb777f4dab6f661e884b4ea6e578d4921dd69f45adf25152b86c878963d44975``
