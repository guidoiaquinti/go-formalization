# Independent review of `math/big.nat.mul`

**Verdict: FAITHFUL**

Reviewed author commit `e0a26e9` against pinned Go 1.27.0. A zero operand leaves the backing intact. Multiplication by one word can reuse the destination, while the multiword path detaches even when a same-start destination has sufficient capacity. The corresponding theorem passed the scoped kernel audit.

The focused replay passed 60,390 native and Lean rows, from 390 fixed and 60,000 generated rows with seeds 17, 2718 and 65537 on darwin/arm64. Seven independent word-window fixtures reject nine incorrect observations. They exercise exact carry, old backing, detachment and lengths 12, 40 and 80. The scope uses normalized operands up to 82 native words. Stack scratch, shifted overlap and Karatsuba's intermediate state remain outside scope.

Run the [reviewer control](../../../../difftest/math/big/nat-mul/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-mul/review`.
Evidence SHA-256: `ef692f0781525c6b5b816ca950340b2718a258ac0d8e23904408466b57126450`

I independently replayed 390 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `df779e75563ed40bae6178bbe860e3403acd36215326eb7c8fffc78583c80aad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca5d0db1c076aba964e3def2aa44bf91cdf22cf9c8c0ddb0aeb1f789c4e67754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01ceda5bf0c0279bd6feb8ed3b5d2bdfdcd6145ca8768d73d7584b756bd5d751`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd855ccb2a92c977fcb250bb1a0fe0a1d96b5658ec4167fa74e714b196480f9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92d7d8bab871af4c5a5dd0456192b01662aeeb8ef4c1a6cd5f79cc625c658693`.
