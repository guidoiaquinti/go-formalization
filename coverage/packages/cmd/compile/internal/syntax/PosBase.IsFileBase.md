# Independent review of `cmd/compile/internal/syntax.PosBase.IsFileBase`

**Verdict: FAITHFUL**

Evidence SHA-256: `ff17cc96ee94e6b954db8ce29f395b7dd24aba67faf6cb01870a6a8f22192566`

## Independent review, 2026-11-28

The predicate checks base identity against the anchor base after its nil guard. Returning false for every base fails the file-root fixture.

The pinned same-package Go overlay, independent position oracle and Lean matched 1,800 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. The four reviewer fixtures passed.

The preceding digest was `26c479b35502106b77c65b0f34d4e5f52548a191416e4d80362ef08a088149ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `673cd48a59f41deda9be8bed5f081e93b78323d89c4b555f54459db4adafad3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `846fb25767482ea30804d9849cdd807b0011f0fb576056c86754e718717382b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d218c15cd7b8a0dea5bb5bc7872aa5b6f325b055f5ad827600bb0cc6e2e8f2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91c4289fa378ce3c79e65168002ed1cb5b6db7dcae187fa630b382adc4e3e638`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38cd84e7508bf582950e34d0a0ba33bbda8e9e550176dc1494a9431a53292950`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5d55bbe9ad1dfcf9c244049dae9dd2e3b57c25354613d5e5cb6fe6eaa2f48c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf51eec270f733a8aa6531ef390f3cfb354d0cb73fce8449809e9ecbe7934ffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2126a78d00110e9699c374cd60869a5d29191344fe50ecf001d36952dd6e537`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28f48359cb2db26eae2fce7edc626dd984729570be632a003f0f1a1c06cc0991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84dadec96346a6b2f6b46855cb779d1c0cc2679d941c3ffa349b9f9785e8eeed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e68a78c9d6278647527809e096d022c4c8f3b367b8c074a055e081700b5c027`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2a60291dc5dbca5bc2912aaf79d6485668ac84bfbca9841d0fb6188d8e52f65`.

Returns true for the self-rooted base and false on nil or directive bases. I checked native position saturation, self-referential file bases, nil defaults, and immediate directive anchors. Display uses relative coordinates and adds the absolute bracket when the rendered fields differ. Comparison uses relative filename and the stored physical line and column, so bases with distinct identities can compare equal.

Pinned Go 1.27.0 and compiled Lean agree on 1,800 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise the saturation edge, nil and self-rooted bases, nested directive identities, physical column ordering, and the UTF-8 rendering witness. The reviewer checks reject a changed result for each declaration. The claim covers the declared ordinary in-memory position profiles and coordinates at or after their anchors. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/position-display/review
```

Evidence SHA-256: `Evidence SHA-256: `7a631a54756506785f70aa331a3942c61043ff4c1ba380becc034699807d84b4``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
