# Independent review of `math/bits.Add`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The registered equation reconstructs the widened unsigned sum from the result word and carry. The proof and comparison restrict the input flag to zero or one, as required by Go.

Evidence SHA-256: `b18bb63abe098d66f969cef57a4096779dab80bc9e87e15426c6b6d33954482d`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean) · [Comparison](../../../../difftest/math/bits/add/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `00bc81185fc9728c3ce5fb7534ff09df4d33a814fbbb63d65628c86d2acb197e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `67eff531b37499e0df7ea019c661d90d18a12339ccccb06d856818c7562e1817`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `01727ec8632cb73790f05c34924ed62ca5e3b9518c4dcd905f7dad6fe0fd42f8`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c0aaa51070bba0aceadbda4a74faa94d279163bc4f9f0d1f44a117f9f4134fc8`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `e21d21bfa185ac9501ca0b6a163054ec2ec89910f3d13b78b862c508ad221245`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `ee8c5051e239ff5b5a148d28e73b112a08904b35db64247af69b6919f515960e`.

## Independent review, 2026-11-28

The driver enforces 64-bit uint and calls the Go wrapper, which dispatches to Add64 on that profile. Lean likewise delegates to its 64-bit model. The claim covers the returned sum and carry flag. The Lean Boolean matches Go's required zero-or-one carry. The theorem reconstructs the exact sum, and the independent big-integer oracle compares both unique radix components.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 288 boundary cases and 60,000 seeded cases, with 20,000 each from seeds 17, 2718 and 65537. Go passed all eight controls. Omitting the input carry failed three, and using only both high bits for carry-out failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `8aab732d462bd6586bc6246446d41cd9b61c11823e2485955cf87130a761fcfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b82a99a1921d7adf5da3e4dcfa815d9e6cf8f0e065781005906f5bc69d62feed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c34480cadf953cade925bb0b7ee2f4817946788f757d7d917de368c0d1ee181e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7666abae511930bb5f53e5e1fac64554da34bab7aa2ddbdf56914af53345fe43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63fd765e2ebd6bbc966d77ef8ebc4ae46dd12d1bb5a3a430c8f69dde84f8c898`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `771e4af18a252b2df9f1a9220cb05b3c7a684c24be44ab4fca307ea5f9269b41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13ac5e91f520ab7c3fbf4c72654f4de7ec45e77b57c23f21187601f14b4ef112`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8015a3f4ea4b28dd56c3c2b2ec85bcca90f45d9550840056f0a6d237ea2b3e3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45ef19ddf52a09a2efecee495c1dbf2d96974b8cd3fc266cd010ac505783bd2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `464da644ab764f26959365077e50084aa0f87fcb226b48fa11ec2d8d8239abbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff87db04fb9cc017e10ad9dc089ab37973756c8fc63c85a5496f543e1c09165a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e481825495cb7a70de5df0117a100871a3d33af888d88646077214b32f53c09b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c44989c29c5e18784b9131f746d908f1a408989c0b28bf823e8d4cdb091d5f64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `101ebb29d6d141a26e3c24a4315c3a76bcda6cfcdf4b0eab2a334cc1848ccecb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `719ea20cd56de6e0c22a19af49d5fd71c44d1be1e773e01cddd1406c54ee1f19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb3d650cbafd5677df085be49abc8b5ab692e460fe104f0c05e8f9d29ae9711a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6902d8597428fc4c46e23cba338d7f4a4695c0cb95666674dca372c36276cd31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b35ee1aec72ae77eb37b8c26dbb78b3cd010678ffbf995f4b22e2ec40e5d422c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c687d574b0b13a8d07adbc9c9dc022bfec51d46a55799be5074af4aa403d959c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0057706211bea9a81221a8cc40f510e4976884232503b1f689093ac3ad6d1c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf6367193db941785c2efd1a636ba548ff4036b9f47ef1ac74ed425baddb89fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1e304552daf4dab3fa4090791dc80388b72c4b444bd8908c1234fd99610da2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd6898580c66965e9b64889e5395039cba9c467d0803c81ed57b0b327284f6f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c45180166da35c0b666b530dd88b1b5c3b41a5d438ed6336c21b9560f9afbab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b2a4b31ad1d3e71cafc618221cd966304e7d520c221b7da6c35f5f11fc3dd1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f51ba58080360ee13395fe49fc838a306f5fe1015ec9c42fb58ab02d061ff43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f8eaa8e47558d6bf688958aa6876c48cc34f1b6055f5e7563942e4bd1931829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eea322e27555fcfe756f0fcdf08d73d8b4fe994f24c6439f2de62deb965f6840`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7778345fd929c1d26094fb19a462f8018bc4f0258479f23ce0046211fed027f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f005ad2afb12f23fad293eed2082eafae34a19a9b9ede1c968f132acf4c63140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3caf55a9d7d14fb6100c2f0a61acfdfb386fdb41e957b7ff116effc0fd223b73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac49c74d560012d9836dd8a3c02be0d49db696e0c88608012dd301d72eea78a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a3666f8a39a9a4a7c3f8da93add10fe05fd07009601cae9cf597cc6efe25acd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e3398d9caa640aa7dbf0f0b355cd38a7fce5bbdca9e157d62a0501eb74a04b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47308c69c25f5d07e46d75f76e721534b5ec7d8e5ecfc9c277552883b4d74ad9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11cb03960779a6b0463170ea515dec5ab670f3bf895e4303f43e2a80f14d8c6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dae859e98dad8c91f739570465f3009e4cac4c8fe504a58a10a7fc35ef044cfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cadc93a20dce58aef5d400a0adf069b3e439daa9d33d83bd2ed01cf21befc366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca15d82f5ef924ae0a20301e27e085886cea23ce1c295a6ceec1c8513d3ba2bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f554bcf596182c8583175469f19637cc6255efb8ee33d01f1ce2ab5fb85a5b8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1be3e87a1ecafbdab27e1aeda26d581f5e7a9425992e29e12a9d3b4819c7f01d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `086fb15f81ac3f4417bc25e40032088c7c6bfb9c85c98db987273bddc816a182`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `535857b986ed84ff9657d0e5ab72d36bf0c351911a757b082e250763372c82cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `227b97c019e4f82babe8a3bbc990a1e7aa855ef96781db0951cddf68f147efe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f88337c698a637693b1ea6e90d9037859eead3190ffa2b0e8992005bc767cce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `949f2ef86c22a426cf5a8e39b0c3efa76bb99b43203aa993b068f508c530ad83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dac608770d620fda37c8ec20717dfc7ddbfb4a6d25d6c950c5d373188b0205bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ae2a63a579ee4e279b7f7a9d42571f0039b793d96f3a44c1246ea70accb8ba6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25958a1242d8c556209012a00311c5b6b0fb1047a1792853667bd0c5f7b94145`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5df20720ba2abfe5024374172db502ecf6488ecde0ee899ea753a10cf9aa2752`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ec608a41c7a6d39ea604a4791178758d9ba414cfa3e60ae167fedceb01a5715`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f89c901ef8aea6465e95670ccc59d51ac1b43d48e05ecfa7d1e22fd818ef9bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62950f2a6b81771e71293d638b84b7625dc7205dade79ec71f038cb097ad75fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce05f29d47b8d025d5dc420a114e83e968a25e9c29f4240f1a6e1eff94f9d2ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fb8eff7bb25a4386082e561bff54f68b85038ee82f3a6e3fbf820eea50a574d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbedff57536aba99139d912dbf68fadacb0621c83689c5feb4b54d8b87fa7b5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3d4a90cb5de0bfb65a5310ac42778d13ea83af220112654c49366f3495965f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf56bdeadc43030a1ecb17b812fa232fabec0a03b75cf419fd7d41debee3f476`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dac79da70fbcd014a61e4ddb9c90dca60733f824f70e34375d832db2ba88fc4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `644af62172c788fb9bafeb087f5df5033a7363039988edbf2331b7f41dff24f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e93d1f48563bac0bf26eaa04c54276524301965245381a91397412ba8573394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef0503c26c3feb8fb05bed17be79f0abfe21c6a58fb24834744e3a4480d95cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0fe63f23529c2213e2f1f241b7d03d8f8d47a98c8678bbb328e364fb6b454fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `884bf582553c4ec401ba8da44ef09991441cfe161406b98999c06d00558f6607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a98965a590c1ab9d579c8c8c1b2d4e27a2f7a1b3b6099cf8d9f07ab9d3ae217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a2a433eef58b3959d33f4c8dba3cc4b7f338181580142d475eb59cec8fad3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29676e33b4405086c4be25333e2719fc9fa0b2efc1999039f776fb3aada74472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5953a94bd364598b84133e2cdbfc4b3c6e48e4942bbf0d117c9edec4f360b66f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8670976604489bac027ee246a2a7bc44007a269e49aecc3e98e2812bd21be7d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `955b3e7e786ea16dacfc51e06eb4adb314d32ba514d07e9d09e9aa2c8df2c3c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df54058d9c87c2c8b395fa23f135922bb64e1434465452f883842d4d93564cb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48c91d7d46a556bfefee4b6fb6631a22ccd235382c35c301b7ddcebb7103c965`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `906a7e8516f23566e80d7794180f337c5afd46226359f7b40ef545e4a33ead62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb040d7ba57d0e96b6d03a83facda476dd88f31689290f4f4311f301a1fe1da9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51093ee2ff5d2ee5679e2b77e8a5d0cb01f30cf102e66b919c2de78541f66649`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66a4055509a889685ea7fdd4226efd158b1b728890ab3f6da12934743fb96e06`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a22da0a192ebf801d212fb601b697abde060bc11b776ca5abebe04f6b90978a5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe54cdd0a7dff2a8bef5f8d38d9d1dfc6db842255649768b8fdcdeb56fe0a0f7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `537d74aad63389925b473024a2f0275300ca34f73ab595760ef595932ff7a721`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53d9d575be3ec4e6f14bf9c78a38691defdb33fb970687569afdb164f0c02fed`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d1ddafe753ff2ec2dfb742db74a34af3a44b6b3a5ddab4dc222f3854e2a4682`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f05aeb3f38ac16833e00c455211bc5af6d64c76a17b9b9587cab5450fd2c11d9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `31064c6222d582dcb3fbc8ebabacb1ee1ba7225f73777c137ffe302dd0d59ee8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ddc388c3d29e5104967ccb845d9c41fdf75b91e13fe33d301790e516a0a9ab7d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d7d4f9010bdfffe5d915e975ef8ecc1edba18f4fd869fb005b72e10a4353e2d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2b04e404713db658b9105c7de66b1c48f19c9dd6633ddb1f0289131f4c13e52`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9dcffd983e8f81a4581a125323e56e135f5bacb198d54b62ac25a07b43b3bd96`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c00c7b2fc813bb6442f2a65b78b3674fff87dd8311b27d92ca8478159e452f4b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e499d09ef043fe2807b31160450d0b25131161ed1ecf34d329724ec870a650e7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19d4f6c419ca1585a65f4dc036ebe5448b0ba4e65333e78f6c9717cb25dee80b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4504f1cb80fdc3076b45f7a71ded1d1933317f3b05460d9eec37d91607740d3e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2999f32667f6b0a7904d7017d08a190f816b580a2d47216d4dd165576ef2b41d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d83a60d0f6ead94648e7b888ca6f3744a3c95114834409bf3ee959b3dff19a2d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `060217dab62982575afc8680d2ac2d1dd69361848a4ca04408ca9cad6bb404d5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79695d994cae8041503f77b9443681a0568f01b6db30bdc0d6efc7495ce6bfe3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3cdb062709704c47c0702fb473281c2512091520de1b180e5f1dbd013466f615`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aaf06dfc8497530e55693ac4603507c3d8f41e4b9f52434edee6eb437aa7a139`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e323b761dc2bb4c944826ed66ff20922b2d937015f2b9446e00e2cff1423ed12`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e6360f1a788cd8597d88c837ebdeed04039c600ff24f32a8176e24d36d99bfa`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ce42652e034a19d43aa877807313b23549f839a01af6cda237951d3298a2016`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5285a8f9804156be35bfc40c7b1cde695b9f5ae33cd64ca761a5569387b7e0ca`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcd4af1fd2e032f5631630ccad50e7ddcf5766ab8d87e616d62a9128758bfa94`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0fe6e8a83b4a90c643aec26212777e433199d957698dc15461d31d395559e53f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf24c24ff67d05de4fe1a69d8e049ecfb2dc128d7181d4197440d8cd7814af42`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `449c1e73d5e573d90f73251e14de8ec8df40b5a8b3376d70c51cf64dc8595229`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5cc0fe13edfa0746751ea3b1850036c1bb9312f618bf4d158adf02785bd39f07`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `746d80b9b7d0f948ee320d334764e38d7100dc4580f2addcfb5ba2060d98da4b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `10c5173e6a54853c08868459fa3a4e4e5d21d601c39db7241214bbabf35584e4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `216526c77515bd0d3ef858914fd454ae088f5f09d57137dd836346120b8bfe9f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e43300c25cf0e327a2953c628231f3de6e8f4c6dcb45fe3c03ffd799cd496a8e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `994781d43b16782ab483807930841e54252b525cf2a0cc56f2e24fcce64cfce2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `30c36d70154f9097eaaf8ffa77c5a997f553c3921ee601734d173f3ac5034f2c`.

The native wrapper delegates to Add64 on the covered 64-bit uint branch. The 32-bit uint branch is outside this claim. Lean proves that the low word plus the radix multiplied by the output carry equals the exact sum, including the input carry. The low word lies below the radix and the output flag is Boolean, so the equation determines both outputs. The input carry is restricted to 0 or 1 by Go's contract. Timing is outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L355-L367) · [Lean model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean)

Go 1.27.0 and Lean agreed in both the default and intrinsic-disabled profiles on darwin/arm64. Each profile covered 288 boundary tuples and 60,000 samples using seeds 17, 2718, and 65537. The independent Go arbitrary-precision oracle computed the exact arithmetic result and checked both returned values. [Differential comparison](../../../../difftest/math/bits/add/check.go)

Go passed eight independent fixtures per profile. Dropping carry-in failed three fixtures per profile. A carry computation based only on both operand high bits failed two. [Reviewer control](controls/AddSub/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/AddSub/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/AddSub/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
