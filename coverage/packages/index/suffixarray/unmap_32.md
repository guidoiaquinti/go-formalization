# Independent review of `index/suffixarray.unmap_32`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general proof gives the exact prefix lookup, text-ordered tail mapping, and unchanged intervening and spare cells. The disjoint layout follows from spacing of the classified LMS positions. Replacing the inverse lookup with the original compact ID failed the general proof. The comparison passed 69,841 cases per declaration using seeds 17, 2718, and 65537.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Nonnegative signed 32-bit symbols and suffix storage. Length-matched text and logical suffix workspace with representable values and additional preserved spare cells. Unmap takes the actual LMS count and a valid compact permutation. Malformed internal states are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/LmsLengthUnmap.lean) · [Comparison](../../../../difftest/index/suffixarray/lms-length-unmap/check.go)

Evidence SHA-256: `ab488ea841b481d1867ebc4198cd0bb408bb1c1eaaaf4533e068daece8a379f3`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `830a337322652926ba5ca853d8b349e9673b7f30ccf05d72ac29a95479e39d9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14f849bd0adb895ecb189580a353de521f74c56bf0c07635829c09a978cb318d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad463f576b1308a8b0383b99c335f6a576e9af9ba0b895974c3d9eaf4f794f8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8207425841fc28955d6a561445cadc589575041d08b4b369796d4ea156eb16dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `252adbd8ae607e81007f931c90e9dc234684cb137ccf8d6ffa1fb1eeedc4253f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f4e94128104a664b2ce684d4e2ed42e982ae2f188f69740854021ccdfebfdd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f2101fbcb5e7af3d01bea4080e99783f18e7e0ce4a5f4813cc39279c6cfef4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e025940f262af27ed43938b6f18095617074c9444e3097789a999ad13baab48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e8b94166b5dda6f5bdac38a1ec4f13e210defc730fc542755959662713b221c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f99633e51521e2366ba90ec06b8ee7160255f69663e550de1f6137b174606e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cdd3c90c2d50a1147d4a488c85384db97b31731cc410ae2b7227123c75e7ffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `326c5b67bd3367a213ce18031efed8cd266053e68a7f8b4f45db29f401b9f9a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a4f749dee71b285f8bb293593852e08644dfcd25e4ebd54f217f516d5bd3425`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9aceb3bc6d4f594aca21d1684b87e7d376c69ae82679635c5dd76e53e8278bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9652b0e78c25d58a9f1777a04aef2413643c95979e3548b072c8e823ea3df329`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c16059b37dc3e29de65136ff21c98ab7a5a8e44ed786631c223406f7003d0666`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bae00896d70e3215bcd63689a43523f4d0327e6be3d4327c4b6d9da2dc34fae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7781b2e940acc75dfc4771e3b1f6512f92ebd96aafa4237bc0b4d362d56c0446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f68fa17d16c61df010600c4f4014d7305d4973157b4f7285b1837511059d723b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e30aae6b805c27ad93727c0b862a3bcaefb312038e1cee83e4d704edeb7cca4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ce8185ccbab5ccd5c034179005a0165b4102fbcf246494cd9ff608be2e80f29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f43dd0390a5188139a5719262540ee9e2d2f165cdae0dfc224ed4e00b14a5e0`.

The pinned implementation writes text-order LMS positions to the physical tail of the logical suffix workspace, then replaces the compact permutation in the prefix. The reviewer checks an empty mapping, the exact single-LMS proof witness and two nonidentity compact permutations with unchanged middle and spare cells.

I inspected Go 1.27.0's `src/index/suffixarray/sais.go` and generated `sais2.go` and replayed `go run ./difftest/index/suffixarray/lms-length-unmap`. The pinned native and Lean comparison on darwin/arm64 passed 9,841 fixed ternary texts of lengths zero through eight and 60,000 sampled texts with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/index/suffixarray/lms-length-unmap/review` checks four fixed Go and Lean rows. Three rows reject the no-write mutant for this declaration. Evidence covers valid length-matched workspaces, including retained spare backing cells, and valid LMS counts and compact permutations for unmap. The wide native tests use nonnegative scaled bytes as symbols. Malformed workspace states are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model writes LMS starts in text order into the 32-bit tail view and maps each compact prefix entry through that table, preserving spare cells. Omitting inverse mapping disagreed with three of four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,841 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `4907810a8a99dff037877faec12b8c055f35b5c25def91bd9cd4f6e77ed8f034`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
