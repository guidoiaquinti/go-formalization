# Independent review of `bytes.Buffer.ReadRune`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferReadRune.lean) · [Comparison](../../../difftest/bytes/buffer-read-rune/check.go)

Evidence SHA-256: `fe9df79d679118fe3a22b10afeadd6c745b9ea0fdf392ebaf6cc79b6533ce9f8`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2335dd483b83b9cf484ea83305a96fcf5e5602190ddbae8b074cdcbfdf73be71`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1981180ebd69257817622c69ccf9070943c9547db43822da4dd4c5cacba1af38`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e1902575eb4881e3bbab5bea1d07bedb2ef0e589477fdbe6a2d12ef6b2f097e3`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9320c06563bb4dd21680f550ffa93051a2ac498db0827fe2ccf6fd3b6d752d6e`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `629c3df3608699e90b75b7046f294922b5bf44bbf8d818979a51ba4a9038b0f3`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `933c71a2cc3af5751071b9ec40a228dcfb0556cf65593795fe03435a82eef12d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `54fd086cf90407a8769beacebd43487592f72778d09e112653618a617e1d1e89`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `2decf29a2ce2db9ea2e0a637a95805a0e06d8eb45086fb7942db83bd31a1cfb2`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `7846b09d3a2eb4367a5272871eb63bc63b8f05a3ecb62435e4c7fd9e5c2e1fd1`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `029b76ed4b4d3c712d16360b294b98bdf667e2dcc9ca6ac80e01cf3bc9c9c08a`.

I independently replayed 68,668 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64. The registered control passed. The reviewed model, driver and control match the integrated scoped files. The fixture observations and mutation results below still apply. Previous digest `b4650969ea71f845059ea1e5ebfad1e7d72b9c3ae61532d6b0953fa06cbce2ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2507218e3e374e9115b6a51e4c3f1bd37fc53887a5b213e78b02f54d3c079f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36f3aae394e6d4f18870744c649f85a57a12ace256f326e11bcee7342e0ad8b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c53ca7ee739dfebc1e9eaac39ac5d6528dd6d6c0d6a313e96d6fee3a54c025b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c14ffad7a49c01d95a86abbfb3abbd721df49ebfd508b817d4898bc4e800ae15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98cfaa86b19cf33e3a53418a8501ea00ee46463c109e019d62f35e6c2a9f7502`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f04e902f8a8cd8b3670740535d66b1d172b7616c2ebaa158fd1019323f87967`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17801adac0b48b627c5eee9dac54cf1da83cba235b377f5e79e1e5d797cba7b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `808e96ff89981820ac591d25ef89a3fda838bf5a24ddacaf7b7af91fe8159f7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00ec2a8b92a6b6f569e62fc5b9266924069cc59dc1ab35c9645eca5d8cd75bc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `777c10a1e356c2a5d1c0a3cccebb2815e25c1704ed753a4a092f86b3c1b1aaf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `070642aec67de628d9e489dfc5b14f4870bc8ee6043f3653afafe479193d91ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32c2845cc29322a67218556eac47bfd9ce1c93d0c756b347d4748d9c2d7f0a3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88af72772471b6b506bf3d7915fc73a882aa2a436988e06cb19fe20fd6659d04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61ce763be3ae84cea4a25247e12aa6a1ff4d7d8fc7b39ab2054fdec814dd1cdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `644f9b45c156750273e2c29d780951314263525503c5bcc4f5b2a5a4b5ea45c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a005b4d56a6bb4e2dd40955cc9c9755f93d656c9c16baaa36dfefe41f86b1e52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88d0cf569e281d4e8b0700ecf23fcba767475ae075d2be52f836d1012129ad31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cc20b878d710969fa57e672a13b10feb06f69e4f99af18bd5ba3add52f5d182`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98b090665ab59df19d27d6d86378b1cd31d975ea74356c268172a02fabefa7c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bdbb261286d20be27267838ad7856ac527141a9e0c4f5e166d531fb5ce3c429`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27150cb519af9d8d338bfdf3346869255cc1ab843f3ef59ca2b965f04525c3ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52dc2e64dfabcb3da829b0842e66fb834783de77e36dc10977d07a8fb51824e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f67c90d8348c3054aa4a29a7178927af47847aef1f9cc09d9fe2eae2bbff3f36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6037fa0794356663594e593777da806755f381b21b50f7b61fbb1d21a6807ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36713bf9a17fa61a7bfeb9c8839b428254fe36645c33ae97b3ad5111b585c84a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01d513a82c97380931c9fe001c9dff556105a1af5125fcccc3d51c63a74c85b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b1948bc83e9e324e1d247ec634772c68a06834cdbeb6469d89669aa4f0a1023`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a57d64dbd694142657cb5ccc2af996f463b1ef5bddd7c77ab25430fc0289a635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2001b608acd9c4c86ae199d36789392a20a5d8e315af82bd7a72d9815cf17f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c1ae47ae7a62e5a6626ffaf461c4743690c42870a3d1d2e066cb21947cc7035`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `809ebb6b9a7e89a288b8f4e34bf030ed3e62970a6f7c5720a208149820f2a7b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aa3dd195192e5ac1763aca28eaf693e02b557c6cb9dd49e8615e809a80c9808`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93cf6e51504db00b04789d86751fa9088f985b7d39b7ca836383fe1b9030a717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2eac792c97c7ba6551c310bb595704379ed9a7c8ae08bd9c53564b5ba7992c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7797f2887ad30bedfcb40398072e1b8cccbd06e37097bf53be73eddc8c96d5a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `940e5004ae3ce0e6cfd17e5cb6432bfd476cd2a98b9fc488c7a3a845c904de39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d197937f28bdb25d527bca6ea1b2a8827dd3c40f58d08014223ca21558cbf1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8393823538a4c5aee7c6eeff0c910dfaf7572960b05bb8fb783f36416306a443`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `466595c554641dad65193daa0b9df907cc02aed83bec46ebc273bfae29131402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b12a57365baf461878da22603dd517cfeae35ad3cd7e82c735759d620babed9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56a20e5440141953348c913c9e4bc8b838fd5da9ae2ae8605f12ff2066012ec0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `457cf97610c23bdfef69ec726efc2e7f87c602bf2461a17670ed4dc2063cb40b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecbab638eb50530e185159961289a8bd834c34d8f52359655c15915fb307fbe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e049114449f708146f96dd3e2c333734cde78e02f9d099edd1db181708dbe5bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f3d01a7bfca258ab664b2c3cf275724b0e9dccdb9f42e426a15cfe2531ca27f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6feb171b77301e63df859ff9d75ab7fce6ad8b961155abcd267906237b33a66a`.

The pinned method advances by the decoded width and records that width as its read operation. A malformed byte returns RuneError at width one, while an encoded RuneError has width three. On exhaustion, the method resets the buffer and returns rune zero, width zero and the exact `io.EOF` sentinel. Nil receivers trigger the runtime pointer panic.

The darwin/arm64 Go and Lean comparison passed 68,668 boundaries and 60,000 seeded cases from seeds 17, 2718 and 65537. The independent control passed 15 native and Lean fixtures, spanning ASCII, two- through four-byte runes, surrogate and out-of-range sequences, truncation, overlong forms, and a prior byte read into a rune. UnreadByte replays the last raw byte, while UnreadRune rewinds the entire previous width. Omitting the EOF reset failed two fixtures, assigning width three to all RuneError outcomes failed five, and conflating the byte and rune rewinds failed four.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/bytes/buffer-read-rune/review
```

[Model](../../../lean/GoLean/Bytes/BufferReadRune.lean) · [Comparison](../../../difftest/bytes/buffer-read-rune/check.go) · [Independent control](../../../difftest/bytes/buffer-read-rune/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
