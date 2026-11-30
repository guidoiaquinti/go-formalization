# Independent review of `math/big.nat.mulAddWW`

**Verdict: FAITHFUL**

Reviewed author commit `e0a26e9` against pinned Go 1.27.0. The scalar-zero branch stores only the incoming carry, preserving spare backing. The nonzero branch adds a carry word before reducing the visible length. The corresponding theorem passed the scoped kernel audit.

The focused replay passed 60,390 native and Lean rows, from 390 fixed and 60,000 generated rows with seeds 17, 2718 and 65537 on darwin/arm64. Seven independent word-window fixtures reject nine incorrect observations. They exercise exact carry, old backing, detachment and lengths 12, 40 and 80. The scope uses normalized operands up to 82 native words. Stack scratch, shifted overlap and Karatsuba's intermediate state remain outside scope.

Run the [reviewer control](../../../../difftest/math/big/nat-mul/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-mul/review`.
Evidence SHA-256: `cf2f3d98b8d2427c445fc290acbfddeef2104441f694f7dc599ce07e22c35189`

I independently replayed 390 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `9a3011e4c9ec4431ddf819bed639449695280a5816a4487626e4bfe2dc72f9d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98586c417fafbd101e40021c2452835fe6f4146043d7e85f45d074538ccf42e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d57215072065dc42f6981bd18a72af3d46990d5bf9baab39979bccd315eb55b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ca369a69ead9c622c6202283aa066e27d59b8e55305dfacb96f6a2cb69d46e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2186e8a7481781f2c67e677c644bd70c62124ef208b4d07c0b74043f68737cff`.
