# Independent review of `math/bits.TrailingZeros64`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the low-end zero run, including the full width at zero. The native control distinguishes the result from measuring the opposite end where applicable.

Evidence SHA-256: `31383f3ff330454a1508ddd10328c9ba5abaaa2de53c2e53a59102864df6b5df`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/TrailingZeros.lean) · [Comparison](../../../../difftest/math/bits/trailingzeros64/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `c1939d2f7a21f97284bc181482b7c7b91c5b38b69065ebb6f104c4a3a0952660`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `2538bb164aed28ddd7f402e1937a191492b6ecc4a2765fc0f9d1ad1a303ec3da`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7e8969a7bea11dd7396d0c9cc1f36c839c94ce565a1332bae7ae331ffa6ac072`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1d57f999ed7059670bdd506023fe4ea4383cc2022d85a58830119f66415c5b13`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `1bef530a6f5cec9810b36adbf7995a482ed47dc194ff8bff2311ceb849a1ab69`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `1e7194b82b7608f1aa4c377400f1fb1e83de03290e08591c5114097fda6f08fe`.

## Independent review, 2026-11-28

The zero guard returns 64. Both Go and Lean isolate the least significant set bit by unsigned negation and AND, multiply modulo 2^64 by 0x03f79d71b4ca8b09 and use the high six bits to index the matching table. The theorem states the zero result and specifies both the first set bit and that every lower position is clear. The driver scans independently with a position mask and returns the full width when the scan finds no set bit.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Go and Lean agreed with that oracle in both lowering modes on 258 boundary inputs and 60,000 seeded inputs, with 20,000 inputs each from seeds 17, 2718 and 65537 per mode. Go passed the control's zero test and all 64 single-bit words. The reversed scan failed every single-bit control case.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `ed63e7b541936acfea63646a4cc7bf317799192a2e86b9a83a8b2d44a531331a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `711a49bd4690952180548e83432cf419b90af4ce673b078aacd5f08425bd49a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc229039afc0adb0b159c2abfc55a70e349854bfb11443cd490bcbdc2e7d0bc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99d82d4a25ecb62a2916018001b43915a87aba3f5087b296f932face4a8af412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6ebb6b5380b8fb038c1414cb999bf9867c08b4d6bff3628735353402a08e53a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84b702c0f67929b5bd4379b9a8211cd0bbf2a5d36d2d975f4d2b6a82c88d914c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ef0fcefc617125c6a9fdcda518bf125b6f5cc268914f8e5805376f74014fef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb0cfa7fa8a3968cb47c0f13b315c83709741607266544cf2744472ea78f8353`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ac7c8a0d7f2003c57ca8681686e1b5e38778e5b3113ac404c2e72181514d789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a8da871754506abcb3e4caa6d599ae2c55ba476ce93ddf2b011d84273a26f20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0d420d1ebc466934df02b4aa5f388f8cdf2ab0de2cbd3e3c6dd06c8c23250d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85b99abd1bc99ce4a2b4dc15ba0d211360f6c3842d889660aa0476f587678fd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e91d18edb6c7b579b0cad6d58e0e481378a77e3e45c9787f566568bbbab62745`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08adea7df99bdb4ade00de61bde9dc0fc6d6a0f35dfc24645692b089a0e3927d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58903497d7536be5f6a04444cbdc2388035dcb0173a6fb6b9c07f7c426cff2eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87e6e634185db7cb4812aebbf645bd14054d89921493a7147d25e1b6ea2516e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0ed4807075e15209704346a5d30a71fe5d848e02e38cc273f844ede62dc971a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43c6eb7500da15d6148595c4e9060a0a23da9ffb3d5ba815163a9b3e529aab33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d620e8afb1c3cff34ea91235f5d105836b6ed15146702a0e6ae5cbbdf66eaf88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcb11f07bb9e77bc5d29432c5d7558f719b5ca96d153d2cd16d8f3741c5dfe91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b151a25d13941c4f48a63be1de2e5f7b6ce4c3a57f9a1e64df73a1d560ccd64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9899016772c202fb7b0fca2dd8db282b0298be2871fb30a83cb8b5eb62614794`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bd7a1315df0c232152c3e61910679ebc34356de552a116d8548ed8d94c25ec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5982a0a1ad6d8624dfbc962b9d85b7f97a39529b576a611ac5396dea558f2789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `544b2cfc1473489c596c95fd822630a26835d7bb2420676e149ebfce140ecc18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6e94a0410114891283fcbf77332dd6038fd34afec7e7b57ad1587b2b73de019`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `269a51f08a3809adb16bbae775cf75459a445af1f7e5fa62df78b32867f42133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9c7f4eec606576ded5b27339f3b73fb37ea6d7dfbde349159df22c16019b58a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `289fa419b5e61d3bbba152e231e5f8231f7fedd80b2b40c3d8dfb7635871e3ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38f00ba57fc5589923520ff419afccfb2c24ec2e4012b7e7bcf4f1b187d655c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2565ae4a1dda468093fdbc69c4dd1b1033f51192d2eab585af039a2ffa142c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54b31d1eaed62e51e8a0776c37ba6ad363871d09f33d184dfc0efde2a4f45275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff0efcc830ce4711d0f1fc1b5e27d72f7df73a07d19556981751d8807405ad8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf5431dbc9fe8d36f84b7eeb2b0ed898356641fbd3b1346027d7bdf946aa5ca3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef9bc9c0c131992d67712cafd0dc757471f5cc0499954c2beedbf39de429c31f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaf1961fb011cc11c1ccac570dee967d2864bbe459d0cf5039c630fe5e6c9de9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ed98151f3d62df87a87108ad9df0ca426f6f2cc6eb5d15f06127a532c07dfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89c1825e9208335aa23799ee5bc02cf96783a43808c49ec9463b498f0e02d8a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10318e96c9a77f8fb8bbc38ec0836118296cd75044b0c112dd9dec6d7f38e99d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7c92f15b044bd05afd1be7bd6e43de8a65d88ee43ed28415746ee8d1f7c1285`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b86d9ce492b00225c7b048f859e880dd4d590b41933274e30b6a009ba00275c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4b7d2117c74344d8a58a46de1dbc7737ccb854142b2b08040eb325c5654485`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dc46592d62f359800e451d2bb150d8263e03a734b86f38bdca228baacbe4836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75a2e7b3be1e947592bb4f92ac482bf5c3cbf519d3112f80dbdffc923d103f0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d35f7e68e0b9cb682b5cd6af7c5cd7cb6d5c5301852c2781849d90ddcfb230`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb06815739876edb70f71a87263e38e2aa629f3e8d3ec0017b8d3db04e819136`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28c10bb322360eff8588056674b4f92d1b2dc16440e17677ead36900eeec3636`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01bae21c1c6bcb1beb4c7cefcd3982fe87c869e76e9bc6d55380be8c179cfdd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3af6cb399207ee65d5232cb73621066599215eb68f4534d89fb0c869ef9801d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df33531d81017c2b047fbfb07f4f2cfe354b5ffcf144902ad3491b61b45881f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba82c5850e2e41a81848b2ae7a3f87fa949a3fced1ab8e9ec77810ad5a3cb62b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f1646764fb60431b0bf9cc1ad9d258eec7053edd63344f27bcdc2c4f1a13bed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00ba15f99e5a54a46ea4ef54a06b31ebbef12c8bc2f011ea6c34d8c83adb75e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4899e1101a93dba4f1e12c0119ad5ac1c6febb97ad3e571a1f26609fcd272e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c9144627ceb3ee1db2da011b2d37b87d9766e6caeec42c47298dbf00a076a1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbbb02920d142a0b19218cdf8918917957b9e94d7eb22e7679eb8bf8137550d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f636ecd0e4354a29b1c6dde9f36dcb1d4624aa134691cab61e662a35611db45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aeb1ec142a5cfbab8d6912bf5972eecac55583405a77c25b141b0f6cc777786c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8a69d58bea38dfe3ce9941eb038c2ea3813313fe38838df525f2054e513e951`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7710d95361793641a26c5a3c19c23f7d34fedba9952b20d95d3d5714e3f3c4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f10282a5fefd2078143ea959e453a8953499d41f9790fe54542b7f0a6383aff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7de8967bce92bb20964762b6a82664ff314b5386d2070aaa8880172d7b937fb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb7c8570f2c72fbc6ccbce5f726c086ab1a99c79cb4261bb80fe2a58d71918e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce454ecc5290591046bd6cbbc9201dad5ee943cc18664009fa39152ca210996c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6bd03b12093ba624f4772bcd37b78f1ff6ad55bad2167faebf36badb4a43566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cfcd8453f9eb1a2f58a2b86ed83b668823680f499f8ec13e613604b5d79629a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36adb238f7a4699ef380d1424933c4ecb99aa5c45357c018e0abc1cccac865c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c259c0585f15e1ba76a25e1e73aa6c6e0cb473c25b81e7a7d6642987b1bb41de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8765a29ce931a96a3a513593fa3be344cfd65e1602ebb4737caa08fbfafb2f69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae4f18989747e57748f125c0bb93ba3a24977587c1aa4d8ffa4f92fdb0b612f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b21b2b397643f40c1502431aa0190254bb88a1379433f99846e3803a900fa467`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d058588964d20a80a61cbce18c0ba1f4520206c2fd0b2be8e2306943fdd3695`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7865adaec017fb91f8fa0d5f71652ffadf88b126c2572c10d4a76a0f912371e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f38d622b23cd061cda930e69103844f9e984682c511d39122f7885cc1a0116a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25a0803043b253502aeef7f56e309c6179aaabe80ab98c86fe1a2ea4ae296e13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6f160bc23228b2ad0a14f2ed5bf2f348b44a098e6ae7c30e6aebca3deda6d7b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37a0b42c5a57659ace5ab6e704db1b690206d43778954d6367b0d6d97b8ece10`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0792c1f11f2734c8da571e0fddca67e1d77b3ad74d38e13fa19508b966d50bb5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2b53dde6980f38883ebf2b0e88b864e37e0afb0b93294f1366a13cb5f7695b0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f79aa1d8cd740886d72d5c032635da2d204c343af353c534f0e81e4b1acfd907`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cd1001efe665f51ed8dbf2655de9df6b70b2fb8f8a54e4fec83c5f2d2716ccf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ac3b2a079fe27bb2f281285278f9d68eb00c6bd064b5d616f1a7fd554d801f6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8330aeddf192e0a439d40a3499e49837ad772a68793ac278f78dc129f0fc160a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef7c9d3f18afe52d334583badb8f923341d552baf4ca0f241f2ce6364d3f3ccf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36a9f5c669c278afa8b4f3782e13578c044686c29d127ab84289bf0f3fccab10`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf4c6a6aeaa0b4dbc330b4988c296d1516d9f16984df16a92e0fa1976d86aea2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `baf7bda711d6cccc53a4a517e9e9b75a8b5240161ff1174f233a1246f1ca680a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8afe11e475dfb5c4ec3f0f123d556233cac8e6f38700a7c21d84061fcc1c7b7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `574b08c51507973416d513b1f46b342d8d22eab997b7112e51daf76dcf347fbc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15c24e4596bf71ae9778a0270584632e34ff56fe8d15bac21406d9b9ad494005`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c44bed08060b07b8ab9318b3d3737a0a77238b94fdcfa4bb73384eea35a8c6a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `51e7abb634d56fc834070901b93fa750aafd9f1ba2b19d8b2b44d265ca0a25a4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4702ffcd7b9292f40c5b9c89202f06b526f1f4ac6b673e9fa7bee5fe6f70f08e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a386512d87a9dc08ad95fe6c79ee1990bc470c050976a16a0984b5c3d59d773`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b0b479fa2d6ad490d64a73c46fa0c36c4913eed208aab1812440a38a20ae6d8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d63083d46d1fe8bd0ec442002c258171d6bf071867b11057416e6dd9ead97347`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9013aa8fbf403091dd83b0a002af714c0209e32f7a8f6e988ae720b014d63cc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d80ee324ffea9a441d1a842e633df37778c0931e3a1710112fffaa7b1b16465f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2c339c7ace055abcc1eb1efe000c54965e6b534943eff47234fd9b6a2dd0d96`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c51a0d9ef86359b69826898a2651657b4bf3c55e9c8ec4991bcb542a800a0ab9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9480c21f79840648648242bb23ef4a68fb99d78b887f7a678b2629282f983868`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc77703bc184201b6813cd82663db258dad51eefe49ea9ad529ddfec080c6e1d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03b05d00761e51f4f6e6ebde40b316fd9f0c72ad09a00ad6b9d35c785a1129bd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d550eb6853a9b41909564cad5c5dcfba0b63fa2658636f0f3031e4e1391ddac1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c1d30b431f86b36c40c9611b4678f4994439302cc1f3c814f5fd02b0a948b8f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fa052fbb724977c33d5d0f5c83dd72483ef1c8175387584d987b67eb7d53e19`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53ed6364e34c995e1010a7906f3c51e33752f6a498faa31ba925fbc3f7c65203`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80b33832fd74ed2a3f42fbdde37339a2a017f2c489d2e8dc86e9ecfe1664334d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `086165e3dc1f9eef088a01b7b5618b0552c1a5650c97215e50bffc7fb5dbb5ca`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1517f07ebabbf3600fa5513765ac8c96bd695e25028c501ae189a9047bc71fb7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0e7e09d4ce049f0710cbdd2c35e678af32606b04eeac782c2d65987e955d91a7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9ca0607acaf0897ba6b1c0effea6e2a6e85267d5b0518c99a0c541a5c0a7e1c7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bfe2795f39508d1959abc477d88996dcd959d12141f48042a6dafd39a6102159`.

I checked Go 1.27.0's zero guard and de Bruijn lookup in `src/math/bits/bits.go`. The source uses the fixed uint64 product and the high six bits to select the table entry. The arm64 compiler listing shows RBIT and CLZ in the default driver and the de Bruijn table reference with intrinsics disabled. The Lean model preserves wrapping negation and multiplication. Its kernel proof isolates the first set bit and checks the decoder for every possible one-bit input. For an arbitrary nonzero word the theorem identifies the least set bit and proves that all lower bits are clear. Zero returns 64.

I ran `go run difftest/math/bits/trailingzeros64/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles matched the low-bit scan on 258 boundaries plus 20,000 generated words per seed 17, 2718, and 65537. The arm64 default profile permits compiler intrinsics, and the disabled profile exercises the source implementation.

I ran the shared `go run coverage/packages/math/bits/controls/TrailingZeros/main.go` in both profiles. This entry point passed zero and all 64 one-bit inputs. A mutant counting from the high end disagrees on all 64 one-bit inputs.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
