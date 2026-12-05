# Independent review of `math/bits.ReverseBytes`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps each byte to the opposite byte position and retains bit order within it. The native controls distinguish byte order from bit reversal or a partial swap.

Evidence SHA-256: `af86736fa4ac93afec48e59bf632239690bfc81f2442936605111b4754652fb9`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Reversal.lean) · [Comparison](../../../../difftest/math/bits/reversebytes/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `e08e8578dd707177e936922a1745e86a5e530ba1c73552975a56c911c46d2def`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `157e152772fb229490f06fd4530ed2df8e26e3cb00033c46eb2850c92d881bb6`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `569e55d3125c64aad1c960d563564406489334d834cfe1d9c1a2e11de5ccff8f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `2ea0796bf79ef16871760172fa1277772bae953bb69fca05a9e848dbb1e9aa1b`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `edc6928be74355e5d26a74cf7af4e9bcd33286324a5fa50b6b0b135762172e50`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `1d88f7816fb3bfb1fcbe201f08527504b42b12a93f81675dc120e2c4f2002ded`.

## Independent review, 2026-11-28

For the 64-bit uint scope, the pinned Go wrapper dispatches to ReverseBytes64. Lean aliases its 64-bit model and the Go driver enforces 64-bit uint before calling the wrapper. The theorem specifies that every bit moves to the opposite byte while retaining its byte offset. The oracle extracts each byte and places it at the opposite byte position.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Default lowering and source fallback agreed with the oracle on 258 boundary inputs and 60,000 seeded inputs, with 20,000 each from seeds 17, 2718 and 65537 per mode. Go passed the control's 64 single-bit words. Bit reversal failed all those cases.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `8969884cfdcb1eb674bb0db27bbc718f5aa9bbde3a416d609ebcc21daa957d2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91420929ea1e4e5a210bb5ed482aa1709aaf3209693a84d0bc422e748238f538`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbb80d00f7117b269845f2805ce68c6387b1d7e6893a63e648d9ab80a3225bbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f0a9708726822d19e379862c149cc763f90cff62793ef763c00d3457f359add`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54b567437e712ffcd9b24297fa2c24831e9e6da6dff8310c919069f063c9d457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `585a462cf412e24aa1fdddc67318e1eb2fbc1b293029557838b860257034b6f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50e672af5da62465c4bb31aaf50c7c581d2c91754128cb6220488250c30a2a0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58018067dce4b06341281b91f7b5c79a05337ecedee9272ceb13eaad50aed227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d88af05f7deca23c35f983438e3d75f5ad269480da6e8ca87893f5cf2364b5ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `489d2d7c3fb75ce5cfd8ed851ea6c93eb57ba60b4c5e519790dc3968a139712c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `193df03b8ad6f7f67efeb56f6aee1974e0cf1b77dbab6f5933494ab7e83c1521`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73b70363a1646dffae62ddb78c09c7bb8dfbe88d63f365918bc77fd8c0d36735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `760c4ade314042a404a78c9f423031069983748aa0bef03e2b2f14e19be5132d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `915a1bb99d4b26f4613046339f9e291c2add4c837204c30bc0cdd94a62c72655`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d83de67b7ea87a0d0ef3fb9724c2e6f3ebe104ec2a483e2f47e9a41aa22d9969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bde71953029fb343d463b65d6d634f3b154cc0b101bc9d8a8c819086b592843`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8fb3b617a8ae6f4f8df3fbdc79c113ce22e3d7aaa0fee956481e7ebabbe2c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9313fbe632347d80381fbde62541d2ca64541b6e93a29ec6d95c939661442fc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dff6313f48bbabfbc2848d88622dd6af0fa0274cf73ff04222b5de4f5a1ef0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8426499283a8a559704e2a8854c5c57f9130ffc98ca13529eff4d0fb313feecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `046ee615781ef70e86681c6bd27ecca6c0941a110c67300ab16e6537c5e5be2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e596eac886403409a94ae78f73dca42631dff9172e023f9bc60891df26e4b606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ba63e3e17665e2384f4d356f7bf4ae4f23fbb268dfeef6c522f9e4b5a939cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3fc50f94560a7f99430e3a80817e7bd2b398b80d1e959ba3d16a7b6672164b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d344c1e0ef21a22b818225d9b1038a2b9e3f1d386e1813102f40c12ff878be7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dce820f378136bce771451d7d1cf94b378343e769ddd25918a4a5eb5740c25a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7128ded3bcd32e3e4347ccc70f4fb9b2cfabbd36df8df698bb2141d3b81b035`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `033b7e17097de0df159b3d521b5d2b233c50af32fcff08f8c28698732b64e0f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0d1f6caf1aa22ac188ba78df7c831e0525a10ca053ae07ce0494f9ccbecf54c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a164a61f8d14e037686ad63704a68cac417291be9bb3398d2f940667a9c7a8f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `002c83540d7843077c593c2f75a770f3a1277d1d3c5780205fd601a9d2d43cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b00675249d590e2642aab2f8765b6f03f60c7e32e2ac72488dd8b953eb1e6740`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a5cf792b4834bc2afffc698bb51ee96a0a669aa34bd76be809df365e18d8196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cedc864977156dc72e201c835ba5c8ef272c084f46a3c33dbc5b6545af9a1d9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1127397dbab5e159e72481b8e09b9cd318c6cfba5115a3f0abbeca1bb1dc2f30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6573310c31d84bde7bc18f86d724ab5cfd6a12a03ec412965dcb8f74b636eb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15deebf423338b5bab075a6d25a5984801180e7ac38267a02d8e5cfb7d1b6b21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0641f948006891f3bfbc30c4cdc250617ee499d878dabb35f6effa3cff069d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39962b1e18a7f09440f2c6bdad10d6ef2ccd5dfeb55c6035a943eee024f6de84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22cbbba15a009e80c2272571ee7e37549bb48f134b83e3f3d008e4eb862010ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28377d4e137385fc79b2a83c6e8f883d92fe47b0f134248b71ff6568aa74f1b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73d4af491fd578b3729b1992c77c2646c2aff1109948d3520bc029e43a449485`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a26f61fcb0bbbb73a6b916e87f38fa17d394e0ae81df17b90a3c24397b45e195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b734b5c56281d93793fde13ecae255adacbeece43ea178c35ed2736417d4906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a53e5deb717a41b0058e366727af459cf38c3ea2182ba205eb748f1a9d0ea360`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8256f036592dfb4104b924c6e254b2f1873481798e20b3086d19ea42db2221c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a82f303b03fee588f0567f2049e077bd2a51f2d34a155334ea37a29f2643f7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e45c6e981c149f2dff7b7364742f3ee058af8663c4cab3c332ffe0df56fdd2b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b74a17a543dfc688bb98a807a06387dd9d9ddf691e1fc54b3be829bb0b369985`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c3f5629e7f6bdd851313c2c1a71e3b4077a9ef85516407934a2cd1d135bb0c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fa541d9b4cadda96af50ea616e936591ecb255f2013a5116297c3763b8fd8a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd578c7ae9ca6fe6414fa7af92db0b8fa23918a993853f80cafd79863ad286c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd18191b441af79deaac246bfd2f38cacd57a2f208d5e9c18d293a46f937f9ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82795bba6a23297b6322cde1a329f1423521896caed73f28dce3e11cd50b3067`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1917f4bf7707956af83850008c7f65099d99dbbcce8f3c7b3fced2e5d87cb7bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aca21b854bc7ceb29c41aecf0378998cae947eb8020e05f919f3d0384c54123`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beb3e0cbda0bb84894bd17bd86a2172c07ef7ef02ce25f929398499e8aa85ce1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9eba933af98204b3e50fc2f9f48ff9134debea5a5679a346fd001727576eb61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `960a93b1b03bf0f6b642e18aff5ec49ba50f97abed3361b7192b3f9ac8fa9a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b25396e7dd4939f1172566e3b29311d341e6d9a5eca69cd70d75492ebb7c9e5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad083b81bbdebde72f314733caaa89c804c858bb7ec133555f4a9e867d883765`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e67ebd1e78c899eef7666b68b3e6e4f0181c3be93e955d4923f6637ff562a95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `900546fd4b973c80e512e57bc0fec39da17740b9080181d1669668cd019c627b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3c208727118e164aad476e898e51ea178a240b841dcd75893e02a3a1d2a9fc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `212ee017ca56195045fb58ef5113247575eea682457766a7349c8fa92eafdc91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6762e7e75ccf7a8296c28adffcfee10b65f99a6f42c42fa06c22b64a05acc267`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e78ecf27f1648407e7781fe8460d480be405eea570963523a937ba6138a1e19a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87edddd500d44e1164267d80acfd7420322cc808fd28b49294412bafd4c461f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `988b16c13abcca76791bb3e74122c06da77d4bfe87fd07a32cbd36eed1305c2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbb19a4bb8f3d0164d1f4022ee5448dafef028498f791e2703abd667f2380515`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d25968536100eb66b223d68163ceb18d7c57db33535a8ef96b878ee18f44028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eacd00dd4e4e29fd997196d2bbc7fb88b42ed096f1ba4240e127642ea2bac47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cf3d9f5496c9cd4e19ece8e97dd0ba7f06ee273292ad5efec658f589650554a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ee4e08ae9a834a6a96d03987b85f3f41caa62e3914f6909c972a544c8eff0a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c6ef091c195e12adea2a16c32b8e651c93eb41a11d7dbb032f599b6e2906c49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `679d90ffee580a10d93e3b835ecb979897172575a742defeec0a7d8b78d9f82d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30afd99d1624729551758eb7727e846b886d5be946c13ba2219c28d76d0263cf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8b1a786a2efe21b47499e78751e3de55de5e304863f2f421c541af300d0ec31`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e9f3d1144cb63ecfb65eaf613594bd3a38f4d99e625a0fe748c9c053f25405d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `868c1a9e2f1b7d3c420200152e164d00020465508c0f703397007d3908abdf38`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fb6df076ed2cd142f446fdf9a5ad3b21953b5602e2a5c0889b83a39c7cd34e4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5763f725a71e0772b56180129885c33824de3dd54ba1940e341c8b6f599614b3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21b691899bbd81c2372c76cf3ed8d3384b38cfc3d608d1a4a567c08e156ab821`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c858726e7914b1c4231469ab65c5aafddd610aaa857a2e87ecd57cb678270e9b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08a65d6f45bdfcfb6824c867a015f8e6b76436c2a79f16c028b0b032e9326e61`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3954e7471923e8958b26bd2dd60b050f52fb261d317f71f9d5133cf435b55321`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f75569877d9863d9a2b7b0ea0876ccf9e2a411cf5e84d3e57b8c0d7f58d7090f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60b1932aeb40b413385a8939d7d176b61f7bcf82a140fba7e5dfbe0d87cc924e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2188c549000eea6152b3c941a3730ef96ab4f79498daa50046bdf1561a73ad75`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `703e903da49d5c95be7fdc276cb8626bb670924a3a9634e57506f1c83edd66ef`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92f63088faef7c07dff6dc5765077438f357ba80543fc61cca7e0fd6b4d05559`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be6ff3572666394153329c10a6e6e8f78fce9e39f9e11f2ef6d97e5d694ff37f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2999f80640f83a27d76ffe136c7ffcd98881903436abfe4a9a1fccf984bcaea4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `871badbf3e362629853f7aee99d1d62636684db1dcedcbde7cd0adc00291b258`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a14ec96964c6181069ef171e0e9ed46232a811733a2893bdfe95b36148c06a8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `630fcd8735bf18e1c676a6366054e949ff1b48e97d48bf494f71547cdb3bbb48`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f3e4b2b69981c090022ef4881abf8dec7b6667d27a81ca40d6c78c40077a519`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37276af9a9c140001bb26d6f61c7ce61ad5c761edca85eb1c92958cbcb299e95`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1159dc3398f359a3b5640e6e529053f07f7f5ac8d70777294f7eed7dc8116e05`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9dcdfb9d9c051f806774f7b059ac59887ec807364ae30d1bf3c8f60f83ad393`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb42f1eb26f26f49c3c1ad6d4ee615ce9fef51f8f4bf546e138491590b0a526b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15e34a152d01f7121b52f88c85b70077cda51c431fc75454e9c249716d6eb0a3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `facd4c5d6c182a1603554e91128d4074f10e6be33608910c837f60e04da97d8e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a54ddde06f8d0fcf378003fdf3507e5e1f24ebd7a748247b10cd3e77fb0a273`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ccc0ef1d83b71e6b23e12780a903ac8ee7a2a69d31054361157d780e43c5afdf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9f6474d69173bb5981811a16846492d3ea05feb608e82531fc21063e79e1504`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e8b01864b73787fae760892f97065111557c84238012bb9941a3212c2e7bb4c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7505989eb4c4b48e9e1b396bfa8f802ce636babd193f877419505ade9369fd03`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f553519ca1f29df93bbecb743ad12f1f4777f56415ce87a0a628758d42bdfbc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f3d3f91897007cc767c57f24a3a3701689cc2757a9dcabbd7608c2298e52e663`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9a38551a2c3b00b4a28dc0f15804e4cc2cc8152a071ec4f007b383b317f0cb8d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e6eadce476e3f8f22f2cc927783ecd7f2d66e19a344bfbc567996fbdb7d950fa`.

I checked Go 1.27.0's fallback in `src/math/bits/bits.go` against the Lean model and symbolic bit-position theorem. The native uint is 64 bits and the wrapper selects ReverseBytes64. The arm64 compiler listing shows REV by default and inlined mask and shift steps with intrinsics disabled. Native uint32 is outside the registered scope. Each bit retains its intra-byte offset and moves to the mirrored byte. This evidence covers returned words.

I ran `go run difftest/math/bits/reversebytes/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles agreed with the reference on 258 boundaries and 20,000 sampled words per seed 17, 2718, and 65537. The compiler flags disable intrinsic lowering in both the driver and the library package.

I ran the shared `go run coverage/packages/math/bits/controls/Reversal/main.go` control in both profiles. This entry point passed every one-bit input. A mutant reversing all bits disagreed in all 64 fixtures.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
