# Independent review of `image/color.NYCbCrA.RGBA`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The control distinguishes native precision from byte narrowing and checks the order of saturation and alpha multiplication where applicable.

Evidence SHA-256: `92a28c07f67c2aa224e72f9b68e8b23374ae5d49717a3d640960da91482768b9`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `666f1be826304edbebd716295ff7d61a0f709fd835358af788e655b46b52d320`.


## Current independent review

The proof saturates the widened color values before premultiplying by opacity and shows that the source uint32 product does not wrap. The boundary sweep crosses every alpha with 343 YCbCr triples. Scaling the unclamped values first disagreed on two of five native fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 87,808 boundary rows and 20,000 each from seeds 17, 2718, and 65537. The registered comparison and reviewer control both passed. [Model](../../../../lean/GoLean/Image/Color/NYCbCrA.lean) · [Comparison](../../../../difftest/image/color/nycbcra-rgba/check.go) · [Reviewer control](controls/WideRGBA/main.go)


## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected removing the blue channel's alpha multiplication.

[Model](../../../../lean/GoLean/Image/Color/NYCbCrA.lean) · [Comparison](../../../../difftest/image/color/nycbcra-rgba/check.go)

Previous evidence digest `80560eba089c36aa68f4f8ff8c8844882d401c24055038478d7f14df0dd01273`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4f224c379f2e70ba2e25ca1ea54483b6729c6317c1247371ec5089f7a381be8b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a66bc1b273dfa513a8655867983d880606ab4a215175aade4d1882c99f58d379`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b09dff6c5b4691de95a9fee16486a52d6f51683ecdc61b9fae1a39b848393b82`.

## Independent review, 2026-11-28

Go applies the replicated alpha only after saturating the three RGB accumulators. Lean reuses the identical saturation and proves the product stays below 2^32 before canceling the alpha scale. The comparison crosses 256 alpha values with 343 YCbCr triples and adds 60,000 samples. The wide control's mutant failed two of five fixtures.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `d07f57c55196bf0408c3e3a9fae59d13790861dd4c01e2701e11e28738cdc8f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `555382c2777ecc58bd0ebd51eb31b6fb93c97b7da126dd038c3287f4f895bfd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bed14ee6cff61cb324fa6f1e8df474fbb29cfa7b824c4b65c2b390af9ab10199`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f4ea728e8657d63c3254d5d522670ef21c1cd1472b84ea7433db939b583f10d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27a9bdd7edfa9f8a1ca6ee131665b459c4be1a726e984080239ff8f4dc0cd09a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc680fd0e4fa1e78fcec8e7f7a5872af597f3a7ec3374326b75d592cff23c7c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63de9ec206d0ff1c3f0be0622b3aa8e0f6348f260208315526f5e735a26549dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffc2519c818d88e98b0e663e5035cbd541f65e7898025171b106811a25c6646b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd146ae8c6152fcc602302684623403e829654a78a907c748e7b8098839ad957`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db31fd5aca773142fafb7fae28455d9f970ad9cc121a03e47717c9e7be6cfb52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e52073d391da9466ec420865dfa6e3c3a77a9fe7d88a7524b049ad147fa08e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27a5ee2481d33e18bedee5d54ae32434a3e84ac8403caf9b21b8585f0ac496c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd37eca05ae9cb8236da03217be8fc2e06bb8aa8a292b95716c220126c03db87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45d5738269297032bbfc87b18a5c782315dd4b2be23cb35343fd9c111cb4cd8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9de84bcfe8f6b41197aad81fcad5766da1ed2dd61a51409c353403e831c9042`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c272c7db365cfa9d2689e7c02545029f156b861ae1c50a67fcbbab8c6910fe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34975366a9407f9abd9f9a7cc219f42c02ffee65d3075af2cc68d5011f61420b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `891e998d75675547e093bbfdb6a0e1d9d3f56a6df53fbfe73efff1739a843187`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc3bc1c3cd128fdbf6cbccea241d98aab0fd35a17cf41c983eda99f1832b1475`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42f3808bc0e79536c3519adecbd2b1b0ede7a25ef608569b5ef96182633de3ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad8982f25a5d43df0fb0b0f0bc6c7857ba6166a0a24e8eac06e4c012fe841888`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ff90d607dbea8dbd4bc3523755830003163838b4779287e2e41aa3869ce9a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6cd7c7794ee76ea440c0d1d872cd4f8ba78729fc5f9e16edd2bfa96ed8630ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bafa6554fb2c304ba42d60f124bee21196f90085cfba6d835e8674f485358cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edf4fc5a713fbcb88cf3d9fa124466f4b77ae2fc014dfb435ad7f2c3dea67927`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef3b9a0f7ccf4a30ee53399e3729b4e857613a61955e8853950df396c7fb3f5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd3d63d071d822f7bcb9bed9b1d5e8bd23c016a9ffe24ed004f3feb1f9d65683`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c56ea124788b2436abcb1861949be5a53f7213767741c08b7d68a9cc609ba8c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73f1a47143815b1937acbffbc5a79a54da997981b9eab1a2a2d8f3c35f0ea0ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a99b2c9f3d7f74afc9eea564abb9c173964f01e2ff68a36f387645117518757`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff77f1a3fb4fdc3c7ac2a908bc668aa51076270ef94b75b5882bef083dfbcc54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6494ed5fa249b8341fec12ee55abf14840adb60ccc7b8b63d10d18b39cc3e938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b663d1c4d07308b653b96c8286c480a6f309a9daad8d7d4413b4f5161d54b8db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b2d4d442952c4977e79aecb34ffa2e40632fe74b6f6d20453527f2d80a99360`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b317de7088618d0729900593fcc0b22dfa9deb31dbe088f88dd1681489d927b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `609d300f068407da447672661c1a1d3a43de77b639755e2a77ea1c4ece0903b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29af702f45be2a31a0c1ac99de7a73495cfe7808809cec4bec7d983a2ad296a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `495d5aeba72e76827b220dd8b7ca6037fd64d402e54e8e6cad850c1434b87e84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c014ffcc9f2903815c0ad3400edd04aa4f0c4303be9280bcb27cf45bec6cf695`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5c0573042e5bcc12abbcba4cb32b32884cc4cd1f632702ef75d076e30fc2bca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cec76f3d1484b6d43220b35ff0e508d5d23e5f1e4780120359793d49792d511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `691e5a6e18531fa18f7bd1aa2c33c2fcb930bc6a6f0990b55f70eada076142e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37e4fd09de6c0fb5a00673148c8d65a2021c35670b66371b416af108bffd323f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bba134a102bbcf9da46883b8807de074a9874821465da0e1e34005a45d321bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03ffd4651a36b2f535b08e6f0a2f56e4807b41a3a9c925d4a549abe686d6ce60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03ce40f9f13619a03f3ef470d7ddea3c01203f237327a52308152d9942364eeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08668abf24b2299e16ee715dd4cbfdde6d6c04bb69186b5b69ac70f6f3bf0961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f302b6e047a397fb205fc205d7165670136aa8f363f78b4fc0fcd2c25b809a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b906fb644c38a8ce9bf212f0cedcbf075e2d0ce933e8e5ebea0e3a0130558a47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46bbdad773f888d8f6cce83787bb9713993002eca748519d96de525dd9e975ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `752cfc9dc67de115013df0faac34dbc17de8d3737341382ff14f835fb9a143e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04ce90e82400764f58a214e198c397f499426a97f87f5d1f5c586b932e136a85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37161c2975de0fa0ce2d2faa51a7d25a9b461e181f6a7c02c4300d9c3fdae2f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d757442ee34b1572f12bd2062375db97be57f6442c9832d7c6f7b6c78937171f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79b4e6d368412d631e93dcfa70d7594ece77c017b8ff4b72505263842992644d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb8b00ce1aa79f40ee2ef44c093fee2d062f6f0c8abc23bc62187f91f1dd78ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ded4c33d6e0dd13e1a164a4a0dcc897ea74b3831c0e20c99270c37eae234738f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ed1acbadbb7a1f5705bcf529f697ac104291de782af1f2e342d9182a6f6aef1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d125403247741b82f70b0f4721db3460831f25301a6b2140aecd8694350ece6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `342c5041a38e51e36a481fb6f45a0fea01f937fc925a238557a9aed1931df47b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b43d5ac11a8f4bfabd64e3001bb7ef1197309ba28efb74b83e9413b3f2833436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `407a3befbb443ee3e69ce8c72415d21212d032261a6f810d3381dcc28ec19dce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c22ef5558218003a97564e50b75112d83f2b9041c16a27b970bcbd9d1e745bc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9dde3eeb2e9adca557a06f57996e84314adf50c8af7ce643e42dabba77bb9df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b2507ae1f53cfcd0935b381858f38de044f922825c8e86f545892b398586470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d180e987254b1612f09a73977b5e733b8b31c37468bdb17ba4c630f6f15208a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17acd27bd048f71dbb5b8292d6add81db1daca71724f391060c994233a9fb90f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a12515153a6365dbaadac4717cc3c55cfeafa3f2316c54cf6f582eda80961958`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aca2cd11508c5ded59c0835e4633296dbf16b433b647f2b941d3e5606af2f51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `201a44dd8e00f3c837a1652d8f840bca8c5565954bff935cde457e88a1b9731a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c2dca7cb316e57fc6ec42e01f95e8b7bc30bffe89020c9b8d3d7250c394c79e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8c52b4f756385eb467abc1edf05c387fb30b6803acde4935a093c45a7968088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62cf40ab86dbe3856d558decb29fd3ae344d57ccfa9273dafd2a7b5162179e3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45697a362b7568229fcf758b273319179f49e45c37a400b54546bb8b50c750fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a9e73af4c3b92d5780733390fb5289e0ee88379c741dd50cdbdc3dcaa5ecf42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90db8ddeee2d9fc588cf6e05b0c0b8057dff04eed01f5d653ccd1d7bb824f9bf`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c91d5677c022df509d344fdb6681a0fd75a85992ca89db275cb87c08326c457`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ecd1d7f684c26342a692f8f797acec502453d943d52fde9f1f1dc6b335d93a6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0ef76d90dfcc95fe84802e9fb38fd971c8d43938bc035b77731138191a0cd23`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `864757621869978ded661a349e4dc4cb20936481192aa7db6c92b43a7b2e5e7c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a186d287919d5d5e5d55a16d68a4588c3fc4b9d01747ef76545496921c5860dd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6330ddfcfb678438db6d64ff1550bcc6e0f5077c646e5d9c8faf2e6de22843ca`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `314f00b77c4b88af617d4b91debd94670e6074c0dfb2c0370868c513c8043279`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de1c9d497393e66f734398495b4f0543791a21d05f0e0ffebd8adf14c362c229`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcc0ad1721421b54ddcf033e101ca7ddc804991e0f1aec07dbec19adbf2d983d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52142a90aedf752bbbafa97c46cecf6aa8a4e8e0bedcac02b5cb6e9f4dcf884b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d422f2d1726527359e71c531ef227bbaffa4560036cb140ad52312e9d86fa177`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4003c1e49dc6d0f8fd7d32b27d198b2324e65ad9a5dbcdb1ad9a9ec62bd3cd14`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87b0ac0e234bf1865b84e5e5dc2f599ac8ace8ca14afc88e5eb47e191b7f78ba`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91c5f4a332b866ecbe2d658de8671419e2925bf133a33aba68009fec053b639e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6f86a109a861e52e5e996ba1c8a7e30e77ea5a756bd066b6206244565deda1a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9eadc421990527762e028d074c155c4f47ff6dce28d7e78c9faf08c4986834f7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `860ee9a8935ce495a4a07e1d2b949bf5f9ab5ada0fd4ef2c1675fd95effbc6cf`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fff4292e593bcb9831481a11083e14f6090efd5aaff2d67f09355a05b9376968`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20cc9c756571feeb8315c1567857641dfacca40b0df776243f1bc08b3a8b4236`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c05d48f0cf90fa5062ce7e441c2154a46fb15227945a013f2de70b60bb9f9df3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f29ce629f9d47d1a63695491015ebc0fe705c09d0a265a0f6998b6bc32b4fda7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4701dba15155cd2ab43db66f281982da4d53bdc3ead448f82ba9e24c30110862`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79d00b17bab79d51874959497bc456ab041a685c17324ba6090a6bf1adab3ab7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15308400e060468852d5faebbc7d00fd15b9fc3d54320ab7b5469a08c037dc14`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06502334fe2bd9d5ecf9a1e7d2bfcf94111cb053f7a568cd473cced920587b93`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2264f3f1d55fba4158bdcea36b82f053b089e12ff603100aa9bd2c7f7a7134ff`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a90562a691edbab2df300c9427b4fd0fe3aeae1aefa2166a436d14562030aa9e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18b5d4f02bd3c3bee01d8f45279e89ef7dfa27498526a1cf30bf7ebbb6e5f591`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc46c43d4ff2123b769e63816a5fa9e1018273f4d42eb6f37b30b9795d94399f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7c33639d96547cbdf399a10e435c3ac6e0689dc78ff4146bc8e78cc02fdcd09`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e58bba1f7484d66c1463dadefbb7f7b9f435e82b3bd71d635466f66d7c40071a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9d579e65a12ab18d0b2236ed6205768ab1b6034f2b9da49a96095096bcd428a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbaae60611fce5677267a930d2ff7979c9b4a20a784d883168e47b753777f46e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12e52eed1c19ad9d7f582501a74f3bd5578716ccffd5b0a28bc3ec9d3fe9c53f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38d188838022ddeac48e749926359d868ecf7d09f53f33475f837fd9797383bd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `642464fca2ee34ee5ae915500155360dbade0cbb83a65579e463483691d8561b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ffe067f1e68e7a535d3d457e67ed541e3cbeb27cee72fd741a2ff7f86ab46a95`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d4b7c22672a8ad5675f737c4a1bc88c6d3198e9dd2e4a0e6c0f209e325ca69c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7813349e125a209658bf8c930ad068f76eceac8d0088d4b6ac113bfbf746c0bc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a64eb7489bd49051b9908ea526b7711a0d5671cb516aaba24e3b81acf6bb6ed9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f58e4e7d3ef1071cebdc2eda4fc3af8ffdab2d9aac218a34af42ea0da9a1f2d0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1cc802fb95d58e86feadad527d4051f69aa06039f78f0be332fe21b2aec7ade`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6fb9a752bddbc19eb6c0601b51bb8cc0586a6c4ecef1cca2a4e8c05c550850d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3c518aeb0031b459d702355ad05ef3ec1b821d4cd6b0c5f4c9402d1e7bb617d`.

Go uses the same fixed-point RGB conversion and saturation as YCbCr.RGBA, then multiplies those saturated channels by replicated alpha and divides by 65535. The theorem proves the products fit in uint32 and cancels the shared replication factor, yielding the floor of each saturated channel times the alpha byte divided by 255. The result alpha remains the replicated byte. The theorem covers every four-byte tuple. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/ycbcr.go#L247-L288)

The comparison passed 87,808 boundary tuples, crossing all 256 alpha values with 343 Cartesian edge YCbCr triples. It also passed 60,000 sampled four-byte tuples using seeds 17, 2718, and 65537. Go and Lean agreed on Go 1.27.0, darwin/arm64. Run `go run difftest/image/color/nycbcra-rgba/check.go` after building the registered Lean driver.

The control passed five explicit fixtures. Scaling before saturation failed two, including (Y, Cb, Cr, A) = (128, 0, 255, 128), where the saturated red must be scaled to 32896. Run `go run coverage/packages/image/color/controls/WideRGBA/main.go`. [Reviewer control](controls/WideRGBA/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `8613c69d13829b8613a4f7bf26686d425d3f2e150c64e359e25c125c0f997daa`.
