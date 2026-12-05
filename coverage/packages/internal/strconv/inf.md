# Independent review of `internal/strconv.inf`

**Verdict: FAITHFUL**

Reviewed author commit `2606a78` against pinned Go 1.27.0. Zero and positive native ints produce positive infinity, while the minimum signed value produces negative infinity.

Pinned Go and Lean matched 2,880 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent cases rejected seven incorrect results. The check exercised the private Go functions through a same-package overlay, using noinline wrappers for the raw conversions.

Run the [reviewer control](../../../../difftest/internal/strconv/float-deps/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/strconv/float-deps/review`.

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Strconv/FloatDeps.lean) · [Comparison](../../../../difftest/internal/strconv/float-deps/check.go)

Evidence SHA-256: `d76072481449764d20bcedf158c0e8ac57b902271c5d753eb53e98eb1230d216`

## Independent review, 2026-11-28

The sign threshold includes zero on the positive side. The control observes the exact infinity word. The differential compared 2,880 fixed and 60,000 sampled rows. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `02188946751cbbde3348982c0c08d6ba4af503a5b69cf36325ea9ba70469346a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `078aa4648636422e5c2970967e08a52d4ee0a253bfd1b0b4090120e792cde031`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94aaf6d0c0764490e5b0c795a0662e112a180c67ea4418edd9fab383a1f21cd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `010899a358101554a083934f91120fd8478019c15635e6c6a27b14949e34e514`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `032c3a5c1653a6c2742daaea396e164e3283124cd652d219cc49eb9c7af60ec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfe63074ee8fdc1341c425bc7e1a811aa95ab1c3c65ba9f5a19d88130c711929`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b6793b16c17cb01a65d8006b3eab0b14953ad9e2172bf9eee154c3eed78a839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1723fb1bc95e39e6cde04b2c396fa3ec8910e1ec6413b5c002f77775a19c3930`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7b5a283e7b034041bb689063dd3291d9814090cf73b4184e1ee9f80aa33fee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d3a699289d7865f3e65c91b16e89e5d7e0ea456b3539912c35fe984c08d2126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9c2a825d689c90c7b4ea84ed27db1495fd92036c2d514abfaf1b396de7dd2be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b5db70ef742e2283ecd687f54ccd54f9c5233277f7ca3ad9d79e03a11919724`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bdb56eee6f00e61af36224daf5d837783d0d7e2834925d78bf0d59ef15d132c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56f4537ceb3134f9e0320c31a38ab0c2e260ac992e96b1102a716e35dd4a5279`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd630efa48c34648893e2b12127609c9fb4be318403c49be09936686c7b4e65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d406f02fae34248f55f54b1ef19f20588bf3996781ecadbb061a90011839814b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a7370bd5c735803566b7474de178fb2fa7416caae9c7c6954fe121cde5897af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `709df9f390efff54224e0e35cde47f4ed3d060273292c40524c7e91346dec15b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d599eb570bee928fa60814c26227b1da5b1a199a0ddd3da6ca3dd4239207011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55fa30197bffddb358a2763fdd39f022c28f6f5a308c4ab84b78bb9b255de61c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79e21b71beda2839c53d26789afd4d507d56d35e71fcb4f3ba8fa518ec7cbe87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `760c09b1049741bb857e9a0764a1aab867ef643c137e7690159de36e5ea1fadb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e85f486f1e03f94ddb77d5aeaf3aabca7a4ef81b8082cc9560e70a26ffc70128`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
