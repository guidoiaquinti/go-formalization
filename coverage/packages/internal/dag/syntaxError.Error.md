# Independent review of `internal/dag.syntaxError.Error`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The source converts the defined string type directly. The native control distinguishes preserving an invalid UTF-8 byte from replacing it.

Evidence SHA-256: `d07c24afa4536573fb652f302876a967ccd3c7a4ad7d44403cac1dfeb880d17d`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `2fc5c7cbeeb9c9da9493431d59985f3451ca177937c6f92fe91c5384dea95c96`.


## Current independent review

The pinned conversion from the defined string type to string preserves every byte, as the kernel identity theorem states. All single-byte receivers are covered. The independent control distinguishes the original malformed bytes from a normalized replacement.

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 262 boundary cases and 20,000 each from seeds 17, 2718, and 65537. The registered reviewer control passed. Both ran via `make diff TARGET=internal/dag PACKAGE=internal/dag SYMBOL=syntaxError.Error`. [Reviewer control](../../../../difftest/internal/dag/review/main.go)

Previous evidence digest `ddbc7f10bcb5d4286fb1c4e1a43d7d1b6813f2bb7fc0d366de05d28764fd3a27`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked that the receiver bytes are preserved without UTF-8 normalization.

[Model](../../../../lean/GoLean/Internal/Dag/SyntaxErrorMethod.lean) · [Comparison](../../../../difftest/internal/dag/syntaxerror-error/check.go)

Previous evidence digest `15a60efbbb663513ecb3af04b5785f06b55e214f9c78c430a0dcaabd3dcdbddd`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `cf1943c227002f1026dd65bfb7f57198fd552eb921fccb0cba49259c54095999`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `cfdd0da67648a76c84a432c723d2c5295027fc112820539e3d3864da888900d5`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `16ac28be39532ab286e7384bcbfe312598b156b93a6e5f44c592d15f4f7c9690`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `5a21781f68e11b6f0d7b55eb5daae200ae72117c3180d0752cc45b493a1cb3c5`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `abbe0235914ca28fcd4d2e305bbcb6fcf3a70d1f04ed47234ecf204430e14f0e`.

## Independent review, 2026-11-28

The Go conversion to the underlying string type preserves all bytes. The Lean theorem returns the full input byte list. The control rejects replacement of malformed UTF-8 with a replacement character.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 262 boundary byte strings and 60,000 samples. Samples used seeds 17, 2718 and 65537. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `29b8a6bf496c07729c3cf421ed7bc72f9c3a2e39a44c45e4f2cfc455a0804779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `740b0464e268eab76713834b9b05203717e2799184148eec7f0babb6a88abeb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1cd0722d8c3aca90584ae0f63913ecb5bc83dfdecb0dae88ad13d9ee28f47a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26be8dc655389de92728704db7baeb8fa09a1f7ec747fd38cbab88cc084c1bb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26f4f70c04a937d3921cd5df8e14a16a1bf25d2415d3891e330498f698017f87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f4368bca6b3ed4988d96902f5d6d56ac4a737b80c789a67765ea73ecf4b0b5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbdec93be10cbf67e569712be570b5b0cb27590a4090abe1564e62d0b5ce5963`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f268a2919834d0bc75f6af9a77c3e8dc89c3400b4c2f91a78d3d0b6b94781eb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95ee835e1a8246c1ac7aeb51ee023cc33f9db2d35908df073c2742f3a061d567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e53e20fa2b417461ba01a7661d47ac02d1f9b3f75cf6a6030148f2d64fb848e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2273f0ff44e6dae40b31ef48052bff431b9335455569bfe852d8598e23e16d46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e01b743982500069ff7aead41613d26ed61b0e122e954bbecfc508e27fa1bda0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `851b74ad15d6003e91e9109806ada10fe30207a51606a2180f23233fd14af025`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba5ed4209049b57958cf4e10d9d94c018d32a7ed8aea2f6edb1540a8f7e2c75b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd4d73882d10128d7fa08367a86ea7a1dcb68fb622cab9906df83afe67391c9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f812b5a4563d49abf98518cb3b7225de0c8d7cd67993e6766b76aed585325b8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b432825742025534e72700e6c77c63a99f528f44ebdca0e1c2029cc8777711c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d35b9b9c264b0aab390bcf2d35c7739b73613ae0993386ee2fd9c3fd95061c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `855117851382c75151e004a46c9aad75a2e565ed6ce190af082d11afda641d72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5969a7643af44dcb55394e3c58c911402585ab07f710b22f63ef68afcb3bc379`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1edaad4338197053dde4a472f43a980f428d9f4692c4f2e1cbda6b31a31815d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ec2d15c2bf484b1dfb387a7dcc08554f73a2351e6ad874c51521ff4a2cc3c70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d8d3812340db5d994d61ccb3b69c8e98d026cb1709c1cdccb879f5cd1c3a534`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `245fe151bd02c9b9c9a94d5328954d00e0abd07cfa901316ce1a2433cabe160d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cc11cfa8c10fed84ea60d42d8ca57f000ecf4e5c62763076912141a9f022906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7995cc0acb6a1b77bef5065d1acd952f8ce37fe81554a36a6ad27ec0c8c997e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89c5753c55747c984e705b3770b87866e61a52bfb2cc3da6624a1a89919628a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2062aa3c7e10ab6134ac5c2eee8f3de0399595783d6db2a04a8ed10710e2ab35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `324478077f2b0bbcd239d6886ef38ffbf2bba28d82f51fc4ed56fb5c55c1b10e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7043a1afc670a9664ca7c6c28c350486e77cbbddbcb5a3c238167cc9aa5a717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be42fb422a0011bc3bfd28495b9c4d3494f237426b54bb7a300d3f2cf5d34cad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24a337bd56c8ca661eb29e1e5ea383d391a788d7c1f2fa132b1cecb261d0cab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8c881b443fb7a8f9cb2a23023922cd6bcbcc149f728c326efb15759c70178d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b42d45b8271fe4326137e3b23f54f85c27c50f698db24bd727615d6986d478c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9500b3cf3eb4ca2a002de9f175ab412de5f5a441d7b2266d078ceae69a1a47b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1269765718bbb53936d313a8c3619beec2e4678908aea4539dca4b2e032cb2af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8ab509a4746e3cb7e2015c99a856982cdeccabf1bd7d1669015d54ff57a6c8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf424d44cc690060ac7b8466aa782a954fd046829dc826c10110003a6abb5cda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59d783f5b61e0bab9711367fbc4b145b7e44e2ca96f6778294e13164549113c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ef2699aa69f35e3ab26f1dd62b068af500d2d8495717c7c652100a735083667`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8cb769fdb7d12e477ff97ec07c343627f0348aeb5028d18d38bc9f47ed5d20c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a67d0ae4263f944ca907a9021ec9c15b468a315d3673151519cd287220bd1703`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b33dcc9733298c676534345396efdc1948af13266330e00512368dc4e4823bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da985bf9019ad0b76829cec3bcc4fda281b5735488cfffea4efe297634c98988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `544970f49336bf8afa0d019390528d07ceab1a15fdc68955f5026d43e6dd75b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02cc81a0de8530bcf51d0acacfd17237ba524a12c8da61d308f51a773a269e8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b778648909905e732253166310fb9f5ccc324f66b6773648a9ba855578001fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07e2a844c6e2dc59af5619a1b0f9882a41898cb3c6bec1d3839ae1400c8fb93b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9970bfe44e9b5797ec10517b1a8620a87443b67538186816d31308a74226f4e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6637c62c817101d8b12d7bcf8c19516df8c2212e9b6fe1333f9d36a478a2346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dd337444740134d8256299c46bbe84c7014e9c20a3f516db81dac8b862094f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8915e5193b7843c53b1631a82ab0b33715f24ff51f734ca4ccb1daf53ee773f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8734485834f85878388a48c719e71161890b997d203ce670214aa7262bb5406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59a2d502e54e76b3789e0753c4a1121b0e0e6a5ee91731399addccb2d2d1fcc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea1181cc60ac348aee18028599067927ea5c603fcc7574d50509c1e8a79b71f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0c876640166c4e9730671bfb0cde90a5c79a9b4939bab644de7b4f256b3c008`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e61f09ec21f068dc7734be51ab9cfc9c14c3da2fec3f3184e6debdbe99b0f83f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac8ad547a19136e0edd47b3295a8c04f1c3f29683fecd4aa6cce2b520ad4d30a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `915fee8eb24c0376bfe8fbcd636e834e915696d6385683def846fca65a29d466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73d5ad7b3c795d81a0a0a8a90a43b455f2329ef30c51fdf98c1b4bc528915870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a28361618708c0f9f28cdf351787c7117038e16a16277fe6bd1d8632867c6f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9275a3e66b7cec4cf2d3e9316a0df989e7f9a863138064b98a6170512aa2657c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feb0700cc70f29acf74a5f5cb93bd4b53489f0acbd62a4bea710a4ce47c8af7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16a50a135f6ec27364f8b6db556f67138d3ec6f5acf616c66a8452872550e4d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0df51f26eba8a5247e328979b413813eec08672b6233c46cc9b584b60f700d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e54d50b2cdd58baf5f960f082aa1b276d5b8be7685c6e1cc4d16deae7d39414a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d11b3bc23ad72a35be2db2eba07845a6d29a2da4af7588b7494110d75dee219`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `926edca77fb4c2764d6bec6b807e595fc4ef40db382854e3d44ea1915c749220`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d4b0ebf825680731011b9ad71ca84324439da5c95d3c192aab0023beb79e72b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a256eecafa0232f646198254e86e8366735c8bfb6d00f75ed9ec9bec1d69879`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fa6c7192d5f1df0bb8b13285904f6aa5d3e82671515f536d26be9bfac918658`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0a80f8a324961b9ed8aaad55f1abbf26a3f2951fb25bbeb4d806dae90f42af1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `277e64693d1586f933bc508698e6b674df8114413777f34e503d7cb1812cc5ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a00f1d02953145cc620ae20cd5e19ad3095983e5066df2033844be58a43911ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a835decae6e7b5bb805c63e8d0a16ed53d26514bc9e00bda2b40f622f343628c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `543c2852c85383dc9ab931a9d07306e109ca05eaf7e4c4e237765cbfd950e3ae`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12133db22c81d18b6e289a0bb1709dee44ff01f3456758c57872454fb949dfb6`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b47bce82273b680f161308e0319283571b3c0c493013d2c7d568707734b42d67`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `140d2a6454f9226616ffcdc7da3e78d1049e7b5eddacc8b6642ae040fc9dbdcf`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58b9da872434ca78a7341f21348f24f39113a75d00814eb7f88f1a84910bb530`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d415019427a4e7974a018e0af87c1ad0ae33b9317ea405231482814b0f5e524`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `202854937b7800e87925ec941efe78952f83444eed41e97d82e8149e8732ba21`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4006d7ce0014a7e7a1f3456b9e0e60846a969ca5be6c8bc7105509901bc4cfcf`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7bf3ced9c809726b539e083ab020ceea6aad16edc36338f73c81b2c4f49fa287`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fdb76ee1315b18fd695bb01ba58dfe90c0a148dd8b819a6376ceac465e08bfc0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a772cae47efc902232d903910bcd660847057d7a7ae78e214eae866aeae74ea3`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e5dcd8f36e0442f376c0b82cd5a8851134820bcbd3f6b7b878d824d861bae393`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2451b3cd0e0499cbb6f7b606271c075104fec50cff55ad3cc5470bd0ec48d1a4`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b1e9bd4750afa7e83f4d82633405dcae9e7bfa8b1ca0427902aea6503879265`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e36aa6517883b26276e542c1df53d46d16b96906a87df8a58c1433f61d6b8e3`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e05c12508c66345d1b61c6e4cec32d14963a978c43bb5276bc1d9fb58d7b229d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c281ecaef49fb2b76978c864fb29eb6db3e27df7d2b3e8c10c7cea5fd7c8783e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6626afd3c941cfd1b620f7ed0b3151dc28961c4f7bf5980256ea169d1c1b69ca`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `13afab9fd4bd97888da384176fb53c05874214c0a4ec47943ebcccb848082da5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `666aac507ebe6ab7b9c1960aa25b06396f7cf8c4b6ef765dd07b0b6feee96571`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27c16504f8079aef33f47525fb06cacfa8d9fe4d03f34f065aca1e56d0fe8c2d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a6a807f658ba1f26291da5d8377448721015dc7d770641aed3c70150543b10c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3de93745074008705e6bed1b8c971ab9a54d7a71adba66db7a173fff403057bb`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7ea216468301cd99773f0d3467f09049f5d7217841ca4ec496ce785a5bca136`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b945493ea25e502f56b88016624371ad2202d39a8314e1dd492b26ed39a0168f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `868a95a28aa166494c848e38680a5c62622cd804d8bb0e4e4f244e078d51991f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f32d0de106c2c4fc2c7be66432dc8d473b3d057213e55b55a3d14c6d4cddc396`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d215db4fd96bbb0c35c44e161ded6d7a327f209549dd0958f9a279bf3b8d4af0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a8883e7b88900fbadc4e3d1799eacbfb177c00cef7acb58c47236ce6f96b6a1e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11e198469dd949d9843931e7f34e23aa9f83df8bc4c4e1b2edf96a5476290df1`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `255a8cd62b603fb87e66e8470253df5800cf3fe874041846853a01930c9f17fb`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8208afcfaf7a7b803936b7da7c2b61843615c69480005b627c7495cc9edf81b8`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `934247ff64b9d432f51dd0526414cf421bb7cba978bcd37ccc12611d79fb47bc`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e5a082690d4435960796c0c72a45cdeaee4cc453ed704778e25983b29d0062d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `613bed9c98c0a14509fb4f54d1c89b714afe078a1af8447f332bd2788fc35cce`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `99213aa1ff19bc5a1f4b703e400235f4f3cc75eba9a6ae6c7666916952020567`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `71d8f1df90c6951bd2224a90e1c4184c8ee4b2f551d3a09efe65963306fc6529`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ca39f6899060128180aa9a479bf5ad56ff12cb9d2cca1bc0fca9d7c4cfe3a3fd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f4a2d7e593c46925aa49ae34586854261a00c5f555e858bf728491eefa85b65b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `679d0be799c2f32c8755785dadfce137cc25fead25f30320de999c0122dd5b9b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e4eea201d7500dd3692481903fd9deb1fe191eb5859b5505839df66bc6ad629b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d03375076e59c693366a5d3e82e1b194798d39171c7d66a5574b345462d60f7e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e2d8006edafde1b4e47ae07cc623ab3a9f43fb0db7382af3ed71bcf5acb407cc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `739b035e629dbae4b6fced249f952fe08f36c3264274129000965581c5990062`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `170f967b302650325eaba06ec2de18d631bdf259b2fee50223b9e10fa884b7a5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b308bb7c3d1deba324b195149179a076a390385330764c5f57ccd155cc60ccd4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `46ba2e72306af69eec7de451c154bdfce7fceae6e5f6b87736dd3a3a9e30f2db`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `53adbee6f0eeac148b4b4e9cd197ee123a7a39ca5c4b27dcbd5553e810bcd381`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `688cfd932724a2138fc843e7e38edf222fda24d0495a8b2604bdc9e954da323c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `03f5338dad4ef380095965ea41cbd05d6e7391bfac9a56e5932eec07e1a48469`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1b46c324e1bbb8ea644e2de52bc573f201d58778b376c26d8f27623ca7e626f6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dda202b4996f6f63266b50cbf09ab312c14ec254756a52c4ceb1e1b7b322350f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cfa4e02fe5ccd9ec6d3b10ec8f4d7dd436537cffb7093ed3cde5c97fb67e78db`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4a680817a45f4e8cd3478efb1eef357d924d5bca18860e66f25fe10425c135b3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `24a76f89934c726ec4d14e4b67191333219ddc5eeae20dd8a7e887abd6ebb4dd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7dd1d89f8782d5feb8c7802562bb85b27761d0e102f1aa00d4637bc7c823841b`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `73c407ccc0ed82199f4cf009cefb8afb177b9cc627cc84556615f8d115808121`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `e7b6e40e4223f638c2d9e970cf1778b12b4c12acf55b02079c6bb4b18b438047`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `3c8d734fbca9b517c62955a3ad9a0e9080f77404cc00ce2910fd2b2d92da352a`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The source converts a defined string to an ordinary string, and the theorem preserves every receiver byte. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/parse.go#L188-L192)

Pinned Go and Lean agreed on 262 boundary cases and 60,000 sampled cases on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The receiver containing NUL and 0xff is returned byte-for-byte. A UTF-8 repair mutant fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
