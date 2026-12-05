# Independent review of `math/bits.Sub`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The registered equation reconstructs the unsigned difference from the result word and borrow. The proof and comparison restrict the input flag to zero or one, as required by Go.

Evidence SHA-256: `c97a66514f147111c523b2063544f43c0e327f8e41f2cddd86ab8628594cd9b7`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean) · [Comparison](../../../../difftest/math/bits/sub/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `05e31bed298e74274eed1a92fd7c81949e29a0252f33574dec259ab089dbe786`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `fae16aa4d6023a5e268b211aa07048214bb9e687cfa8e54603f139b46657df45`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `056124ef4050de12f481bb15133b4234b8777679abe249c21a00c0f26df6e7f0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `312f1bbe7991fed613969cf8856199997244f53f10783135b4a56d2a9336d3d4`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `03632be9f5a2e63103bb49bed7c8977c457233f36f846c18912a9a338c9b7359`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `612079755296efc13f57e88ddfc32493b9775a2e29476c11cabf25a1ebfee6d9`.

## Independent review, 2026-11-28

The driver enforces 64-bit uint and calls the Go wrapper, which dispatches to Sub64 on that profile. Lean likewise delegates to its 64-bit model. The claim covers the returned difference and borrow flag. The Lean Boolean matches Go's required zero-or-one borrow. The reconstruction theorem specifies both results, which the independent big-integer oracle computes from sign and modular reduction.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 288 boundary cases and 60,000 seeded cases, with 20,000 each from seeds 17, 2718 and 65537. Go passed all eight controls. Omitting the input borrow failed four, and wrapping the subtrahend before testing borrow failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `dcb51b7b1535c855f05775034509afb56e4b1769d7f0b794995d7ef984da05b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `625e30a4fd343fef3a9923ad245dfdee753d96eed1b0fe6f779d6d2f267dbdda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d57adece6fc6fbbdb40c5c6f7c8a46b22952a5a576379449cefdb5b16ad3f70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `703c28bfd3006cf71a6f4924ae129582d95764bc77770ce02af13b57753ad8d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `797940a5d79d9ce347fd889692f98ae6c2cab5c99b55b15772277572cdce04d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f92189a236973d84ad203c7ab050fc9a39a99da57035c6d487f2d84858197203`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d18a1aac6e7fce50a2619ee177dea0c3e4cd9f6ffc68a62eb7d8b169ea8354a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53ba5e20e907833fe391c55f57d4b9bc922baa56f2974ea8fcec64aa8d96d5dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d791ed5977440b443959ccf417e0b669fcf166a9e76f23d6657b61dcc03cd1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50ee15c43d36960b54b66e9b0cace6d26cc6f16631a354d52c9eae58140affdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2607ec9e307ab39755d997190e4a1f37309c390bb2256010061cbded02a5ecc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62334733c175d751501dccc0d93a5c597d9ed687657308fc7f7db3f244eb7007`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57e38c0be76d4fd0f522ec857baf2d3f1e08f1997f5001ca49b3c145cd5a9d97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a13d4b385ddf6bae615d3fa651c7d21c386a81ada449b98c656a69ab7729e913`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb93eb15d6e5b254a3e21c57501c965f2bef450657fe6645a488ed96afcdbc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9485ca373f0074018151d394f3a9bcaa3563b46be6efbb38ee0df9ad62bfda13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73f10c9fa4e207f64fbcf2bd049f798ffb66cf78abe108c5778c6f88ca521978`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d4c349320ae983ae235d2262f0ff5e989f1d332baf9387f673fb5037286437f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff446add845384795b0760b0773f39e87e857e14fa9af4f048b36c8d2e8cfb24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5e15bfa7f0892ae6c1afda3a6e39cc15f12ce561ab355de036afa775a450aa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d75523d5dd3f994ddd27310f19cd61182a4c0d69164dc95dc89300cdfee971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6fe460d5dfb12cf2c079850c2f20ebe668076b635d18f336eb77d4f8456051a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59254be020dda39c2008c376a552f41788a2bf9a52feb732b8c0239a96f2d223`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a6153d5cff5f1657596a2da3166f64f59b9e0320d27dbd0b53d9db51604cbce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45ea5fbccfe857ed4729301ffb3fd141e06e9bb8aac03943f2f683f9ae6c06ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f7332ec0e2a50306164ba6482508ae7977b2cb9652fe56d3bceee2a0fe6a340`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12ef4f4d1cfbac9b75cad609d4165fba94602813e07443dddc59e1dc7871320a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7675c3cbfa540cc394eb069000f9ac0d195150646f76ce56324f93b112303fe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24a47a7b365bdbc1b6fad7d8ca0554467452ec55ef1354b107e3656797a4f604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `990c8dcd7704b94ae3c79e81cb47b546373310fb8fc051cd00640dbed1e806e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c7cfd02085e0b93dfd24c8e7a3938eb04fa7b8278abac105a1d4809d3a186f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94fe92d0cc9af7d06c5591ae2f6e1924a38a6ebaf738cd6941ea89e2a0fd6fb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bf0b8951933179219f78a0c9748e483ad6e22d5b95242dd5d5445daf38f65e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d0bbd2b5d7155b7e15dc6337010509e8938e0f714408f37aae12d5ec31da3ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c8ad03a7cb0bb8f0cbcbd4626b6d594ea5d9104f2db9736eec5c3738bbdeb74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d75eb521553bc8357a0a21ddcf279056b23d2e67323248128788493c515ce90e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `688dad25bde64464ac189ddd3983d71e5168c81784e738634cde8fd14253cc26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28f67f9770c6d148eb50b2764611fd0d2bc6907435e696f97ff3fdafa5da4848`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46c523b972d62ec982584046a32c0b43f1233dd339ea91d05f49e22d1863588e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d446ecfb9c0fa6401e8fc1329b443dc2c962fbe96761a82a1758ed6aee5c630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fc70def427c53fc91e5078c54f06c917f8b18594278307dc6eb8ea56753a29f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bfe954465598ac32c590884c862cb2497fc3c4432c7360eb34cc85379b4990e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddfb2a8e92ce36b0e7c6c46b48babe38b8cff4f2a9f1f75a5004821cb24316af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f8e00f40f47ca322fa8df28b8bc87ae7d231ee8e78d55cb283e6e2b497b1369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e37ceef197fce00193026f70eb1bd648028c0c6a11951a36b063162c1001cfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b9f08b226220276227e8103236dd47b89d3eb0670ca69f5259240785fbd60f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5155b437a595d56970483fc19108a038e44a8ed789319d93cecd4b0a53c842a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e99d6a898ed29c86462e2b720e612e85bd39cf27acd8aca53653e928f5a7e80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d773d3f7b2364be43c442f0100659296917138d874d1d79d525c97f5d46ecc27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64b4a6a8bbdff35a664793a4d35fb7411e156b692ee90472186ad77b241dac79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2316dfd85c338252b1315075ab39ed22f35917adc634de10c849bf7ae2e75e2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5beebf3057eb26f0cfcf1e9b6c626baa6c27ec3be43233bf81012c95d8bac29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ab9fa042d31fb7d45b59db5cefae27b77e4c357ed3b7fb76f26ecac88614b15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e035d48da13f2bb3e8cabf22cf36c4c5dadae1ceec9abde3f3ab79414cd4ac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b4b3134eaaf8d9ce8ab1462100dfb1f93e44e4a8f69a3deaf2b57cbe29c9706`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a149a1503421da60e809d2f877798db97d48a3990cad8905322959311d07c691`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ee2e050a23c26b22d9ebdbe65d8f79055e714b7e8fcf2589805df2beed3fc66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98577e8f56a63a42994734b673e2bf23004b1040b139be50afaa9b25c2964ef2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d4e37ca7cfc56f711b153a3b631413d7a764dcf279a1086d575bb22111a9e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17c7bf40e01abbd798721cf893f003623ec42daaafc064187b733ea6e42976ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67d673348f15da208dc8543770c950c50af44ece78b9cbd935efe51aee8189fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b41efd9ed546e7fa9c66269c8a363676eb9991826e6037ba3ae497135fb1888`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80d39122a355e632201f0b0b90190088855ed1f393f6ba430f41f25a9edc2e2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a4114df1aea40398e390159c9c5b960c02b4de4698e30f1cc7e22ddb217b199`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8408c3878ae2f2559f6e87fce508016428b61a75989d2b765f8d784c064ed079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d78515dbb15f4c20e2a7ef7021d4d2cf209b32a34d4bd52dc591cb831e9b2f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b1c2fd79abf565629e8e8872e7d76a0edbf5689b364d56daf2db5fec7a33851`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `170fd0c1536f1f64ba40c000690758c67bbd189edf090a9bb8760b088d5ec812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2e50c39e4be94ea5233ed7687af2a1641b2ff9100555aa553c37f6916157b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8c17a55ac930d4553fb55a830106e1884b568f6869df4986934459bc98c3856`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e8df59647dc96635dad0c76ad60e9128524ce783541c465f9aecd483f38774e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71612739bbc9a8f80d8ac0e007c71a0f604a6dc4468a8e3f210af31031f7b60d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2825a2823763a0d62816c685119c432dfcc5802f919c210af253ecacee0bc478`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b849521edf637f867c526c3f6876a50b03e1d608c9c8327b03048ad0a3dee506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fd9e43f6da6c50d626dbcc19eb5cdf2e4b4d13bc5cc0b8c9bd90c9996454b20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6280c02e1bb258982c6d634602b1487f1c20ec95b804fb218fddd5abc25c7578`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `432747cadae5d231f882bc0937a4a3bc48853925cc4ec36963ef885be1cbf702`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `600860a99ac5c1c4d70b596dd52b8623882ebf2df3819039553158c722f36b29`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93b9e8460ac75698828efc3d5448ff292153c8f7e9324e64d0b115dfb14602a9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `145b1e7eabb8c38f27ec13c88a11c48da2b08ca124491dbec52e1922f99a9fba`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3742db02954e06e449ac2ceae9963a66900fbe27c7131f00e5f5c2afc57aeab3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6a4367258c9feca1b21c7b333ba2219ef3c71c4bf650eb18c0ebe1f97fc9936`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf6dafc36382e6d960576798007e15c372bde89ea5e04628b0d10ba93916bbee`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0b53e2cb9a6e91facfb5a456bacdf4dcc976f9f7e2f66e759e5f2c8cdd5f373`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c9d380b572c4200878f3b9a98caf0ab5d50ef5527348bd3b501428fd2e0164cf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f438360f66922cd15485739af76346254dbf6fd0fd67e7a48f19b888a339d877`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1cf9a60610f4cbc305f26e136f6dd69a94aa4dfaec7971044e6f9afac84daa4f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19042bbb3c743330858284937d4cc3b1b6ff72d4d2a20fd464b7adee69026cbd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `508c2e6509687cfb4e17fc2238d159ea4a6fc0a02f6531084d92e841a89a2fac`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8725ba267e32e5585bd03fd529a9f4741008e89c908934dd4e4d495dbffb9243`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7709e64b1e2e5e4f7307d2296e384288a5f7d5bfafb742a3c2d0a8994768019e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc455f593890d6435e1c39b3f86ffbb023ab125b207de4fdaf5a8340f9968ece`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83f283c8a6875f0057a96b20a8754268ccb15e9607c8a4324e3bb744e8b6c2b4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c52ffdf58743d9186da047acb0024ebbc402f63d7309907d89f8971294fc58c2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93879aa11c7e341fb7caa56e90b20c950fd75f5695ec3327f8b80d9eaa39e4af`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae5f62ebef6e2a2dee853e675b63aaa0401170604c1cd5359ebb47340240547e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8786d71b8705027a5a35060477bfee76b464ae2beb6efefcf650ecd913683f6c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87026a628ca8271ef83d6dd6c88ac06feabbb733467fda675ffc81eab513c14c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62c6234ed6ec2fdb0cd32d7a857172b2b58d749a8137521fb4aac6e296529b06`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5aad62f2770e02f5e790417af97feca01dc118cd5c6eb8ab8ebeefe335770468`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19ffcbb2f93a31a313afb7114a8727545c6308a3cf9c72b3689e79cc8e146e0b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b128b252b5ad82cb59b45ac3a2ba6c1eb30cfc25998eaf869f85ca62aea7464d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fca7358903ea61612cedae4f0d0b41a3780b3360901e9a214930b30db95b087`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `deabf03fee77be2aa3b946fd3cf42be28cb04228e9fb4c1330c0b05635864726`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `611b0ce61e00aaad7789ba8b86f8a1593ad06bddb96539839fcc89197363dcf3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41140b1ce0f154833147220e40ba36ba2fbdd4b4c58edfb1a8945e1317d8278b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb10ec5431cd8242e4c6ba31030070eca184335394bd109952121dc2dccf6137`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f570409ecae5006c36b094406c6d727ad97953e35e094d30c7d2b1d34164e73`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd6098830dd6d6c7c92003b1d09b270293fabf05d7074837d9659c8f67d211cf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ca6f4a18beb7c2d3ee74c2942b76ab3bd7cfb42dd47b26210db15303c2c7b0c0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `617ec0c6efde613c5a64a1d92e93de3d96428b8613cc54843df601a6b8b5044b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `032cbf8d279f1e389af8f0b2f45db60b45ff702d7460e14039eea744c14fc90b`.

The native wrapper delegates to Sub64 on the covered 64-bit uint branch. The 32-bit uint branch is outside this claim. Lean proves that the low word minus the radix multiplied by the output borrow equals the exact difference, including the input borrow. The low word lies below the radix and the output flag is Boolean, so the equation determines both outputs. The input borrow is restricted to 0 or 1 by Go's contract. Timing is outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L397-L409) · [Lean model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean)

Go 1.27.0 and Lean agreed in both the default and intrinsic-disabled profiles on darwin/arm64. Each profile covered 288 boundary tuples and 60,000 samples using seeds 17, 2718, and 65537. The independent Go arbitrary-precision oracle computed the exact arithmetic result and checked both returned values. [Differential comparison](../../../../difftest/math/bits/sub/check.go)

Go passed eight independent fixtures per profile. Dropping borrow-in failed four fixtures per profile. Wrapping the subtrahend before testing borrow failed two. [Reviewer control](controls/AddSub/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/AddSub/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/AddSub/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
