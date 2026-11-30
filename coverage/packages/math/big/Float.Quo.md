# Independent review of `math/big.Float.Quo`

**Verdict: FAITHFUL**

Reviewed author commit `d59bbe9` against pinned Go 1.27.0. The independent ties at positive and negative 5/4 distinguish all six rounding modes and signed accuracy. The native observer checks receiver aliasing, signed zero and infinity. Both typed ErrNaN cases expose a valid positive-zero receiver with inherited precision and exact accuracy. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 2,916 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Twelve independent literal fixtures reject eleven incorrect observations. The Lean quotient uses exact rational quantization and the native observers additionally verify aliasing, typed panic and receiver state.

Run the [reviewer control](../../../../difftest/math/big/float-quotient/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-quotient/review`.
Evidence SHA-256: `a2c1732979ab4016e4bdfa2a87693b31e7715b1ce3f93c322645b3e329a39aa9`

I independently replayed 2,916 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `f752f1bfe09b6be0d33df17812d0309269fc3a253b1b24baa183c54ea401aa0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6e4ebfa1fd7d7842f4571a4bd20e75bbc946c1848d3ee9ea58ab66a6b144984`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3868d897909eec063d94e953fee4b7fc70b3663add993f8a0eb85206603fc474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cebd91f1056294d73210468716c51cf9499913957976e9859463ce71a59c83d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09f276e069d2b7d7e21e1bc275cdab53eb002590155378f8edb1995cbc805fa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a90191f81e8d9b4590f8ef16d6f20a27e4458bf378f63d6d71d16511827afe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5501a7e2284da72c5a0a8604a4eda78e893df8c88ea1977a80b7847336a581fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4545932a15b2b14477faa33164911e4a5f823d72e6d9e35282822a80bc1212c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a710159137d3dbf353ed42a0f2d350cf16e1058a8f1c8837cb025a1c07e9e02b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a050bce6fd6de0d48d4fcab434956b8991f63c7ef1c9e7c68ffa6ad71c3377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2d83a68295f108d2c905dbdca6979f013609c5672ad902fc60d443956ad4601`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03dbe34aab225176dcf4cd493a2ace41edd85286ca4effa27914380740803cef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7e86c9bd7e490c0e849425aec87a12914b826c1216f8c2abbd10dbb912fcd38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57230fae994576017b8f419247d5d2e1f09a63dba0d5d0fdb84a00a6f2c4a6cd`.
