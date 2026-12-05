# Independent review of `unicode/utf8.decodeRuneInStringSlow`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `2c1e1e50eea197d55670fde7d214f4f696a0604638633e10ba976f78ddba884c`


## Current independent review

The theorem equates the slow helper with the public string decoder and proves direct ASCII calls return width one. The pinned table distinguishes ASCII and invalid cases before checking continuation bytes. Rejecting ASCII failed two of 11 private fixtures, and collapsing a correctly encoded replacement rune to width one failed one.

The comparison passed 65,801 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered control passed in the same scoped run via `make diff TARGET=unicode/utf8 PACKAGE=unicode/utf8 SYMBOL=decodeRuneInStringSlow`. [Model](../../../../lean/GoLean/Unicode/Utf8/DecodeRuneInStringSlow.lean) · [Comparison](../../../../difftest/unicode/utf8/decode-rune-in-string-slow/check.go) · [Reviewer control](../../../../difftest/unicode/utf8/decode-rune-in-string-slow/review/main.go)

Previous evidence digest `da20e7ece6df6d73296271cc5a16bc4c5ec8be04df59b22fbdef60b4085a09cb`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/DecodeRuneInStringSlow.lean) · [Comparison](../../../../difftest/unicode/utf8/decode-rune-in-string-slow/check.go)

Previous evidence digest `08b78068d8c0226c48c236e093de38f2c188ef022d75e826adfab47e62a25b83`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `3076e060eb051886518c541aa2c1a45f1c46ea076b682d217ee6f61459b4dde9`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `097cdb291b6e2cc45d0e8ca88b8ba6b57f190404f2e355291bfcaeadb8f39931`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b03d8e98cc1c0f14b9fa98c6e13d63649e346f3b05a4907d0a85af74a258acb8`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `3593e26ad11fa5a8a333cd3cfdf8992b5bf4226c7869286397bad759a5d00853`.

## Independent review, 2026-11-28

Go's direct slow helper uses its mask to distinguish the ASCII entry from the illegal-lead entry before inspecting continuation bytes. Lean models the observable result of that mask and proves equivalence with the public model and the direct ASCII result. Direct helper controls reject the wrong ASCII classification and collapsing encoded replacement width.

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 65,801 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `0636161ee97d618e479806df947d1aefaa48ef4c6bb2d02c04cc8e8c04378d93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdd91266d11b6c9148deb0b8c1b49b34845715f0792baf6cdf76f79a190b0043`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4c84872bf1f4a4eb112360ccab901a08d56d56043a242e69c488e2563dffe62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6893edb17d15f3f9beecad071c1e8262b50bc4874ba498661563b017e4af8e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d79bf66a0ffdeeb0c38d25cc6cdbb4d3750d2b4ddf98c1a08b20c4f5a717aa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85c05df64353264ab9edbb58e217bbfe88af0304846abed3bb4e4e9aad05479e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6b1e04fd0c864ea121cf8ae8ac0745dc6a8d60f0ce1ed0a4212eb6ab2cb72fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd734531826709753e0305838fe030e9d77d1ecc5d7f47673591fd736468a386`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ac9634db2d6794826c6a8a611cb09731ca5c5c1ec029fb0ca61f3c21d2430b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7399402de963ae8389ba9db893c2e39b2bfabc049e3734f677eb5dffd2e98474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14b0ec14cbf91deb3b44f65074128e05e2206b0602b3dda0b82504b08d4ab800`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `858feb6fe5c22a2d4d806c1be56130b6825cc7e6f3e99ea091d46f0d3a2cec0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7e6472d1e7a3a64d40c46c29b0db6239223db7d7084a1e13e32df76ab77b520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da131948568004bdff9ec1d916b80e2763fa3d6582dcf28cc08d5cad68fd7000`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5fe5d1b711490f404689f7bae4e6c22556fcfcb95398fcb9d8a9bdc0f2cf91d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `165e990a6d271a72647b6bf16474528340cfbd2dfe556065ad0fe960903e4452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a3e5594923597f356aeec8bd6d44a70ab0d9ad94310245fb5bb3fefdadc8244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07404cc37905a55404afece7e97af62d598ec3bfdcf69f8c1ba657c1cb68fea6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b91287a345ca55bcc85f9eb38aedae242f5e743ca394a795b8f2230f7d0dd0b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4688783bd9bc121f757cc48f93f8993cd8d716de59017c86a6d984e64172fcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d83b9a5944748237add71b7aeb463f7e333f2dc799198ab19377b7bc42669823`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c461933ef21909541067833cf36a0fb91927e6e02e6dcf6cb938d9d22289427`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f943faeb7ff331ae007db1f99b68aeff9a63ae8f385c9f93d860c6f5e27fb9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a237238e7f2a480b3b4e7071530f2659e0aacf1734e4c61f186d5f21e7658c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `110c279d365429ab2ab4e4175bc1effddfa67cb43b5a5e2bc65faacc0cb88405`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1932912cdd3a9f2d522ff41d7829f2f23ad6890c1367fac1ec9431c0c5f52bbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ab640d1cc8ea9f6d4901de81052afc71d84ef9bd4abc9b52cdf663089d8b9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3cdb6d1e1289f21ca530ccb3de5abe86ae4b1409b6ff77afcdea1dadf496471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6ecee397600a67382aa484d5d5126aff420c16df32538f6c466ff7e708cc094`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e067f09b0b6e5fb34e626e11bdfb150e620d93fe7cd44e7aeaaa05ad677e1a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11bf755475437e4ec316f0f266a0d19a0842acdcade63d92ce5595f811e86f3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32c5315401df6eac06d3d55bd3e79b4311656c74f2f67c8d4f1322507537bafd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `640dfaa7c91885ad7944645bdaa5b0d84a67ba429b741df72d9e17e765ea88cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c19af5958b3d3ed570bf7112bb456ff617df9ee82ddfe7c2be5c61058ab68191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bae18466a27d81f063c0a66c3b8d784e1281845816a3448bfdf2afea6a0de0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bc38b20374e5d28d5b47d2b5dea626b79ff6248cbe4a2ccde703a049829279b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bc95ad7f27774b256296fbacb35f38384ab827b447b06553b6448067514edfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddb5d56fb80b7efdc676aa9def9a5bb3de8dbab98da79c676f57dc7fe0c5bc62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e60fc7b00f034115840d9f747bb2b5e4ecc7d8bfdad7ea5ac67ed980b5c0440a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e795a493e588ff820faabc7a010380e97eaa469c197aa148b6f0f07f0e8eaf5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5abda5fb64f577dea6adccfb2c6ab87d63e232e9da7a439c2376f9fb94d184`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3a6012f9873aceec08f1d53ca3d31aa3e9e6b284885d8cb48439283b6fcb209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce4cab664fe0078cb22f1e53626e9ae9bd1793522b8fbe8626f116919005b527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88ae270f1419e6ede7fc03c9f93d1e8099bd2c3fc3402e8f99f4be8ac8ffff6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23dd22c95cf0f6694d034be5eaa1ffa18911a1257604bed9c084cafa449519d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `259e8e6869b3b4171d915c97a7f78ee6561840b7c929d9fa71746f85763984d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc94c1f88234b0f9f4dbe26576b374c3c859860946201b384559a8cf875ae400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55cf5a79279da3d887164f55f9cce1c8800578ef36be92f8bd8d3c1528b7315c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c12870e4b5e058e9318192b77feae8d1ab63870fe9bc47c6918dab936a7680e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d133cd478a715f162b8d802d2afaa4b56a12361f721adfc1a3864cc2f21b401`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6215c328efb38c42455d6e0e308b5bb8e970b3e94e4657ae098d7f43de4a9957`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d162550d4501f3f506157d9d5ab10ac6a6ce00d049291b830252332e70d0dca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4980db94c41ed55e202756eca4bb92efd75a2964fc177d13fe5f35b95561e791`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58932dfd9ff8932f7edbc450c9c475211c5e9a33865ff56b97c9357c8c3d2422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f497aebd90790ce4fc1ad5626f1971323103e91010846f762aa3dabe99e9527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad3784a95383551c10d6312f28045f294fc233ef7b991c951fa989cef39aa0e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc47ed47282b83226451dcd25d1401193930db1937db7ff83073d96f69cdd77d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ada20140b647aac65c1645d6c9d4d6035246541cfce43456c049e0acfa6faa6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c4b50797fcac85f1b751b1458f37017edcce3674df3d01441ec27c94f1c3928`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e892484d9efd185e35c78a8b4ce763387897cf5d9424651b1aca1dd468d3df4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14c1c959b212cd386f5083bef52738c1a0ad92a99d18a7040e31c71bb1a99c53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `652400ce892e3903573668c26f8662d92d692f9e5a32d56cc1be2a5fdd24eef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b821cd12e1d292e6733dade6b2105ffe8e24fdd069c92f6484b2c1bd66596cf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a19a48b25e9896d1c9a4bb64c27e01e44f3468b0008bc486629fc114cd94b57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f12161fcac8a0fe283a10ae2696539ad0da8b2b44aa8ebb9d098fc16ba85073a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5b252ddd0bec1cd3dba0c07e66ae8b56af635e9d0e870090f60c5f3f210ecbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfaa54d7f6d978ae154f8ec1440a6603a46f678ddc81f24e13f69ace4dfc4a0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4228b462156d27d4ee6a9774af62e4b6257852f10167ffb7cccb776edb16dede`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92fadfeaddae8f5e82cf4a934bc9a3b30d084939713787566a3dcc5bbbbc7c4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bda92145067580a41ebf820a85751cb2ede914bef8c69ed05f2e02888a96671c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8468a1a6065d077204192134d0e339bcd6f2e5a1d589692f6177aa1edea2fb09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb96cb2aa18b31bed99cb2aa21d825b0c7c36c78dfa0f832b1de2d810be6eaf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8361240e9dc7bb00cafec54687e8cd4be77952fcd42932032b221a39bb2e3e71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c351c6bd89cd1980f08329fbf1c61a8f3a7eee39dce01971538049e74d5ec7ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a43d6d8688fcf7d3d224a9b2075512e9d6d59dec1be00aaa52ca9c5fcea6db5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f1c2fd34dc1231331eb88b9a8beb523169797e716c07631cafbd3dd1fc46265`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27a1304122282dfca342b6b0f59c239b52bb7d37bfe85d58fcfcb473c713d92b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27c53d41673099f13b98edb7da8948549b2010af8738258fe266f8d5e21790cb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c37cfb1f71b49fa358af467220210d9e76a18c6385ba4e7505b81ff08f6ece89`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e26c3adbdbf5e9f15d7624717befa93e260dc9e96b387507e2b557e9ec7576ef`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7c4345503599498febc7f46f89ea4917658e01adeb410d7514fe91a29653b29`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e24bc76d950bc7e855db61ffee2b07b4fd4e7320e408124c35b08967f12e85d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3744f381197fe3ea42ef6ae373293a4541442314eded9a0efed0f5d12eb660c7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68d9f0b08cc0ec1dfd29c70706e92cc9fef524d1e35f1ee91efa99757f77344b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5825c2371cc96da93670400ed7eadf624c7545ef42c4fb76b2eca684525d8fa8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca624c21230622982bcd91ed4f9ba8b4d492493329a71563954f70d8fb9e12f7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72da1d5a4e3592fadf8087d156ab13d9ec69ec9529c4831212cf729b808c4703`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59670d08f8fba7313ce53bedffc13bb5f77cae05c27690dccc0f170ca4466620`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50dc153158695d8cd5e9e03d01ea06bb2559091a39abc35b2657c62511dcc99b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5892f0ebe907b4a88b1a2b5844736180c9b6e6285bea4f0dc7da8edcb9145a4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd1842ad54b5242c9cb8ece7033ae71d51b14f057c7e36563bf22d1cde50605c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f028b12501a0a624d4abbd27629d238cd3ddcb9ad4fc3260add4d3b0283fad4a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `179c0cf7668c58d390b53b5a7858aebe44f08658823ec9f5375e38df0fd45b1f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6909c5381ebe8ff85978815c711ab41cd3d96929cf6111e73716b64f2d7ac248`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17fb40179ba8a7c199a802d1a13f04bdd20ca3ad5f0a9172f26967c7a1550b4d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2542c0f452ccd29ef17d9857ab083d188de700f2f12dbbc71b281f8754c17903`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d3db4987c4c19fd2697ad98d317f868a1fba3676a4be1aa24892a651a132bbc`.

The pinned slow helper returns RuneError with width zero on empty input. The first-byte table distinguishes ASCII from illegal leads through a mask, then the multibyte paths check length, continuation ranges, and payload bytes. The model represents the mask by its two observable classes. Lean proves equality with the public string model and the direct ASCII result. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L231-L269)

The direct same-package overlay on darwin/arm64 matched Go, Lean, and the scalar oracle on 65,801 boundary cases and 60,000 samples with seeds 17, 2718, and 65537. The boundaries include every one- and two-byte string. Run `go run difftest/unicode/utf8/decode-rune-in-string-slow/check.go` after building the registered executable.

The independent control passed eleven fixtures. Rejecting ASCII on direct slow calls failed two. Treating every decoded RuneError as consuming one byte failed the valid U+FFFD fixture. Run `go run difftest/unicode/utf8/decode-rune-in-string-slow/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
