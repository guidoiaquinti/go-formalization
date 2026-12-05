# Independent review of `unicode/utf8.RuneCountInString`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `9d269f28b309b9191211d8de04ffa3c28631db2f74e4535eff1f22aac9bf2a7b`


## Independent replay

The string range counts one step per decoded width. The Lean recurrence implements the same lead and continuation ranges, including rejecting overlong, surrogate, out-of-range and truncated sequences with width one. Each step removes at least one byte, giving the registered length bound. The native control passed nine counts and the bound. Returning byte length failed three fixtures, and counting only rune starts failed five. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L447) · [Lean model](../../../../lean/GoLean/Unicode/Utf8/RuneCount.lean)

The comparison passed 65,822 boundary cases and 60,000 cases across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed. [Comparison](../../../../difftest/unicode/utf8/rune-count/check.go) · [Reviewer control](../../../../coverage/packages/unicode/utf8/controls/RuneCount/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/RuneCount.lean) · [Comparison](../../../../difftest/unicode/utf8/rune-count/check.go)

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `85c7b4a5e338b2100a9e05c6404f1eecd25bbe97d59912eba35ba5e8559dc848`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `49396c8bbd351818794467d1149758be730dcd065a2fc16b045cc56be97bad48`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `01954a29f83a781c0624a78ef398386d4485cbe3ffd329c51c7bcb6a80297325`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `410d3a754f7686ad566aa19ae72ee1b3e7974e652d92cc2036156ea98a15ca63`.

## Independent review, 2026-11-28

Go's range advances by the next decoded width, including one byte for a malformed sequence. Lean proves the step law and byte-length bound. The shared oracle checks both public operations on raw bytes, encoded runes and mixed inputs. In nine controls, byte counting failed three and RuneStart counting failed five.

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 65,822 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `77c1c4b1c61dcb4ef694059760148717c2a572359050c3b0068ae39a2566ee82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e7f2804fe41e56a19148549bf425a2463e7d9ddb40e36f7bfd60457227cfc51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1a5b9a97efe06ca4034aae8a57ac7f463c80fbc9dd033528ebfecd638e60e6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ba9ce6c7539449ac3999c0ab9dcbb35456f407cb2448555466f3da66bd1a9b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b41be1e7ab0efaea3bc16983764b619ca0b1c9f5643b1611af1fab8e9eac3ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fb094d5edaf9d305faf612b3c13e7d59db449de908d05e11d2cd216127194bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6e5f29d58622a7d960232822ffc3dd9b151f17176f53d6d7a1de847822f4e3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `613d8515cd8657a60c878eb68c65b8535b258b7d76f31ac24aac2fc2ae41c1ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8394b005225fd2e7777ccbf3fd39f139339147d4b9b430a6115aab4254896d31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f9bafe5d60de439f05e01df2f32678780c4427187e98e73b9324471281e320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2050ae483e6a3faeecb02bb63e591385777120d8538bdb9fbdb16884d83414fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2523663f316a7bbb225aac3fed0e0678109a8ca5d2f7677f30b971703deb3a59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f60ab03188a38869ebd975d85f85286b90925c3cf90faae64ae3a39532bc20c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dade8fa958e51b83af76874860e05f1f1cae2af4b9c0af233c7de3d7c4fc3a54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a81ce499223af739889758941280ffce5b94a4c41941be74ad2efc3f04b01c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd20c4baa8f3d0fc60a27e7fe85f7588f9772b0b17eeb4f337ff46dc1aba839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94deab7c51085b088fd95a16dcded98b6880b7070dd50a87631a03653276b2d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `486de28c0a899c4618341e933e81fc4358799c8f943c995651763659bb3b54ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a24122799433c7252baee38bd83178a6f35ed5814c66eeb0e0e51f128cf64b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee81ce488a8b7e60c9d4454ad04d32670973aba55c2ebb29e0847649021ebd05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10191432c9e95ef5563c555104d0a54b2e01210463ff53b1704a830297ac7557`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ff139f8b583b19409865240b1f944c81cd36615d12d6dd1b5cb1307ae597e4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d96451652753f94d865e2fc459dc67f04fe598ddf5c132649ca2ed8ea5aa130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d22340c05c5a0cf60b37525d222539c22b3695e74c9a78b35730ce9d2bbd1b0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5cf782a0f309c511d9cb414ac4ca7c8487f25843dbd082d9d90b2435b28de9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9907dca8f6043ccb13665634b59ebef0a24cd468bb8879f931049430e9d1710`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc820e714c43ae12c59d97dea24cda29465589c6bf0096bab9d5ab664d3387ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d076ad52fdea7e51dd31e358dc8b5be973bca3329f7654a52241c072a6a27138`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59973fcabe3563523361aba1945572e20a0ae4f7aa2eb5f182f796faaf6e3883`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6820b01289cf5c3861629da2f291345df9def13052e16672b1d2bf8335900d0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7555017a1cb19361df036b85ee87e264351ddcccb7f142bdf9991c30869d384e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48ba5d59bba2ba86fdebd39c490b5053ff97da74100fe3bc6d792bf4dce0cdff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c885cb5c161e92529b9c28abd37025f15d84990377726e1f3bdb214b78f6a6d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62dd7f640bf91ae53ca437bc0ba57598505e7db758ebd7988aced6a8448ddccf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aa602310fd4a0a38cb428659da07ecd7058207f4e63fe74f9bee62a58727446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f732c56c87a1b4848dde4342a756c66b2ad3d4c45d3098640e5a8dccc0e55935`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eb7b12e7b4e102024c63596db5558f5cd34c1bbb97c5e9f79cc92aef62b2330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86d42768dfcdfa6195e3cf9d7e748a98fff5e1c9cf592597205411d687f6d1eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab7ba5adb35f5fa89735716b2afd152719fa036c0e988ad8dd772c14d0128f15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55bdaa6e6de59ee90de5b6823275acf8637dae0b8e2e30d3b99f313ec7b1fe74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbd7df2945308f171bbfc52a1f879371bfd29c73ab9c80f5f5b7f0bc5103952a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8acc8496c33f3b8cdf6bf1b07adcb267fcb1b5f888e08cf20f1510c4e9caee93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `367f907e2460ef42f32b960946163cfcfc4f3355bd073257f70dc98da5bff2e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e99ab87cb520509751e0d1e40e6abdc83b526cdf19b154a7b6f92dc2f35f5d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86cd7c0862a2d80caadd8c80acad6c36fd92aeefaec00c04428bed9972e6f449`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `195191eb6076f37307af5dace4814bc201b12afd02555750ab7676d6bd5cfcaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fca8c3fd8d63274077e2d8af80012648657b1fb3135befbc7a76a059fb1bb6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `795ebeac39e0f45fc34ba9822b642410f1099044f96b2f44313cb96c788d69c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bcbc7cbf72520db3a857af8a858b492d128a9ee8db01e2ac7f801d84b12c6a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de3c4db682133851db1ebb28f1124adeeb2cbfb79f51c31b9bf0b8b008f2a056`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39751a618b1d02a41db51a941f6e1acedb519d4f774936c8370c77cca94a1596`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b44892807e6e3bb08acb1b13633a06073467a24456bc19cb43c2c76dd7a85ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b60508da4d38ac4d5b3c611fe4fc629aa251fc15f5bf6652b259dd7328c75b20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4fda44edc3b088c819764e4d5c9afed6351b2101170b475238035ee842ecc04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce454e61aef4e90db2ad15eb25ae9709518c3527fbc1f6867759b424e7025ae8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc2fbf23df221912614aec0b7aa5055e426a8b0ea0d26cadd09802f2cc5c7b46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c70169146a16825d788618eb453023f4a727ea298b832c241bdbbc049f11792d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a95cb8030ea41a1cc4d65ccfa320155265d215f704e3e6f7426197cc72200bcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5da4e56a6555be8ec6403c33657bdaed3d59ed90a8a9901b6e673a77d4367df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0783f3db193c2fd3d0dd763fb12876f9c1fb5f821897844d9f6497d99457bb9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `126356930e7a91e924d97eaad9b391cc901be69f555d6db491de2d424c58e021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `770bfc6e35e5f9504e7db3ae8a6d0fb9d0cdfd3da2e9f649821cbdfa80d0bea4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da7b3f344e15eee1112a41d9c401c6443e9e878595fcc7ae34142302b3263038`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `861eaafc024e4913e31328f7d792be4ef7581db78863e2c58d57356b8be370d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bae0c7b8eb2711636999cc9f349d13888e7f09df6278371b3110e224f50df86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcc0dba816573e1384a56c7b697e73ccc9620e0e9f993d9078ad0a7ee977c44a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90a10296b72d90317d01cfd2ed3a8b3280f4bd4ee9b1b8e53e8e593f72d62702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfe98a002a5e8d6bef67a99d039f9afe0b079dd29ffd606c0ea3229be8a96e1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1c6f898c3f2a56252b2de7b8bb084382e89bba39c35db662686279b6e08d384`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce865140786b14556c9a474608a5206460a7ac2b4de1a4b7ee69ae57fa346c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea2ffc011bb8a3453f2da75259e7a31568abe0fcdd9f27c25ec2f9e3802ba44d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e1411c746fce30b3542564697ed554396ca85428351dc5cde8946a505a16fa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9188393a01c77260aa92632d6e35c83ff903f1dc47e854aed8793e5b0eabbba5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f4937b8d3dd5f7265cd50b153b4e9be1ba13a8afd46c7be054936245e8ac550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76fa9c9fde0689371501188a45dabf1b5b51db171aea551dfffb9a66d7de0a3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a57627638720c870fd927b86918ec52a2070f53ff2fdd1602c4fd4860724a833`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a8bda760d48976535e681b6321de77a7941f6b7bc39c284a208fecc5e771943`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `125f9540990cac454a0eba3e54a36de3fc50c9a72b0e46e3e2b06a62b5f5546b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33c63130c3ff2d45fa5241f313756302ea3312ef50453f5acb168724ba3bb5ad`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf5db997434dcf1db4651f5563fc2973faf045ae19d5830f451eeb65b0dd8294`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e61466a143203c7ea3a8b651d93178c9d8b95fd74c27feff45ae0a175cc5f4c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fb55ca142ba67562bc086fd74c44dc22a69a95dad5a9284c559eb3d2782ee5c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eedf9b48caa1ceb8ec32b05b2e8ae6c00a66ac9f7b119c954330c3210acb0145`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25d1ba73457f9cf2ccbb31c70513e1fc7cae256d1e3f34647955724d3ddf3745`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a3a2d8683c351b39953ff5bac345f0b8d86cbc50a181090df878b44c8ce8645`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0347dbda3f426012ab349fc6e9901c692d9c573e429b10be9f2285aaa0b8fd64`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf02b81347d639273db2ff997e6021674d2489513b6b7c6547309e2aef77620d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2aebf63d672c2cbd269ea4d518ee0e7c3d1f61f17d11b9c4839829a32924633d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a0110fb6eb1ee99e30715a8063c3fd3b3d341ea9f43b55a52ce2328c9fe5242`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78c463fdc256cc1ec8ade4780cd95ccfa4e953f7b62377fad9ba53ea5332bd9d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21919f8f85e5dbef16c09c6216d17b447186c8eb727d05a50a68e22176d494cb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5915b3eb9c6659b5ae771e304c6ee9396ce912824f84444bd1c34fce55cc83d5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0265bff8318f4d178c6b926a3a9a72e8ef2118fc9c4952522967431060765966`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b995dd4749f68895fb806b9a778ee876ab77e3aff11b81a45253d8ce4d8e613`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `297f2bab929fd4de0be282aae389223d0a7a38637c2faea6be2bc8d11cfbbbb4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e5313358990242c1addc431bdbe95b73ced3410dc8759cd085231fc0bfded0b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a487d4c331ab44e36c8b3b9c1d12dcfd8630ca5f65bcd5a6aa15bf6bbbf8a009`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c9fb59c825c9975b5c1538ea479c2f412debf74d268490886f624caaacfea1e6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56d2d9d805576b79a77918a69700b30d0a4ffa78cf6a61f8f7f64bd8690e51b1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70f2933615af605dd64b00ab9b30ec5c23a5061244ea981972440f2e2bf80660`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `011ec04bc1c861ac33f9a58871ef506afad86be552ee05ec9ea354e0cc1a39ef`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `149988f1301023512236b0064b7e2fe016ea91e755ec93ce41b27dcabd39a9b5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6ab7eb0ff1a06ef46ca3d04d1933cd712aa7a9ef9e114bc08dc837b47ffcdaa`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d45ae0ed16fa67c3c12950e7280a7d5d6e90cce7fb20ecb50319db3ca6d51ba4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec402785f39cf17f922b3d4ea58b2da8e8786b472376b23a77d99135f866db3c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac32955f374527215f9a2fa0bac1e4bce7d1f66f4fa12acdbae572279937d95c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ef4f586cc76ad40d08ac0e9f53d62232927d19c2cc793aabd8a8f9202494986`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f15acc84932e817017e5c3f2e996561f6fb06d2d8427c5011d1af0df6f8bbbd`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e7f1a96135d7f8cfbef7ac6dec8a61ee02c2323b0bf78dbac24099921219889`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a6761e9259b8fd3edca15d0f32b1d8ee715e2d9657a0a983b5bf532f9f32233a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c655df635885372914adda6401baf2aabe3a7f7191b908a565b2772b8b2fc0e4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `84b7d05b9130925746c831152015ddce00b71e68d1953a96b02fdadbe72a7592`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a7a0e7cac1c7325aa32b85cba38e130a064666c2d60818034bbdacb344833aed`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b815757578e8ac052c11aaf536b1ec652abbe9cf5160c31ccd0dcea9bc32da6f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e87d41dfd42fccc9ccf47e35a2232c797b15f029032877deed60464e59cfc223`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6de5bbbfb0895bccbbcf87b514332af7fedfad9c7973ce6bd93dfa10861923c6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `64830834e9919d70908595be5f4fc922dd9133ec90a7e28deaa1b419d3d1b000`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d683ea0a4a16af5e0dd6fec77e5489acca42c633c5496748ad9cd6308da8d691`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6d74f070f011a83d94b662298acdf8c95c15095c6993ed6c6e64025a25405b9f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `be6cff371ae069af6ffb7ef35e1db80e53a61f8c45a37b2f337dad578a6cc30b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1f55e397f97082db7abd40d4afe1b515ac425226a4ade1f8a3828aaed7238bfd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `318100ff0b49cc9bada86ea923894d2af19b854389b7e27ba6469d14bd7a7e36`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `423ed064be9bb00cd84abf0058a297923eee85fdac3b10b16a28eb6353b19720`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5e1479948574ed4a8d446f7bfd297370795b6bcfdf06bd95c3bd70e27f7f5ffe`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d6dffc61d470b44b2b3f9a3082a738c285164d22699dccfe2aa0b190e803d4f8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bfbd0485ebb3551523f0294da9bbc149b827713cb01cd8c555fb0fae772b847a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e2e7283b9d4084d2fd98639c3a4260b94dd45c173c1d36f13322a55dc86e38b2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `763b26ab3101c9a2a74b9bd6f2b6a4169548959adae533325e6930ac0bbc792f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e96082626926c2d6e701e58eeeec616fe2415596e8de16397610d6d89afba376`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `99f1c544efd01f3bda874a6da8b675bf93819ff907462c9802384aae95cb501c`.

On 2026-11-26, I checked that the Go loop counts one iteration per runtime decoding step. The compiler advances one byte for ASCII and calls the runtime decoder for other bytes. The Lean model abstracts that decoder by its width and implements the same minimum-value, surrogate and upper-bound restrictions through equivalent byte ranges. The recurrence theorem consumes each decoded width, and the length bound follows because each iteration removes at least one byte. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L446-L452) · [Range lowering](https://github.com/golang/go/blob/go1.27.0/src/cmd/compile/internal/walk/range.go#L299-L355) · [Runtime decoder](https://github.com/golang/go/blob/go1.27.0/src/runtime/utf8.go#L51-L100)

The shared driver directly called both Go entry points and checked both Lean counts with an independent arithmetic scalar-width oracle. It passed 65,822 boundary inputs and 60,000 samples with seeds 17, 2718 and 65537 on Go 1.27.0, darwin/arm64. The independent reviewer program checked nine counts and the byte-length bound with zero real failures. Returning byte length failed three fixtures, and counting only rune-start bytes failed five. For E2 82 41 C3 A9, the malformed prefix contributes two iterations followed by ASCII A and é, for a total of four. [Reviewer program](controls/RuneCount/main.go)

```sh
make diff TARGET=unicode/utf8
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/unicode/utf8/controls/RuneCount/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `303133dd59d7f0fa618d5d5ace8e409692b5793d7144c37ec1424dc60c3784b3`.
