# Independent review of `image/color.Gray.RGBA`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The controls distinguish channel order, opacity and exact integer premultiplication from the relevant alternate behavior for this declaration.

Evidence SHA-256: `7ba66b1973ca72b7fb21f58fce03217e15b3de0b2f08be13ec5a48781b0da7ab`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `55917eaaaa5937e1cd18714f32fdc18f852e47c40b0341426139aefcbf38e6cb`.


## Current independent review

The model follows Go’s zero extension and OR with the eight-bit left shift. The exhaustive theorem establishes replication as multiplication by 257 for every receiver byte and fixes alpha at 65535. Both Go and the compiled model matched the unsigned arithmetic oracle on all 256 gray values. Replacing opaque alpha with the gray channel failed 255 of 256 control cases.

The differential and registered control replay passed on Go 1.27.0 darwin/arm64 against the pinned compiled Lean executable. [Model](../../../../lean/GoLean/Image/Color/Gray.lean) · [Comparison](../../../../difftest/image/color/gray-rgba/check.go) · [Reviewer control](controls/RGBAConversions/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected replacing full opacity with zero.

[Model](../../../../lean/GoLean/Image/Color/Gray.lean) · [Comparison](../../../../difftest/image/color/gray-rgba/check.go)

Previous evidence SHA-256: `f1c5b461d22ad2419d37c596ffec64b61053266410732d6447775c1dbb1aa628`

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a8b8db28f2a6e993b0656e5ac8cd1b048fb299002c336fff84feb3ba9bfdad43`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `e5d6008980395fb321dbbce1a1662d39970b07446581d5af2d135f48910db373`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `3f2d5c66edeefe75397324c6f3a3e6b3ddedf86565bb56ea9d429c9a7d8ca0da`.

## Independent review, 2026-11-28

Go widens and replicates the luminance byte and returns opaque alpha. Lean mirrors that OR and proves the multiplication and constant alpha. Go and Lean matched all 256 values. Using luminance for alpha failed 255 controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations.

The preceding evidence digest was `2020bbbee2dce43131836a75a0bbc47dcffa961ed3f5dfda5c532c5fb76d14f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90c1e54fbd48d814b9fe22bc51b43ee5301b3c65939e0dc31e317a03c14db705`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac41adf19f2f2a4b8e8c95ac15ed20ed3a03bf7af461cb7225dbaeeb04c0feb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adb0bb2aca3deb280fea4fdda488dba3d9ebcb1a5964ee90714412c6312fd1e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0bb9629881b41e6f541aa7a9cde9d73409c9ead38aa16566de125c51bd8e196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7c9bb1f6dd7e7e69af56ab802776352543db2c7f3866b6d8fa4fe2c4f6f0005`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18ceb95e7894ef6c9aaf8157d038f69a638d28da37d6a1ff778554e97d876719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41127cfde0c30db432cd4121c4bd4f0979d5e8e0efcb053b91fb465477192155`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5969808447614fbd38034be224927bddd922f420d10a355875c536ccfbd2e693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00d3d598a65609dd6833b4221376ef2a555130f783aa6105dceaef9aa275aab3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d641558ab9c0031aeb11635a080a769ba32c78abd2781b7c17281dffc85559c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2e8c248a468b2301aa7f136c8ce66e695b769d6b33f68ba5102753015f34a8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `058c80cbf3d083f88ce4cf6f48d784989c821cb73655a69fc88bff85682e8f32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4bd7b9c4aafe909f0a1017c06cad7798f5b6a57bf33949af22160a92cdda0f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55f61921db6f490bdd8d658ba192dec4eb9f4486225a171ddb2bbdf2ddd663c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22ceac3a9344fe84a8d872695d37681c50a5830a1f40cdb1346b53dd916841bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37b7271f5b84ae386400a9466f5539f340ad2dd6a1bd3f5b8efc2d90f0a04d7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `247c6580b63595bb1e671546686f3d30efcd2bec7cefe569feb501ce82987f3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e75c8a4db0ebf959de15096d419a9ffcea3f81dec3a6d04e7c0f22fd91a2d0f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f84cfea4fee686b72d9bd2ea63fad775d9aaefc6126ebb006e9c8434b9f6d855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a62a2e7bc7833b1f31c52e83b78a2884405f60e9ecb3c1315ed7cbd58278f50b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bca4c3ef6fd3dac95274b8e8e85644c0e2ba4ceb56e864b53a7532eb45548c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `719b98e3450c1db54e78eeec396c0315c1da9aa6eb61a87cce26f7c943dfa369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aae53aaaf8992dc8073c40c1d442e71aa016b80506ae55e2361facbc73f23c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f01ca5e4a78d0e550d323107f2a2e09efa1e4a60f96a2053b6e8b5c3845265f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff5d7b69a25727fa260b22e6354b267d1cdf6251d3ed7bc50daeafc2ecca4c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e237e0bca4fbfa271999e40617e8c7db04b0cfb421ec149e202213cc32aa8054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2959555f574a2e385e2b7e0b685e9f0e9f4a1ef667508aba639d886ea944847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaea8f5b9b2a30abf483cc7db7f6edf3480b35659cbb8de056d0e81d242a54a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9958dca1642ae3c3249dbd805394ea0e5ed41a218e11e1a84f69698595c3c43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fc29d5a989c41db28c379f92cfc139ffee9e0d6b6d482a81907c0d153055510`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cff77f38bdd27470381cea0776becd3ee00ff73e78f13df418a7fd77f2f4c72d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9bda7e2c7faa032067888ea91d747c167edad80eb975487b02185916bfe0466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdeba738e308fffec9d30dc2726eb3335ec29fbffff1b6f68a58fd462ba26242`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4d65974d8373f078ae5299134a7807d3f516f1c95a4bfb8e7301f45c25d7834`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6926a14d8af82814ef8c1c5ba5596f8ebde46c81f9850e775d90176dc5373909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `709ab5ec163dc5f00aba2156afc3649a20d9a0ae1c833573fefc98e3f2beb6d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5edfa23be1ac66a6cb304a2b66349d22f873e0ef52afad28b2af12fe7587234a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `308720116a989f99aa9020652dccade9a397bea26761178ca5bf3f6b83550228`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3945f048ca1b56fb22bd287d3651083ad414e2f24b4909caaa83e06e444b618f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `331584f28301bd77db30f63eec32b8a9a0ba7cc8c4a5da93286d003a707cf75e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43c712f9381bdb209c40f9437790e72a293ba0a99ed27db70e1b86af96f764e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43a39b67ff704e479c238cb7d0293c9d1c44ea72d4947c7697ad5d86b5b711c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c393cf874019bae96244e6b6aca24a9973d9362a4b67b19c4b905522f7d81a01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c506f20cc2a8462c19006e359c965a45b8711bab97d2baa96f00d5492ca739d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad0ba6bd7a1b7adbdfe41b5978a5525957a127cd8c04e1e6da4c8bbf9548d4a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1cfa93cd490d0dcc7804b69905bffb07ad5a3f0ea11aff42b1325d4d966a1d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c1cb48fa079d03348aa6963819f96d2a87a5f08d46162b4a9a0df39ce6da591`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94af19da01574bc5c1e2c19c3ecd7620f75da5d050da158c1203dd04fa985ab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5910a6da444b2b1ef4c2beb3777ffcb100498ad72ea9071433a29b4838fbf50c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c426408a099535eef8d658e996e35a412cefba0aa264f472a548e5ae3ec4ed82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63521c8d88144c1cc1137b2486fc12f33963d2907c8dd564dcda0a2341c56520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f597e98d096ed96682ddfbffea2b343a0ac9834c772d389ba34cf62d2e3cc853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8476562b1b08c7aae96d8e23a30a7d6b06bc04c35b100e060ebc90282f7c3244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b44603ff1caabb9b83a34f10e3b9ba664ae6626ed7ad443070ff57af66243877`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b20aa6cd2e4f065497a8fd3ec01eb33441cd86ad9833ce773036d94b58b1250b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7929fc25c1588bfbc498a0cef7d7bd3c41c8c712659ebce4d08da02e1817f5ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f61c21d9ac863598bd8ab89fa3a8605ec731d0593c6004765ab1a39588acec24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `615773d25563427dd5e5cc50d3f1692b152d0dc27cd67fff53b4601a127b0abd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a584c9a055a4b634a1100d2114c6d2fd29010603dbb09126715383146cacd47e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22fb42dc6d3449e1fbdd727af008d205835381782979404255d356937f12359a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `346501f831442cbb15e18c27da94f4a9732f852568ae3db9a0734aebbfb22ffe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca5f931146884c24157ef5a61bf10a5b1266bc891de48c7b6b1cc4052f6fcc38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba79fa4e30ac5d4d5fd48834abe3d6a56ed027c1636a3721d39ab6f4c72337fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7ca872ec65b0cdb02838a32c10adc258ef52b5562af78eae24e01c71f64c455`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92a4392d7c5b36209c22e34c138f48c83755ff2fbfe77432b9897ed66860490b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `203e009fa0092c7aa2f8b8ee5acb94dab657f91407b4c692c1adcab316bebf79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `768a1d88ee86e0361c30bb3438e268e69b38b2af8b0ff0260323a9d8b8d2b6d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e01f3a70a13d218fbee057b1a417dcc9befc68a7209e85b2ea5aeee8424726c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6b0be43672862fa885e44fe66ba8ea2da0a4f17f02fe7b6dae7651fced2afe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `928f453d89ce6101f03638165e625375745a4b4c0e79215436f8afcdbc7bb900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6b7f5e90c8377404cf81d401ddcd8639709f79be21578cea90e1231f131f7e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `299d4070e9702a31b9a788759909d68ac28012f269011c64365ec08e663f9819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8de802d3f655fe5dabdbfc249a40d70e1b89943007fdedf23ee0e50fe89484d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e14b7c703c98e7ea28bfb775ffb8a3605c85911d90bb125a02be4229bd402880`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16b3d3a93f1a257e874094b58a1b58ea334412ffe429fcea533084b31f3fa541`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d386bd342da54ec7eac66dedb03a42493afea87df2b85550e9a2d748938ef723`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f85c561513fc723b9c1d834b909b2a2e927be3f20663b22eb9e8588b7d98d264`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `753c061674fd15e2604ea8f1406d822451eeef4b8c67ceb0e2358b1de0dd1f8a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e0d2186bce876179a3883fd03c01f4cb32092f8f8140e05919ef571cb8e5c02`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de0169d52fb0c49bdeb11a99fe21339f7a59f19a1eff7d6004bd90fadebe911c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecd49af715334d49d8e54d54a520436cbaebd651d4b36fe3f28a0714e9eff75c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `abebca4fd6f7236cc4120df766c4ca4750bb1d58f66ae1ad4e23bc1a1dc279fe`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09e7defcc251a45c5fe77a93890db9663b69cb76ddf49869fd13218b38aef8d5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e0354039f1b82f97e5b52f1cf16ed65da95cc6dae4de02218c5b3d60958da90`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e87da105ebfea461e51bced9ae43cbafb3a81021e86b35cfd9bf5cd6dfc3782`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9eadd87b64bce6844df178cc531bde1c5c53c904165b97ae9e76c174a94dc020`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d9653ef25d0e67d7c374c1cbcd22ee5a8e9165fc44bc7838afc4b5b97d29a5c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `26d215c77cefeacbaac40e79f24e30d0537d62f2698fdb450cc6462acbcc85f0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86e91970962c9884a219d331a61ec2b673811aa6388299cd27aaba9e8f8e5491`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a90f90aa91743bbf8f4ae5bc736c1bad6cdd3a196ec41154d24cc637cbdcd920`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21032bea362f03d2855315825beaf2cd92277a2372ff79d808a568ded561e5d9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62cc28cfbe6ebe84fc4454b9a94190a339af5a115c8157582c30b392d8325b58`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `76b0e90aad77833fded4e14af37a54e9445e4d41edfe43d466f6848b07af4a8f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc4ebf51763736cce448787d7373c6c557756b4a9b0ccb744e5dd67ae8d50254`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3516aeeb7ac77ba8f46417570827cb6b7fa65f8b6640d3eb593c0c76ba968b73`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53a4c3ed06e365000a55c6dcc9fd28b12eeb67da16fed10cb6f0668aa28fe1c0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a5e10905f7a3b49bcaa6076d7a3287e14147867d9dd5822e9f11812fbbc03b0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f842c21256bc89e25ef41ffd60308448d431fbd28d56a17152faf2f53aa362cc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `10fcab0fa11396f684db929268722934c4a45d6bc0bbfc793842679aba505b5d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6245793840e9fe2ff404c00e8f3607ede52c7550a23c68d616218234f61c8c4e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `067eea9883dc267d005c27d3f2ad0b461694b9f5ce834e3b44dbbdff071768e4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92d803a97b5bb2e27b000d2e62e7dae91eead907c19e64db636af8e129510a90`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2f8fb79f65225cc5bb201e6a1860114ace3028311ae6c14f530623f1c015094`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2973f3749509401afa9df8931e32419d834625b92ba82179ed643459130e53fc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `abf90dae23f4614a09082a6623cbaa124a0401aac56ad16ec17d27d34c46d4ef`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7229123ddcbe62fac19505da7dc96efa291b99b3216adf2112522dd5de67b73c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e055f6bc0aaf708164cd3b0e9abf171780696fb2510bbe45b3481de176cd5e88`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92cd76d043fbd010e373ab9f7cacb81befac0a74561c5baec4ffc3816f30291c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87f0c6fe065fc030590e6438647e08e3791baff370ff714fd1e7f93aba43d17a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `162f91af0dbecc7a3248b8509e2609cbab77669295643ef72251754ce83a6264`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2f1c4c122ed267954e456e310bb9388795dede95d7054ea52e2b563584122b7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45c7d68fd6c41f77ec26e6afedfa3bd852e91d4307e1ae278729734b050185f6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c726adfbd9f08c8dfd58f71b7b0280fd141d0e7dc1f9c06b1d1df2d8d9926998`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a80b84816b8c23fc8c1e9faa61ca4ab63e5cab6f5de00ee1743a61a74ed3ba4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea5c942b29e5ff9eedea2409091dc7addd63529e15e65954c24d95bf996ed05c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58bf237f96431690335e562fe892364806971da68884c503d13e85730589212d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `143afe5dbeef4bc9aec87be73cef2beae6db8acffe874f00d313d0d1747ac6dd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb938bdb573edfce583a87ead1c2169e09504fff50627aa1bbde87e6941e6ed9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72ae85255106c8b5796a507a3f13b6ec33f83fb044067b6bf0181e83111f85ea`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `176f19108caadb0fa28c66fd2f66e0b3dfa8a3860b93fdc9350817eee06ff9a0`.

Go widens and repeats the grayscale byte, returns that value in all three RGB channels, and sets alpha to 65535. The Lean theorem proves the complete tuple agrees with multiplication of the grayscale byte by 257 and fixed opaque alpha. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L119-L128)

The registered comparison exhausts the full 256-value input domain. All 256 tuples agreed. Verified on Go 1.27.0, darwin/arm64. Run `go run difftest/image/color/gray-rgba/check.go` from the repository root after building the registered Lean driver.

The control also passed all 256 values. Deriving alpha from the widened grayscale value failed 255 inputs, including black, which must return alpha 65535. Run `go run coverage/packages/image/color/controls/RGBAConversions/main.go`. [Reviewer control](controls/RGBAConversions/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `9ad5593acbee73e14b1457fa317a0ee74337795a6e20e098f42517f7b5a25b82`.
