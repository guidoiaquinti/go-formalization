# Independent review of `math/bits.Mul32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem reconstructs the unsigned product from both words in high/low order. The control checks the high word against truncation and swapped-result variants.

Evidence SHA-256: `61d3d8fbf59fa30aa1d59b5724e826512aa20e8a13612898fb9c143d8a88b841`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean) · [Comparison](../../../../difftest/math/bits/mul32/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `c96ef16aed99020eb90a9a102453b0582083ef5fb60d1d74eaf3163e1818e499`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `200483162d8ad52fed7ff71f7cd89fd9ca9fb3a8153f929c656306f2e7397920`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `27b2d1330d80f099edbf8e5db77b168ed1abd41a72f24d567c7fd5037ae64e6b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `dbbc985d88e3ec1d90221e6c5b0e7737c1a3dec66bdebd1e6acf428bc21b9a0f`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `7f72f653b92b94a60a28ca2502c5daa5b4fc5301ac7d9107e96050d364612606`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `e60d3bbf7b5a5df6bacf0591eb8d66993fa631a70cb46ae8b3808aa446616e1c`.

## Independent review, 2026-11-28

Go widens the 32-bit operands to uint64. Their exact product fits, and the source shifts and truncates to return the high and low words in that order. Lean expresses the same division and remainder and proves reconstruction. The oracle multiplies with arbitrary precision and independently splits at the same radix.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 144 boundary cases and 60,000 seeded cases, with 20,000 each from seeds 17, 2718 and 65537. Go passed all five control fixtures. A truncated product failed three, and swapping the result words failed four.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `5e6e2cd698d2db15bfbb1f123aabcf594c3efe256f56fc15a58d6a67c0134771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27f056f245923a03dc907508fbcedafa6417d141492b3a0aa7fb26773b5c4be5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8b8a36e3b45f02f38c04aec7105c47ec3cac4bf55762b964902175c22dfbefb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2ae29f27bc1e1b0acaa5744616048ab5810da97a2f9556bdb37f1d533db2060`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `974a369e5084d429b3e50e0ed54ff4c82be740ba9ef1d0e621d617354fc5abdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e8f0388cfca2adb22d6204ce63ccbbd9ecaaf816939df317060b1080bd2eadf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce125f9143fd929e302d2d726a30fb2f82fda060143a9241a738abf2ac488af5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c98e9f59c67013ed5e18e61a428a16118ba50a6bba690adf97b77dadc714e91e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5c98f38182298b875ba2e829ee8d0818161e2124143aea099f286af1a8290a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `327a75e4aa3e334b3120e63bf2166752039eccff0bd77fa4e9c5d142758a3592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acf34cd1d35c8e2a119a258d81433ffc68d3dd5c293995b24874c64547757dad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7518eeb1b2372cda72cfb2897fba558e5804adcf839e91bf5ea753ac55ede852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c17570da1b5e02b8ad4af87cc9489557d8dc36a97646ea15334346794be81475`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8313d2d6df8a7f7817430ea3fe88a78b3b4c1be38238e51db2dd5edcd6030ee7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e3566029f2a6ae804858ac7952b63340564e606a2283e9ec45312d0921a4049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fce15528ff0bd23fbcb31791b2edf7f7bb423985ebd1863fe8dd1d7ea044909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f147c080bc8db8b1ac83a12c048fb587741b533c6161408c15cf77d7beee41cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `209ebde954ebddd3e2ad02d28c8e40fdcfa274b1becfa968709f6ccdd2371470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b7b78305a405fa38c96c76ec3b90bd060dbfb3141dda33dae2e141c7ada1b77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b964892f22499b7ed4e73bc3df4c2e202a0482d536132814f455527d18c13e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed359494536dc1c30e5f9fd755e9d09efb4eefd23d971356ffa30d7d75fa384a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5b74d9661894fd7713c9033941a849d3d37f3f705c923a2fb666fdc1401dacf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `323503c71a9ebdcd75d934249bdbcba23a5cfbfb4d48fae2eedb2eacc0b9a26c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `801e2e73d88ff9ecb87a297addacfea4242640ea286d7fc6a394713c33c0d4d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c16ef61f7aadcdcffefe620b5b58f15e4509e547aba9251fc222cf7b8f04856`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cf0c6b9d56b68edfd6b42770f5d29b12274ba511f4bc571241fa3f7475ef313`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03fe4f99edd18d7a9d8158b621047f5fc673482e299d8760059bc55e0337739b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b66716341029febd7ab7e1745078877a430385204f94298af2001b0c42b8940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e04998f2622ce046c8c11fecc16562c262744f1c57be3a50eb10cbd1b37d3d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae30e9c9ae729138a1bea9f7d54e81ff1de6269115cec4ea9d01349ac7b00307`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4efee7ab134bb6881ccc559a6bc14c5fb7fbff77888768950a3c4ddd3b775e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba6b2747525920e7ed346452cbabc85335726bb7dcca49c64fa172cbca385bfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5072ebf6252dc289772ab45b26ea6491089c848075bd245b6ff0e494529884f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90848180424d82a9e56f36d57216cb096ec995e33d935e44717bee2c9aecb44f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a08f836521dfa06b79503dc3b3a74daa5d53fdcdbc5354d64f5c04bfb14c3c13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a0540a42fea5d6db70d54e3f1599ee45c92c22ee21f1f2ac737fd22bd299b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a9df0c87da731fd5676031bcf36c8b782fd635dd9bd091bd429a77636319a40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42f436c51bd7e0a7cb11617bc2cc468852b8c4ac21daf3904bd20c8749a3e79c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0f4ab8256f11531e25e8cb3c61cfe06942ffa1c43a4b3df25355e7c52705543`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db56707057d74c8bff3706d85744d3518e9eec259a706559745f34b92e2f8ddd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba27f131c25d08ce5e0fa4cb661860237767044e320a9d4fb33305e6b2e33da9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4957895bd14453ad299f85109027f42dd5b3f1b02d0090156b55d0e86c5eef06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35e78450abf5c941500121b8d2867426eb39a8a9016beed11a66392aa5843e07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68cd9c0a108606d374eaaef11413d892b5ff46a51a544d4ed29c287897a27d03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `384c6432860ee4447d15a6bd1ad7b1569198738915b8346b24e3cb32de966d44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb9d14128b3367f83c27d194ba7cdb087f7663cb5b6ca536f70a02661d1b7730`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a65e9673ad0f7e9275fd9ee18f113aa2646e8ce01875f1a4389e7b22169d7f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ff49f8712dea99cae90ea708b24e3bcecb83c3d9543b1deaf6ac9299edde8a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c037715ec51732539707a8c49739557378f4f682a897571b25fa588cabe227e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30918f7b8cf3f3f141b8c5bc09dbacf2c18561f79d8b813067c4b4a2a9e70537`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed34ad12ad94e9a791be3b1bb900f322fa04f211f1f73c3d6568377971bcabea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2769f7b5908b38602926dc7667c409ba15856042526eab4920ad860daeb149fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc46a157992c8fe352f715b1ad1653a42c568493cef6cf670c618d698c9894cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2beeabc0bf535ddc9d41cb063bbe3100bc5542f2e7af595223681245c821444f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `826ceeb8c4a94979d6a4da7309c068b14bff8ff3cd1cfad10f5296a9fd76b679`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fba75dfb6af247cf59ec94ec1197cbdb99ffa4ccc02bff4c6327df44dcd7ac17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1456c605ca7b7c0453afff511557a2908d239069b0220357432a73246f8b4369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b39e0d3223161806cf6125a21d743daf06afffa21823e2a3af6af02571ac0a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2b13f8ebda4f31559a0887581fcc03d954141b04c024270c00a5afcf571ec7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d948d8df751392581d092a54c9ddeb0c2010002991fe45a9693f631a1c9eb03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9851a92655811afbca9d2ed70b883f910a541598c9952166936fd44e0fd0fbc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ab819b43cbf2cf697600204e1c882fda45bc5dac294140e451c9aac5886b9d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba33b29f2902bfa5f1524ff4b3354fa6cb45ee5e65a849481da197a4a98b1168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d155422b444e6047e4b57e927e9d4e4755ac4875cf2cd243a70b3855d5534f35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `710808639d29229b40e61bbd9dc60913aca434c2a037562b879692d39f995b42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f218f477ff4a83f74b3a319a25e3f4fb1da383d090293f93ee7a97bf7457745`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c0fb84dde7d7d0521891f2bd4c109a3cc631f8f1ca0541cc40bbd0e7d9af3ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d274ce39923b37a25e1f753af9d044e310e34395ef3615b2dd04642dbb343a46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a028b0837b1a5f982858cb0d0dd0b91f45ee899ab969d3bdef1596b0eb094f61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fb05cab1a783aa145ddc249aeaf42135e48d440c7f0df6c4164bfadd4f25753`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b23e94c2fa849461766f7d603051a393b64f421acafb48df2a9f73e49e970c1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f43aada3c3a421461b462b515eb261b794038ab0a35a83273a28097e928721f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1e127ca0688d7c8290040254f1ccc06e8156312e9c4f3dbb47b442ed6d2c9de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fddf0d3e28d202973564aee8fff98ad094405a7646a1d29ee51ed4267e482eba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a843e7e8c71ce7ca97c9894cec34ba4ead80eff236e0b54bb94054dd848a3df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1839c921e9a82c795f11f75bb0818a996a53088d72ac7daccd80da06ad69335b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56e7e9a22eb67e3b0aa596a99bc7e56c5355c4f63de715f0366dd8a86efd920f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `323e704c060ca8c8faade1777c1022f052934ae5a252965126c733a29978b23e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b232afe4c9ff4de9df6cb840b09f02c2230d05a6048b2a270ce3141fb61cf48`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48a56584f70bdf6c756d163b743adf4a3ffbf5efefe6d102fd7fb87d961a8a92`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `995db3a66c94e4927a227069e82756e71574cb64b2830c91e774913316834676`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c90729f33992a6eb60cae905975740547e1663ef4fd5b8decc5a3e4418a5d94`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf6d9f525a7f9eab8a5fdc627d01ea9aeb0ea156b014caa76a7e7deba5d98d56`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c7ca0d2360586c7260b93bea9c0fabe57fa303c0d829edb98485bd23ea8d46bc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32c94fbaf5d3cadccd438137659c9343d7867f4a4ae9c3f27c246c04c410b700`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `893ee3a9b349627b293bff2ff7c4bc30706a88c66c0cdb63b8729fc59cd862c2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7213c2e15be8a77ac390ba99be2527b4ba7ee82475662bbbd218ecb877800e9b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `089002e2371699e053a24eb300cbd221d7cd1616c6f3e53fb2181f22f32ac0db`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6773eda7e7a5e2c2376c7773c3c8d48b79afd016272e732f30d59ec30949bcc6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be3070817e81e91ff3c264e0e45f88ffac5dd558bae9196e2776752ef9cc74cc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7fc27a93741ab313dcbf40bcf057aa0ee0e395f17744af32d0702af7b2b6e5e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ef60fd8f3ad096ae36a350deb62f250b6c7cdbbf0d259fd517e5b11e1d80343`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5124f0fea5dedb02a89b62bae82829873d77500d865a6737d4446d24d56d1a06`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8aff002ccf04e534c81b9e7e5b18a03a30aa53adce9ac4362fd39b742a983839`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e36cd294fdc7b736b54abe9954ebcd19258e2338de9d741bc57b4b95dde3b4a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cbfb0b10af4b33320bf5439d2830db25765d4e86e1f7dad037d7d883ad2b62bd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2eb1074f8d4b08dd5509e5bff629c00eece491dadd6afe2c04f203ff7cf63e3b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2507973f25690a2196bd9fab611e0f335bad8007c78de31c0cd82768bcf8ea9c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb449497b05f13bb24fbde6366d91fd27130cb5e3dd74fee0090dd3711f00d18`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f0e177339091343b1af34c4a25062285528f6563545e5adb707124477480602`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e0b81dd558eb2307ccc74cd09d2eb6604f561cc6d727f51d78ec8334c05c2d7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8cdb1d6f6035682d9184fa95f7f76b804886b62242f51b4afe459d5c8ce33983`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6bf69cc4fe23a38f7e71e8573ac36fa717f8e766aae05fdac70e64654fa3951f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c6fb46c40e86537eaf22037dc67a680b9e9811632873e2d08c15936a7f9540a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b286c43315c27a1f750c72bedd1b218b4a26ce64167a4ae5f787acccf72d651a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f533cdc048f205530fa8968767d1c079ab5fe1f327da235c35a1f803c930c514`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fc2688fcb8ac00f3b72ad1a79f5d41ec39fa6e8c37eaaeaf33ad3fedf64f24c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f5adb8062f19458d1d4d22eeb3bb5c3a06cedc51a2430d06ff716005f3de03e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68a1c042d7b07b4667504e2a9450ccf05cea4f4cb5df4c04e384096a48543e1a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6fc5faeb5d3321d1e6520e9fa705d7910da6386f33b0985519e1bc646df89dda`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `be2e513e26c8dc12a2204c956f90358c3bb904a602e99c933edcef71c3c784c5`.

I checked Go 1.27.0's widening of both uint32 inputs to uint64 before multiplication in `src/math/bits/bits.go`. The entire product fits in uint64. Shifting by 32 and converting to uint32 gives the high half, while conversion of the original product yields the low half. The Lean theorem proves the corresponding radix decomposition for both exact 32-bit output words. Timing is outside scope.

I ran `go run difftest/math/bits/mul32/check.go` on Go 1.27.0, darwin/arm64, and repeated it with intrinsics disabled in the driver and math/bits package. The explicitly widened source multiplication is available in both profiles. Both matched a math/big.Int product split on 144 boundaries and 20,000 inputs per seed 17, 2718, and 65537.

I ran `go run coverage/packages/math/bits/controls/Mul/main.go` in both profiles. Mul32 passed all five fixtures. A wrapping-only product omits a nonzero high word on three cases, including the product of two maximum uint32 values. Swapping the halves fails four cases.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
