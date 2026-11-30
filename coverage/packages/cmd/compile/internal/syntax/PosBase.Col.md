# Independent review of `cmd/compile/internal/syntax.PosBase.Col`

**Verdict: FAITHFUL**

Evidence SHA-256: `0fa1e3259568324a494c3c10ec58d06be3ddcfe886c9a9d03a19ba1a191dba27`

## Independent review, 2026-11-28

The getter widens the stored uint32 column or produces zero for nil. Returning zero unconditionally fails three literal cases.

The pinned same-package Go overlay, independent position oracle and Lean matched 1,800 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. The four reviewer fixtures passed.

The preceding digest was `4a53a7fbf54efc2394ca82a263d9412fd98bca58b57c3de096971e060954e40a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74c27f338874c7125c0fd1c5a05028c15739992538688f4bbbc962285f16b85a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12b2aeb588f2f977e399cc805b59d8201c20db9e5b43f1fa8fa3bb035b9acbdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17113f376821bd6dbd1fd8a8926e8b1b8def9b7c88ea52b639a80ad6c98a2b23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11ef87bc1f998038d43b9079c0776b9188a80177922f4d1d4c9e77dc0f3d2585`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `420bdb2b7d060d769ef3a5fb96845e59c4a896d33367d29832c3d2cff8853438`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dd31d67fd551366830ecb93ba6d632c6b6bd2a14fb994526f5737ad596cc054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f64ec080bddb6c4826d5017ad795eae3fad9d12e9503051113b9db7b7acbfee6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a76b82033552e73907c225fb99b6966c8a3401fd4716104247dfce9607c09f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `255954fcc8158f9d91329c561022988c5b39a2352c44e44085c504a589dd9f04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c7f6e19a232623b5d11b23016a5d984ecacb5f981a172274bbea221f7e84853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaf511492a2691889c3a4fc45f027e511b54fa872ff9182c732dc5d85eff986e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1996722b1349f15fff56aa76e6d4b19f3ea9260c90ed48f55129d6e668a26e19`.

Returns the stored column or zero for nil. I checked native position saturation, self-referential file bases, nil defaults, and immediate directive anchors. Display uses relative coordinates and adds the absolute bracket when the rendered fields differ. Comparison uses relative filename and the stored physical line and column, so bases with distinct identities can compare equal.

Pinned Go 1.27.0 and compiled Lean agree on 1,800 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise the saturation edge, nil and self-rooted bases, nested directive identities, physical column ordering, and the UTF-8 rendering witness. The reviewer checks reject a changed result for each declaration. The claim covers the declared ordinary in-memory position profiles and coordinates at or after their anchors. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/position-display/review
```

Evidence SHA-256: `Evidence SHA-256: `e6b70480d0b961e730baaf96d7c622255c5436954cc0610916210bd672d468db``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
