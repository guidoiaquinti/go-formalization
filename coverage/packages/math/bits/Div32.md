# Independent review of `math/bits.Div32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem requires Euclidean reconstruction and a remainder smaller than the divisor. The native control distinguishes divide-by-zero precedence, high-word arithmetic and rejection of an overflowing quotient.

Evidence SHA-256: `e09d777e47e8135fd024cfe27d09493ee855fd31b604cfd00ba5c196f3d668ea`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Division.lean) · [Comparison](../../../../difftest/math/bits/div32/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `770431d1fe5516412680085a8a25960784fa780cc347a7a55e6dc31ba3ba9431`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `f19fc207bd5573f3c1088c61c7198517d9c862a7210c27227ad6f1901330cbef`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b853db9ed1f954b342500979da00f9922dcaa88bfe12e91724117c4f37d82bd0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `18ebcbd285b620c41037ee246a9dac2672732dbb135f8664a58c3f560ac718bc`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `a04eb35bc32473685ab224ae63eab2d20158620204777c697b612728ed09e7d7`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `f370ea7c323b418c4a2d6d35735f0b17d2dc92b6f886c6394eee606654994d5c`.

## Independent review, 2026-11-28

Go first rejects a nonzero divisor at most as large as the high word. A zero divisor reaches the Go integer division, which panics even when the high word is zero. The Go widening and OR yield the same two-word numerator as Lean arithmetic. The theorem specifies panic classes and the unique quotient and remainder, including the reconstruction equality, fit and remainder bound. The independent big-integer oracle calculates the full quotient and remainder and uses quotient bit length to identify overflow.

The differential and controls passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 1,728 boundary triples and 60,000 seeded triples, with 20,000 each from seeds 17, 2718 and 65537. Go passed all seven fixtures. Checking overflow before zero failed two, ignoring the high word failed four and permitting high-word equality failed one.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `57e94b24794e7fac13b541236417388cb1175db5ea33d039648a5bbc24d99f5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c38132ec506df8aeea8001ab2afadde61082545f8178d663ae32f36b5622d1ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `678cadbddd938ba84b2d57a848a4a5d9aaebf1116f87e071049612d5b77a5717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dec751ab903dbd20158b97c9bb5e7f805ff0ebb66387511e415ba8437f665f72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89e843973118fb4513488c653b1831c2e19edb91cd0b733ae409c2ca178b3365`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bec33c6d4a9ea9cde7f0a8cec841ef96703e6201affc9209686e106e981504f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66cc8d9b824127b6d03009161d50b38ef5ab231e02e5b054936e884983f4a83c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42049bec2e7a0cc1d1d1f00748b2dbf9bc797b74a4edaed4d36604186043cd50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b00daf4391a66e664b786ba86b1e904f580ae8af38e0454c8b119ad1708ec452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22a0c12a6ca464c54e6cac4d0795cb1bc5d66ce9f47332ff3bdb7c23419c8b6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `729b229af2bc4be41d220fbfdb8736aae307f926ae0d501914755504c0e6d71c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d129beb3e2402bb298d046330fd250ce8d89ec8dc7aa67b1844ba0705460346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20bc63185000051ffe8172ef46e713767122f24cc7488c7a15d57d04759a2eef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9643ff080f05332bc1fbb0d23024b6e093829a544c47edf0316059745c07d24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `679d1c72bdbb2ff11604333ccfb656915ae23a2483bb75053e8bca9db55e6e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a75c678fe44275358854863e1cb24cd8f360ccb988d9aca7d4dacb290e6ba7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a2c151cd668cae61d0886ca36965bf2fa5450d72a29db9a57193d5994203f04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `933e11143d1a5fab92535b2827eec09eb7aa9a305e5f4bcdfa98729ae6250e34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `993d7b6388106ccd577bbc060454f393b005e405d7a521154366f8ec4b606bb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62937c945c8680daae811ed542ce0ecb60b81c50e87c59ed51086b1621677cde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40b49a5353b7350074aa3d46511dac35b358c27c40b227d34d71a36e51374212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bdbeb2665936e8187b890903483a0aa712a822fd584e639f211b617a22670dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7a53e8583f43eb8b7efd86984e96398929a93cde2411c8c8cb6ee242a87eac5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33f4349a618eab3b78a988fe516af9654296e92cfcb29a42a0d832c170847792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89c3769a40535b9610372917ed802660961d80b5d52573becc4ec253d1ee2715`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eca554425a3a92da23b975a3ae685af7b4c3d9e75ab00cc5fa8dbc042dcfdda4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c7d333f6cd10321e6a0b4a8eb58576caa5afec520da750e4ea5678eeebfed9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a4fe4bfafb8fddaf432e8a09787613d4566d01c07e06f75aedd772a450526b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a721eda5b8875f8ebdbb3a54ddc981ca18c357370f68ce97c6bb151221e94309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b630fe857fc91fb570efd910f4155a68abd36b746642e4a84fd894db9a9bf000`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3f57f95d498b684bf4c907825997f15397807463e07612ad9a8ec4de6acb3be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5207cb1bd56295b387c310ab2ac4f80e1688dddd6811efc96d9b69da9c99a0f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `944aa51132952048e0b9cd346a11eb67425734629956b88f8f6f127a227b6b53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e66e1ee035faa6b9923ccffae361c3bd6a968d51cbac83a63fc3b70821cfa933`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a833ee9457eaefcd12150e645f6335275bade2805e8da8bee2d68fe27536c26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3c1f53bf317da486e2858463c09e1051502d8c786a98eede3b52f9ad044e485`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d04ad86070818d3b16f8350ad7dc58a052f1c8d4053d6e5f35df38b97849d995`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e70a532747e236c568e2edbde7c14905faf9f96c0c5985b7a52c783fcc2f7848`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfdcf3ab1f08dc9a490680d866de518a52be1bf8a232b354d0d3c22137c13af2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3595fd146bde4ed62f276bc19ba13eaa591f2a97b36b8e713985adeff437d9eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71938def24b34f7ebc27856b7c24976b201de914869c304c7f2410f05688574d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0bdb98a2c5daa6e2223ca4a27f627abbf75fb8b2ea06ebbbc6672db1a4cd30e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbca4110f6317b88fb790c8942c170b867835bcc401293b63d053232488825c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a1500c549dcfe790ad36225ad391a3fe3a05b440a45c6d4670b9825c669f66f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `166c2c46f40ee32ceb869e955498b594d965df157d5f5779a19168c9e68df1fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd88804a8b10fdecdb2325621a6c280864472180b9b6d01b6749018d363cd0f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19e3545c11c3ba5d7b7e883cb3104f510fa1ee7c7b7a94364995876651ac1bd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f271d9356ff021317528edda711770a0b9e8655e2aecedee4cbd6d3ecafd6084`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `285d5f4e020ac517eae99e0e994a2d46d3aa8ff1e4f1f12d3ce57e988caa4f45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e8c24f5ded0804da050072b2f14f0b934591531f4cf0e7fdbb757cd85d229ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc68703a8a79972378a5af26248cd2409dd0d52b5cd697de11923c85b9816ca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19d6f9192d6dabd7306c7cea290fa361b37a7d4a88771527c3a9f223fbe75b93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `347c789591f8d6b68f37bca3f2e062791ca136e283e37d941939176bfaec48f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5d125171524d2c660f41b98daf02b5e7991c3a3c8920d9c39a5421fc8d8c566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d80f2a514b507bf9bab3276254a34353c52dabec0e9fb7c051aed3ea612aa7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81af170671446dff165a868979a4ebad1e8e1fa6a520fca1073e93635454586f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c516cfff174d28dbffec70fafcbdf888516ad6992c6e899fdb332608210495a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcdf39152c7cabc7a3a57338aea231491f4fdcfcd3bdd27d2a478e77afe1f1e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `641d230339d15227c4c03e5eb55c41c9526d9ca6733e4875a07e0743128fe702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b71d0b1d9e993437f6046e8eabab68fbea870fff895e0793a9ea78baf174f7bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f514bb4ba2944b15075cf190c758c4fda36a5b8c83ce77bd4de7d867695bb21a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd1808eac52974e0f97621eba4410c31797e9b7a774ffc49f5184053f5aab918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98c65ba7877de00649cb864e2c5ca957a159619890093b3818b2ec8d53ede836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18b9d0a731879830d7cffc020872c9cf2cc16598cc7072d449e38e1a8c6795f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f7d611b764b2ea1f31bdb05cb3d45e749f141ae7103936fe070cf6eae81dc5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6264ef34805eda0d2f3f4bbc5a3ddb9927e197414f14bcc94b1bcf8359f50e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31c64d58558114fefa329835697aa7d46fca6b6414d26a98e3c16c6c890baaa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cee729d617e637863be2f412e89068345b6b1a3b1a32acd9c9b171095f320169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbdc848d669c4cf484b58eceae11af6810030a4e2101ed593f8fbc40e2b9ed2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7680763d261f5e196edb36c756664af8e38200b70b5e467a73b854487798b24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3b164f49d323ad313a2f7b86dfed7d77e024bc6e90ece3d52ad7fc73ddf8f2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d8942599fb15d892538e6c8a1f10a52b03f4eb66bbf9ef8b3b4fccbb928d4ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80240cd0525912ebceed20218b2357060b3c0272ef2ad43a0e422a6b216d67e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1730c0f7c06af782864f488d47a1c9e8d40a1142c57c255415fa8f3b6ea713f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `615d56ee9cf65c0a98fb71612044a2cbdfae6bb16f049476ade167b7f22740e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ff6426ac8caf3fd904a20ad66bce4f2f4b04d054ab138c0f902b339c4d7a174`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3143d7164de49cac574b4c905a87e5ac518df4c3c7925b1daa8bd3f0b8a822e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19aa908d7dc73f92214f9096d838b6c350d2f27690bf257d1687725b9c2e89b5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `369361b6eb375e540b6349bf2d3c24023c94ba0ae40db08bb00ffa0bec94e2fa`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2069494e94312394702df15a899e025e4bab6b9483afde366a00cb2824dd2e0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0735e488730b4d8e66a684d006b4995f092cd703bd9a98faf1761ca925831de6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a9abfeaf13037b2836d21fd06563579c0fa4eb965caac79cf16ae071d2a3fcb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa21771d529783b61737d795caad029c4641966a23b501b375d5ec8d742fbc7a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0621a5a5602dba65606de9950998654cf04305bd922000cd7ee63629f6e9f9a5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11dfee1a230cbb526ef9992013a3ca0f14dbec788a6d442ac09fe90d9a489c7f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `135fd79b50e6a640f43daa2051babe25333f71297fa423760bca7a56ced96693`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fb1e1f0563152dee422ae5c6168941a8de3ece4acfb3a63b66323d7eddddfe4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27633dcc073fcc159f87a84dbb4f6f1d45b17a4530296fea73f1e25ce74df720`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46f51d20183edcfeddb6347eb67d9232e2bd95fa943ebd88e9ac4e27fd5e3003`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `587f9a972560d3a3f64534f07aa79811175903e7cd64a8caaafa598fc94aa66d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2493dc63af60539ac3be13d0a33aea12115ad1d6bc53c7e5921fb71064edfa06`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c26a93dc9d759849bec04dcc759cc9e68cd9507109b01bbab3b894e914f958f3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6d2f2100d42d572a4b460d8458cbfdb76603d467522ac014bf5e142867db5c8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `361c6cb78a88084e12bf6c416b6ed55b0326d8da2ae1e9cbb534ab9c06273f7b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9114579c6718b8fc7e5daf517afd5f80204a8dea84434df8dd563e65bfbeecd3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `365333aa4959a3fbd7593ebca4145a3a2692d9e7d5c1b53cc0ec8155b18f0e8f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `185b2c5017e924429c5fed671301f8ed22ad0d9b6ea6a20cd14f99db93378074`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a69c26af362ca914e729e29f2b1263b1e9aad31271ce6d42fb57bf0665eef70`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97abcba1451c171f5d667a69ca573741274aabb895bc6efe9d876c2a79b0bbd0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eac7721729081607d2c9a7c3e404747907ee5af89e9a10a7bc91ce4e152929d4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed14b7990da479f79132121df7f4ddb006523f5ce9e5998bcc89761feb62ff0e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dbe081f6bd9b43cf7accb63042ffcaeb9a102ed1c0502688177605154cdee64e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `728df5b8357456949302c30a4336d4f5552b5ed0576c0a539e15b245c75f0181`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `042e4acc581b9114eece47b11836cd64a065cd8cfb5a1b0f4089b0191cd14c7a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef7a1a1cabb5079f30b2c2c5e7f769a3a5ddc14a425ed26a04d4db75a0ff19ac`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39294c8e108f993259c4b1e3d02c49f503d563912fa468e6e88a7de79f88ed03`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f72acb4f083ccd7d0a44ceae80890b5c98ca55bbdf9aeb6b6910dab962c61362`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c51781ecf9ded0b20b7c83cf90c0567c9c416a22ec7bebdd63117fc372edb3a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1a3d85cec6f7bbf12996659bf5bf50c233d3eda17b58865ca12b37ef7aa8cb0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a85d6c451c7ede29471009a8650523aee975622d274db8b9738b731fbf96190d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e606db2aa356f7619987415c8104d4736be23e1316f04639c37cd0c7c69640f2`.

Go widens the words into a single uint64 before dividing. The quotient-overflow guard excludes zero so the built-in division supplies the divide-by-zero panic. The theorem checks the two panic conditions and reconstructs the double-width dividend as divisor times quotient plus remainder, with remainder strictly below divisor. These conditions uniquely determine the observable result. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L501-L512) · [Lean model](../../../../lean/GoLean/Math/Bits/Division.lean)

On Go 1.27.0 darwin/arm64, Lean and the arbitrary-precision Go oracle agreed on 1,728 boundary triples and 60,000 sampled triples per profile, using seeds 17, 2718, and 65537. Both profiles check exact quotient and remainder words. The panic comparison requires a runtime.Error with the corresponding exact message, either `runtime error: integer divide by zero` or `runtime error: integer overflow`. The fallback disables compiler intrinsics in the driver and math/bits package. [Differential comparison](../../../../difftest/math/bits/div32/check.go)

Go passed seven independent fixtures in both profiles. Checking overflow before division by zero failed two, ignoring the high word failed four, and allowing equality of the high word and nonzero divisor failed one. [Reviewer control](controls/Div/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/Div/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/Div/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
