# Independent review of `math/big.Int.Sqrt`

**Verdict: FAITHFUL**

Reviewed author commit `b86aac4` against Go 1.27.0. The model captures the floor result or negative panic. Pinned fixtures verify receiver identity, unchanged negative receiver on panic, and preservation of the source when separate. They exercise alias and distinct receiver cases. The corresponding theorem passed the scoped kernel audit.

Pinned Go and Lean agreed on 2,112 fixed and 60,000 generated rows on darwin/arm64 using seeds 17, 2718 and 65537. Seven independent literal rows reject fourteen incorrect observations, exercising signed and unsigned endpoint boundaries, coefficient symmetry and limits, aliasing, panic and consecutive square thresholds. Word storage and allocation stay outside the value-model scope. Long nonzero range products, large reduced binomial arguments, roots beyond 256 bits and other native platforms were not tested.

Run the [reviewer control](../../../../difftest/math/big/int-combin/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-combin/review`.
Evidence SHA-256: `8bd4601934a771de4012a4fa381da9e53665f685780e51033e3c8dbe880c7077`

I independently replayed 2,112 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `201f3c1940adacf8699b31161fa13d6600c49cd90b4ddce0c2aeb13013e31954`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `488b544552554ad58ed61a2f1046054862861bfaca321722cc36eb8da3732840`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43919457c29fcecc50d5bcd81e379bc402db5401d1ed100b1770a1ee3d6f2482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d20a183631ea8492dca436f91bce24fc434de6a767919849fad1cfb580c6063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65ca8a34b1adb9b7a9a6be1917035caad491bc9607a2953b8910af2d4db1216e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91c7e4f3fd1d80503da97fa88da08da7fb7bb20fa2fa746d246ee7131c6121db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94eb200f92dded9f1447918b36ad592f4bf85b15ca92593c0d2ef9ba2ecc9709`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f804be1a88b7b407e65f8cadc07cdde2ea97752c8cf52044048629e777e4bfba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba3cd31bf3debb009b1b68685d15fb63d74e284ce3e32ddd0bd14a646b14de68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50a63ad75c5decb268bc6f552675e77cf60e82456816d49e9fe0a991672a9c49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6caf06334e0a3dff28e6834c68d68d76db72dc1155061b777f2037d7aa07e659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `185289fd9c3c5c3871a512d0aa64ae7ea6715e6396a095030d3f28fac6acbe6f`.
