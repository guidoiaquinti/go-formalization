# Independent review of `image/color.grayModel`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The native controls distinguish the applicable word extraction or weighted rounding, and the same-type fast paths preserve their typed values.

Evidence SHA-256: `2767d5b348c775a0cf1e9106c3d22383affb5270d6c43cdd27aca14953e191df`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `670f4407f107cdb89347844f4395c9073ab95b0a34cf0c6b1c8dd2d428be8566`.


## Current independent review

The weighted RGB sum matches the pinned coefficients, rounding bias and unsigned wraparound. The theorem extracts the top byte of the wraparound sum and proves the unwrapped formula for bounded inputs. Omitting the rounding bias fails the green-only fixture with G=436, among the four arithmetic controls. The registered theorems also cover the callback count and both panic paths. The differential uses a same-package overlay for the private entry point and checks panic identity for the callback. Runtime panic diagnostics are outside scope.

The comparison passed 1,258 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/image/color/gray-model/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/image/color/controls/ChannelModels/main.go
```

[Model](../../../../lean/GoLean/Image/Color/GrayModel.lean) · [Comparison](../../../../difftest/image/color/gray-model/check.go) · [Reviewer control](controls/ChannelModels/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked high-byte extraction after the rounded uint32 weighted sum.

[Model](../../../../lean/GoLean/Image/Color/GrayModel.lean) · [Comparison](../../../../difftest/image/color/gray-model/check.go)

Previous evidence digest `9c97ae0944704f4a36111c5c6581512ef4b209d633820da2dcc815acedae2947`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a2333cacd65d49ac2052a1c81356fa90533662e23c51549f1412439b223c29d5`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ff2b4c18d2bff0d92abb6e4ffd5c97e8f589ba884b84c6d0c561d40d0ff9a59c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9dbbc6ac493210c87cbef2f45ea6921119b3001d6246a3247bd49077a5abb51c`.

## Independent review, 2026-11-28

Go preserves Gray and otherwise uses the 19595, 38470 and 7471 coefficients and bias 32768 in uint32 arithmetic, shifting by 24. Lean explicitly reduces the sum modulo 2^32, proves the bounded version and checks a single callback. The comparison uses 1,258 boundaries and 60,000 samples. The arithmetic mutant fails one of four arithmetic fixtures.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `e9e824526b81711f6cb7461ca95bafc28b92bd4634f12abbce6a1db95be1350a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `185143091fee211fba0ab394fb577d6e0e3b0e684e66cd051b2faf5a200800f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57b3d1a07cefa35647fca80a5ca12bf3189c4d5f9e859674b6699abce73709dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45f2e40b5bbda5c768864c26c1b0f62633af074535af82948062ff9e8c7dcc62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4d2580bc9237bf8a1016fbcfba655e386d5d6b42968f2e03547c838498ff8b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd3994a94a1ebd4b158121afb6e76d889ae93e7d45f38339bb8a279f971839d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8958512039b9c57e868d41c2550f432963c62be9605ea39c74b337028507c061`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e19d03e0471a5b935123d5a4ec38d3d35a39763353fb8942b3dcba05e6fe9219`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9613f8e7d1e270176b2e2f269cf8f4052a8a4e5a69e2e68835f23af5dd97f819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6184aa8aa609e9c8bf76429cd5eecf9265a0a2f30ffce10c5f0469be06257598`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fe44d8191f43942e3a3db6fc1b3c93c2346d634aa8147f38d91eb02d842c4de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `338436b7add44538ce2cac98af848270577f5b61634e521679ddef30f414fbfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb6fbd5cb43c781fb99d1dece4a91fc80d80b5ce5a90e6c1c11d8fe521b9011e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac6f5d649a18fec2217ee7271ef83465e9bc0008b7cbc477edca8c7c5b73989c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dc2996a5ecf0917ed79f0c82a26da635c157684d99d9e26a07fcaedc0458b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d77668eae206a9a4b14023a5124c1d3979eadbdf442ed08f78d9b65faa5ac773`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cece062295643e68947f0a0b82a8680717d097af9d761821e84e283bea5b5787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e814fa47d46fcb88eaf7a957eb5ad3d5c8740813ba781dad72ce4d721d5d891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d392fdc68e540c6da0afa1d74e5a5efadfc8c747defab8d8ee434233f91192a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5164418d6e11ddc82fbf69d9dc5b6e5b9041c5952e9e562999f29a911166963b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ae9d5979da495586b314c9e3c4be5e1c57e8a6bb82e68e6c471fd213412b21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fb6e8de59019066bea890f410a9c5db397b3afbc5e27b35fc65fb9a7d6b4e44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5dce52be8f7c59b154d197aba0f61a97abcb901af2d5f56e5caac613c8adc78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5542d6e89b98e4c4559cbefc0a7a107d64aa98e1af66bd366975e0a537fb9bd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19df2333947ab604abfaf5550ca39c8e738a0d0213c5b312151313de962cb84e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f2345ce95c7f67dcd4286ddc07ed3ea4481b44894c2ffe195cf5e3ca33f74ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2bf6704975e65b57602bbb9f97ee3f6927926c0b00ac2756c3c4ee93a5a7b2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `162b3c404f7e66a368ce0285ea018674bbc7f49f10ecbbae6c4157d1106d5b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `197913cddde8e75978e85cd089adc8880230cb20d6fbe926e47979474078d102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e64514b2caeaad3b830e09b52abb817918045a034b2c44e861168a83da7dcb81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfa2f37b1edea31844479c8e0ac4347f23d11a6a69a70458feac82230dceb641`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `879745c8cd6f731025e59068bfdf4d18f1e32419b6f93e25236ed23a6d1e3975`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f8b7190b01dff9b96ad8dbf81d6acd4b3d42d33e2e7ef1df5a8a7ee12df8de7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d38695da17e7446a7d1a7c631f740f883fa68fe5b2c149171e468b6c601309b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9af75f69d3c3edd9c7b6cdfef411695270d2ef9c2114cb916a73c1996bcc89ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf54665fa76795ac2aea2513abf168fe51caa4ec5d14181c6835eec121b81b8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7caab3aebbafe6e8291461f7a8a97776fff12180924890635f08eb3a0172f98d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d996bb1c3e6266cc6688f79e10873ac48384686aed8bdd98b4b0f5b3a7001c8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bf81180e197b00760e334ce68c34e9a52b47d15b958e923298793b12afab7c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a365f681ef7eec285d567992e2f8e45f94c5f9ff0e311bf9e4a3672b8f2ba69c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `135b1a5b920ef9065b7ebb1da27a67c14f66f4a21bfd00093971a0ebcbd42840`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28dd2a2fe7ace82dc65ed9e5fa72500cf2b07c649daa708515c12af4cc0c1f16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64a719443ab90682c49e205944ba69dbea49c244c7e4f07ed62495b8df8dd47a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee4ba41a6f5122cc432d2ec7ece85ffb6fad0fff27d4490b4c37c5a68b53196e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58c5940e9b982124d184d2cb8e30f06e209ac8bd3bb8bb66f872041283db126e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73aeade187217473d79f9d03802fa49a1563ea31a4397a6ce63c342c86d70be7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d04e995bd3792688cdb78500a0c884c78663ab19c18819533423b35c49157d34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa7014ffba9b76c277e6aa903f4807166b438bd095d03f084cfa58d1b9c47c11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26c5321be2cc4b78b78d6c34cd6240864ed953c9d098bb3e454e470779532117`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2493dacb154e5970a457b4857b09430cb36d7c8a328b99d3ad8bc766b3be6d87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9bef26b90a44b689ae20985f253354a2415734357baaeea6a7a27a6bc8e3db6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a557767c5ec628204132d13e98695c5727dd91685adc50a1b8b7eb86fa62d4a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8b30848ba00616a07e53965c819fe9a283a0bf000289c954d0c69dc82a80474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfcfe3d4153ed37a5879df80b93bd64bc2ef8308413cef417032099022f045a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f29722699a28a71e7df5c75f7aedd4de4b13d490f42ea697c7c72a94c2fab653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b07eb4cbb0dab3966442bd155e182a9306e84b1a5470dc8559753f9d7afcc33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a84f83f578a6dd1d27cf63afcfa7e1f849ca3dfb2484afeb09753c912f3d2f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaeb5e6c11ece029cd0a88fb233ce66700295e22ec0fccf206b5d855176d2248`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4ef5f96bd633f030d599a4e3f7afbd8e115885e06412e1d43046dc9e30f751f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3b3fd0983ce003b458496c97768e1ba149b86ae4811fb8c6327134d80b09d09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab8614c6a3cf349b6841e2807d7cd6aef7d27d78932184e5010682d91c9b37bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad4e76a9e9b0c1adeacaa35eda32007ab123713f1bd6e4be6f70bc22058b44ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `704e21f5562453adbd7e66b451c8e3047dcf808ccb4a6535161bd85abf15d19c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `834dc970aad5d293e60094a97a0e81e63a6764d2a702e4a995c83d34d29e9ba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6b7a72ffbf28299f4356fa6297702c224adbad844e42c98cf5628b72bc060c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e50e63dbad9adb35c69a574a550ee4c18bf7707ff029908a12342fcd72403db8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e602975aae7a5fdf219c019b2f9cb09e598ea5fb3014446497b4f93d5364407`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `986bbfd2002de8a13cd0ec7f4e3d14e47fd5e639a2534ad03c6b3c61bba23018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4ceebe55738668fa68af80456edcf28249bfb4d5e0ecee04287d776d23da7d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9144f154cd98b28f2b8727821d605c4843e9ac3a83ad4b755f314d52823f484c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b054eba85957a461627d7e12b218686b426a75ebcf280b6d614019c3015699e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `515157f0e0e6a5421b52ae4f9a6d3f5373c38272cc6740027a4904eb16492b13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `943990c192ef4a414b6881b96666016f756d47a1a7b8d9d96b55cbc73fa74483`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5216a4458ee96a68b1641fedb42a073406f0ee2c676d89bfe7292a559ea22e20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `792787c37448427a1814ce2abd494fc8e64eabe3dcdefde301d0da5fdcae37f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `893486d6690d6828b3430e4ebd292613e5428badd7d187db2d48e0e38754a243`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42692363360f561258ef0244b15675c20c9074533a85201b637ea307c3d92a52`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f8c6ac8a20c0e887efa3db2625384d00fdf760f5e0a7b5683facc6049e227d9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2521575943b641fae723c381b32622edd8e07d01bdcedb761ac4eae41f7cef5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bfcaa0a99e47a022d0446221113e565ec3f658037b573ce2b9e97f5127e11024`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `828a32e6c0e1f8d22427cf2764cff6b158604b99f1965523d5b025e5e1375f7c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7fd0e630ecee8ee03f27442e4af685e086397a4352c6bc422704a8b90e6e81f2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a01f8795feb07b15764d82ab187600a58e55eb54cd86bcdc3d6da1f426d34a56`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd96a69889833fb7d23d1ed3eb033a052abdc580c91c521d1467d8fa77c48b54`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc44707808500df75d9aa7fe7a375f21e6874c87b061056d1a76164493494b85`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50380a6108d102f9a1fcfe36813d57ef0a6ce26d8dbe0df2177e14c470477828`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `300a5e5a6300e0a344cb85cd6a98ca2fd76d270513e85770acd7634688a28552`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc625542acb84703155e6930cd78e60930d69d0507240a76cc24ab8da45d6a0c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `caaa4e6152505004895d5c6951ffd427c37f757e729e840404018c46c9934684`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59b9f09a12b54457df6965ff58f6863828d434f1cff574b6fc2f9234c55f93d2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6772040145721747d0fc503b2365484b999bfb186beb41ccc2db441d20e2bdc3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02ecb0f92bbed60cfe02840a64e1092cfa9bf9c8085dc3b247dd270b1f0c961a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52ae56699e328f984a03773cb6fe267e20f5270885db9ba6387682455d2eeb55`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a171075e6b73beaf5076fdec728caa6da4ab07d2724a29781db9ca3865c5c4b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41569f69682022e7c6fdb7ce3879cc754766f0e34e106b33c8e820993dcd7dad`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f14a48e11ede4f1504773f5687e73754904c3564176b52670cffe9bfb00a0f8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d1c86be83e1471b1de843460cbd0698166a3c46047df9c0f7f44ba942d5f709`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61f3c25f8c5a0bcb8a67543d6eba16c503edc8d26914645e0ccbe0dcf16396c4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa880a97b9454db714fed6ae5e685d883126a58adbdfbe7b401e515874664431`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9296ea40cc3f1b2c79654d09b983ad4a8912d2e4f19aeecb2ac61991b09183f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8968f82d9f74a16b824101d351007e852f80ff3b3f136a213d98211840655e0c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `957aa3e060ac228aba4022bb9404bcc9a95a2d6cee722993cfb87b4ca1b43cff`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21b4e0188b681723414e3486bc4d4cfea54a6ae4eb2e211aaf625bd4eee1c931`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `546a002c6e5b78907a71b6b4350c07d568a2a7259fc609cbc275c875d750a145`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09701ba52a1f6b2b16dc3ec2d91d2af3e237404fac92b641a865b9243200b7ae`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1f4eaae44ff968b134b77704b1076a726dfa7c36ba9000fd8bb2f42e628bf23`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a95c3eacb5f183c6946233cfcd00f83826fc0b87d3d73834253fb3bb0dee8aed`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a52230a3a174652ee3c6f6ca82fd2fbe2dd5a7e436a05ca071d1aca5df23729d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1d57b12f06ded7c5852246131f0185c67c9795b61e9ab05400b2793ae80a238`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b32b559ccf7a790dad7bfc906e7971e37d4dcca3c01635dcb96a2e835fbfa382`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b40f6e364f5a3f218f312b65f3f2d14313b0d6b1f5c5160d2e5637f9f6c783c6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae6e5aa88a96f2f33850e23e6eebb6c06e93d0d976cbd57093cfee41ce8470b3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d239bb2fea07131dc72af205f950f1a61f1a685439b8ceb9f5861a6b256fa16`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3fcc62416b3b96f4876e1b7f3d65c8d4ed5c79609e1f446a2d8fd9419601b5e4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc57a7aa2dd07383384dda9d0541f8502e3521176e82e89b2c004390585aecca`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94e0fd4f5afe039520437baca2a4c6e34290bea7da4adfb6f0b443edf5783984`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30db9374b9208abb518dd06ab2aaa27ccefe7361e95f089f797db837821acc27`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2249b9326208f9812d885ac258e5244256135bad3239db1e7e6382af114593af`.

The fast path returns the existing Gray value. Otherwise Go calls RGBA once, ignores alpha and takes the highest byte of the unsigned weighted sum with bias 32768. The Lean proof uses reduction modulo 2^32 to model uint32 operations on any callback words and gives the unwrapped quotient when all RGB words are at most 65535. The Lean panic model distinguishes a callback panic after one call from a nil interface before any call. The Go fixture checks the original callback panic pointer and checks that the nil-interface failure is a runtime.Error. Diagnostic wording is outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L244-L261)

The 1,258 boundary rows cover all 256 Gray values, 1,000 callback RGB boundary triples, and the two failure cases. The samples split evenly between 16-bit and full-width callback words. The direct same-package Go comparison and Lean agreed on all boundary rows and 60,000 samples using seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. Run `go run difftest/image/color/gray-model/check.go` after building the registered Lean driver.

The shared control calls the corresponding public Model variable, which wraps the private function. Each model passed seven fixtures, including distinct pointer panic identity and the nil-interface runtime error. Removing the rounding bias failed one of four callback-return fixtures. For RGB words (0, 436, 0), the result is 1. Run `go run coverage/packages/image/color/controls/ChannelModels/main.go`. [Reviewer control](controls/ChannelModels/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `da959d4f0c023c0d3a9947c5ebc9980a3fae826eada0cb1c3f29a27ea3fc29b2`.
