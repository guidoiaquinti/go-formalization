# Independent review of `math/bits.Reverse`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps each bit to the opposite position. The native control checks one-hot inputs and distinguishes byte-only reversal.

Evidence SHA-256: `aafba2cd7ad9ba4201370fccb83c62e9cd94ce1d6b7aa9d6756bbf6e93be698b`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Reversal.lean) · [Comparison](../../../../difftest/math/bits/reverse/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `f61c74bf5989ce8c637bb5c48bcd6cc80fa881490f3233e059dbcd4c4e953be8`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `f7607a580c15c56992fdc2e91d1aeaf71f141f85e9402c947f2fa5de4058782b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `863add434324450ad3f647c6cdb77e1df7a3ea0a80ba97adf24cec5a22dec8ab`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `99e6247ed9f483efe072074bc089bb2370977963602c3d001485fa1917741385`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `99a88789e0ec0f6fac0e08d5e88f3e29512b468edc3724c8dcba8b4123de68cb`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `7eaaa19f78c33708ece3929b7780de2a2a150065bae5e1f1440326ec807a439f`.

## Independent review, 2026-11-28

The pinned Go wrapper selects Reverse64 for the 64-bit uint profile, and Lean aliases the corresponding fixed-width model. The driver enforces the profile and calls the wrapper. The theorem fixes each output bit to the opposite input bit. The independent Go oracle sets each output bit from that exact source position.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Default lowering and source fallback agreed with the oracle on 258 boundary inputs and 60,000 seeded inputs, with 20,000 each from seeds 17, 2718 and 65537 per mode. Go passed the control's 64 single-bit words. Byte reversal failed all those cases.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `63c07fa20d2a7b6201b530cf53715b56ad46784140a19f44d7ca28157d4d8e11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9bab0b6d1d484c733db5de0f08432fb4332848c069dd13fc49d574dddccb431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d10e6ec32eb7568f7e47af7ddb454a30a9b54f040b3ea0669e7aecab26f77f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f95b42bb7bcd039d14e0d92f83966d3b4d84c672cdc6856e57f6ba066d8efae7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bb9e79bcdb07f5bb528ffb5d8d6812863b410b7d085fe9370c51d69702f9baa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eebfd2f0cd4673bcc5fb1c52e0003b11710f74f1c3448710bb0c0b8819778c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d334013549f23c03d39ea8f99429671872594c1d5676f87587b4f9caf57bf842`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0e466d0525cea9db346526bfade6ae7acbf57bf21e50176fabcd2c37c04a8f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee39d2d84f881a050c19973427bc83d0e7715b70f71adaa5e24343fcf37f4bfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c80fabc56f9395f988306577be4ef4a06c790e7aca5fd3dfcbc65cdf7e8c4a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9daa5fd04026f5a3e34d1f7dbced551ffcc7e43e599f32677eacaeccf26518f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bb179f7b90a48915799cb4e18dd9b341b6f6c45dc48b072acc411429cf46782`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a001225e266437fb0a1ea88dc890f5cf8e1bf1eb9f31994731a961bffa65a6be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `467f58dccf43ab7c338a4bb75dc6d40e8f04c25faf889910ca0d8a049cd608e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a348812234b28c8be31bb742cdbb265eb4625c98b3db921ff1ea4837c0be190`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e7112776172ed01cdc3d1de3996e4c9b1d69d237d635a5c5b6b668e8ee7405a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9de44f729226dcd3d6fc30b5f9f5288f51349b090cf90c582b0c0c5837010a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10916a80830ae36e8f3615efeb70eb82f15f274f21a8dbb28e03288c99fc4a49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7259ffa43145ab659ece9ac862a5a104a5165843a2c0baca812cd18550a70f86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e19d4a45215827596a97f0dc408853506f4eaf7aafc0236bce570ef8d1afa5a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64df98009fe70d2397f79f2123e54b1187281257740432bb6098e49b162b1ba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7f3419eb169ec58bf2f4ebb0e363ff4147596e6fc40e4ee1bfb391b465a8ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `090ca73fa7bb80d793d4af23c90f4fd352d36b653aa7e3924b12c84ab7a0c4ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a3b2fe4ceefcd90bf06f0d297c100f13b51307b1540fc2b31cb7a6cb82ce112`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52fc2036cdca456ad11d663d48b98a9f8233cf175944e0ab742e38dde759b80e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2d80e41fe6d3d52d86a1587ab055be266c68adc5d3fd604d65aff1472c69275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94cd6b8b5fdbd139eefc9a2a9ea6d7f597ea16f7cc437abbbc80b4e3f75bfa80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f5fa823e072e47792d5c29b7f5066cdbd02a1fb36b2fe15449ed9d9286af7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22eae5a3ceea83510f253eeae9858fe1249c9c9b66afbdf6a33f973efc04eae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b8f7d54a05fe3546a9f7d8ad7921875ade81cfbd5a2f9406885eb1a64bd3d5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b1a21c4370a6b75f11b0f70b8333e2f45220f714f718963afff8ef1c116189d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1035577bafcc8c53fc9bfde83f086d75d5d4ac0755a021880fb3d50ccc1779d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afe62467176467e49c4be06b241f5e0706ff90da871bf444c727c590f39966a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faab2a5e95a5823547f1b621d1e83b464f40505774b33dac47eed66c07712659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a0acd67c0b233ff7e90cae63614fafd668f5f321d78d52c3360de6707d218db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cd741f707c2bb95f1ed099de0751f43d68ef046c77d2994b8222acf71881415`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18fb24f7fd79ba0266fed72125e6b702ceb4ba9701e08367e77e9d211f03d09b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5688c7c1345219292e4810fa6428d0bff02223fdac5407aacc7bb6ad512bfb15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b317d52afe02936bb769c3b910b8e37d37d53d7dbad55432bd14acb15cba77a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcd25feb531432841b5e639a5979a707adef3fb6e4187ffc7885ce558d255e1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b658e6e9deee8c2ba2bca2f89502afa7c286925c67a190c7478229e283ad0c63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f3fd112991db93797b72b9d7dd9dbfe6c04421c0ca7d0a766f3b505ec7e374d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ece49629e01a66fb55270292ec7bbeb582b6224793121d38f54083eaba413498`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a7ba46d066f0fa75ea6ab5e3daaa777bbf81a363ca4977b056219e9dcfaa707`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f11125e636cef13490bf46c5a9d0de47100d1f6c8b32d29e68ec126b21e8bf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c1eaad13089c8c21d123c4d87e5a0ad3961a63a98bb42207f9be57aa5ac7a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b27af7fec161dfca70f5681f4b1500041132b7312e8512774a6698be4a18d8c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f67d0ecdd412def82263ec600efa5b8e840c43c7bc0c68a6225a9dcbb2d2a92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58b52644b4f213c6eed3af5a5b2139210ef8ad77b65a8c2730ab730db66465dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7966b321c9ead1fc04d80798eec6f012c8a86aa1c10153bfc4a36d73764d57ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b64987b557d0814f658d890c7d18f0fe795a5262f66b2330936c38ba99946797`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2777c67a56cb761c0e042a49e04da0251c95b4e559d4fe92cd3bca8da7b2309e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be2cc19142e8bfd9808ced3ce8d14394ddcb547f8e311c8fd3a81d93f1e24a59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e23f494d5488bd99e89c18f1c9b1e7f96a8d34da32e8f112fd95e9960bdda663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1229eb11252e08272da41840539e3d15e99c777d88007fe5fc3013b0fe3b578`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d8fe14780d7fb4c550f2a063052ef215a84125302b6813864fca071ceec9212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d163c7d4a236d16fad875478820b5558b5dcc0847eefc795181b97eea1a145b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5ccb15d5ee38f327e357d43ee28511212f7e2d7ca9ec4be6d3dffb50915f47d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e719d7e6a352f2766a5acd32c46750585fff36178a02be6d1fefaabaf3d69efe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec9643ed9c20423e7d0edc07beab7f9f7ccd028b67e473c454aafe2fe415d3d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43cf6312db5e9f65e86cbdf0ae67c10ce90e6ce3043ad7644484070a5594e1ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64c3022cf209f99f1f1953734956abc536becbf69dfd416137395d48b168799b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `422b304a256edfb7ca6d8b70d0a80e820b2cd7feca9a56dfc73958fb6fe70fa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff51dfd3fa24dbf00dcebd6b6ce3f76fe801dca4b695abb988d6eb561ea9976f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cf029a80d3dfd8fbe1ee9ff9431f7fc3090165b49eb72950e8627cf41d41fe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea693140ad711bfaef596d08bda823eefadc67313a1bc489ec4fa6f41b18374b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11121c9091436b2af9857b2b7ec63c24d98fbb167a7588c0c3a24ae05d4832fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebeea43649b41f322613849b2a2e4e63b211d60755930683ac6984140f8788e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2342347ee4213def60cd6740024c52e800934312af538647724f5ea76395578f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43dacdb85976a68419732115915f3736347692611f036cf0fedfc4fe04b8769b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaa49e928fa03eda38fbaecf72eb5a8d9bb05f5c67ec87fad639f6baf669333b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42ac392c679e96a9b536f8840fa6051b95ad372662a1a8547ade210a12fcb3d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf84e0fc36200bd812e5a48bd69ce571faec618806fa7cf288cb8d7ee513b951`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a79dbfc815ff586bcca78df4d365ae2a2052c062b318e9b93a43b64b0abb76b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f1d58a706fb5d714364356551491454c5ef430d384b8d70076d2e080c90456`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0a046cce21813272cfa0b8612199c12a9ce8572305229d76850f75140d52614`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `abc86026b7747fac1e2eb2946fe62b34aea3957797bc85a20e37a6370e896980`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e11d5c57c83f9f26e6252c2e350714944889b143ae7a43beb04c5272142cb31`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b35700c62bd523fbeaac7305a157432ba3a7126add9907aea4613a7ee3d0b03`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89ad851e8e2623747c2cc22291b595e1c8433f48aed89860b9500155341c23a7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c5e826dac56fbf16a90e0427791e7435a70db0f58bbc96cfed53734d2d5f1b2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3939d2155c8ddb8d84439e7252168f4fba13da0db6630785aec8467d02f0db64`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `04ad6b10f4deb0604ea17a45265d6064997a67bc24d2023f5495c36244ff91e5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5fe754be3ca595721c0dfd207a5f4302411b13512cbed09d4d2d8035bf07baac`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `046610b2b28e1a6021c82c527a53e69025467ec4c2a134eb97158345b3180908`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `405152206808a6f0ae7d87bc7adcb648065ae8a3a95fd4b9cbb2c6825e004a25`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8eecdac231fd51ea20b0c16dc2899e9c8b17c94a229f046cda3dd73b739d824a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2130adcb475be76a82bd49f808c10523fbe593e93631f4171e234e99a2e13ea`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6eda9d69c0649f62652662b387983cef5e4094d24a4f6bcefc34ac177fdd326c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39eb73032dba502093a53dabde564da2a2adbf2ba5b9e22965dc0d0ef6cdfd17`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c264d96a21c98202eca68226d328b85e449e368eeef2f014b3a18f86b2211f72`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ced7a1a56dbd38c2834e2562498c1b34c46ee68d95db3f26cde7cf86d7271be0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `626c0d5a736cf6508c983d2d54c778429f42594c7daf0808f93341edd3a7b5c7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9617c7df5b4722a77e5f48fa17e355d92dbe66bf1adfc314f60b39dd7feb709c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6d97d41604f0c7954a1984a7334b1d866f5975a48f6326a8e69e259d9ad7bbf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16ae401f715ea2c3ed48cdde6fcfad9b05d4a0e1647f9d18ecaae59c5cfba576`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e34717c9dfc1003536fb1a45f9092fd607171a86bbbc97811a07f499d839b87f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5617cedd9f0a93667c204af3da936e3584533200e4f8eed96fc4cddd77237a3e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85925c87f4e0969721b98fa2dbfb045866ea6f3ae5093a2315a55cb9c9d60793`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78095d1131e07d3a6227b320154f2495e176a7eafba76b33863ac1ce910c6c8b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d3d39bea000bfe253a270ec71709a9c16cef7275acd661ccba9120547486d28`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e25682fb409f418147287db9d86a6e6baac05cbe33a105d879d1ffbbe61ddab`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5e5d6fbc86392e47adeea7101dadd7cb507ddd8fcb836ef9af251a51c73c35d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9ec4d1d70740174d9d937a17db6fa77630e2e49328d58a4fe440f8ab2680fc6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `985299058debc4dca2c91716a2e65ebe9a4115214eee2bc3a50514eb429a6859`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25fbd3443f1d7afabb74b128893551f2f0e63c4671415ea028509f1180cedebe`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `407023a9cdf9d4c85a60e0fa7bde6b02f69a82f0f26a999ec0fe6c3ba746174c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99d1e859246f9fee8e50bc5f6ff094d8c8f581673ade03448ba42b88cbf4e597`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcd311f39122245cd64784ff986a9e9bb11dbcb9c115c6eb88b57962e04a9f63`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `01e2dd555ab7761bff6056f470a1c1237b99895e9fdaab5daab79aa5802feb5b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a921b3cd61d2bcf58c4a46dd481c82ba0cc4ea7e5ecf5fd6eaa2062260f4fec3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0ff506063e268b6279c0646509bd4451a75f3dca1fff81893dab5ad7a4c93950`.

I checked Go 1.27.0's fallback in `src/math/bits/bits.go` against the Lean model and symbolic bit-position theorem. The native uint is 64 bits, so the wrapper selects Reverse64. Native uint32 is outside the registered scope. Each input bit moves to the mirrored position in the full word. This evidence covers returned words.

I ran `go run difftest/math/bits/reverse/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles agreed with the reference on 258 boundaries and 20,000 sampled words per seed 17, 2718, and 65537. The compiler flags disable intrinsic lowering in both the driver and the library package.

I ran the shared `go run coverage/packages/math/bits/controls/Reversal/main.go` control in both profiles. This entry point passed every one-bit input. A mutant reversing byte order alone disagreed in all 64 fixtures.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
