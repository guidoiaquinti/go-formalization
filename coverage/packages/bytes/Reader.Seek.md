# Independent review of `bytes.Reader.Seek`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/ReaderPosition.lean) · [Comparison](../../../difftest/bytes/reader-position/check.go)

Evidence SHA-256: `b251ccc75655bb2e8d98df3eb4b0fa35307140687313c41b62e94d19b8e30f9c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1b1ce3c6dcde67ccd84432b847cb9b7672ff6498ddd73c72a5bcc1ae735c13ad`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `01f4cb6fb73d4a6df582d635fc80761e25ac7df9d730a8f7ec13880d9e6094e4`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1115cf7ca11b51f9f99926f1bcb7c9489743b7104e4b4e545aeefd26ffea7542`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1dbcee0e8c17e858d88bcd3a63d21e7ffb4b21f340c6c7dd5702a70c8bda0bb8`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ade691192391b6c7352028a3862c87ebcb28c1b93f278f5320c76807ddfca54c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f8302dbc5ddd9e321f5cee2b04823a7fc7a88d1ce8b3e1ba176039b6512e53cf`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `57e0c8e7ee94f52e23705379dfe6c39f23c302ffe85fd60d44533adad0ab0bd4`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3c388290dc03886ef860423f2f9f53d1d91830ca53520322405d00e7157d20a5`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `a3965f35157ada66112bd76ec3720d98cfb3c3987db3b52cb7a461f6c1e3c0f1`.

I independently replayed 8,403 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. The source, model and registered control matched the integrated evidence. Pinned Go 1.27.0 darwin/arm64 and Lean agreed, and the reviewer control passed. Previous digest `1e40eb0c9f6142c95541adb5eb3dcd2cbf308c797efb340cdf70c370a2d60911`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99900e919124af9f2ff1182990fe119b8cf927aed2c4e52c181339d063f36f03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a332ec94fcf4884fe54a6c54be5dd5b21a758b0193634d1bcd2e3475e80840fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8c0adc093fc18348d7b833bc852ced193dc3664d0c33a9d4fa86203a2b5c0c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79bf750dbcb5e77c7304adaee69835919713112cbead2f28a7ecae07f2dd7c60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9b46f486f3fb63210511839b4edc98412c0f164214cc7abc9e8780198575551`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17c8409f067f0fb8c234b1f3ead3aad118d1feee85a67ad82c498be8211e2fc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d04e6bdd6da82bc576bcdd60f6d6a427862e52a904212060a2f4dd55720d9953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe7863d4ff1d6885fb172cf20d36264d436946b126dfd9db0ce9856f92857d8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74c7e7f86a7d1fc799e4e7618b53bd5a171015250eb4d1592e58f3bb09b4a0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47183dbbaf5dd0a37b139fac15e5fa453108928f82ddbf72d272ace83b4e0995`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b655138109c367055a8686d3ab7156d7392992e92d8ee13239b4bf8229d295e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a0fb151011b5b6d04136f5fbfff6be95e5bc468854a92dc9c7aa433b72f3b10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cec66abc1a4453286be921ea37ac1fee09407e0646d540460ba4a500f01b65d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `261efd9666240030230d4baf10c8b30724db50511e190a5ac77e3c4a9b056131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef78d1cd92f785795ad9de5e88c309e7c6adcd40740735ca984afb6e79f9172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca07d807739144609d03860fe958c708549f6fe556a96627d6f0764af82443c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d0e575783c966950a704a6ed2c184945e513ee5473b2959e7dd4a272ce1f093`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `340116f818e6eaa399c4d9db30c5210379075a6dd718207f695f17ba5746acda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed6c4f968ebda62a7afa1c3fb18fb67d4750bba7e01e19ec8e93cebcd83c1a39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `082d4030ff9e29df99166ff320b7051e094a6ecc3a5d3aadacb6afda0e0591d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `466f9ccbdac6efac9b89d0337b5d2fd2fa2bc9af06ea5b5ed37e2b26a852d827`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `497cdf89d356a20419018fc7109861156f06e3a454a9190588c54b784896a166`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0ffd6cb21cfa277a68fff0c2b230fe0e7da2fc346092d1cbc41bf3067fda66f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1ff5dcd2045a82318aad1c526f674ea357340263aaaaf31d53f3fba50985ba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54aec40ca7dd481cded6cf7aed486c4364c1031cbcb71b046761837ca80f4c08`.

I read the pinned Go 1.27.0 declaration and checked the model and native comparison. The pinned method invalidates the previous rune before whence validation. It selects the start, current position or end as the base. An invalid whence or negative resulting position preserves the cursor. The MaxInt64 plus one fixture exercises signed wrap into the negative position error.

I ran `go run ./difftest/bytes/reader-position/review` on darwin/arm64. Eight independent literal paired traces matched native Go and compiled Lean. The checks rejected retaining the previous rune after an invalid whence, saturating on overflow, substituting short-write for a supplied error, advancing the cursor before rejecting an overcount, and rejecting negative counts. The author comparison matched 8,403 boundaries and 60,000 rows at seeds 17, 2718 and 65537 per declaration. [Reviewer control](../../../difftest/bytes/reader-position/review/main.go)

The input scope is sequential access with a nonnegative initial cursor and legal slice geometry. Reentrant or mutating writer callbacks are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
