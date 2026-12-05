# Independent review of `sort.StringSlice.Len`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The proof gives the exact valid subslice width. Native controls exercise empty and nil cases as well as subslices whose backing capacity exceeds their length.

Evidence SHA-256: `4d9c66f63dc24010eff02a13f8a1089c3e50b6df93b2782e38b83509b17f1291`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/StringSliceLen.lean) · [Comparison](../../../difftest/sort/stringslicelen/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8bca0a40cb22f90917126ba200e0bfe26f06238caea553fedb1d7ad45bedc66f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `081c0269aa4e4fdde9f73a2bde7ae0add143f5e440c4fd9c178d08189a6d5f9f`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `020cba3662bfdddf40983183278ccb550db376f4895f660f2fa408c0305c9de7`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `87f6532a57202cc93258a69362baa21cd9472120a474939501c72dc83df6b7be`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3655f56be8e337230e6d3cdd97312e9371c8d0fd438eac1857eedaa7bbbeb3bb`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `df9acfe12fba820e01c4558f6e8669833f68ab71d37e87b22e7704677d8adc20`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `55228f2f12708ef5d361ba0f79fd6912f00eac0cfd24e0ce224fe66a79fecabf`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `38981b74908b942b3ebb3b7de5c8ca2826ecc656af4d3fc98009004e17eb1832`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `44e76c32366b3d7684cc1a637664f54f9d3d67fdcd332b8900afd3416e36c851`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c3aac93036d267c7c4cf23204b3a7ef701103a2a134667d9a499ac608d7dbbbb`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `65f8bea77569edfc72a12a7fc618c8c68cb249ea931e848835d6d4737f7148c1`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `c5501857f547cf30488fd94745c6d63e6dc7348be4ddea80818958143792e022`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `26eb91412ea77be74862413bf1e1b12af363f85869bf0953a7fce95c7fc2efcb`.

Go uses the visible slice length. The Lean subslice theorem covers valid bounds, and returning capacity failed three fixtures.

Pinned Go 1.27.0 and Lean agreed for 7 boundary cases and 60,000 samples across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40753bdea13e6bfd1771d54b084b4443439998aedee7c9552ef9ef421063d9e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cfd56d6722d6632f82115762f91660901686994c49fc8cd1cfb6458b60ec1ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9baf5a49506dd2f26a32ca85e79edb1237ceb9120a615d862faf0daefce6978e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33efc7932fd09223d4604f4ac9af70e67ceac62f5ded932db882427e4976424c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `087763fc0e79bd19bd407e65f034910f27e62b3150bc4bfebf52b750abfd8e6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8365b22ecd0596427d7fb7e8af45ec6b61173030bb3c000213981096c7a2186c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bfcc60d4054bcdc17853e7121723594bcf1cea319ed993e815070589c651056`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d431045e611e6e2ff0035f6b3a26c17c875c438d3fff2e93c90b2793a45036d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d3d2f1a92297ae194e369d5de870d09234c98e75bdf29119ee92d4db7d17cc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `200de4ae9bc47904ca308f9f8878007b33b25032042427defdf9a15a076ef2bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb3dd002949f97767eca5d12448f7544f654d96995993ca61d9a115d0b564dc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `531f579ee741b77097ea4e57cadf31b0721fc95cfbbb0b63d846ca7ea53598cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42f933d202c0fb6c27606663730637befe09f03e3b4510e5589793bad527d18f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91b0a64eac4c6a08193a496be02c2fc80520581003c10d900a3cc8b9a0d6feb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cecf817dba4ec4932f0c8440635ff4a9253d35d536c823ada3b3051102fa159`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e1a2720a62501de29303b1808c151646561ca9dd641f055c10b02c84f6f7cbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f49396e346eb517878264f0c4dbb3bca3c05ef58e63954f027cae16baeef70f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8f228fc31e65cf88a4db8637d1dd090a9123ffd190d78f4d72365d9533ae613`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ced5f717af0755c4d6dadaf0f7f63d0af242be30612f3f70725d704a68fe5556`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf996c52a7d7ee1d2c2305338af071a945cbaca3dfe729eb1a8611386895baf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `001abb7b42f814757f43a1f7976b38a577b6ef25cf9c71c1b66f5246ed50abb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99d71080bdd5f6f5257c99ad933ebe3f85a5bc66b7394d65bf329a258fa81b59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9627e35ffb886ff79409d60f3c6ca459643348fb8d9f5b4294fb9906c4ea21bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d6c8325fb084db76b04f6d7129a3c7cc3650e25adc5e32486f1a14b645d8026`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7881a38615f5b03ef5a8ea203475230922b34cc1199ee5b048554a3c427efe68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab10f496d88bb0c13791dfddbf151586d8950aa21de13298f14634755769bd10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e3970779a0766f645a77f77e5a9be000eb22d0c669019ce36c4db643af6b881`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e83bd771c4272e71163b16f2ba578dd86fee1dba655e22bbc516357eaba0540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95bf5b6f19a2ad63bc9c6a3217d2fde409064a335adb617c7bea7b9f74b07661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f642e707e60469a3fce36153fb9e76a34c5ed75872ccd26c1802dcca002b4ef7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f5b89b10b1309b6f5502851e889478969da66f04da6cdfe4d9716ea917112c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dd3c3db6486e365e7202b2a1736022409f08a88b68d983e1a923658ea337aca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ac7ab6429aefe8f69d957742454411b6e2e7a568830c93f2df765f0601a0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2efa45a3deb4417a3f2fd7a8de24959d0b791243b1069331908cc2025cc41a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9b6296fb3a140a04e78a42f00e3264cd1b80ce811f735f7b6c44ce8071d8108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d19959f40c7661cd87ad990bab541f360cfa0411bfeacd45738a1ea13f2b4845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8703fef8956e2d41610e5ec58920d4b3be59407cddde409352889064f165d01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35416e82782ae030c9543c8f7f7c45664128bca10c5c73cf3494ada66ef6416b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f5b4dad77cc5a60fc574ab995629227fcdb657f85c28aef78aa9f11c7d6fc48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6704b797571e27a22383ab6277425b7319b03cd58ce40163faa7cd5cc558bd11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11e2cfccd124da690d008e67fb31c94dd61e56215ab5e4740c92e1659bf1a0a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ead1e113b00583f762df0a89dd78b9c1b6dbc4280413d61c6432f0bd1ac44bbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a46f694e6c40e3a04f98c456b90f79d18e2b6047c9c8e641a1d6969750a01e1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fb619b42db8ff1f40c84250734f5b0d27804533c17fc0e139d005197269d2a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47e47783adb9661431c8f36d0a1a635cccb89e7df431785501ad2bd61e1f52a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4281d76b6849c52d8447dae9d69fae41c8b7d2f818525291438508f73ac71a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b2e919c25f4fe6b1f0ef2d28e26067fa92bcc8eb5579272e146d436a7046dee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bd659e7b2e522076364df0eb7be29b0163a7075d897ea93d20dbe8b01197213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d87ab5a0c72d071a9df21b0e602bf4cd598d7fb92e44f588e6eb6f896fd0ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93ea41fd9bf96253cd11daa909e08ae799ca559a924807d6e2c2887bed391077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd716497c048dea1ac6e697b7ced0866a4dd824a5bbdbcb37996e51c43ef4a23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d241fb773b1932349a9553b9145bd8d1900faec9b14110aab1b30fc9d44839f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8da4a08c4d3fc3380eefecf7d187521e115c5994919c901713b797ea3c0d890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `038c2c69a331e16a96738ba6f792b9d545a9ec285b81a8fe486160226c860756`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04947d1bf1985004ecf0e88535020407c54191c13cf19f956c01228655552aa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b626de55b757ce1cab213f6118db8b89124a4f866eede30742604ef7eeff603`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b30664bc94e043034e3ef28a287481f013f8cdac651f7fd9bc842954108f8b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3db14b12f766542433af6fd4f8e590becb285380ef9e894d2621321f76e17a8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2e27d718f7c3b26e1ad2488e182c24a2eadfd10452bdec00b458503346e5ea6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6a646d5619d7f968e412eb9b0647a099d4b0122788eb7dbe5bee25aff366030`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5acb2245e746cc2db8ea0b34147e2fc9d9fa2a0958561face5dd5a888b7a825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7215e972181420931f124067b72d8515294edf60dbca3d0538af69947c3a2519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a4dc6ad02b652da264fc53ff87f8b0d5a55b2654911f0f032593a3a57cc4618`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `015e86cdf2544542d55f77051cf069edbeaa638a3643e0b7518b9bc2e1348828`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f233c1477820ee48971a5e9085f3464f1f8483c4a82231aceacd36ffaec3a8e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51dea15bb5baaf79fcc74995f23fc30095040f1326ee60514c6139e13dc970f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0de593fe73b968408adba8d98a4da4a85233c448d4c10994c521e5b2f7b94c10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ce8d0975b745be7515f69c681f5317ad231fd0dda0e93b723f673dd5e57b3cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92475fed6c367ae0109398fb98ddfeb2f677bacf0023f5ae63776d2669673bf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0383e81dfe8f16e2dc30021a8f0ad325668325377e8719b0c8ffbb4291de1e49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `972d37d70340f5ef246ff846fe146771d5f8fbe1dd0e50e18f7c21fd98983dc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0dc345177beffa52bd554663cfeb9243e67cbe82991acfb86d04088df39340b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68c9fd7c003276fb53d5cb6da3d45b399c905279c57ca340f15e79a3bc837c19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b48ea1d271d780e203393330b0995014895523d430a4018e392f9f9b258ca15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0177e6f1c1977fe4555f127f17f6d80d0d0e08eba84c90935f896069204fae8f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81671db476ac67ed49238dcb53155c8ea238ef8f8d9c8e32e8b143fce9a9bdbd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0054e8742b7e14309333375043ee01995f4fbad19ada2b9ecf1ba8e00e067022`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb0e18be59eb4d55d7bd9b8e2ecfbe3ebf63bd226fa530ceb14fd3421f6544ba`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `583530a9a7a5f683684472d90e8d292084495c7aac5b233a78532706eae070ce`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `622309f4381550e503ee9306ca3c26c7aa8d2366340bd5096a29536d241c9ac6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8150707df8a873f788081dfbaac8324f421481d95bfe30ba15e2c8d2d35d9a0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5235feef7489aee5eb46c6bac2d73443e96486ddc21ea1e34058420dfb5fc534`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c716a489661755b9fc894fcc6051ed94b571e8935f787bac2af3b4ab3fcbcc6c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee8c49019690a50771a23bb9dada2ba7501c81bd7fbe1ff628d6a00699a7dca3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8c943de7f4f97a27dd8fb6d629bbea1ec98b9db1d3b0492e0507ab0f92ab12e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b7312295fddb782b194ccbe6d4a0a43697976f82ad8caeb4186449cf1f6ffde`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d701e5b527cff3b6e4f525f43a11e8df867f58c32e8c197fddeac221aacd0c35`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6720c6dd027b91671621f81899352167518de6e100731e974fc6525808ccfcdb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc4e32582fd617daedcb930cd6b2fa917307fd34521413b00913084fe08c987c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b39bed915e94f052714c10d289eaa1c0a27229d737601dffcd80dcb4a424a607`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11c65ec0367ebdd82175d05e41eec6d83b5bb73e01875785e64b14d158180f90`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7175651f90ece359dcd8174f02b9181e3fcc33314dd28ac504a64adcbb39d863`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ab6ab6f24c88962def6b9a4fc8413a58f92c3a3d9fe32c2ab7b5ddc023a16025`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `508290beb6e02482bf3305d50cbede7d9452fbe7b2e46879e4f7857ab15c2ee4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `100e667aa3d25adfee4160da1d705bbed61c57e61cd75d4ec08492d836690da9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e680a2d6131c16140c9d94b62ce12f753cd2d0420e3cb698f7d82ae19ab1b32`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce1ec4dc4047b48bc906ec0c680c4cded6f9b8a9cf71761fd158f7b1b2336563`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3dc5d287e257738d066f33e8be5af1d31877e9e6e57bb22b12d55a4d19dff360`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbffd3443858fb63f252ab3b474ca30178834c5ff33e920c1913f01c5a08caac`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4b5d538744f8ef0a7aeb365157ae606ea685497c423faa2664d6337fc67f39d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79e7544c4c0e6add7fc7028536e6c28e282399bc20e50368f14682d3642e93d9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f96fa11afa6fdb0dc7b841e96b1989e93beb23ac59ef051866e7244d985c9a16`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a06f5e81de71470750f582ffc7514ecaa690d335181db8aa3e8a4556da55d3f6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47552c11ef055dfc99138e5f509c144cd5f76b968fffd7733419aa7db20094f2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `212755f057760288e7019f264a4af2a072910ae211ebaae43d220152559a9f36`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `965698d7ef3a72113aa32334abc4b06ea8792c4a8fdac219ede91f209b145a98`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79a5d2e55f4b0b64c966ccd7b99e361da90a236034101d9904d80f385b135cd3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f863c7e7ed886106cd1cc76114439b5973073be8c8abc7e2a981407f7d62eba6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58edad7f24baf63e14d9f6098b1d575b7b88397759ddc41f64158b684a1c461c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2fa20b5b571905417f31039e0e0fe4cd2660e20210ec2141c416f010dd0916c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a3739859ab281db249767fd0ec42c0395fa8e53300b15b5c9f728067a3ab758`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ccc5bd84629b6e6b9c2136450a3475ce1ebc04d3c192ca08a746eb71b308594c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b8197cf0384877f5a7e39c9f7096139a967ded4f917a314898f59106bc13124`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cc87efa65a49c2d5a3fdd81902680044e782fba77468d3b330af91fe53980f3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcc19a4fafa911ad7f618627bda6ac605d0fe04844137e6f7eb5585f40757bcc`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be1854de08cc6ef93e20e14d24da1a7da2aa51d0987e6dd08c17b4a540f029b0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0b2a4b04cfe8aa8e0117a8238a0c4629480d9281c43d8ee7cb888bf27d46512`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15e0e796e94ae18cb3683fb780067c04fc3fb8b1a36b8f1f52f887b5ab992837`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c164284ade8923fe4420f976839bf037dc712f90be9adb144f8fc2f3b790d45c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f08b1d4f64eed112a3954d08c54957069a266bd4734df77945c49a30178273c8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f40ecf18115a97acdd595739cd24511d3c50309c8277728ce277a6a62089d1a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27521b4d9594b8019fbc3c5b87101568cae83cdbd7fd6ec1d8d2115bbc65fd6e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3116189c58e49d0bb5b00f2b859cf79933eddb273bf554e16ffa1ec32e72b07`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e1a2ce2f576ea9d8f42b4492b7a837cb32e5ba99e41afe64be4b100b9b2ae7d`.

Go returns the built-in slice length. The Lean theorem proves the length of the corresponding list view is the difference between the valid upper and lower bounds. The Go driver constructs two-index subslices, including nil and empty views. It evaluates length by arithmetic on the bounds and exercises backing lengths from 0 through 256. Slice capacity and storage identity are outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L155-L158) · [Lean model](../../../lean/GoLean/Sort/StringSliceLen.lean) · [Differential comparison](../../../difftest/sort/stringslicelen/check.go)

Go 1.27.0 and Lean agreed on seven boundary cases and 60,000 samples on darwin/arm64, with 20,000 each from seeds 17, 2718 and 65537. Go passed six independent fixtures. Returning the slice capacity failed three, including a nonnil empty view with spare capacity. [Reviewer control](controls/StringSlice/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/StringSlice/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 7 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/StringSliceLen.lean) · [Comparison](../../../difftest/sort/stringslicelen/check.go) · [Control](../../../coverage/packages/sort/controls/StringSlice/main.go)

Previous evidence SHA-256 `4003501bd6477098e8cc0b2cef4575b483630fa59c255958ebf91da6504dd77d`.

Previous evidence digest `c1c3cf7b679ce0512c182e76e32b3bcf399e28befc5098dd92dc244378ede52d`.
