# Independent review of `unicode/utf8.ValidRune`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `50f6d0cd0c23b5b840eb32c8b97e28272dbc4330fba60be8cb32fe6b1c51a4b8`


## Current independent review

The pinned source accepts U+0000 through U+10FFFF with the surrogate interval excluded. The theorem expresses the same bounds as plane indices and excludes quotient blocks 54 and 55 for all modeled integers. The signed-shift oracle agreed on 65,543 boundary inputs and 20,000 each from seeds 17, 2718, and 65537. Accepting every in-range code point fails both surrogate fixtures.

The scoped comparison and shared reviewer control passed on Go 1.27.0 darwin/arm64 via `make diff TARGET=unicode/utf8 PACKAGE=unicode/utf8 SYMBOL=ValidRune`. [Model](../../../../lean/GoLean/Unicode/Utf8/ValidRune.lean) · [Comparison](../../../../difftest/unicode/utf8/validrune/check.go) · [Reviewer control](controls/RuneProperties/main.go)

Previous evidence digest `d55873381f4c24855b60ab0a17dcdc988c3e92a566acf71d6dbd776f0d605dff`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/ValidRune.lean) · [Comparison](../../../../difftest/unicode/utf8/validrune/check.go)

Previous evidence digest `8edc252eb9e3ac6dc11b5508ca2f5ccb2828cfe34df0b3996079aaa721a3c98b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `2c0a7a55491ca48f66b05c5faccaa0fb12be845356aae97def134c56fc4bbc64`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `21348bd00dade602d973675e65a601304adc29a4367c9fa4423602d657a69eac`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `69142a62600193431972598952475079c01ae4c32f78844e43bb8e611eb59e3b`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `3c096dbecb15663ec5938d89ec3c100c152a8ddee024b0f227c6717c8363426b`.

## Independent review, 2026-11-28

Go accepts nonnegative values below the surrogate interval and values above the interval through U+10FFFF. Lean mirrors both branches, proving equivalence with plane and surrogate-block tests. The independent Go driver evaluates those tests. Omitting the surrogate exclusion failed two of fourteen scalar controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 65,543 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `45d351a912ac690d98a5845d7ea8b42be60b8858b5f842f1154917911aa8d225`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e835ce75d196f0dd0d2c2ab22741bfb00240676328f7aed024fae4a451703d4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `344c3f143916b6314ff99c04d36a25f5301e04ec1fb73d6f4303acfa9608eada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61bff4edb098fe67a61f6c63f783688d267fe348ec3e4d155b371529ef671b4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eaa668333249f16348556ef9edf67edab2499864ec80206e30efeb2ef544806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a65447b2c7b6757fec9eeaeba45629dbaf57c4fd28c03a0ebf6df1d2635d56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1556719a506f26512b38115decd28f42188d5a9423da7e2bb410f111d96876cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3498ccb9d736e9e8874c4200ff28ec72c7b0a8c7ba59f80cc9beff0cc4c87c43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0d35f92c8e25ae0800ab2d29626b911ff007b0a66b9c3ed62d87b2fd856a3d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93b86618109f4e2f9edc6bb58275f5a0cf3d7be2a5613b15ae6e3e65b1624f59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50e976b9f44a565cda6ca6606b26c53b936f704cdf00ed476975358f7d703ea4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0698289a02713d8a6f780e417f14bc4b8832dbb17e2f16d0558ff2978a0c00e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34d472d77c0996415cd805123f8c54f169a34c4505ed9bf9829385c8aa348118`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5eca60d5b8f7868d2e403013146ad7f9a33511db767c8bc2d624e6546b6542a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `813f62dc856995a59d74ac55afdae9a1d82d28219437447cde67f8b1103215fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10b68246f129185d02f01235e7c5741a3164cb1a805a0029b0439efda00044b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b0ebffb2e088d2921ff72a4a9ebe1503022b526599a597bfbe881befa7475dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `494119a901e31c278171d3d190a004e08b69345d46bacb892f54d10a21a36537`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb5295d4b99d662a3fcf35afc27ea763fd5d7a47042ab5a4d7c68a6bfe1a6712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dae5c48fa4cbd0e3cf18f0587ef660efb6bfbd57a745904e9978783ce27e8b13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8d9919b08db334d6035ad7aa35a8e138ffaddb0cca6c8544fbd6f859f5b67ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dcdf3e6024633c60ae42c058b45e933a3f41e0b6b074c4f6e0ddeaa719a1d27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c90132e803b91d75b8bc71a550da86426d05fdc1d62380cf8fea472f1a962382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ae72d2193a91e5200102a1f0a25412e3dea889f4db33f9c08c5a3326870b93a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86e777dc3bd0ff175febc5573641afcdc42700150d2a6dc020c3d95a4cff779f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6732147cc91f2e6a7effdd671649eae40142cea34a909006cdbac6165442ce87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7cb34093799f061eb766b30a1f9eb9aa9a2f48be37f3367f7a5ec0e5edbf36f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c07e1051d861b017855cef0e294f281fa87f686ce10440316c12880649abe637`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a86e4ea919cca956263ce2fc73675f334fa64d466bf90d5ed6f6e096653d9da1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b510ebe93216b4efa523e83bf354e898ece1cdede4462e30800191f161e3c3d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1412f9fbaea0559dfb856a7666433f155586f6de0e4f3d5ad57750bf9d898a14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d37df9d5f534e492629b7d477ea76470b9191350fb59ab645fb121c77e79bce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aecd4711c83aaa015be37a9ef36faed55a520a14c28dca1b00ae0012aeb159f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `408a555ef896fd70cd86ae242127f75bdf565a1cc91c5353ee024c15687a0f19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fa3f874bf50a18229280b497f699f172f94e66ae897ce61220aa243bc7a30ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb646c2d6ce1868bd81c43b3f8cd855c01e628fbf98a0f08b62e1bf9e482bc2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b69bc69158f6d82eb963d79766134097d98de3a3ecb31e49c044895ad6d871`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `253f3c6c8dfbe72374a932754efb5e3f545e8a2fd3d576be1d834f47a4ce5c5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aef0ca13a32235f0fab4f8657cc3e4cb16e042f9340c3bcf88ee51ebf8bf5c7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `042d2e02a5bcfa40e90827a2cc74b7cc82bdab34b9322bcb0545f8ae4506165a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f19376da1b5b7922b799f8078f9e04955d1557abc5a61d2fc8ecd7b18a80b41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c75a334ee6155dc7c3f62699b95e7ce06559c79f0cceee11219ec3956104e713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab9985eb041b44fdf730bfa2f6d51b38ae589fe686efa50ccce58be0dce8d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f49a7f76601d57aaced39d9f58e8146c0224dbfa8a4adb388ab94957431e771a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f866931468e8c65229fd4a9fcafd72761d1d5b417ceb87d0bfba1a4f08864a23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5a48c626886077cc6f17efd4e327a4be8b0c8563909e3893e8ff6fb5bc610f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1fd848da8ac042a7bb76afc9842171f052411a2e3ede38380a6cbb54aed4b22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a82474a356eb4f0b047debef80af88025e440b1b0e0804579fbcb46578ea813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f09f26585fc44b45d21a703699165f199c04cbeb965620e01e036646792ca458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0776b8a18ac8423ffac4b2847b00d236237295da8984022aa524209b5055ee69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d0ac3e37f3fff3d7540579c50eae35a9cf34df9cab8807ec8478eddff010de0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `585a46d3867db8436edc25c7eba97dca43727dc9de5071a5caff57801dc64806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0f3f49070c21edaeb56636d71ef7281eb325bfbf0fc6d92bb88cf15aa878f78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1cbc3c61e734e6f7bd250ac39ff7c24df5daf9bf39f7026b72e5bc106d2d93b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecffa8769f2fefd35c3a00a1e7f42bf9460bf9825f889072ec5bfb8b91cace55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f227d696e695afc3f9d6ed35f19f7f69a192c9d08796b10de41b7d4ad5ea10c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf57d912033f87b8386b3cae1500fbc471b3a31d5d5e9a7a0b7d654a73d410ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `049ea2b3572b748091b50f1bd79715f0245a1fb2bfedb949dd33ab70fed8d7c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70a3fb0825732f64b9a241d20bfd30999ab049bc5dd8a69ba681ba705670c3d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cfc3306ed8899d0f9e95b3c11fa37a07b80970723a791a98b7ad95e8133cae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b93f9da9d3565c5935c1321083b38c3855cdf7bee977b981b5b0f00fb38c81d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1562888f86d6dcc1d916a0fc2a572fa2833da938217099061341978585d20c54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `550764dcfb42cb05651487679a310a95c3715149e5f903d8bed6fa72a2556c3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a88efce8fa1152f7c97c92ee5246e92928af2ead319ad091e44d8139fa0a5f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51d9e9b5afe287a5fd2844db7453c000f25e9cb32a51362f2b0d58711f06a9d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82c9b4f6c1ea7df2daf2d908302b39621a9b888a9f8e5323c8d98cc9f6e7cb27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e31df39f3e8b570b80d93348f6a703af179a2a1a1eb112464247a40496461d46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1a8d1dc75b7a39bc5eac5c925762383b01059d2bd90085bb289ae447846547d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d21f91ed8563aabea0e0c9310ec94cfa7057fe5fe15a3aa4e64e7bd712fbd00a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961ce1f001a998186cb7941c4dc5d7aedbec8a9cd76a51633c0fbbf3fe6f2004`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b28cd116d316895339661597dd6da5597885af25732ac8cf828431d363a8bdff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c955c3a551ef44da837cfd84a46fc91f07be177bace4ee5efe1d2585d681f5b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7e7570c8603c8b2174ff48c749f23397cd1814b51995275908cc8115279d989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cee94726df7f52fee88770a8207231745aab9cfe6a9cc5db5a354e5bf749765d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f440b7e5d69fb8306aa6f0d7b907b76d9ecb15ddf76ec608393e0e4159cde8e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7086074b162d315bc29d125a2fc356362314b0ff621b6c1edf18de8f2cb7773f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6494e8c0bac5ccb182762592d8cabd68b90cd9b5be37c21a0e59471adc61b158`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fab0a971d2e724e9a872695c3119d8aee5d57b817bb3e843a97cf4059ac5434`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37e05ca2c860a2d3dd863fb6178205d2dbde0e6b026cd9e3cc57ad019d89f4db`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a4f2acacc1e679a7f318a03881ccd63aec7d014c125e2a5f12bb8d6d78f28b1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `074dc844b51459ebbe6dc01f51807b9379421169bbe45257ba542df7b7322a67`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `833bb9683c1d989fcc47d10dde8cc16fc981a2b99d99677d73cc3eb5a837d823`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7cf3bab0532404c31699f381410265f664f1039cf14caee2751fccd01ce6333d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `51e1d1495ad811e699d47a45fc25d8228e4cbe5027568bd23fd119946c58bf3c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `220deff463aa5788f7627e4772a09803f264ca8659fbbc0e3e80b0022199756c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12ddb8e50099a38a2923c5facdcfdeea8c4c9435581a4227a2fc483156bf852c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6b4ec941705f3e2b26471fe5a2b3ae49c89017a48f491f1e7eb01c6dbee1d99`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c22c6d1ec9548c7d6229156afea11074a3dfdde38f5d42f8152053bb16d48b64`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07423a9ba8ac216a3e0b81874512b2a173154e16686c042d922727aaeda60593`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c13b55e7d76f12333c8334c57166863fa3c63323734f26e55a2fca1106305c1b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53281e25280cd86562c60c30545f3fcf1255dbed9508092bcfa338032934af1f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2db840e5f5518fae72e850b47429c4c6a25894589cb21c3861c035ead0c2b7bd`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1dfaff3537d0cb69ead19776e882dfeb459dbad1556e073340881e69369fe5f6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9478183b6d973e92db1d77133fe2e21370292b237f17b7b5139031009f2bc901`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c309277de85af3bbeec7953ba31639010eb3a8e05db6f78f4a6e9dd38c2fce8c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef0b489e4505ad00c4f9d7b521703c07b335ca1c54d3e431ee07618671750a46`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0066f58a0b22bf3ca9b6578745c7c2d7b2fa282ebe47a3361928ec33dc1a4790`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d6441d8ae4018a699097c1be618b8cac795995a94d0ec6061eeef695b8971d5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc9e23d83e889f4432aa030d6c6865e937d3d127abf415565077bcef8548fcf4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6956cb98f3b9c8995edd52d8ca2a54fbb8df048508742be6e61a91dc0d329894`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4656fc5b13bc852e5c1005bf3e7773722b422a33efacdf739ff7c3ddc059d93d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c6479ff0e7a0c794c10e7f193a7b9410960970b4ac30e170483ec86df41973f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9a429694aadd66658f4fe68bcf9da53213ba6b09cd27c9b7596cf38895bc975`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b50a2a24e47e39e39ad199e144c6c40a98b34867cfe21875d5a6d8b64331019`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc14a6313d95ef7f656060aaa2ed3fa5405ec1f3823c8da164e52b67808c0b72`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `196fe57ba1d2f5caa2f6bd68d3e7194df1d829199c80a306b3f751ac35d99e88`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20c7737c861735c8367ece0664c3386b0922cd43fc5fa75f8822cb663dc9587a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7cfe1cc3b6bce82690f9fbe66f1b763485de38519ef0f6649ae6c5b3bc4075ef`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63de2606ce90c08f1c8d1375c407afda4ab2691dc2c889be2f30e45ac2d92035`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d43bba9d7697b66407c36f084cfdeabdb768097f45a1a64c378dd6e08502fc5`.

I checked Go 1.27.0's two valid scalar intervals in `src/unicode/utf8/utf8.go`. Together they cover U+0000 through U+10FFFF with U+D800 through U+DFFF excluded. The Lean theorem expresses the interval as Unicode plane indices 0 through 16, excluding ten-bit quotient blocks 54 and 55.

I ran `go run difftest/unicode/utf8/validrune/check.go` on Go 1.27.0, darwin/arm64. Go and Lean matched the signed-shift oracle on every BMP value, seven additional boundaries and 20,000 cases per seed 17, 2718, and 65537. The generator covers both arbitrary signed words and the Unicode code-point range.

I ran the shared `go run coverage/packages/unicode/utf8/controls/RuneProperties/main.go` control. All 14 rune fixtures passed. The range-only mutant accepts both surrogate fixtures, which Go rejects.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
