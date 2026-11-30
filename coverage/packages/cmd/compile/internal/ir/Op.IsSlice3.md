# Independent review of `cmd/compile/internal/ir.Op.IsSlice3`

**Verdict: FAITHFUL**

Evidence SHA-256: `13ba261f3b6011950cc21706f0a94380774c2dff2a60a0705ce6ae418fe0c089`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4d1879951ba33cd372dfc81e3ee8ce0007282e3d7527c7159420018b38c76e65`.

I independently replayed 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `4f00e74d10dff85b0a6eb3e066dd896861b5a06c9597de5d96e0108997e4935d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ef49994da785d6ff38b008d49a977c584d47bdda7e998ce50d643b9ab2e30cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cdb02fc90a78e629ae18e584e41f924766f831e04b2360d0c16ad69c4f84ce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b992309c3a6eddf33775c2a9e04d8b91d61d81bcd195f38e6a407e9ad354154`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `572e19a796209026c8f051573b1e1c8562a16a4ca4ff8675f1daacf5239e3a5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42f07e661208bc8b51af893cd66432b90da03d83754af4f75388d0416969ecc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33772d3046c15f7740940c1d0e9e70dfa0409db2e807b099aea50e43c660ce20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93166acf28203fb63b812f083da19232c9147f98bf2d9477b2c9255284738db0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aada9e99e6d996e3ced1c827427bd209a77ea967267236ea28554c7a3a1bfed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `345fc4d18f4f9f916c93a2c5853d82b57fa3539e7c01140c6a9ad19876eb8390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4604d69951977be317335f6861de87fc71e36c6eb62451912ca0a4e2ecfc32f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3e6d59fce0cd7c7aac66d05a6f00cd605f56ddc468e7d0af487c40b451e6737`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c9d87cc4e1bf1fad21a0900dd6abb335062edc10e67e779b0e4816add059231`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88db012ef11aaabfc1b5bb04602f09139aca1cb6b28539f8dde6c2d608875806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f166d2a2e91b31aeb7e8b3960ccc7c1cffa67e62f19e715c69ef7f66403eeeb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b18ade4f09d6abac19d83c38945fcf2003ebb53ba88c15e2cef242ddb8bf6f2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d46cedeebc7ff71979376255bf62ae79e4d844835af902352ee5c9a90e164cc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76240f04ff2ea54114db4fcb85b47057bafdd80a01bc9956d93bd5c33098e6a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cd5a2acaef19c8712248ef816a6398edb271f90f35c25e9bacb3475bc5c5635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58bc97e2c3eae31929ecabda3ac3d0499d2b5ba4e7298d1099554bc5d032dff1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38a9ef32c6acda5ef4736d850e5e989dff5f07875112f49022858da7f003699f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `659818002f51ec85fb68e892f23bdd3f7eebd8da3b4df90436b83925248273bf`.

All five valid operation codes are checked. The two three-index forms return true and the three remaining supported forms return false.

I inspected Go 1.27.0's pinned compiler enum tables and functions and replayed `go run ./difftest/cmd/compile/ir-enums` on darwin/arm64. Pinned Go and Lean agreed on all 4,096 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/ir-enums/review` checks 11 fixed cases and rejects seven output mutants across the batch. The scope is ordinary operation and class metadata, valid Unicode scalar verbs, and valid slicing-operation codes for IsSlice3.
