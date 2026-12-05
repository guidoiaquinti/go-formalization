# Independent review of `slices.Compact`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Compact.lean) · [Comparison](../../../difftest/slices/compact/check.go)

Evidence SHA-256: `7cd56539704b5552855d28af4c31949de1d4956552cb1d5f70911e542a890d53`

## Independent review, 2026-11-28

The Go implementation reads original adjacent elements, moves only retained elements, and clears the vacated suffix after a duplicate. The control rejects omitting the clear. Nine boundaries and 60,000 samples passed. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `52ca5e8b82522c708ddbe052443976119221f7c22388402faf3eaa664dcc486b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7127c5029d923ac882966280970473348ab43f01433ea1dc3de02de49a398317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8acf01d148f6d8343cda5b15806b23145e7025efaa4ae8751b8478afd2854812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `997a265f8736d53bb4c4cdcabd83015fc83e3694712fcb1d37ba1156d8029415`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `add6c2fdb4b30e239679952311614bf7969cd2b26e3e9248d719a9daf1d02c10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdaa515ecb2113adeb8c168ab19edd443d5c6d1d72fc26d8a657ec3b6ea735c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de8928eb64d9e9cb9134283fcb56d0489b487ef6d00c4c12890bead9cf2341f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae9d280a797c5c00a9e5e630f4662e8b8b4fda2250348eb031dd89fd0801975c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `055bf9c5409f0799969acffcf695063cb76f7e04a9127fb3f1c14f417fa1d969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a205af9ea7d5086e617e55d255f79ef0fb0d553172bc3362474ad7d1c7e3d5e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ca907059abf143159ab788671e976d8f91a2b6a4b35a488934e848e903152ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a81d6ea1650eaaf330235720210b8c09fd0b9ea290631932ab4506209fdaa31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecc94b2ce4d7ce511a72578706ab2caaed9988873f380136c3a5af97b69ecd1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb2b031bff4fb2f5b97b22c85a44d6e2291b7394bf900c2ff70ac01a867b1a62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d900a0a9e219189971f1fc9012a567e86e7b401d1c338cb8d877d83a470af0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f09a34644a6cd31a51806b960c4cd43a2133af4e481ae913e7e7a9673abc8eb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db3333e89c97e1abbb96a081c1c06c2cda10005c9f9526e8b68e4ab7c71a240c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c77d02bb3a85197a7d22def288da28c1aa8f950ac69c199cca0749baa5c8f96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9580a9ea818616756193b2e4fe3e7ab585765bd0b14b336b585916e2dbe763a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60071c0b42b7912efa7ed7a2d63b975b94f6797a7ef844fd715c1c113e2066dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0fdd0606f7aac62bdd13c4c674d349cac9658fb2361ea436c5804d24729c7cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00b5bac2af53837ac9f33a3617ef49534a2eea4c44e1210f83dcff7f108a7964`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `745f98b57dcaced63a0b7ef79e749fed0de44aea5e073d731ff7bb43da635692`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f49bf0e3cf139916451328c2183fa9e447be73a43f4ff66f704341f90986d322`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50826517be255f40b699e212667e20e8f61c3a344d10563d81d860cac7317528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c19a1fe7adf58056fe526f95b0ce27668bb6d619626fca26f80f2b1af15f00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99e7971fa063def7467fb171db8f1567bdfc64ce10c87a903c757580b5485bcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc270bfb30a13545e3283bdb5d9e98ce1df81400ca4a15023ea6117f6d9a8145`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8da405eec48b8f3000adb2dda9ab56eaf151393904de3039cd3dbf246a7f7f3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1cbde5d4e037c64dd6063eebc597ca2570c4e0c7bad72d9bce5d05035dcb6b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cea467ff1d6677893d1130b15c264d996ad806e2a6b753e5f58281af4517eabf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32eb8de3661baaa9d3226290883806aeced892631b447dba579f341ff6beadb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddabd86319216fdf17dbb5dab1285b47ad6c1b7d9c9f0d5988bb16ed315d5572`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9450831d66461688b14c54626b91a725c1155ad3a16a6ff83a66cca9c7f83bbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ee9f98f6a32874da26a50c1129f98a941abff9cdaadf5c5c7f9a1e5b6140b4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f70c62bbd3bcebc0c7e889ea6b43800318053bbe1b4405964b7d1e4c6172d4fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76a1e6b2cece42e0567bf8a42210af71fc8b13021690ddb1d2d3a19a100fff70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22b9334c42a7483a10f72af387d070b7242477c6801fab82dac9c4363456878e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d121028244b489797af4d76de4acf7ac5d6c29d6b017a5bc042b847382ec8430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae101dff72bc6fda1cdf586ab90384962362e1edba567f5b81a98ec92b2e353d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28a48ad604725aeb1733b72687edae63d3a05e1a4391d3b261d71d984cea9462`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aeba31673ff2b8549572b6f6fc821a60f8eaed3f4bd4c94428e3e78a168f462`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fabc3f275417796b5e476230e8db6d732367223060a46d4f9714b7ddf7f56316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecb5afe9ee3e37b1e4827181bbab25fe4c3a04b6366ad17f0d5ebcefe21b46f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e51114e9d2d62dc099b6a45e30c5ec66b736459e45b92dd427b49fb45231ab27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fe6d05181424f7de94df120c197220164af5f1a3d9683aed0605c67798db2da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35691e18c1a057a50c47aa26a3a5694be9d673976c2173cdd010bc50e69703b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09ff07e2b7d595b4809a214e4bf3e1fa2e110807148b1a1990519dc9f143a38c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e556b375a235998ccb2e2fda5b27b7c713abd6299b0a039a9c1b1423cbfc3309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b36d48b2300e99c311f61696e60ced2a4bcd062386be3b75906f6b9b7dc4657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f969291e34841bc838ad4b2436a455326dc475045ac6312a1a1d93e1e8995ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ece2cddedfd0197b31537409b02d718a6d0ee81f99a3c44440b35dd5d4eefa77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c82ec37fe90d497341d3b61f3efd1da80780ec4e29eb4cdef5aff9ff69a8ce1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bde071b2b54bab004b412e2c1a9297778c6b3be3c3ecd2a0bcdd44309be8ed74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fa8df0eee3b158a92cd14d366696620bc51466818ff890df3d2a9d8f7e475f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `effc6a3422e0e19dc7b796aa72cca5da45a96c4d5b4cbfe006e9ad09a3139600`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d1aa837d640c1bc30a631901e67f44c71c0e0670326d48d4bdf09c771712eb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3269f540a0e761bb7998b21489714a6493e44a4bb67aa71c156a7039a39171f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2209a0fbe02cdbc8a781ef1c17504440279f67f9d3c9b80aefc2be2aaeb3930`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f95ad9916676b748e193a0bfbf79e06947132d86c76cd84865654a83b59377b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b8ee03292a1dea5c2bc14cf66dd328590c21a7286ed36ebe5dda80efdb99439`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da9e69ccbb4cc3f5b75a91c0cd7b7c95b5123a83d7f22cf629d2323ed2ae5eb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c79700533f5b85cfe7f196088b7675d5e99791ff2870387eb63d87ddaef6a69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `941a0afea5bb67290795aa6567c042c194a0c71d0ffe3cb69bae78b32acff6d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ca59c04a2466d657c2f8ef1fefb122d88ff3f5aacd21d67d4819262eee821a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d83885b96fddb83536c1fb4f41ed6b7cbced5796fa295eaf2f386c3b89bafcf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f38e4ace74d0d638e0b18fd54e6c294f7cd6d95f9c287f89ed00fc9ae5fae9fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5638fe5e24eb363c36c5edf8deedb212334e5ed458ff300165a9e2f44f07ab3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a89f83ce2acf25264f0c1735f6bca6c9898a107d94a55597091c956c11d7bfd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b31a2f39a1e6f382ebd724b682064b86d1a5d33bb33e2cef57fd84fca1fb6ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `700d627e13a2df60d9abea8f07dbf3c16e95009d9bb224ae3e67923486620958`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d59ca7e1afb43be7a31a9a1a4e3c319888c525d9cfce8e194ef628cae33bba03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `915c35ef7274822bed77ca44c258a7587d627cc2d117dc9bd303a8b6e00ecd2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe79fd7097543836ad4a4d278a5aa5e49328b08162c340618239ca5efe976733`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cc7371e6bb28981127fa2eaa81dc7063c83d906b41f20d89e717abb004a1b30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e47f5e7262c8627ec2ba1e63484a11d03df64e586b66d5b58606b2a6ff5c3d9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c978f6a48651be39132cd0db42ad6893e09558703be3cab06d04333907c06de`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7be1d4f9afb096fd158f0ce4d976eb5f732d3736e407de755f2042b8be4991aa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b92a9226c7e24d312c81d46b6460b6d33b1b647fecf629b705501a60397bae1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0a86f756865c286dff94acaaee98a0e11465b9357f918c051af3bc89d0d90d4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4da5a622551111f2814935b2266fc816f32099f2448059f49ca847d74b0666fb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18c1a3400c5b36c699620f1b52dceb632259c706105273f65899c65e30981a61`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ddc7cbeca18f2e7f5616e4c0eba74617326e8b5f6892a41dd17e16f39f183f2c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `661a48d3706a4869f02eceb3933bfb2fa5cbdf124966105c28a793f7d272554f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cf5841f20f4b177a34441d766a183716f14dd861f5f0f81f65ac72d3eed38fb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c77333807c053d062668d754adf20033e07607ae278adc119e5623b1f1f22e18`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb57feb1bb3001f7d18ddf9f6326fcf0585291ac8ea083922cbd3753ccd328db`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `167a4a14f0a34e85145398ae90a552a22c909de13bfdc1c6302c569a0e503c94`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87efa668b1a06c64f9442742dbdbb87cb4308b40d958ab58eebb7e4d31e40184`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f46cf1dc4b5ff3f4c0190a4b30e39a12b8c57001dec122dd302374978f172fc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fac47260bc048d9f0afe7ba4fed749eb981655e6a46c26532857290be53a5034`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f83b5b37f99d8556c8b3fbb8e40a6dee1d9d8a09c1895a833493b4bda9425c2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6c7b25657c6f29a6f8861424631af0488852cb26e3bc6ed0116cd78632e8e11d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2ff044108681735f2b54415d39d7b9cbfc8576653516f33dd02028d4881e298`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac6651ddfc4806a314ceec4310f490ab87eec628141a21bd89deb4de314dfda4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55088e70378efc361459d07d723ebe7dff44784dd377415485ec0f0b661dbd33`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08256a5e21d341658e7234a0b9639be03be4cd9873e5f4d0987bf67883ca1c2f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2f829b8f71de3f2789f94afd3415959b1b1dd3c72fde67b6bddd6f879ac9444`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e8db2bef572b2f7e505ba88e1dbcf6089c005949397e534214e759933ae97b0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c00303a2bfb1d3cb81df120c7ddfc0aca84a868e1e239b592fb803b18d832435`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8640565ccde87e570784f1ab221c08de81fcc3514088dc3fb6862423cef345c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e52344d7a77ba8dbf46cebfc539b89a1b587905e93b8aadb6d162aba09e16ee8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7506d5c5ad3f263a71a3eddd9cee1b7b02b7b06e3f9d300a13e106cf1da546d1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2423771059a01dd09eac14600387adbbe5b9740a29d8431dca65178855dfd20`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1cbc776a7bb7426ef0c4780a259211f512f04a656e03f88931fcf5353f58307e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37133472c2f4d25836b935aa2adaff05a0a6a2ef9fbd8c000bd3b65c0b949b5f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7490fb554adef0c221db48c5d4c9eda2eb630c54c2736d7ed0eae2e97c86937b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f25b5ddc956a9338cebaefca1dc442c5bd8fb6c9ed54933288fae8f5be33efb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a187ac6af31ce863a7fc90e741e9b4462219399cda4f419cd657b649342f139f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `122b458df540c4ef603c5319d70dac2021307641b6c7b0551363350f17d7d522`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c7c75f985ab4ddd76598dacf097bbab57cdd68fa1f3191697abe3b9ea8dd3509`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ae478b3d546bae2586115ef0062af4493b929f36c2a2c36e5bb360964a19081`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc423f8b3f6aee1078e2d2afb122f99c1e72ef29faed4e247fa16be044f34fe5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c020c8ad8b4415aa352d6ecaad86b49c0fc6d38201335cf8b777e0d952d578e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01712363827875116481be861a8833b15963bc16a311e8a55e3730255532d280`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcd1c3942b83d960fb031e48c13461772da4d9ce19672b907f96c52d82e715fc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa0a902c64a31c83100bd9509f3c23afb7b0b556f4df183127daee869c17f2e1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `443bfd384202c8f86c5eeb646379b3fd3461cda9c59d41a8f7b0ef7ab7550e42`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70c6d3704b35b2b0489b3dc77230887287f19ff80b56988509d386ad8aeefd62`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfd8b9b53131ed6df8f01194f5554396e9e1c9834ffa0bd8ebc6b176df78bbd4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `add0af569975bf084be2a6021478f3984f364f4ec98165d9af9c5b483c45506b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7bb9fe31ce3d4a38a9873cd27b267676668e5f573a2610072d16982d4b271265`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3de5e0d42f21b551bdcfa9c443394ca6c4e3d092e701a9b638af4edd8cef84f1`.

I checked Go 1.27.0's first-duplicate search and compaction loop in `src/slices/slices.go`. The source retains the untouched prefix, compares the remaining elements with their original predecessors, writes the next retained value before it can affect an unread comparison, and clears the obsolete tail. The model relates the result to filtering aligned original neighbors and proves the retained prefix and zero suffix of the original-length backing region. The registered comparison uses named int slices and separately observes nilness, capacity, and out-of-view cells.

I ran `go run difftest/slices/compact/check.go` on Go 1.27.0, darwin/arm64. The comparison passed nine boundaries and 20,000 cases per seed 17, 2718, and 65537. I ran the shared control, `go run coverage/packages/slices/controls/SequenceChanges/main.go`. Its offset view compacts [1, 1, 2, 1, 1] to [1, 2, 1] in place. A no-clear mutant preserves that prefix and leaves nonzero obsolete tail cells.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
