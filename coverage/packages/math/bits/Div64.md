# Independent review of `math/bits.Div64`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem requires Euclidean reconstruction and a remainder smaller than the divisor. The native control distinguishes divide-by-zero precedence, high-word arithmetic and rejection of an overflowing quotient.

Evidence SHA-256: `e9dc2ece87995a205743a9298eccce240f8a2dbc7d7f180b0f6899c0c44373d9`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Division.lean) · [Comparison](../../../../difftest/math/bits/div64/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `837662ca94dcb83ce61d5845156c986b389cdda7a622560ba86dd2f768b334b3`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `30ffe07d097fb326b694023e22d703fa7e66c50ba5d474a53425f5a57a59098b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `830cc2ec8b446c9283107f400d14adf993d76ac7196c34972f2914e813c41551`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `fc3dc35f575cb584dd645a223a68b3b8c8003b5b96c942601c201a8c9b381b26`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `79fd2a1522b0af1a166ed2dba0b29ca688e9784b7ae5763f701a6d997243bd43`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `0264763702b61ee22c88be1cb713d622102e57d66cad4320a2fd825f78172b36`.

## Independent review, 2026-11-28

Go explicitly checks zero before quotient overflow, then uses ordinary division when the high word is zero and normalized long division otherwise. The Lean model specifies the observable results and abstracts the digit corrections. The differential includes nonzero high words and divisors at the overflow boundary. The theorem specifies panic classes and the unique quotient and remainder, including the reconstruction equality, fit and remainder bound. The independent big-integer oracle calculates the full quotient and remainder and uses quotient bit length to identify overflow.

The differential and controls passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 1,728 boundary triples and 60,000 seeded triples, with 20,000 each from seeds 17, 2718 and 65537. Go passed all seven fixtures. Checking overflow before zero failed two, ignoring the high word failed four and permitting high-word equality failed one.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `79595754aab40a27ba5f236bf3f51b31c8ba34a9b6322b65d3a523721696ff1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dcb596299180d40afe3e88fb897a1b5180aac6e35cbbb3434106c768fdc6a19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c78c2df99641fb8ef733f2aad08f3a1058777dce244d49e32150327acc8f3d47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa571665c19792055eb1f652089c2851d3db5903d6ff204c611ecdbc95865cf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a55501d1da483ebc865d6e241d614bc1f0715693802e084f2c1f90df27630698`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bf18fe1064fe965d71b6b7fc418b30d4828fc99d205395e6f763b3be76f67de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e98dc0bdd8558774ca10b0cacd512bd9b7ee3e13d689f1204cd42e962fdfc7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2c40963112f59ddf63308b9094c56e6f805ede76c951ae7de685529a718ba7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ac7112c2a45a74dfd2f35234e834a2d2185177ce5d17933f683d8a53a7e2bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40f57ab0f87c49aa496359f0cee24b2bc8aeccbda8405088f56baced94fdfa9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59845f13d339a3b0c03a5f1e1f35881ee2a1aeea0f10127d1d2fc94e96bc847d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `628628e8fbc9a3a03feb1e0a1beab752355fb5f27424ffcdd6cadca7090c3606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74e210277b2f1f4fc3dfe758a66a30bbcdd019bea516e887a88f435fc11de953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c02ed2dffbfae16e05b74fde4ee9e2a1429d238948113a54744fa9541832b8af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51e813848157cc39c0a21bcb8b6c87bd98f48e2d6a37492e1ae1bcf203b7967e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `964c9e83c1601a03a9a7fb149237a1bcdcdb392c912477b23335f62d10102995`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6eee8e0e0bf18cc675a2e1abf09d8c3288d61b1077db45ee35e78d4684b86e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2111eccf0fa19ced31bd3e6b48eb4ec81e750fadb4f06f4deedc44ccae6cb01a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f6cb5235b802da570d78ca877e613b91109d3c22d804a2640b49356470260c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ac0403ffcc4d31616b63790c0dd831a6c9bc47f029a28108c68bc4f151bdd47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12f2530c9e695bb62491f4109cffd3611dc8e8267065d7865af04ac71bc7d1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbfd686832f75f968d58425230d85d7d2f8983cb8075818fa1421c20d38c0281`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `269a690ba7ca984e3d6fce58e4ae84b15a461523743b34599b6a378be2e88569`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91249f36e2b611ccc41adcdd84695afce5b6c2e1178d3e2b5c058dd8780a437f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e95007ac930609fdb14018aed89fa1cd24acf3e3863140b1445f3e3960ea6ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7abb0285172ee8715a67dae15e1f849baa8f5ed69bafac21fac4ba49dd74f65d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `071d6ce219a388ce3b41a856c491847a4cf349079b1d4a4b5602c6557709bd8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `958635d2f502621694fad7ea73e8b6e559739177ac0f52a6a341bfbcf1cf87a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2320b73148c76b5dafc98c73d3eb6fffc72ffc5fe38e67528e7231fbfbb5d8bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69f077888534fb8f1eb0f70e86660fe1e173eec81b820e4fd1e4ee84f353abcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd0d2550eba0489bcc9431fe9a4243b553e1d09bdde4fdb5f53eab4a134ebf9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3bbdc51300aafa76de95bfc6f481872f0ea419d87c0de7a78d3a533d8dd4b0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2c3c126d258f586b40d57a309e1170047d01f6e7d78523b9c1dab6da03fe6a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b506e51380472033fce13e922e9b6e853ebabc047a6544884cd248f518410d03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1cf4c47909f0e983b83d3b2d5fcde55618e05361f48634e900fe4e2cfc89b88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08d940d106344ddf4c3aa1a129c405db4c4d861f4336719ed894f746f58dea20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e0dccbb8aa84c2ffcb458398c4f9d7593331b4f00c2a41775beafe930bf71fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9cb502372cb26a5c2e95ac0c15ffa480d55d564e58bd31550324f371d547b87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c700f56d1ce9f64e968bb641efb035d76da29057feb24569ef2e4e6beb9c66a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953f4d2e595817c467ee517901e2de09ab4fbdeae59bb82ccee6e7a8beee7053`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a82ce7f58862744bc6b7e3703eaa7599ca0cfe6338a55546b5efecba72aa5f47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6467c2be8144f6136de86bf0a88ef5da53ece170c626896804fbdd9bb17da3ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d06517aeebc3174fbc46bedd4746fd464c4b85d9b9052be372232f276e7b9c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1390cdf6435f5993dd24eaacdbdccbfd3a01794bcff72a70ccaa6cdf16acc1e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02c87e060544c7bd84ea51d9e33d811c753d792e9221509f7c0e3393886afd7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2c91412f06b61c3181c10dbabfa519e173ceac522c4a100e7fa431bd84f6921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b885807fdc4278e281c9aa4cbb7e409137b8080d5858544b51bbd998ffd5e3e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ead3cb70b57a4b3ffa32ec92e0d8b87fd5e00533fb7be2d5916109de821296c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0d6faeb0781d884b5b6f72d8d43c6a520beaef114cd68abb6fe3ee13a797a0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f76c2273cd866ce8ed87d30980c0159dc75930e4b3dfb52212cce17b61aebcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70ad61a729c31805d5bc55d4851d4e3ed5798bc04e7d09eff35f644ba8202a9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e83ff2534f74bd05ef5698e91d19898a328f34eff7f48ab0f76dc0c78368bf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0d8e2d1013808d8f7486f26c156b823699af26c813e863a996805edcc56b0b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4520ccce98afd0022d7e724304ffd6b97245c1a05c47dcad423537697b713ab4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd2baecd28dbc8a1f2aa6a239b139320a4787862cd1dba95a1121e5250cf3d9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dce5636f8e8a20dbcb5cc8d5ea2ba84a583e439aeed744fd8d791acabf3df01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `995c0a9ddec96037f6d212d3a6833fb7c2ada73964d587914c70975b63479454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d22dcf87f7595038c20c091d83afb24256da8948a223f27a000502a7f4cd1772`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8127fb752efcf252dcd28e60fa1dc5ce09b2c5e75b4ae4debe8b4713a8d971b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0b1a8c42bb9fc005636f9bf869349c3f0a2b614f20e417dd73eea5ffb7aa753`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b7cf665792ea43d745da786a6cd7820229b7d5962e3a5fb111357479b5106b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba54eb124380040d41490832cbe4c263e67e1a0ff1be1866ed44fba7a8d40bc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea352fe9d109721b8617f5ebc94ef3ccadef7683c99c33be559b054386846f83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76598d8483a1db13bebd26e5db0711e6fbe9355ae92a6dac0972ac72ba235edd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e067a7e51b4352459f0b9e1186053aa78c2db39b4e1930289b4071095b4e8c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f31927dcbb6582993e6572b043cb388822cecbf0f9eb7e848df3eb20c163aa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c6d2bfb9fb27acc0179e78e7a6bc3fbb0600814345a15f6875b24829282ca11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `618b0d937695fd9bf3ee4773c5f1b3370bf74a2f5b68fa920f934f1e7688b843`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e573bfd088cff824010c6f67c26797129462988e540c9b308af6e35f0394f32b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1113ec8c9ac98896aa94ed53761cb346ce5be4e71478c761feca2de70f0ffb75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e49f696217d7779fa0cc2e0df0b657e1c2ce35e85b1d0967cfeb472b07649385`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0162e7baa4e06b574ee991e303ace3961cd8034df6ef1ca837f2d7f16f96b6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5ca195d6be21d7b0e1ccba858e766be215632594c8be809887fe8ebc914ae20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7ae7ab592c018824cf089d4f93fffd38bdf266e653f99ceda075d1270d2e6bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf0875f05fa39f8cb63694aa6a6c694e2341ff35350494f195222cdb82b95c22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `211e3d701f2cc751957249854595bf265cd15a081669f41525a3813c289b3a10`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0953966de74d4c8d9693f45319cff5f1c54b571ae2fa6ece32711d16c0acab21`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9416edae91ec0a15f524b4bc137980bb65e496d65f63c3769aa66b1bba12fbc7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1bb317ce778f430a8d741bb8ee477eda941cb4ce29873eae6db8713648d81e7d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d11387504da217caa97f53d091cad52b69bab731d7a312e7d2a1c57f9f16573d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7ec3c29900795201d65a90c500602ac3109b9c34a02423f985893cb6054d45c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b62a3e3cf9f2aa9d9b067a73a6b64c7a35dc9378e6c67b380d61f388ecc7abfe`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `489c4a28e0cb1f7a514f768441dac07286d43431df6d6bebe4d0c9c44335b3c3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e88a9997da8e88910cd6b1487f5e8644733f458de94a6ac092c4156960e58348`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a24f71f536897812fbf62852b11229a77db0698555f826b36fd73912b1e69352`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98367471e6d4d1c7451dbd5228e100963b61c3c851ef64c5a2c11d3d45a6fc9d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac9eaf7c445774c4db27e5f36fc20ab1ad4b3537332c24aa42cebaba028f10fa`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `263e760656cdf987eb68665440ec6711f059176537e62713d5d2cbb32d83a022`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e6631d978b2f577c31fb1e3b56f074e490dbe48254d17906a5dd940d014619c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68f0c32dda7b2faaec81be4a94886181163e0fe49509eba99b5e54bbad0b915c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9da2b14f8e8a510f0249b27aea06612f0656c50102719e2a98ad7c95e622a99b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aed486f763375286dc2816af310e4c8d294d505eb1b555cb610e1fb20231a526`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3096d0231f047bfa6669ad886633ef1d2e35f562723a74806fb07e6c43ade54f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d25a513fd14855ce527bab06849a257b2de852bdbc096d613bb0176f92c0b8f3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c01556e3d056e6cfaacae15598c26c438deefb24960665e550aea61a71395410`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8c370a374d59bf0dc6434fc1b0ef413594b4d8676aee6ec65d3e318f07c1315`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3fcc72f507833259edec9697bb1f17c18d9aecde1e4cdf3ec8006eed7cb1b5eb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35f56a584543dd73fa4be0efb7bffcc2e5d39cc4b2c5ddd446fc9577814d8253`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b5a4269a4ce2ea2040cf4c3a8beb2252c26af20ade5318c641091f3c95d6e8c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c3c0fe95a8517e8c0a829aa80f10fb20417f7337eb22cf7957e94b5554a6f20`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f45a710d4db0fec37d5a9e871254dfd7ad66539afe76e7edf5fbbf9cdfbc6fb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d77778f55cd971d69ba91a75485bf71f02cd768fd1d2a6ed4ca04da181ffcdf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14c1f3b0fbddd74637db487e15954c212022278e2065519acf460f140908c5ce`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5755c2470565c33866897ba6450f192103956477e92c3881008f3d55af4be7b7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b4e93d22fd615ffc9ad931043c6bc21b786bebd1ae82f5b0f154acd58783ee9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19727354deadf2628930f2bf172dc5766782d63fa334f0516d8a12d0b1e26614`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4124ebda1b2975928841c3d537a9b7e025dd239529ff5ec8409937ef511dbef`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ccc33828fd83b0e975335c462bfea86581a13b37cda63ef04f54b3ee6ef3c319`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e45d8d744be863f3fa0ff3dc77d46330f8c0500acbb5f612e50f2ea4c37b05d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `61fed81c0f44847ef6740c7df2786860a9ff8266066668ec18f0e86b83b2bb18`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `43d600d1a85a1b836c3ec5a958eec6bfde8d0e02fc2a837dfd1388f7d51427b8`.

Go checks zero first, then overflow. It divides directly when the high word is zero and otherwise performs normalized long division. The model abstracts the long-division steps. The theorem checks the two panic conditions and reconstructs the double-width dividend as divisor times quotient plus remainder, with remainder strictly below divisor. These conditions uniquely determine the observable result. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L514-L568) · [Lean model](../../../../lean/GoLean/Math/Bits/Division.lean)

On Go 1.27.0 darwin/arm64, Lean and the arbitrary-precision Go oracle agreed on 1,728 boundary triples and 60,000 sampled triples per profile, using seeds 17, 2718, and 65537. Both profiles check exact quotient and remainder words. The panic comparison requires a runtime.Error with the corresponding exact message, either `runtime error: integer divide by zero` or `runtime error: integer overflow`. The fallback disables compiler intrinsics in the driver and math/bits package. [Differential comparison](../../../../difftest/math/bits/div64/check.go)

Go passed seven independent fixtures in both profiles. Checking overflow before division by zero failed two, ignoring the high word failed four, and allowing equality of the high word and nonzero divisor failed one. [Reviewer control](controls/Div/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/Div/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/Div/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
