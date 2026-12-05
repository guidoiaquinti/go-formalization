# Independent review of `math/bits.Len`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the least unsigned width using powers of two, with width zero for input zero. The native evidence distinguishes width from the population and checks high-word boundaries where applicable.

Evidence SHA-256: `78ba1dd9c18ca62aea230848e5252915e1cc6abb4673148d5eaced3cb5d6e3c8`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Length.lean) · [Comparison](../../../../difftest/math/bits/len/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `4351a73b1593ae7a5b43ffc641967c1463a6f12fc70bc38324f9643fd140d083`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a1c7243bc1ee3f55d7f44475e3e5ca1a9c6d3fc7d7b281ecdf2c8771aaa19b89`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `597ed8606eef81348c0d7f701331e3bfd896759e762d978a574c05643cbe0820`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ed8e56ded90af4905a4df507cf7e205f22aea063caac269d556701c5f56b49e9`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `edf9af44c9683206a3b233f5259310a8c0a963266f3bb4833cecd8a10d90a95e`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `eb8e6fa805017705129b140c9bda3685f67aa429438689302f00b13a32f602da`.

## Independent review, 2026-11-28

Go dispatches on UintSize and the native driver requires a 64-bit uint. In that profile the Go wrapper calls Len64 and Lean aliases len64. The theorem states the minimum-fitting-width equivalence. The oracle repeatedly divides the unsigned input by two until zero to find the minimum width.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Go and Lean agreed with the oracle on 258 boundary inputs and 60,000 seeded inputs per lowering mode, with 20,000 inputs each from seeds 17, 2718 and 65537. The fit-equivalence control found zero Go failures. Dropping the high half failed 160 of 258 cases and population count failed 189.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `ff10eecad099b5a4e87b5dc73b1ee6eb705aaabde335268e29d4025c3a36d07b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf80dfe72ec49417aaa55986f802f1aba8fa35a7294f28a41aed6543c27c71f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fa595bb72a203ffe5c8e4711c15cd7668c553fb8b758efeb97f217a3f542327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `874bb474aa3acac6ac0a8c052c60daea3ebb4ec2d8d44e3468fc2cf403ba117d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b478ad8557d0a385459b964e8780e6ff87490f19793723729376b862f71d0af4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c708cbe1e092b97d8dd2dcbdfc9014e9b6afc92661893aa5f83aed168b70b08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04e5b29b42142dbf06bc001488c1073be4de672c86cd567ebebeda4d5d021318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef7d40cd86c93f2cde8f338ff808edffe1645e142877035f67e31af546600f07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cdc9fd65d2da60a16bb43b96560d7910b1d2ba3f0e678d686b62994e1269923`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c06031151cec6b60262dd41145455a0675494c74873ca86bfa330985c27799b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `258e64322d1bb2a53053d87b36fb1642fda6320bdd8600e6e5fc388771b5aae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cb388cdbd52bfe296be85a118b9932081ab28678bfc55b891855521de4401cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `712eb6fe9c9df6090d6f0a231d9cba3e8a030d75a5a99b97cbe579a8ffc91179`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3f2a15794f924ba06ff809d5a088b1909503b0874b5172c811cbc2515cf72c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea01808dc491444f143aa358ca6712dc391447a5ad09c02b96e6fe2381186663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `406f950e7bac2f451d634973badd0572f093a8c7d840e955b6d1d6d36415843f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4200be9d5828d095b6c89cb3f682634f34d3d555d6bea4558d74fa4fcb8b4cfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee5640fbb69e9991e94a0886545a8d1ba931769c75be5c09737a2be0b2f788a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95cf5e8fc4a832a78f04733bae683505aab6d9c548749a052406c0ae0dab79b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7ce04cdb43ead689f6cbfd9c76c34c5ec7d922450449653e48a4403f0df16d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b792732dda712347656de4e8f169b5109a3efc591723daa251b7c8ad3b2d570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c16d3a72f8557991fae03dc0d3a45e6b7b6f4161005c7ae3796a61caed1b497c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61eb35d021673a74abe21496ae3202825f30a0a06a8d3a2c34c493565d94de6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c7ba497c7d9ec868174b523133af654110b77352f785f95594c2b819415320e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af55fa0845eb1d701c8338e152011408f00a804cfc61f330dbaec089bc86a955`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `576e7e8f61ce13b49d954d08968a83a35d49551b4893d6b255a6db32b4781cb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d8700fe8112612773e6b0ecaa59817604549b769824ed737c59894683bbdf5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88c9dde5eca4f95ec3cb10fa183320d1240b6f7ef9603c3ac9ea4d1599194106`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3b4b5c33f26f39f15ee1d70fa5bfd670d519a01822aef5d803c07debc60e846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58180a5fed76fa77986b69445adecdda8394d65a0b86507de58da2e3eaf224b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ddfdded442ec320417b3e591a00173e7012b2a2c34071bf125eb4c473e49577`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aff9814e1f6adbc5e354e83bfc07d5597ca8cb4fb9d4c6b53c94b171103e3d3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `390ed6aecb95de97fec32f02a95d29959ee4cb332db8d1d2926fca024414c403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a9cfe074d43e3649ce3fd7a2849d96a7e288201843e982e1a5d641bd7cda0a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4be9ea7427fe9b56fd08a4d9048f1e152cdd6b1c05496daf43041d3b9db87a6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cd42834b821c86d3279efa080f6b989574d75cb4a502f15cdd916a7e8fa9807`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e82a21c40ffae72db12e9f01e5fb5dbd727592fd6041be71fbf418802230abc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10931b36c3914503315ef490369f0cd16dc35c256152646bca7b5f2356ec1b61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `944b07489ba6c3f234fd7717ce4fc880dffdc1059ccc83861317df8c0a8aeab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0623e5439697b9de88bc083773ab76b2cc25eb66c3fc5761fd371f4a48334eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c57fa1a37d2b33ccb407848003cd796422905077667b5135c24fc2fdd900fbcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9b0f64f5dd91541ed62c0a45d98428fc9d398323d80d2baeb325ed4e9d335a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b0d62a0a0f9d53ee5e2315ac13a9cd73ab4740a82b7123b56b4b3d2899206f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84b4247f7adeb22647efad5e2d0e6a71ea5eca125ecb35274f1175cbc4595335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbc894059d1bb9a8bb52c8f849f60fc5d114c94b1053199f23b7d0385bb4893d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34f85f581c583e0096e248ce98d8edc1dfc4ba6c191ba96f113cce0c3899e031`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4182384b6d5cc69b91e790a33f54b5282b3d95bce27ea231e3d9fcb304342e57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b441de1b1cac848b0a05788f533f0bfd7aa3f36758686f4717626e89edb989e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77f99209489ba8cbcb1fbfcdef11c5fa13826312c092cd6d445385324f8135d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ae0f2c0c9d216dee4aa7c1ec2f78d5aefcd5468e586b53ce39ee24f992721af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b905099532a73a1c7ab94df668046e0954f32ff4615b85f8e25c8022c62cba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a40c2e5280d642dad4bf88875f2fa0c50418e98726a5010c418c9518bdd38433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca288989959405ac43e93b056fd2e2d322166b94c0bd6a37dc0bd21d78c26086`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c37c6645310c6ad8b252e19fc794c09f29535b4fc608dbf4e4298ec0928a2a93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64af7b836db1889ee82ef95f42c07609f7c9b20f267f71fec4ee82fe422195f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78bd1079234013309de47d4e7fa42d626dec876106e8e2dc15afb3bf2f146157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdc85d06631eeeaad1d90c2b9573ae018600f076e45f0d77784a0480b1318604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b842f45a962978273a5af3f8239932004789b8f8088300adf3ecf311f6a80826`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46fe56cae820ec4039e88e09f5c4df5f9a0f4c74ff1635d83c77eaaa78336387`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `321c6d61a3bc809afe3431473b29f383e51c79f2f6d3e5f65c367652d48ef56b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51fdcfb2b6ac216c770da5c03842f99c875f732547d11656c37a55342d0306db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfb8e7e42af7850a0b8043d1178dd5827b2e370fb50e9be4659a02684c41d235`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc9e520700aa2359765cddcc40deaf5d45c889b5a98068fece0197007d067a69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3514e9c529001141598437930264dec5edb94f4ee02e5144843872974bf30a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `343b8f3f36e8b80ccbf998c50fd1e2923e0c51980e8ab39ae471ad2f72f2b9f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dad59d15b38ba2ff71462c065b7050aaa5d0aefe91b91651a1d91951761c1d7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dc03a47416f386a31e9a2c49a8bd379f7cf06515e16cd840a5e2b7e7e4e9d39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f403ed2895a6b254b4c32f9db48cf6f2bf464f99e667725388e4bdf23572dea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `294f4f7b668c5736af2d503bee07c392ac161fbe9ac5e095dd9b5d548ef38f2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdac4d85f4d3e3a13f3c074ada03f05b831f3ec0ff9e788b1e5626bdc9c8be94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2ba367d50085a10ae0b8c2e2ca890d4fd9bfb7585b4f615cb9707152d85b0df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cec682cecf94e57b168bcf332d1374e4fb73f1c2b4ca4190ecba7679d386880`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0168501789b4dc47cb27abd81ab746d3efb87bfc133d8c88ea8974e4d87e5ffd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd5750c65c52424aa1621c6e5bc3c3717a879868e5c7b950e0ad8c1531477866`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4227f00f66b7cd69dbd6f5b653b6fcf18800bb80570d9ea23812c2e40c5850a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1594bc401ec0a01a4995a2844740d2492039e917881725a7880f30ffa0e513`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `422c3e266906eaa54b62bad09971771adac3e214232479dcf2d35a3ec8dd30c0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6106ec73e070090b38d9e306b7730d0d6be577b017b43cd9319145bac14a835c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f73b71b005b33af16972e1cacd324a83fd29f0dfd6b6036a397df389a7533516`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45e8b0101e49de36f955bef67748f529836902793c2738edeeec5542331396ca`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d75fea9e21dda1c2d1af58859616b5dd65f9440d67b288f9cb0679a413f2033f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1fc99267804ca2162de6762e678d51168347b37bafe9a0bdd98bf7a51712614`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62d4af8235be91897a09c162dbba873e17ddae0c4bc75191e24baa7ca85fa968`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd38b5d5073086bfffbea691cb9b1cc1ae992ec097869d492547b7920ca5ea7e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d4bf86a006f28c3434dac31c4ace26d295e053ccdcca403be4976afd7d86b18`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aff7932043a68a4007d92f81e91e55fcb9bdb70733dc92f4d4cedc6e0107a738`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2056e9f23f5c8dd63761ea782f5d797c55640665f73ed059dc3e609834e784d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91973dd1b10258de391e7fe394dd4a701b34d5e32c55cfa63deaae1ba42b61d8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `529e911db4a8bc9abc092b8793dbc87149ee08c8d5bd782d4d3efb50daba322f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f4b34a52816b6f76137af51201132eddc655ad457df44e7cf14e0fcea575be8d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb3738b7ac20c9f28d7fbc8fb52df8a86642b9b8f1ee0d42e4b33078f09cefd7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b31a6bd9cadab0330cd77f5be2af949c3355b3566847b9812c61007aeea4e4c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3bcd8f858581e14192bec90c7c7a82fbf063408da6651b7630fa01592c0d993`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89e895c0bbf2fbf507b25ac77fcc0d63b2db0c9d26ce4bf641935b3ae15defcb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a25c87f28d7083662fc5ba9aa566ee78f1e5369a936d0a0ade9395469f04487d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b581a640c6c750bee7e60be7c8dc6c6008e7c9754cb3e6a30d2fc9449d6b2fd2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60fc5b3cd087d49efbf1117fab3d53736c96d2a4269fc5eb0a11b2c55fcef17b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6a620b2a134e5c713bc07354d0532f84dc61a8b26b601026402ca615c6f2d9e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d79438ffb7f198e6bd5e4f753a418729b6e72208edd16e04441f77c2eebd10e8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f46e1ad7464dffaf6a2af77aa346f869a8e27fd2930d254d06723bb8d0cb9e2b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cfeae0cc671eaffbb087687c36cb8a9af6acc3acc39d87a5751399555fb9ca35`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bdefb7be3c86a249e853149fee51702e9af80351f06056b3416b9d4f3584f377`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b55685bb449cd3af454a74ef23e22f7b0a41d936e66ccd0e55ad346a2dd6e93`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eeefcdd24e7e0291b391a259d2449be3d29ab240435b44dafc0370153798198c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45bed7dba3ca3572c3418569947d434a9ee87137a6720bcc40110671ad5b195f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29ce1dc75f8595107bb070fcf23d7e118069c2e4c367c8a0315720db2298c661`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3eb6f66c409fa0125a57a0f8a0cdbb4d7e8d129611073420686909a1d7c611f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55ff4b1e1c30c39ba0f40924bf88476ea12367fbc1fece219816ebd69743e154`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64c4f168b1a60816f7fa8472793d8f3142f32b576894e498c50ab5e34abb4d44`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e1288ff32eecf9529141f6520118d4c77a717138ad735dc2ead262e9b5fb2b0c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8a47651c275c03113d958dd5480d3ad2369e239a148c97ad5720cb900c61f2d3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `120e453d7e1f98595f8c734972384c30d558d6733c1e98bf6a150cc1d276645b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d6f35b5c637c326abbeb0a83dc53e403457f9deb4913779539fbdd7c59eb22f9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ee7df6b3ca060b2911d6ea00136f12666b882bf568188749aef5beeb32b48523`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e7a8ea96f44bd32776e68b3f68e879bd69877500c1786a469315f9b1fea67aa6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fc2d632f9f38e3eac72cfe686bc44b06ce388193c79b976fe711423fab0c10a3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `72fb4c92dabd8f5d3e7945a9aed6568df29baf9d278d43a5683a145760d3f16d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `da707628700f720e44453ed746a916b7b49af06d610bd78dc851ce5a86e4ff2b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `923f8d926a53f0787856fd028edb4613a575c14a8da8aa46a174a53d884f529f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9dce866e72b3d788d263696a506b45f060284b385ec9375efd3f3289e6f1e6b5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `30cd6f21b5955d1dcb79face21eda8b8dacb70d24595f1c28bca7b58758db3f2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4cba0126a7c2809941c57a9cb1fc4730af9ba154ecf06c6ae76d9ddb94560b23`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4e8fa8f081e651a28891a40afc0d8d687b4e7160a963a8571243aea047d7ee49`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9188c4097254d9386c25747ea693859aa4a949704f5907717d669b4661b1e456`.

The 64-bit Go wrapper delegates to `Len64`, whose threshold steps and generated byte lookup are modeled by `len64`. Lean's `len` is that same model, and the Go comparison calls `bits.Len` at native uint width and rejects hosts where it differs from 64. The 32-bit Go wrapper is outside this record's scope. The kernel-checked theorem characterizes the result by the fit criterion for every candidate width and includes width zero for input zero. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L302-L307) · [Table generator](https://github.com/golang/go/blob/go1.27.0/src/math/bits/make_tables.go#L85-L91)

On Go 1.27.0 darwin/arm64, the registered Go and Lean comparison passed 258 boundary cases and 60,000 samples with seeds 17, 2718, and 65537 in each build mode. The comparison checks an independent repeated-division oracle under default compilation and with intrinsics disabled in both the driver and `math/bits`. The pinned compiler registers `Len32` and `Len64` as arm64 intrinsics and aliases `Len` to `Len64` on 64-bit targets. [Compiler registration](https://github.com/golang/go/blob/go1.27.0/src/cmd/compile/internal/ssagen/intrinsics.go#L1010-L1055)

The shared control checked the exact fit criterion at each width from zero through the word width, including shifts at 64. Both sides are true at larger widths because the input fits in the machine word and the result is bounded. The real Go entry point passed every case in both build modes. Truncating to the low half failed 160 of 258 cases, and substituting population count failed 189 of 258. For example, input `0x0000000100000000` requires 33 bits. Dropping the upper half returns zero and population count returns one. [Reviewer control](controls/WideLength/main.go)

```sh
make diff TARGET=math/bits
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/math/bits/controls/WideLength/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
