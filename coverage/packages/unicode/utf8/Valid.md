# Independent review of `unicode/utf8.Valid`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `c7cc47ec29d37110d8dbf41d89fa358bee0bc242bc914c815e0d0f76efb63307`


## Current independent replay

Go 1.27.0 on darwin/arm64 agreed on 66,604 boundary inputs and 60,000 samples, using 20,000 samples each from seeds 17, 2718, and 65537. The model preserves the strict length guards for one, two, and repeatedly four native words. Each packed mask checks the high bit of every byte lane, so the model uses a bytewise ASCII predicate. The theorems establish ASCII acceptance and conditional valid and malformed non-ASCII head steps. The driver checks acceptance of whole inputs against an independent scalar oracle. All nine controls passed, including one distinguishing an unchecked ASCII skip and one distinguishing rejection of encoded U+FFFD.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/unicode/utf8/valid
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/unicode/utf8/controls/Valid
```

[Comparison](../../../../difftest/unicode/utf8/valid/check.go) · [Reviewer control](controls/Valid/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/Valid.lean) · [Comparison](../../../../difftest/unicode/utf8/valid/check.go)

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4ea759537fe3f17fab35fa294db114cf3945e612ce8d816e5de299b6629d164e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `fc4584fee88792ba5860e63f0a5e9a32a3028e5aa2b9d687804294fc0b1181bc`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1b782fc25e215e92eccf71ec3e20b744a55859cf23fd5dda6e2bb07b75b7ae6a`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `d101bf1d34b8c8d5a923c3e60b34e2158f2df2e008b762038d9becf07344f707`.

## Independent review, 2026-11-28

Go reduces the capacity and scans ASCII via strict length checks for one, two and repeatedly four native words. Lean preserves those guards, replacing packed high-bit tests with equivalent bytewise checks, and handles non-ASCII through the shared width classifier. The theorems cover ASCII-only input and malformed or valid leading steps under classifier hypotheses. Both unchecked ASCII skip and rejection of an encoded U+FFFD failed one of nine controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 66,604 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `5a5d71adac2f8d3827a72f76187a6bc57ce6e56228bbc1ab65c6bfa0b356d04c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4e4c6ac4e0300a39bca9fc9b5d1b24ec3a05c6d9300ccce40c6c9ad0563d0cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0c8725c9d4c1bd31be50506d9cad2024a179ab0143895b22e90ab206e1236ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02efc72abd288eb89f6392e3e4bc7ed37506682062f24dbdc019dca458d1ec3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f0725e13812bef13973899570051a73f7b608b3cf80c08ff3204087e48a37ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57b8a2c4ed198245f4c896cc1dec1c0c2c26cb41d532eb5ccf5529a8f2ae31d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `875de688cbc4d4ec51062f312eec58541ddbdfe9b5d9cbd336c938a4b5b3e615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96b189d2f756acc09236543445a8dddcc5c3ba2502b28bd3cbc4e4f24c2d58ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `178a07b5192e37f0b1a4ce02eebe89649bfd208ab79875b163e38440c771368f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `400e102ac92252ffbf899a5454cfd7c094b86dfc2357fbcaf6cf9844f8e4606d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e537ec971c12b36708added9710ab948af9273a2ed0668c41bbe256f0f2a4a3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `764700c043d271d42e826f72b63975ce6f7938058087894d2e7213763c4d319b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bea45ad8a9bcfe7514448d179cc428b2da3c25a0be527157746d4a576dee38ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e342fadc3117c370feb6ddf3d17342bc2abd2fead7b7485a28a12967af5d8192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7604515197cb42d35e933bd3ca2c4dcd81294bbe91e9215b80d790a36589d227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dd09f9e9742b19712df04d9cea71ccf4f3766dd811f252e03ec2ef2ca204c87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `275de13eec334befcd73d33967ed4e32305ab33b088ec51d2b43627c232eb728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32ead1c54b518d9a7ffc433deb3da0a501c85cc83ae08e8a635f3f06db1f2771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0416c3193bbc3ab3e7c8799b2bc2ccd171ee5d41790b5679f2fbe8b4175471f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb0a8a84f3089579dde720d252112700ddbfd0680650e9dabc2148af6e74552e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd415e8ed7c67dca7121e263d7250831b3cc970b0e4ebbf480c8ae911ff6a361`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78657abd74f0e8f7205faca5474ea2e54d51e5528f7acf4567776618c2f824e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfc3496b6b0681932654c3b1673fb0f0d07707071e302f59b1a0abef7c296bfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1441eebbc916f97b759aedd7bdf31910fada0827a10b8542ef132467a904a083`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91fa84df834a0440e8623a1dec8b28db6a32c91fb99f834c10ffe27ee1112d5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f8c77513ed1b18cdd6cfd61fe9fe136f404ef50cd3474015c56201cf7b6e5d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0abeba87605c77e43f15d4c66b16257807b48bed8c6eaf06df7f159313575ce6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b021d8e7fee4f7848c14500b74256ea2eb9c6e51c81c107d47eb781070810851`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `814c20cfc9d67987a2a0b45ae09ab5ac1585bf5577a5c318fd84b4823bf7f604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac8ab38dabebc0ae95e1aefaa6502e10ae61ec180f9dddd444037d1f2bac6f93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a08858f13db536b075c49b2b0e8c9e989859001c39c97d18e48ad1582c497a34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c8ddf5e1761518c7b705cd4bdc8758f4d9870126f4f18092f6aaa6a5e587cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db85d97dd0ac4f1d2108cbcc92a44865b3c60a245760fcedd2cfcc3da43c4626`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c00c93e8241e4abf8da2fc4e763823e0fa83387850e7f2503d28d6b607fdd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c3b72d3fd37202964a0e72f07745d6577850b6d9066f114443fd293e2442d4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4d30da66f1e96891d12bd37ed78068f0ea21fe26244a8de78f0296460dcc7ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2701e1e3d4a4ab046c6dfdb52e6c476d69c72d6ca127d96efd9617467874cbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `838e62425bae37f97c8623e32d4f35bad5b26a16ffc10bb95ce7b6c39e34926c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65e1fecc1aa7b9b951a3c214a9ee7e3bdc7962f67735927f5400d3aeaa455936`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e6489188a5800b62260b7126f782439300a26781a9e46201903158d89afff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f36f27349ea6ae552c88e681f1136485dfcb8df04c9a91ef0b42cb1339788a99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `231eeed772e85e25bd6e8445a0b8a594718cd79f2103b808afa69c82bcebfa2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2f2c8a5726c29e79c927e9f7461ec661e622b51a6def84bbc642e360f755121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f97d3d139bc66c6b702809a87833ab6f9ebde3673413e4f2586bf2dbcfbd3d00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c3f61e8beda1b836bb8d991665f2c966963e0c2525b3fb578dce3cd1357a722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8bbfa161ef427d6015aacb8691b60ce79ccbe2ad540339c2fa54f5659e2258d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae1ee0eb231967527aa7bf54881a66691ff1dc7cf5bc51d123dee5eadd98167b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba9ffcc3e2e99086ac0dffc5bd97901a879c3d10a0283d7a10b7d36ee818bc6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a80a513fe5298dfd8ad9c333026d13dac6b464bcddd16f912c66a228933015c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `466c1086ba711daa4fb0ac1a4aef4b32806ae0fe6ed1c8864f9ad21e1b26bf86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2d77b75b105205a37df2e6039dbd08748169a689484b709a7c51ec6536d9950`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baae755ec3673b232a32205c743e7c9cfd69ba386ca00166f5b3bd9e57874a79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8653cac7dd79166e740155d2d8ae74467015105cd7fc2605e81496816294d272`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9efdb9fddf3b5d431d612756cf568097cc7b4e5e4424ca9f5e40e7f8d5680d47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f223337c622c31560e2d69f871dda59f486c6e2e027dabc56c0f506dff29c125`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cf7ec44cece9bdc0218ab114b5272e9ae08023a4efa5fa6f48abd8807569fbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8bc2ca4102158a04d20604e2e511757e2e9daf146e23311354ab824f114aecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `719e85cfb3ae343e2d5fdd47f689bf11bb58b44f917e1f8dd1ac92b04185cd7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aee81cc32971a3b4308c2a7a3109b94780fbe8b23aee7d001234672dfedf3fcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48b34183bcf7407f819b5f602e78861f8b45962b44e3e25062faa4f42f30cd46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5ebd7c11dbd3f1d1800d5432de7192790070e0e304ca14605b9a8f2b45e6ee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f53cbfe2c4e805a80c92460d3a552726391ac389efb002a761c55686672221e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8693289055d0bc5926601aff50111e01c5653f1b4e7ce574b1f046e48eeee909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d89e010d10dae9f6315ce93e41e7ee67a5b433a07833194c048cc1e2d7a03c92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddecbfe071e9c0c4d3368c7e519ab44f00b95d542b66d3b51e2f212c6a76ebad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a81270261a684d35b086787c763b5dd129e13a5126e06892758b7e18182d6f98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dbc8dbf4672839ce5d78614118034c930022fa51897b515988b31260e5581fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c02d1e0cd767edbbec60935cb5ad660452907040c2a5161fdf2223f8b7dd2da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9f2e8c17b7c6aa3892eb1b9531b2480231515457446131d354ef8a90d8f9ab8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `630909faff8a3abe1f4715846de24b827392f906a78c672935022993aacd18c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `583379311721533da6718a1ebafb581a5a21bf070af498772d381ff3561e1aeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `829111487405f7f8924217864b8b90af395154ba46821492f804c08e3be5a371`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2304297bbadb514fe57fa13dbc26def55ee9d4f4efe4515942c18e6d4c4b15a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `859f79ecb4fd22a7fe8fd37a8a6d04257b11432f1bc39fc201f9cf23a7eb4a8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6613535ea663a74dc6a022ac05330b734b85251831d3ecf0fbaf0dea64fe7f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2bfd2f0f989030b8d1846659a8bf2a09e60e853d605c48a07c894007d11c08b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46ae9291ff48150428c88b05adb5713f7742fc70ace869610d3bf79f72740209`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a0548bc3e756480707239d832176b0816685012108d573365d9d31c37d7ad91`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a81262e39b82510fadf0a6d21f85229fab8234db4d4ddc355dc445d35dd5371`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a62acf01dc391a7df8b095bcfd4fc99fd70451e13b250d6bf48ba26618f092d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca22875050abcf1aa49f573924de1b6c8177ad98d77a7f23bc489417a9547fa1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d353c26eb4dad81b2cbabe751bac5f03c4fcf0913757377f5ea860f2c047c462`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6c6093b5011adc32e5611769add203718dfdcec9aab6fb7ae4c3759b33d7321`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52856a9267ac5456d36745d2d803c7fe5fc648cc6472674f51d84af22b8f35f8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9caa270047797740a4c91314322232a6e45a2fdda790e33da15c51e8166b6d03`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `886940417a0411a13388b3c263ef2c670fdf4d2b14f74b33d3bbeab307b092b7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `795c0aa0f235a686d0a9f3de0de40d8c78b4a95d6789cf7507c0215b3e0f0129`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58e509bc7e53fc2e0e61124655e5235a67fecfcbd4ea955a8232e4b21a728622`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d74da0457fc1325a7948c67c12553188caf8ae4762fb8d72d185e6c0e4b9d818`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d3466543848dce442cf1b1cff2c3ea8a208b22de958bd43a15e980fe774326d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d77e41e0f2957aafa60d0240884948734e1c45a11da4d0d19d3deb03d00b718`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5576f5587fbdfc6b6fec267186b4d1ffe284d33e6459be3587b3b30df4ab1685`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a71c248c27043b0e143225dc501bedffa6279579e2dcedcbdcf65cb77e02c953`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95b7531a1d771add12832283c59882aff3daf1b5d7634c51b4204d9cf8f33b48`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2f971209db653923e433f30d87e6df10a9b79af9ec74038e412fda38199233a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d9cf86fbc15f70f04583dc21f2948abcff3b6c3cf2c6dde1a120fc10be22da7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c01809cd45f0093b864dd17b404a021224b4eb90945c8ab010e6b7e733363cb5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef3a64084b7bd7d8d72de9faa8152d7a3c5de161d23c4c9eb4fe779769e995f2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59d63ed288ae6a279700fd1028271806cc327ba5404366683f1e32768e3dfc50`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c400b334aa80211377e403b55a4f3931a72b2b4432cc1b8d4ca768fdabe6acb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75513caf72b12e012164b2b4e47b8caf18859ff3e79412db8de6913f3fd2c05c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85554022861a8d93c859c27c0ffe1905538e899ad097159ffbae9bc7536cb07c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9fe112f16736660ad95ac366acc577a8a3cedb9b7510a4a10601bd3e5adc4f3`.

The pinned byte-slice validator consumes one ASCII byte and then tries blocks of one, two, and repeatedly four native words, using strict length guards and a high-bit mask. The model expresses the packed mask as per-byte ASCII checks and reuses the UTF-8 width classifier for non-ASCII bytes. Its theorems cover all-ASCII acceptance, empty input, and the malformed and valid multibyte head steps. Correspondence of the complete validator with the pinned table and packed execution is checked on the differential domain. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L460-L519)

The direct darwin/arm64 comparison checks the returned boolean against a scalar-accumulation oracle. It passed 66,604 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. The boundaries include all one- and two-byte slices and valid and malformed suffixes after ASCII prefixes of lengths 0 through 80. The native run uses eight-byte words. Run `go run difftest/unicode/utf8/valid/check.go` after building the registered executable.

The independent control passed nine literal fixtures and checked the input bytes after the call. Skipping a word without checking its high bits and rejecting a valid encoded U+FFFD each failed one fixture. Run `go run coverage/packages/unicode/utf8/controls/Valid/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `60c2d9af3befbdd4064e2b24e044f2371972b4cc93cc5d44aa03920fafcab86a`.
