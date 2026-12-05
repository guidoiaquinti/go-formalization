# Independent review of `math/bits.OnesCount32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes population. The Go comparison uses per-bit accumulation as the reference for the source lookup-table or parallel mask path.

Evidence SHA-256: `9eb1404b6595ffec1d7a0a3b1d613b88ce65769eb96be2d16a354df2aeef0ea8`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Population.lean) · [Comparison](../../../../difftest/math/bits/onescount32/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `75d32235db3d18e7d06447bdcce76d54b98f5a11e35fc0db0bc6bc7a8d7b7b4e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a067fb8c416187d908db555650f2b6f9150e674585b7b65b4a6cf240826640bc`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `664229c3b685855b4e174c6c8ae794696e84f9b538fd64228d4dab3f40331aae`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `64dc7ec64f3774f006bcdd8d0f36709c3791fcb22f25e39291b8b58a0952dbcb`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `c6408ad0735b83de90d4ef779bce7f6462dc5732ec25b5f671df552e1c608a54`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `361011b3dd4cfcfb0752f1e6c0db9dea362f77a6baaf403496ecf8738860e685`.

## Independent review, 2026-11-28

The Go expression adds four table entries from the four disjoint bytes. Lean groups the same lookups into two half-word sums. No table sum can overflow because the total is at most 32. The theorem counts the set positions across all 32 bits and the Go oracle inspects each of those bits.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. In each of default lowering and source fallback, Go and Lean agreed with the oracle on 130 boundary inputs and 60,000 seeded inputs (20,000 each with seeds 17, 2718 and 65537). The independent control found zero failures in six cases for Go. Discarding the high half failed four cases, and counting nonzero bytes failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `4e26781ecd538090215bdced8a07ac6b2e13e954675ed0e6bc01fbd30ceac2ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aa263a94da6652fe4e8a1c73aba71311e3f1bae7e4ff0c72d60cd33c248b23b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e02f0528880fdd164628f781d8b96eb858e59e1046cb1a5f58ef3a632f851265`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7021984e0755f5be091a6f4cc50f83421317dcfb84c7c044ae7976ff6bf6255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1e3a8658964f9a1321cffb4cf4fb83c32139f85d2e609998a097cfe4592fc3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c4b949165bb137ac7f3695b83c6d3d20ea6729cbeaabb014087aa63d774828a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbfd91f519c48c4c0985d4dcef55734d5f03ac82ed0ee3d833fa61ce9efb203b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72c030ead04a1b8fdd900afae79cdef825d5daa887b1bdba0f2d7cbbcc23984a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b41a430ce14d1d5293183a614c1f775e3d48ee4dd5d4620fb0ea5e6a337016bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1da36bf64f11f8e2b7df0473591c2e48780cc1820f7f99bb946c7029e3141e04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dfe2565555928f0097c01bdc74902ce0273f549d71cf99985a973fe29649e82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47b5e10e68628398efb0a6e6c67a957352415e5780d3da3721cc1e4c3819c8e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `833f9265728c38792205dbd38fbca97bda222fd93618cabd3c395c2d77995d33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed6fda1086d1dc5dc181a564dec95e50a6d5aabac8bd366e6f24647310d55028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33129bb8d944c06ec3ecd9d5a253fe0b2567dab762059d518fd626d9303b9ceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95d09f289a053f40a3400c8c3d081b8abd9260c514f2e0291f8d9a360a7c9a05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e689ed0a7003c72e01d6b797599b47e17c14bb84c5ae7db2aba4ed4035a71bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55e9d46d90bbd5605390658c711601467cbf287ea3de5973c4d9f7024d471a94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a13b779bd2fcd366f6f1ac91ff41af8b2b9daa452c40167c86394dd2beed30de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0c0d1f28d31d8785c5a8567057bcaf8ef042f5c2d2e3d03205c8947ecdc7fd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6933f59fdd3333367104765a7c9a3eb0e94e48a67b97a50d2724e6642de7dced`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f70e3f9cbe5876f27e0df83293e465b378b4153d188a76c68e45fc68650ba02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2b902cb0d3376b0c427cf22be015fd9fc6d1d2f67ff7687104a18c598890e6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5170c1b1df0bfc335477961a6db0a03cb7e7fb7f3bfb427cce94396172dc7da2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f61aa2db1db38009b401ed4117501fb305662fe0a696ad36f793ae2c23fcb7aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ca0d5440d61149342675c8b97798d8e85bf5da8855850a4081afed85103c744`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a635fa4c9dca60b35d819848cc5813853ebe845f6106bc858d6993a6dc90a8e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a96f90339dd173b11aa442f9064ac0b8171efd6eccc24cb6fbce3d1b5c40df87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8eef00e02c56098bb5c9e0de23f4b093822210963afe552720d9ed016c84961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b888c239961db959936449004ba6c123470d44bc7a21d00550307ff16e13657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc022747ab305df7d9afa13e8affecaf94ca590ae8f5128eda9e028b247f7803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8714f934d3bf494f12e3d1bf27488901954db1b862df32c868bb2ba0b4b0d46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c372e40f217c6ffb3ad87516a59c4b3248f075b5af29adb85cd2e999c005c418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9462ff5cfca2e861e02af5220cb159ba389d05d78dde6758ff96f1f9778ec404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cbcbca3a82e13189074e9b051ce7b08ca8b2873c3c26e8bf5c8caa22585097d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `816b43632727b8ae9c0d74aca57b3f3c47c90011fc9cd31d9573029b6fc2ace9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb6f021d4c604c747cd01be0568f3217be393a1e3e212f945a362843f403a737`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52eb21ea8abb2c58e64c1f8c99fff3e8d23ba80f9ab9e589828ac7ff2dd5b60b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bbdf09b6e56de4b93c820da636465cfe5c74ead1efdcc627c2c203ddc2cf45c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca2a5ce9545b6393f6d1c1ddc7573078df3d396e00319c7edcf5e25b63e20fbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5975ccb5b8b6064c5bd070b40cc21ac1af6f75e64c65340c7351ffd5222c24f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a15164ec4670833820f20911c4e8900164fb1f65cc4af0684eca5afcccb02e62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5ddbbb6b1010acd4c4cc42de8cdf0b4bbe5430b9e5454db97f4df29f7992d33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81deac47edd31d275bfd1222f8bacc9f0d514005521c53a4f4ee453f735b0e86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6240ecaaeb9812748a6c6d2491ce64b2fa449f1d6bcaa49f0fa3c5e5cba93e1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b1179e31d93aaa7071d871ae2c54898c98be627342c7821cf316dd910f67883`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0167e35727f0780c893563ec89c26fb8d0d51136775b737532062bce498e3460`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a4b9b5218d8379bc3dad4ef7754aabbc9904442fffa66d0fa81a9e0f1cecbd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73066672d22eeb4de7dcc768d902b55216b4e5e631b9b73112f32629111443f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f1d715a9e571eda3bed8d89dbe074d6ab135f68c20b7dd7e4eaa8f74088f6d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbf59587c8b7698ff0b42ef5488ca0f9ee12d714609044252f6c2a47f2c4ced8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04a33507c354a2a65d172cbda82d55773673314aef89c91b3deb9d7ef9389d0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1fa78860193562588a49da03cd3b4df9502bfcbf9034c0a6cfe527aba420d6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f288eb69cb425f76ada1dd28a890dff0a048d59e6adde511a6c7ee423bd692ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c067f68c317301d6d95c221be6439989140afb66a06e9dec0d6b82a84488fa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e02b62c5ba550b8d0f3802f3f412d8d8940bba9c5ad63c48a2d30f6627fdf8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bb4f395006e9f61107b32a16be3a3c48b38b47d4f68c7a082a4f5468fc2f366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35c7469ddc7bb217e0d1c747c17ea1d32fc3566c69ab53fda0c5c6f346177474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fc3eff839982edd067ca8372da2dd073c0340a6f85c135a70423ffdd6c62124`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e81d39c21fb1b48b2aaff2ab720246978889defdbd21d5413355949436e6ab80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b126cf0cc9cb1a6bdcc0ce36fe117bf68c0b0b6486eebff24d837e2088c7f0b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2908c364e1bdbd870ae334a3e65d4dbb888af086128d9fddfdcf34b67e7f3cd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d69b03f02846cd776d91b4c4c1c4d1374548be2dfa1052d30f3525a68a138b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cffd17d4a750651f92a3b8c3ba81749aab24f61612f33a42543b1f5b34f3c8be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9499db5648d346bac0293469c11aa8d70895f1310a2743ccdb20c7e2bfcbb66b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56a96602bbb5e992c8812e9fd8fbe50bb09371c4b252fb7c62f2cd66b95fe934`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87bf52661a56fcbd09dcc1139a01bc019706423b1711f1b70b2105b7cfdca298`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68845aa86bf3995b6891fbb76ab57af1adf1fb32cd3120a22d5d00ed992fbca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e3698692a7e52b6d430d797bf0667f3a10c001e2294d9956933694ad67f1d2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1743d2531f5039ae46dd86612a412408ad29f85b3faf12160a572d9d5f4b3fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99ab85c97bbb2baca56962209a66cec80a2466e652173b65b94b756d65b19685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `291ef58c5d1272661c7c54fe9d1d48c2d40fb9c8f4a9cc00be9e6fbfda91fef5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80dd37081d5e3b1456709bece8af7e8fbfb361254dd44c93d371cc7faafb4867`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6e8af611475b2ffcd9d76f4f51a1e565ab6fc923585b9e8e9d0174dafcfba76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c84f28fdbdd70ffaff2b7150216d5d29f958606be8e3ced3720284add4f11f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56b605b506de92e93419cba69cae9d63f326c957611c4087e4162a5cbaaa718c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20b21ccac8849b5d1764305e2d6a64500d5f738a78bb070ff828bc3dfa69f606`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fc3bd99423a92af725768ed07f4e1435467369183cb70afff72e89683a2e2e0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `363a4565ed263f8c081283fa52a0fff78a180a11ab8164ef601869fe4e3d4d26`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9603e9b86a6ed589210fc937056058edd75fadc6ff7cee9084cd1fa4ac20450`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d25f4b57ee208a2221598ade7f35a798584672532a9b8e4ff3f358dadcd484b5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b1e33d19f1144b054dc05ef7e8ddb860ee0111a4febcaf4be917c326330bf6e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1dee7e9b3e331fd887e3909edeadcea0659d406e72beac6bbae171431d035d8f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f26e71bee4cfd595d1e1d49d550726c25598a7cbde17afaf30e0339cb91f4144`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94bb460079e615b2e7bddca9c87a9efe4a2f11bf6e185478dc50b5f598343430`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0588c9b9e0b0b5141cb9fc4cd2903a5557415f9c556a3fe302c50c6720961ef5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e46a0041d0f8d3805b30b6c336c06cc0d8047b6ebd7940685d369d7a9573074e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ebe77fdae0ddebae29eca45143814d45f2421a8f61e7b63d81a35a0e062bd5c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3da74324f86a654a63d75770d42808967d143ba6320e9b66d89b1494c89e75ac`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a97cb35a1f717e5adf534b119156c3947d79e1eea36ed920071c252d8d6ae27b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9716a290a960f350f2d415725ea0165ff93a3eea5e05aa8fae822fbb8432072`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `668d978a215d743a85994b441ef974912b0dc5b4b1783842b6f4916b907d3515`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06215a0d7ad7acd466f1322bbbc817ecd57e18b90a67557783a091e0aa5580e5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `050bea1d693904fab72d182290fe48bb8e0179c090247bf4c1859d952952ac5e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37e70e3a7c5922df212fc32e7e28b30a7e9ef3d74536dfd29ed913fdbdacb2c9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c1366dfc33b28530ace3f8dc48717c2f2eb82d0697cd885289dd4d0bdf874fa`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47d1873602c0c446e0859f7e57a573ea4862cdf1e4cc9c498f8751896cb0f5c9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30d1625eae8d7fdee1a49612e33cd7ca7a0e60d2841e40452af7a6c890586bbf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `608fc1f2e14c1f73afde92f9a1312ba1e2b052a607c466aa4fbdc77e41c1f449`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `158d0453b2fe4058e291cb5cd12565e671aaff4b5cebcb832a6ebdaea3f64ea8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e69182a79778ff2a9b342da46e78ec78241a5ba43a82d9766e8519a3d9d93c2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4804a06975e1231600763f99f492ae9b9cb2c9fe1d689116490568700af94bc7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d300860c57c0bb1de03c0f83577d4119bd5268282df443dd8b85836aa3baf087`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `442db9bad60afb409e2cbdc31c03fac9f2e9ce0916f6352b6d338ad3eb692bfd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63f108785f16e911e5a6a2e72cc8911990bcb443d0c84280d53c933e94e3946b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8ccc01f3077ba8ed79eaeed7c9ee798152932ef09aeca1c1bcf2baaf2330278`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4079abc0ab3ece66bd1026de769dd505e60e6adcb924110344ca1eb991a93a51`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bb6c9cad0f8197e951b4c3f15552f5f8820b380958f140779c9b2ab1086e2fa`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d7aa8b1a518676e42196739b51a0b25776542367392f688f81d8158004f3898`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ffa4290aca363e57c5dd05b047f3ac011e52ceb1debeab58e74cd8dc54ab0080`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `334ec7e73285d1f3742fe8482f1a1b45fae03b50c350e3092226df27b6f6448a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bb3148dce6c857430216718d33be76463e49526dadc26fe3f91b167017b2be7c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cef9fbb253144705a6d6bec0c28e7a734d1f60dd2f73f5ada5dfd94f9edd4cbd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3407192416e45a7338c11fcc7a30e01fa3a2d6cd637832e6a566c38bdf37ddd3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `33ce4cb73cd9ac11c694c05649f628d83380a4dddbf9feda144a512452f84f97`.

The pinned function adds four generated byte-table populations. The Lean model groups the same four counts into two disjoint half-word sums. The kernel theorem counts the set bit positions. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L116-L165) · [Lean model](../../../../lean/GoLean/Math/Bits/Population.lean)

Go 1.27.0 and Lean agreed on 130 boundary cases and 60,000 samples in both the normal and intrinsics-disabled profiles on darwin/arm64. The sampled comparisons use seeds 17, 2718, and 65537. The second profile disables intrinsics in the driver and math/bits. [Go comparison](../../../../difftest/math/bits/onescount32/check.go)

The shared independent control passed all six fixtures for this entry point in both profiles. Counting only the low half failed four fixtures, and counting nonzero bytes instead of set bits failed two. Run `go run coverage/packages/math/bits/controls/Population/main.go`. [Reviewer control](controls/Population/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
