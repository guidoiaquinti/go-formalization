# Independent review of `math/bits.RotateLeft`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps positions using the signed count modulo the bit width. The native control distinguishes direction, logical shifts and reduction errors.

Evidence SHA-256: `15b55b12dd8b99d22d9cdb7484e8f2d86d006b1e7f9d5f8cc741fd983df3c141`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Rotation.lean) · [Comparison](../../../../difftest/math/bits/rotateleft/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `04f91efd93b3cbb296db8945b8ae488faf93a41302d5ee3a5818a07501f8a0eb`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `32d1925924a6ed94e80ddcac6b493f6bf5903ec7382e8310cbce71e220995c78`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `327f3d7b863b56401d150e80eafc725ee9fc90504c45b540b1d9518b1fd26d32`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a7f01a1d3a47d99a52de1a4cd2dd7c28c0ff9b623aefcb3ee259bdfe0b960c7d`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `66d947bb96495d30c9683fd673cd889202aabaaf65c1bced2f7b5ffd2f5c5efd`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `52483e290774ec4c6043149305093c7fbb7dc1f44c49209eb8a13e530e74efc6`.

## Independent review, 2026-11-28

The pinned Go source masks the unsigned representation of the signed count with 63, then ORs complementary shifts at width 64. Masking keeps the low bits, which equals Euclidean remainder modulo 64 even for negative counts and MinInt. Lean uses that remainder and the same complementary shifts. When the residue is zero the whole-width right shift contributes zero. The theorem fixes every output bit from its original position, and the independent Go oracle places each input bit at its rotated position. Reviewed the Go wrapper on its 64-bit uint branch, checked by the driver, and its corresponding Lean delegation.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 1,596 boundary pairs and 60,000 seeded pairs, with 20,000 each from seeds 17, 2718 and 65537. The control exercised nine fixtures, including negative counts and integer extrema. Go passed all nine. The shift-without-wrap mutant failed three, the opposite rotation failed four and the magnitude-of-negative-count mutant failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `f05a19684045d0faf7915aea21dc4760e4621db031c56c4ef07b0f7324942e98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d165d99af5abf533ac59b10772884db1deb17693461f8a910a5e2813519c04c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64502b1b005df4033e6f40fb2556ae4977962f8df6219155033b16cd24d1a190`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae038a089f43e6425e66aa18d103c4a4394e7ecbf793e58a511be6cad736d219`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d971aa7107ad26915b22f40e86d2d382459a7c60296dd0081de32c4dd4470d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50864f56fdc4e73e969daa3a93bbd845f2fc8807bec1b5388a0a0a431f1d533c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce8d105e0ddb92c8614901f456ef72fc5ee0a0791fa543b7b264736be3fa779f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59e6a0b77ba65a8fcb1cbbda72d066c3781c7d1e16d05a283cd8d69a3dd6518d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25f136135e731146eecf7de086a4ca0d37630c0ec777ca18d1fa8a0ea567e978`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac63a7e3461c90ead46aaef4f03e6a5db7eb073cf8a05aab2ba85670b69b0fb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ed110858b65a869120cf48d5f03984f20512b9a7b0830c5306be0738459340f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b2a2e59d8ff5c45bb0af3694898896a992b4ecb783dcbd4ef03972666e4e1a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ce4a76bb97bf296863d9c6fbb38c0ec19284e7f340c94cc960800c14bf26bbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `909f4d34b5e37c8bf1b277b8a91c3ea4f53a26a99805c1482c93394362e9dda9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa5f11382024caa6f70aed453d548c5d5015d989bb9bacab93a2a724390323cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93f5fc7702efc44b48158d773cb9cc53224f2146711b2bc8aecbc2fecf942b2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8a6b642f4ca325387e2aa7dd8fe39a1cb68103213addcf960b03c61e68a69b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55189d60e48840142b44305f9cc38cbe368f137d09707b8043ceb7188e263765`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8763de3f610e497a65d05c5bffeded1328885e6b87e87af9219b3ebacca39d92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c07604ec027deaea000b58bee9c378bd6f14c588e07643de822aa5fd6665f13f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd7aa681a6b025d2cf1e97760979ca914fe467f4a3e9e9fd95033f76d9094c2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `036aa88b7793304323bbecc44d81831df36b741c8d0af80c7de39786992adba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdb5497d18c872d377326ad2aeb1ee97b09336f781c5b1483df2c92198b14ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `252b60063c6a1b970316e8458bb03f71b31ccfc9bd9e9d93afc29316775720eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d1b23df81c76ded9e49605c4abe432b04e4ed37d3debe22f604a59c4c22207b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `054f2231edce075c09431916d720fefb1a91cd3cb40321283328b294c9e9a609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87539c3c5b409c93f57c26b348e56d0576ad78c82afe66265e1dbfe771627964`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f05cf4a8d65e5db184e145a736a3d9cbfb878500e6f8985b15634c7f091aa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6808bb232401f803598ab514cd414d9db60f42bd95f8bfb0bce9a1ad4745fc73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aecf1602b3b251cece5b5db28bc5ff010af975a312d84f595de9b31c6adcd571`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da367a47191d9a94fa39fba8ba343c83563484148aa07e8de3fc521973dbb86d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953687f122ce64db36b6dd45c65255196b564216f72e8cd67056f4282886df6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16269ba10562cd0e627d45bc73d35490166352e8e091609af88afbc03e078e3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c0b715304e1d85c9dab156f1b83f193828ead57fb8dd585e1b6cd3545637f18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77e2513170cb24122b01be6036bc07c2f700ab5081b618d9b8c165382d3bb66a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5919a4aa73fb06ec46b6ed5465f9b1ecd9b0c62419767b29ac2d068c3caa2236`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f86fe754933552da598823344ec201068ac252f1687705b1d0fbd95bc1370177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb6193065bc27f2f80609e18b63f839d141826b648f69473771c49e8cc98f462`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c01d4b2b7a1d7428d8b14cb3842503fa3e45bd33149e0caa55d225315815fdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06b2217de9e48cacf0b8888ca2261d02bf13e54f934927284dc7eed032f02130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0c509a05c916049c28bcb5177349350190526b234c208f8c355f30db03679d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5c02a768136cf9b2b114090f224035aad1050125b6b67ed76dc82241fbb3ebc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c0c7a48111e2fd529fb1a247aa1157522607b235994ae1c5946a3a1ceb8e736`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb46a99d517b2135edb244634384691ea97070488f4d24d3aeac8c429d5071f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `343d8620a11184953d7bd57a10c287a60a3ead4504d1004b4b5333e5b23c7558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0858f83e9b30264f63a0b9bb668a1377a4a076ea277798ecd44d369a7de55821`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b789354375a67b72d283c768d4b52323d1f5dfa8092f73178e34c1d76dda5cb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0292ce4acdf13fd2c279ccfcff010a413a153c40c387d42e123c987cce3d9f70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b4de5fc7b9a3c1cb371e7f591c65e96b992179aab46623ad9e959c0b9d6d4ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f12a9af587093b58d9a1ea700533f743ca5afbf1a499454d063e0db69cb4c34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17c8cba4ea6a576107b30a6220c0598293d70d6573aa2bf6a618e5a1e50a7a46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `594efa2a138bfbbf9a232f7de88175929e13bb79250a532b0c43de26ce0ebc03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ff8c2318aa6479833bb29a8d1cf959024d32075316190a0b07d46c79c8aec3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7fb562a1927799e2550f9326326001c52b8ae932e8586775abfd3775f997ff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2971bae9c7a78ba925b7bc646bd0693bb636a2336995d77f07aefd16ea2cbb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10db695e4b330a977a63d3a81ebc1e16b982de437779417cc8fc92341647491a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2d3c235f2a39a91a73ce886d41dac1e2a05364dfa552451de6fed08e4fdc62b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31841539824c7ca4f415f5a5e7dc12c059b44ee0a1a05bac0c37f0590b757b97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dacd9d33957fcab73be0a42e0656aec641269687c24246aa60f53a2badb9cf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaca306a028d6765e7d77a35c6b47e537ccc1459dcbeeae879bafd3f18ce63c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eec53d78b1844216ae62c0e86885b278de1f5eede8cf9f07e323a262c9906c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98343c9d8723eeebc78da2d03a0e723094066ca682e95ddb83dcc13405830dcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7e93e27a7046a011d1112e2ae2978e0f0efdc21bb9a8833f275d6df5daf0bb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5cfef3df0af75ed571804ea8a735562f0dc34d39e8659c4d3e7fbf0c84ef1f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bb3c6f6a415b6a7b27d4e77367ce9346c0f0c61e957d8955d2b49e504a4d076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `656d81078786fd14c2cb84770177ba3faee55292621b3e8e1cef61d8b1956b61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09ac3e6cfda4bc3477e24eb0728b725449e76c49bad3b1409eeedb38fbffc9ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f11bea05c566089597ae1697c69acc57ce9c2ec40c9d97a78fe064a968ecc0c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0c89f0eb5ac240c9b3dbed7587e928043c96da39a62b030365f9e482929f89c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f64c2cebd63aa3377f90a8de3c0deba9cf1b6db4476d9f99076d332028f58d35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20c91daa812fa21cf9aba6cf000b6256de2673b69b33cfed35aaa35f23a3007c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94cb3cb2f93a27d526228df9a1b89dc078b842c91237431f71612832b13c4dfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf68d02235d1efeaf0a608d1588c5ccf6645d47ba3f4c9fd101a32d6b168dbbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8228a21f4cfb720f9e5f24465edfc41e51f9b016b3c6eb26ba1a827d7475766e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a6342fe03555e629e0b764db43145a5cf7fe9591a73c76ffedc9493a64b0601`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61163338666f5877c6298ce284890d35422d3edcf08af5dfcda6825ee483c4ab`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19d18f20fab3a277cafeab1e1bbbaa48e482b7b812aec2653dae7ae99c14c01a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ef1b3fb18b9e4764b27474406e054c8b8672858f5a37a8cd513dd1c168585b7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3e394aff7eb8f467c740f6c1dd57cb8a24cd53378b97a2bc06c8b409375feef`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfefc4d131f3bca71c1b13f3fd2feef604407d9aa3d8947e7ff774ae5eef4d35`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2ece5582915f6ee74188cfebad69d0cd3cbe597c5a5abcc05c6b5a080de7fba`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37c0d57dea3aa0ed57496492ef04bcedf9a8975703da4c0cb6e2ac409eb642bb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0304dd9656df43de0dae1c9f1bcb3a7592f81fcd09b85d4b15dc60b2ac35cc8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4559c2db996ed0f55eb11e42ce89ac021665f64139630ce513d9301f7c9fd856`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b631cb1865b860c35aa2cb5861fa1e30ec78e7fa12f046e98454ff87808c39b9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c94bfefaadf1bd94e371781f03e93105be5cd8165e0a0fe06eb16bd0a0b1ff24`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57f54ded453475c673fcb182476a1bd1f99ba42305dd3b74170db51e293fe6aa`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8794642c7ab14531c7c683d032d21332f33619d9c53ffcf630190ed449f82f6c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4add6e16c045bf1032c7726c287a876aaab016f247101d62dd7ad52e4b809856`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6f2795b731244dc6ad24b0d81cfa268ac1e231d5ddf1c6b654bb0bccdd5593a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e2207967cc30e7444a803f1eb2e036d3544cf5b4510adcb13b8e847b993c9a2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d0393127ff57c25167b530e87dc2a25c969b24d8024cc9aecef382c34247512`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a9f6a39855409783e57b81fb69d846413b0a4c6073ac38856e1751b33d11c58`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2a889b7307d88cf8645549585cef5ce75e16b6cf0486c26cabe8a74a541e147`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00904fd9b58adf29ee1c6ed2d80b514da363ccd084b2f2a871fc22814d50d8be`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `630707fe13d50e53249039d2b0beb321bb46d072795737b554f595275269242d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69f826696da39ecd348f835ac34d43ee7a93348c5df91e3258644243f0c14e24`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74d8b3867b20583f0c7c08fef84f1120ed2104f27f48e724901c695e0dbf9f15`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87051ce6f79daff08c40dc966883aab466e8f95bfb3fb1ad334380e254f096a5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fff5efe00aa75497f338b00f38a925345950bd51a72283b183a3c6be06f1a6da`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f04bacdcb6b6b527ecd28f4000c029bbfd8fe5df221325a2b2506d3d8f333ac5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e59f679a5ba134604baa3fda6c1674fbdb421588119233872628dfe0899f19de`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d109a56de264720a8bbf462d05199e85c3046355a51fd1a9a810edcb2245409`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84ab95112fbafa8d522bc2f8e682efcd37f3d15131bbc9c95eb33c9d3cff917e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a2522fcce9b3ee009120e448eba794122b307e1a913dde965eaf9bf6bbb0766`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `277835f6a29c97e3f99691d3e9df932dc7d34ecd8389a5b4659364ae8d3c6061`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `723d68f6ef17be0e9af636ab3fd14dfc62088017660d507943997928026dd580`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41295311d16e3afa00c52ad1858cef1bad771385930beb9c0ecca3d7eb4583bb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a593d23005685d75a83dd61852feca7c79a3c417add4a263f6045822e063438`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d96f09b34f0b18f0146f730facd607bdf40785f4a05841db7d873cd3c886bb9b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4f9c1126067fcac56abaf7cf0f9263a2240eb4c72f8cdc2040bbb886d65ecc40`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b3ce0e46cd3ffffc836074f5c1b1a7df2e98b88fd26b5638d5192838d4251d53`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `27c3d4f73a77c322c5bc841251357e7aa7421af8dd22c9988c81bf2e8344c071`.

Go dispatches on the native uint width. The model and comparison cover its 64-bit branch, which delegates to RotateLeft64. That helper masks the converted signed count to obtain the Euclidean residue and combines a left shift with the wrapped bits from a right shift. Lean proves the exact source position of each output bit. The 32-bit uint wrapper and timing are outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L173-L181) · [Lean model](../../../../lean/GoLean/Math/Bits/Rotation.lean)

Go 1.27.0 and Lean agreed on 1,596 boundaries and 60,000 samples per profile on darwin/arm64, with seeds 17, 2718 and 65537. The oracle places individual input bits at their rotated positions. The second profile disables compiler intrinsics in the driver and math/bits package. [Differential comparison](../../../../difftest/math/bits/rotateleft/check.go)

Go passed nine independent fixtures for this width in both profiles. Replacing rotation with a shift failed three cases. Rotating in the opposite direction failed four, and taking the magnitude of a negative count failed two. The fixtures include both signed int extrema and multiples of the width. [Reviewer control](controls/RotateLeft/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/RotateLeft/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/RotateLeft/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
