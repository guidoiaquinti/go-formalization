# Independent review of `math/big.basicMul`

**Verdict: FAITHFUL**

Reviewed author commit `e0a26e9` against pinned Go 1.27.0. The raw window is cleared before multiplying, including the high words that end up outside the normalized product. Native replay checks that its spare backing and separate operands remain untouched. The corresponding theorem passed the scoped kernel audit.

The focused replay passed 60,390 native and Lean rows, from 390 fixed and 60,000 generated rows with seeds 17, 2718 and 65537 on darwin/arm64. Seven independent word-window fixtures reject nine incorrect observations. They exercise exact carry, old backing, detachment and lengths 12, 40 and 80. The scope uses normalized operands up to 82 native words. Stack scratch, shifted overlap and Karatsuba's intermediate state remain outside scope.

Run the [reviewer control](../../../../difftest/math/big/nat-mul/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-mul/review`.
Evidence SHA-256: `e6bab51ec2b2205baf92a3efc755c7099634e2c28e3976e5ccee97d8cf210459`

I independently replayed 390 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `95ecb20a0836a0ceb6fda0756be371ae24aee4c23c37e70e9d42959cb5c731e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61cc8c4fdff33cde5b25462b785640f21dcbb5d9125d6872f7f67873c8948317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7070c4802233702fe7af13df3fc844cc43388dcc3f89a08492f93d50c6fa905`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f57c8cbda071224ed21ff5ad4d282c44983f91c63564f394ea249a24cbe76b55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89b97a17d64260fa78e547d074b24cf1cf6939c45b3a91ffa6acf51e83604783`.
