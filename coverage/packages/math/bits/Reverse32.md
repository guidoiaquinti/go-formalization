# Independent review of `math/bits.Reverse32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps each bit to the opposite position. The native control checks one-hot inputs and distinguishes byte-only reversal.

Evidence SHA-256: `b454f5b802e9fae2ae9c2258f0f005eca5f19f96f28a66900398653ff5c3f62d`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Reversal.lean) · [Comparison](../../../../difftest/math/bits/reverse32/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `4ac3664376dfccce618a73db651d7a03e1c39adcadf5a590d43e591c24a592d5`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `8c544e4a6b396cef8c5cf2b87b75161dca6c44ddf41264632411c2524cd8b26f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `0a093a18a4d3f06a4f0c2b2171a0cf28145f8bf38b8c838c4950bce7281d72c9`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4f397bcda148161041e93c5c578b7e1d5942bbb1bae1678188e9d130dffa4d0a`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `e22f3b202c23ca180d77d1a265350b50ae927ed76a9b30b39775bc45056f946d`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `70541637ae01d94678ffa0af7a0cbfd08118c420a0a264b5fed5d4a0368a16de`.

## Independent review, 2026-11-28

Go and Lean exchange adjacent groups of 1, 2 and 4 bits using the same truncated alternating masks and both shifts at each stage. The result goes through the 32-bit byte reversal. The theorem fixes each output bit to the opposite input bit. The independent Go oracle sets each output bit from that exact source position.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Default lowering and source fallback agreed with the oracle on 130 boundary inputs and 60,000 seeded inputs, with 20,000 each from seeds 17, 2718 and 65537 per mode. Go passed the control's 32 single-bit words. Byte reversal failed all those cases.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `1140b35928407095e2088f07abf32e0a41fcd3e5804aefb56a4001fd48de5523`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71d3b227f6180565ff239b1c9eccee77bdff482d40f96c9373b4d0aae236e609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5023ac68ecb9bde99d85dba8715e0a0304c735b4a882861a4fc213180d87b333`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4efd08160ca54702ff2b6ae02559c7be28b149dada2927d8d74dbfea8d445fe2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `156d2a9a5a49bbd773dad8d809011af297889e5f8db3ad0f1a82cf2aa1a2596e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `147726c1a956377d2aeaafbbe03d5a3a891a01cdad57cf4c997bf8449da9a35b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57b0840b9f9096ed85ce4b1398894e1019556e82d708b65da3520a2b67bd7e2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27556f51bf771b3a03954935e9d374f730da80bb81ba6b8130bf3a2f8c2ce8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7898799c721d53183a974615e857f5f4ed3beae209d9fbc1c5900debfef388e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84147d7a6bddc003ed239aeffdf9eebcfd0b417d56c690e1a96902a70d852ad3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `714ea3719712024dd9434e032c977598da278284502c8479f2c32ac5dd122b09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96221ad2fae11f1a2133deda708477e8af4410859d7faa118f12f2af11fcb614`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d7d47372915354e4546af58b4bb8a81b825c51d2850cb9544c3f820c5915cb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `345cd4c1fc4cc1860d0bd825bd5c5734f05ef076c288bf59d70050ca679e00fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42a26fcf906c3cd9661fdba00055a48f5d9ac21545ce493264461332b81dc404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `502ff842a53d2977b0596f7fcf988c36cb64ad4ca72d4bc61f4b99a24953cb28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `260a03d62ad87dec83106013889b63772be721c71e72347de2420e4c159cae31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b69183db1ffd9147727570623507e60b7defd8a28c498ee3bc9aaf5154166093`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2e707ef0b46c7257d71e0096b43dbb25ac2b057af6fb50de1c19bd3cfca1e94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ac2b2cfce97137ff6fc69745ee96ea15104c34bf5cf532d1982cb692d0609c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed25116a1bbb337a5975ced270f21683a91f98a370f05a34c3bef196a02f1027`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21b1fc547c0cb50251326880c8588799a55d8f279d2a6b420eea109701ad6c21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97a4addd0a925e69a4e64dca6b3ddf3ccd70f14d0e83371309400a7bacc87260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d98277b05977588491db0385975598dfc40e87a4b78eb29aa810d6e5a381deda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d90c9f2d9bc67f61cd459f61b3440db5a9b1cf32ecc624f4aa133a900db21615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fcbd0545d00430de96ebfc405c62ca11260dd20bea47fd93d91401df1f22e36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `645161862429b8a890b1891f179790244d6598869fd1ff6b15351a6fe44b21e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db635a21d8a0c30629c8833352e43f2761726cb631221d791957ca7cc80ee595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4417052c29443b826f08f37f2d6d28d5d8c291de419697fabfeb87c2f5a7e71e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8736f865733bed47246e90d7a4c078e7e09962a11c053069a0391fdf2e7b7745`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `010d25001c3441fdfb051b684028fba00d2c53112139685bd26e188a075255e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b95fe72be53f50a0ff02cc5e0df73ee7e26089718924ff7fd13338bed193f62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `459838750c211f3cff78da016c1d1a1b60d1a63cc2c6608712d55ac0db43bbc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54187245ccb2c2f4665b68e8383c1dc21c204e412db192c70ed111305e1cde72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db2d46ae6d9be329260f17d4dd2c5c738020987b770739c5dcbfbe45ccb3e2a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16b85f1d9259ba6b8e174fb074d69759b1e3a95bb056ac5b13a072a96e38c471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b48d7fb01a8f963fe95ff578808ddf53071187b1ce33a8cf91cceb500937e26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `789154eb5b93db64b307e3abf1e19ddc443b6260f0547aad9ab855432da90848`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43bc6c455cd980c91703996418f0b5a8f14ccc6fcbb984123c5692517b9f2fc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d20c2151b562b2c5e8c4f76094ffcd3a6583f7cdf833ab8dcf4eb6df6fa8a954`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a58feadab2cfa1e92c3022f6a5a672924b27ef3cdb3f6139859017d7f0834d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf835d62a5b9c1078d34f33895a149aa0aed6a4b21204bd21975531c310a0ffb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c839a2e9771ba05ee5a9f81e3c893f79c7da626b6978fddc1cd7bb85b21a648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aba9797cddc6e26805b6170d0174c8cebf6dc8e4330b57cb9ab13c7ac16583ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e439c4cc50bb206bb8c16cc001d451a016769888e2957c1a1b6c0ef36059340b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0c6cb08465fc19258e9b4371e029f9cbf0b223b0f44d81691a644e530456a4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ecb4c5d5e67e538c8eeeaf955c05479df2b54034853ff4cf333948bfc4a40b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbb6c5f50ab9252d88992c3312eb6126947afc810fc2a4cb4f2c5198775a65c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d541de32473c0627b0ca7ef61585044d0d9fff9eb29c2fb4c9ec9c7150e1b18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6d5b5fdc8beb9de2b929bad8fe9072ba5d7c15a406f24ace2a3c69d18dabe4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8389e64f822a9319ec868c1d9b9b8bfa83a140269868bca2a02bef9066904b8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebb9e424758617811096742f191461f4022315cdb0148949225fde5514b0677d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab3ba2577832b49d7b5958e2548192a55c3505252ffb8d07e180ee5ca549d44e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01e4712a0494915d0eb58e0495c9ff8e493098179b4764f8ffda98493aeaeda4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63767ec38ee9995167c1aa4db4d16bb7c6703788f0b1dbaaff85c74a9aa52cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f01e564420711e8056ce9efe2546f4627f8ce63c822ae74c363c5eb4a79f8255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7118a6c8d938164268a942088573909ec2179499194f69519002ff1efab3303`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6102a6e6629387c2f06cbae03e1fd74ef2307d04879299ee4ad4800fa35691bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2dd40f341c943a14fc2daedb284597dffefa2a4b2dd9df5fb86b18daeb0d970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be30bfdd984f3d9095687afa95bec2eb72d21899f5d47ad5da73b4f772008f73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `874c6e93d9713df73ec5b1eb9436fd9cc80a3c1a1a5479d116a68645a1f49316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6758c531391e9da018fcdb5a1114b1cab0fb39769dbd269e497f7c44fd2c090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `343a854b9d5ac18e03e30c94b6b8d59b5a62d6e224d6c24974ece77bd9ded4f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a6ee1eac164d66f2fb6c67eafa21ffc70cc3c799b8da17376938f6e5904c9f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `152c8c39c34c26ac891f9a6c972cba5ebe9d746c228cc87fea2014b2a553c925`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c815a59c492558be5f2f93d4433ffb4db33fabcfdef14d28310b905549b8b770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `792ec557459714f4c82f3a071afee0d79f84de28f6f906c4eb72802b82d022ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f8062f5259f8bee650764a13080a0c2849ebecca235cfa6d6a721c74b26d3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c514253a38ca35cb718f4877320e1fc4d522d1bf2ace173611a397f21395a0f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `048511740500629dfd3bc6e35bb71c39a641d76f0b28ce679e5fa1283308cf84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9687fcb49b4a00c67fc91efc06b508b6cf15fc2a9890771b4914bef08c4dbd04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d57af6be090f8af689595a5dc7add5d4a36259ef01d77196b1aff44dffa968c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37c4d6ec40cbb250d518203e6205075254b7de23a2b6d61e660fb4b4314679f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f14920d1e60d61757a17c3a70df53688f234a08d5ef53ffeac113b9a0915ede`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ff9632eb60e17356ef8704fa4fdf4acab69d11b9a5c64567ee162ec9e78a7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c722c97f92cb534015ad2296e00a20c1ecc44f7068dc379859720052514b3e8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a92594d9300334f9c11ae7371af70df7724c13bca9daa0cab2a315d96e12c6a5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c4f8ebbcd4c2e10aa360e9fcf83b12e6f9ba99c6aa42597d323017dbbe575b8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2454c32a521cc324dae08a837932734b054e7ea686cf5d49b5ea8bf2491426b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1604a9c12303c5588a8f9966424b7acb249f46eaf75812cdb26f14c6e4686f66`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `134c555ce9824326feeb4e15d969857799171fc17520322f3d4ac965c614a6ba`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `861b1140f82318fec4ee3fc5e602296155d2314b569db058dbf8d35c77047cbf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97454bfdc92b336520a62f82c419577d76c8e5764ef4f03038810c8e6c005463`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `715d1fb906b3e9baf6f1b394be3b7e2d3d01d46d7b27b5450a8b48b71ed4c16c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5465a5546cfe1c36da3a2f4812f9482dfc2392ad80b53900611934d51b26d13`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `503891daf1fe614ed12e6b7bb04d97442cabffd38070d8649feac772faf9d0ed`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40c588548406a5cd8c7f62fd5a3a4c1d619dee901daf801479ceb0ef0d4685ce`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f5d9e47e19484dacd45e0856bc6622a90c149b6daa985e1e61c33c303f08563b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `920d86eb86befd9cf76e02a1ae032eb01e7803f87ad7e83df618e5f8aebc8a68`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c9734e0f759d28f862add8bcab580adf4d45d4a045becbb0702caaf625d70530`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c40ca02fd4b4f6d06e259cde6847f2d434cc54a9f320f4644ae2c4146cf5865d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03b21bac3a13a7f23db45e3bc7e33918b693bba0c3b728843685fb6071811133`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `446e14a0a9408b03558d1bcc9c7afe3c70374f97cb50232b5567cc6070b74668`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2dfa639c6aba4427da3ee9b03fc0de37919399e657322e8b98b95a1b4d3b1d65`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60ac12d96736568147bfc1769f9ea5ae6a4e73d7ac0b729489f1062a7210855f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79e70a4be912b7e705a7357f65f26c3982a05db105f9b0481acd9353f7f29e1c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f70fc6b4be581f268606aa153283e2d55bd9d3cbf94b653c6ea711c16707e33`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77f1cb141d87d7b2c560ac5131d7b1adba0acaed2e3837f3d261024e1a20afa0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a344fd95f61dbb1468017641fe8321b0f3f2b3cd9a94e27a8faeac0719d4d3f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e6a58612626389021aba324a908a05f0c688322c0311e9e3fe0ec2b6916b656`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `514d7c00e9b304344c0b59d9d9bc6154f4560ee36bd3852bfd353fca979e7e0c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8be8866447195f8e1579488ca07e912f2fc9f056736201fd195d4eb6f12fdc80`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ec2478be443ac0024911edb3b8d211f7776cbf22df238f850cc997eb8e3cd15`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49874cde446f8948ead2ba97149276da44872b4288b2affc497ee97f3b91897e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6af7cb2d091afcd1e7e49a25abc50bcca090f03199eec720cf76a9d050c70cbc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0656037efcbf625679137afe53a4b13e5d014f0a62d5dd78cd60b2da98a49dc4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3f49cfc7ac38c231234f9d0739ed78aaf837590d3d076055febbedea69ae2c0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2b5ef204329d06c85790fd7bfafa54d2b7e6f1e0a70056b347701e1753482a0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7f46691838ce84868866ef4d15a8276cbfdd2b68474c1be862909d75d1981bb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3e74318f252fba026a15e578e913a5ccb3c26ac79b94d691e61f56785a25bbf9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d23d1ac61f6954bdf72043d2deb678d0e1f040c207875ef723b5567b458db14c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b656f3bd71f9f3ab45776a4e8516f87991642663a87d88e156aa9633f7477875`.

I checked Go 1.27.0's fallback in `src/math/bits/bits.go` against the Lean model and symbolic bit-position theorem. The fallback exchanges 1-, 2-, and 4-bit groups under alternating masks, reversing each byte before it exchanges the bytes. Each input bit moves to the mirrored position in the full word. This evidence covers returned words.

I ran `go run difftest/math/bits/reverse32/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles agreed with the reference on 130 boundaries and 20,000 sampled words per seed 17, 2718, and 65537. The compiler flags disable intrinsic lowering in both the driver and the library package.

I ran the shared `go run coverage/packages/math/bits/controls/Reversal/main.go` control in both profiles. This entry point passed every one-bit input. A mutant reversing byte order alone disagreed in all 32 fixtures.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
