# Independent review of `unicode/utf8.encodeRuneNonASCII`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `b0dcf9b606237caea727a0acab40d9eed73b66259ac935b81e0a43fde1d074b3`


## Independent replay

The first Go switch arm includes direct ASCII calls and produces two bytes. Every arm checks its final destination index before writing. The short and written theorems preserve the original bytes on a bounds panic and describe the correct prefix, suffix and width on success. Nine native overlay fixtures passed. Substituting the public ASCII fast path failed three, and partial writes failed four. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L377) · [Lean model](../../../../lean/GoLean/Unicode/Utf8/EncodeRuneNonASCII.lean)

The comparison passed 1,001 boundary cases and 60,000 cases across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed. [Comparison](../../../../difftest/unicode/utf8/encode-rune-non-ascii/check.go) · [Reviewer control](../../../../difftest/unicode/utf8/encode-rune-non-ascii/review/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/EncodeRuneNonASCII.lean) · [Comparison](../../../../difftest/unicode/utf8/encode-rune-non-ascii/check.go)

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ab9f7b7fe1c0f22ee68c45b7b3206ff5b5a4fd59d2bb86330879302a5e3514ab`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c963f0ca1cb5d98e1d0298b4a270fd22aa026f30d5edd6442a4d12ca2c57db1b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `564326c5e807f1c2d257571e88eb1b9485e58eed47ca1df16fe4ba63c4d2b5e5`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `7381de643bf7c498646c79e1a6f713b9212047e1d67bb0f757b7f6e1968582c8`.

## Independent review, 2026-11-28

Each Go arm checks the final index before any writes, including replacement and the overlong direct ASCII case. Lean uses the same private-helper payload and proves the untouched short buffer and the successful prefix, suffix and width. The direct controls reject using the public ASCII fast path (3 of 9) and partial writes (4 of 9).

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 1,001 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `04a5812eb46f0424ebb975007f282ebf9ea8c636b0be5562c41ccaccee20a03e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7aad8bba50844fe0fbc91e781ea0088163f7ef347a4eb5e90eda64ffdd215a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ce310fb12faee70c86dc5d24fc3b7eb071500f1777e06912dcfd9fca58732fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18dd8ca2f836fae52a564c91437e0a9e955ffe462223b2135272363001d3a3df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `132bbcb668d1a388663d61941d47159ba1bc492b55ef9b670020a86416f7b4d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e8fd237661436daecf0743776d7811e5233f1c69758aa9250364bf4f6a6ad75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8305080caf7dd3d5be4065acd9c321b77568785e124f8cb950277608def4d899`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `927c161855c3ef69ebdbbb47f349a0607568ef217612e9e0162469ed17c00c5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65bf54f7d13395c029bd6fb2ec047834afac91b9927e45a1756bafda6e8eebb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28638a50c9507858b61adf5e40751eb39d294aecd6fe718ec5758a2909075c36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b51923527a54f6cb3ebfd4226eecee2afd64df03effad34a059243bd04442e24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6fac10551caba02864b396c731652aefa23a9fe807d328463bc0d472f874a23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6558e772e43a19e7ded0bb1424dc0f134b937728929824c76f58d979fd16e4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfd067efa0c85f2d9ae6d47127fa06bcd355dcb641e4ea9b6c7279b17aede7dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2070b4b907cc0df810ef36a2bfcd9371ce7e18eafd45c318f3d9e00adc448ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebb93a2d54a14c02224c4c01d6dd7101caca180b4540f3381e31bcffbe13145b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `395a75bbe0f2234ac9b9800fb19e59330f231a69701a669e42a3da43bb1d9ce0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b8ba2ffb1705c3336914abb29b28d6111651f8a7e19f6a6132d05f8c23195e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3a88e6ca22e25aa2ec4df4ad8b6bd2a1f60af919cb7b9ac2bfe6471d2225df9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78419fe81019755e291b6cd2412669c97baa416701f6bc7d2037a80799e6da11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99676c945512feaa6a9dfe17a45a7b055001fda6016f55066f2b014292d236aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `995a86096bec433e6c23f9ba2c8c8996add595f97ba4075c19fa0eeacca48860`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72c39a62bfc60a95a7ddf169b496ad640667897368b038b293ed0c4f417c33de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88f8e9e5757d78c85a6e6d2205273d08fd10714c13c18942752e4f4776767139`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ceeb53a8fb7f9e97841e58208c0d776d45090651998a191286b46afeb55fedb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0867202f29c5dc2fb4fae0332154150c4d42de01428b5a29ae94aa08678799d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bd5d685dbb1b1af0ef87d6be9246978e8ee2866724ee01cc10df9387cce2b59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5cc1a7da1338607239761278bd440a5ac6450fddea66a15472ecff490e325f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11520983dfe40c3ca2c0bcaa7040c05bf7599027dcd4c9afd7616d9581b54050`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dbd3f82737c131260fde3b78526e81b01990682683ef7d81309bc6aa144c2c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79832cbad03e50b4be8d22f73d1e0f36e095ba6cd15ff74b302cbc26479ece37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13b0745162408a27c73746038e30bc6a5312911deec740f5942aa26fe4334ac7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee1c28a2ad4d257fb40e16ee9d102e7c5aa84835ae313a9b810e0cdfff2f670d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c852793690910adf3e17892de3667af80fe72dc009e260a74e3e7cd13e82b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e0bf58439c128158f46d080cc740cfb8cee2a9303f85141e47150941d2a4548`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daf4721cfc3ef099d72592ce251c97372c383afa83e0d1e6357ac49efaca43bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5143688da9eeceeb2a0245e6659033a5edf8384b680b48e7aa0e863b7c60e972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a38050ac1a80c6f05c3b15df8c5faedde46e8b7afafb6d2ede621e3f8b2bafc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30efa998512405b23e02c1a817fa8e54de2218e9f663a88f7c3015328b436872`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67ff76d3ba3e1b926e517e76392f466e0d79f26cd6559f517020cc3433faa424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00ea5f0821af83232d677a945e1148f67de90f3765f05850143601818b5fd87a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5037158aae928cdf43d3a6c8e4253d8c53f2f74699ac8d841ce2f534eff5f91d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4ec97853362b604b71eb44cd811efcbaed9b4778e00163b6d6f6cc7a2db0d7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffcf7e802ddd556e8c2346eae6c21d5eedb2b227ac01d7876a45a75047e7993f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfd11d754245c15c92a43e4ef7c59554b5fdb0bb92c4b7daca26e49e0d3a183c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c10223879dbda6adc0c71043bc1a845b0fec047db3b286f52a8cb7ae8b09546`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2af70840d8da5da2fbf69fa8cb94cecbdab411f7b32fe8f3c65a8c0b6d039326`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90042b57a4e4232f48edce6f7a58de7ca49dd2785cf24acd948ddd10a9ff0fe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b6d8a9786e9ebe5d1a5ccf4e1657784a4ebd041131ceb80c4613766358aeead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12f42109e5bde87d6db59f8269ae05b9fbc811f30bec162381623365294f0ca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `888c135dcc791f6dc350aba54baa670513e2d3fd0ddf3ec8a16abff1a839c0a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e3a21f95f95573a0228a808aa41af90b70be515f5453b1c2f96c1d161930a59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b0a84b884ff26e15ec98078c2c3550325cfd61314a3aceef120d388d6fdd1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9aec3b35a190b7a953f0974dbaf76480c08544a9c184eaa3e3b3c38a2d4c3a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e29d2fedbf83cdceeb097adfc37b293a4ea920261ef7b9ffe405a0794323c9ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89d97ebf27c3a7629271b4ed89b4afcb8ad965cf9c5a7505fe6000d124bdecf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `376c7c569fa492910c26e37f98ba00a45c6341d56b51e3dcef1f15bab1709044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12d7dc89dda063c0e743d7950e4110a9f617b386bd0701c25bc18e55b002da64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cd4aa0caae61c17bd436163215d269c2a49c0a57b8f99060d1cc14149d209a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7b7f9535a7b0385a429a9c167e831dcc58bfa18ff2c31494f64de7c09d77c05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9f8e1ac2a66d13c73fa16125a401542c623fcae924bfbc663503c81d32d4839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `207842c1239ec5d52dcc398d9923f49643969ac4256a17c3e8f63b9aeaf4c921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d7d1df77b1149f07ad5f1bd2e5c375c6eda85369c47643e78d5326f107ab5a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40f4518ca3642499aabf683d87f3a5ed6222ef7858b60dba1b8830725d2d83cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23d75de4e53c544d53ef3d8c856e574d0a457dcfb6c6fe2d228c9ccdd2e8389d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e07abccb6224f5902b67d556be60dd2350bd0bfce2e0e9f6d5ea362bbdcd201`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50536495160e5ff1ecf961d2a50213bb27037e95f4786a3c569e44af8b2a4340`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e8a6fdbf1184e7ec918de2b966e9918155dfe2407c20983ce0d153e9a1fcb8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f25c9345c12471a7ae78a609f351ff93af1868041bb31a2626231fb8ce3dfdce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc8aa91e046f16d62beec4f39290e9be1b6cf1bf6e31e318b81cd51841240e22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33726230b9f55334ed615b25a9e4f807326348a051b894a4f622b5320436ac4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ded0a6acc38d8fb7b8653a80bfc8331b0cde49533a981bd3d8d0a37803189b5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ef5f5d472ac46e604b4c25d1686a22dbbfd9f737c0b26f8a3c04a384254ebb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd3cb942663cee2b47d7d407a5a606e7803e90aac395030ea6326ad39189b4ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56b849695b4537cc1f3b79ba479e7d3e90f85c6fd0ddb50dd786d76e3a0796e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `203d54f3d1b1c44491d2f18aa93bd01573cd96b5ce5debfec682960781666f8c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0433346b7e8330b5a4d55409f1d796c20ca5600f6fb06c03521766819a60deb2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aede3d3c1fd27de26704d792e028a936c6c7123de9d940614fdef55f4d290920`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49f9e9c62ebc7c2cb24d4f97a0d48281d43caf69aae6e8661ce96e770c4c4dff`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `338da89fb48acadc00a021836ec4547ac8bdc899994144ab06db80880a1adc61`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `680db1f445da4d25c22b7d970bb32d8f71285e91229cba980f6755a34d9767c7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7514bbcd2145991f3eceef3177a217a9a2b414720fa8af06f72321351c6a52fa`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98b52271e05f94ea2d5d2e5d5c37afeee87797c372e68c0830184431328021a7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de87db431f8c269d9f7bd53b1ee8cb3616d405e30be4d3fb82049268f6769917`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a07d562d7bb52c1c079989339e5bbc9e74a32457c7488e63f0e5e1ffb40eb467`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `939424033955736a4f41795607df01471489bf588a9567c9e13ed5f37a191176`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17755e1aacb7697ba07353f194e2ebccb39fb2845a23b6c5330b661c5188a56c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d437f049d2475e3152c306fba29d2df2799cb99bde7acd1e66c817830d000681`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9fca591879b1ba872f6c6007e98fa2523ff2362822ef473fac4d5c3a94bfd0ae`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b708b5efbbd67cd39c967231ff39e3056840583371dd6f500754cb4eb089241d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2778b839cf5139f95ea7cf11ae8466e1e4358aef93eee4d757c80cfac7137cc`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a1f8c1c81005c5b8e5cc6a3008e4889544a583b0d4657a47d8d8adb152cfb2a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11b22761b9b3b95348a50bc30e9c882aaf21360b0b5c4300904e550dd38455da`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50a289b829bfcf4aa4c3d04568a4790728154a058b2a1f901a53b416b3a7119c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c826c2b95ac1b72cced69a1f3de1628c46b3adf1bb9ef9f6e95fb869e247de7f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aaea95a40d7f845619d0aac2f88ea45dc82ce95945d425ff3c5c259839037fef`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `451e6840c226837b8e2c0355b6a732619c6b89dbbdf896151b88cfcdc53786d2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3d99387d5a3afa020f82c2eb3eb04e888535fa71fb8b622efd397561c7d9542`.

The pinned helper takes the two-byte branch for direct ASCII calls and uses the final destination index as the bounds check before writing. Other branches write the selected scalar encoding, including U+FFFD for invalid inputs. The Lean model proves the returned width, written bytes, and untouched tail when there is room, and proves no bytes change when the buffer is short. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L377-L405)

The direct same-package overlay on darwin/arm64 matched Go, Lean, and the byte oracle for 1,001 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. The boundaries cross all ASCII values with lengths zero through six. Run `go run difftest/unicode/utf8/encode-rune-non-ascii/check.go` after building the registered Lean executable.

The independent control passed nine literal fixtures. Using the public ASCII fast path failed three and writing the bytes that fit before panicking failed four. Run `go run difftest/unicode/utf8/encode-rune-non-ascii/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `c4e35ed2728f0c63cc040c665055a4f600ce30e96523d093b671bf7f40abc61e`.
