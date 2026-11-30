# Independent review of `net/netip.parsePrefixError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `c3e7a8e6cccef9b93cf07ae56e37fc6e24fff6919dccaa5acdec7775b04833b6`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `018a02fa6920548dd010f3ee61b19b20dffcc9b7ccaff03be06ecb5935eee884`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6b0e22444693a588b30778f9518250bca7289a9f372c8df5b4838201336b47a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b76c413ec4a56e7832ceedd3b785dcb5ec3cb53974f9ce7e9bfa76a72eed9e12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0285b8627eb0f283a681566a2db0c3c4338a6bcc1834b5e4a9ccdade119bc622`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `699edb931e1bbba8961e84004571db079c09495337539987b482dfe87cbf5649`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1c550b29a2c15e2d8e86194dd39f06dafc4cf48a60631bd6b03b523d795a067`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7440dc33c64e312c61e69f678c7bc0e1f35015ba5532bdccb5b7e954a454f74b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `676ad1f9905a5b343f164139227a7529f76da45cabfc16d4f14913e4cae4fe16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23317fff27068cb82d449a13d0bd4a390ddfbca917b945b60a8a144b75ff16da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `069fe9240863404c4075bd29511dcd1af52dc2fedfc14cd427c18b8bb0b74e66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61b8826f067529850564300d72638ea865134c373e82bd5eacecec3575fcd44a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fcea9a0a53d5d9c697ee8da57949753beb444c93beb480f44fc191a8b4b5095`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ece77435fab2650a91a45705f3c75cd9d241fc3eeb8b3197b336681d435b48ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16fe95cd4496ef7c436c305f18177bac0238ee67a378ce4df672954b089261e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c62eaaa88ca5f6c4a091cf17a66f68ae3e4f2c00b5d00828a85d889529306079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa556e6291dade9a87baed13b04fe5346ade438da7b0732e3db4d5315a083240`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4c5671296f4317280e13f9386e96c05e3887820b1546d9be7250706bac64d4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `284fc23f6e08093db5cd48801a839741163ea6b78addf50653dbb30ac9115b82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `748d84396318ddc394d95dd0639ef6d14e41d66e4dbf4a6cb9f9aee3b3d5409c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5643f72edd21fb4b5e4169294048b254431cce5c5352e894ca50519dbc45eb07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e78eba7937a8dae7f983ed9fd1b808d0461ac1acb74609149551fe9498bd096d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6148d8273a2d2199f9235136f6ff21e22770e953d9215d64e023dad4aef8ff90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce1970b7338adfde3516b7cf10544f700ada2ee7b5f767a29b631588bc754625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ecbb14ac96539338c9de2123c4f54ca2c2ac6804a278cc8ce0933cac3daa32f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d7591334045872c700cd63fd2fbdeedb9950fc3c73a3380c8d60ccdbad137d7`.

I reviewed evidence commit `afede9a` against Go 1.27.0 `src/net/netip/netip.go` and the pinned Go quotation rules. Pinned source adds the netip.ParsePrefix label and quotes the original input, then appends the raw message. The fixed control distinguishes printable supplementary runes from nonprintable supplementary code points and checks that address suffixes do not enter prefix diagnostics.

Pinned native Go and Lean agreed on 1,740 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 using `go run ./difftest/net/netip/render-errors`. Five independent cases passed with `go run ./difftest/net/netip/render-errors/review` and detected seven incorrect observations. The scoped kernel audit passed. The pinned generator compared strconv.IsPrint and unicode.IsPrint across the Unicode range, and all 741 emitted ranges regenerated byte for byte. Scope covers diagnostic rendering for arbitrary raw strings. Address and prefix parsing are outside scope. [Independent control](../../../../difftest/net/netip/render-errors/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source uses the fully qualified prefix diagnostic label, Go-quotes the input and appends raw message bytes. The control checks the exact label and quote escapes. The differential replay agreed on 1,740 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `8e0ca00f677f67cd64309d54d58e0d02f8d2962cee9b8ac032ff20f1e3e5c3d5`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
