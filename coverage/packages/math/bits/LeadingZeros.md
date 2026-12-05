# Independent review of `math/bits.LeadingZeros`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the high-end zero run, including the full width at zero. The native fixtures distinguish the result from measuring the opposite end.

Evidence SHA-256: `d4bdd0e01c37c1a8ed5cd8c2d77cb6e1d38745575e05546abd3319196c7ba4d8`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Length.lean) · [Comparison](../../../../difftest/math/bits/leadingzeros/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `50d9fc8a05b0f145cbfd7712ef94827b16a0e512d722443108d16070e4914b55`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `df59edf7c4d6ea0a9cb11d5d18c51f18573d919b4f6e8599642f749781d6102b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b65110604b1ff337ba06d5a94508b69130f95ccf29475af63c87687264b8f5f0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `af66f7f0fee8c0c71989e9101aa5834ec065347e5ba4eb014eb9ce73a354d59e`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `d268a76dc9b293483375c9518466fc2ffe67d9e7192202f05e81a0d01976cfe7`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `ca1101626d50b5c4d5c2ae50df3da07bf51099857426ecdc11d5a115a2e1eb90`.

## Independent review, 2026-11-28

Go subtracts Len from UintSize. This review covers the native 64-bit profile that the driver enforces. Lean subtracts the corresponding len model from 64 and proves the count is bounded with a minimal-width remainder. A descending mask counts zero bits to the first set bit.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Go and Lean agreed with the oracle on 258 boundary inputs and 60,000 seeded inputs per lowering mode, with 20,000 inputs each from seeds 17, 2718 and 65537. Go passed zero and all 64 single-bit control cases. Scanning from the low end failed each single-bit case.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `b452912e314100837a74cd54a0d1e917b4c8f8090abd871ead970e0d7cb264db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19b1473106745f88f4ecef4725d08a51a505fe30c8e817cb74ab84de363d3e92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c7eae5bada784082cb20bff1269b66fc9c3fb7f4b5757268a4edc1c89345f06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a25e0edc1aa0f32373bc812157817a6082784d9395db4e47b4e8888b7f992689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `709055e6ee2d9ea59226739abd6a2410b5e73bdf76adaf97ef802b3d7125735f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbfefd4ab7fccc75dabd8a0af588300f6af8a6a65fea2185774b0e12d8e58560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `072d165a532787bda205fa1372f94e3860d9ed0a8b89441a737106d445c79227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce6010765b82461a9495dd0d0f646b3e85f8042c814856b9845a3a36ece6ada1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cc00081e09d38066502f4be52e9abe03764cb89c5507a3a87d79d1bf51cbffb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `996dd9f7a74916b64991bbf22edf90458e3b86cd34be8ef6fb0f1603e6e8b8e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc7e9767d4a81de4863e3c690274952e877386bcf1d1421bae91a80eb0e8824d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3896e3632e99c0ffac4def1b9eb3cf9893a8dd139c212b35ad845f6f4ea36d96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37800c3e0d27350d23c56b3105d367309e12cc09ac3ecd26b13cefe01502c486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e41f0350f19701fe5b38c3ef09104e94199db47204f33f3cf990ebed5d439d5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `603527ef42279f38b1cf98664d9d18faec85bb4c9c20562ddad3505e4b73bc22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c310d6481cf97bb40744515e91bfc600c41b2b8096798c109175ab42ca3525ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a2fbe3b4af3369bd8eaef91f7f7bda7f559cdb71826c8568dd538f6b210cec4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a707da5388ec3e6a2feb3cba0866d25558e44b633df56d1c449b9862fc8ae93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0758deb5e2c68b27823c0ec07b34244336ed17d31ae716e78e7adc9a0361a72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cebebb38f4aa8bc8d14b0dea94e8bf5619b77c3ac3d4f1d07c1a33c5f7330a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24ed0481d65efff325c8d8bf730be48f17643ebaf783553685b254611cbdb57b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f575e255b50af31d5da8e73a6dc3019e717cf6b4dfdc42e4b67d64fd6a8ee465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42792adcc49a51f3257e0886972e4366ba9be81edcde18f4471038c076f3c085`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14f20c50887b42a07030c95f4ee889e0c3617a2b29f7f90bd3cf29f834073c5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9bbe2cba408dc5144d8f1f996b6c412d2a9764b51b29fe9865cd5990fb8457c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b923a88a690d5ce194fd5fed8e880d4d615509d991702fe96a95d8036332ea92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b67f16a0a8e756d8e2b36c3e2187a087b27e2e6cf5cfdb576610a9d54a48c7bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29bacfe750fb3ffe0a7c2f924b1a47e6d39eaf847c3188fee27fc7c6bbac944a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3af605b766e13c6d34361fb1c5d76ec7d642df5276ff23712bf4456e22448af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd9efac9546dcf5ebaaede083d2ca3b0b8b5fdaa043534a894b5298cbc71ba09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13f213f1681ed4912d08538a43a8aae36af67b1d2ca32049625f0e6147022e44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7593d52bc6b8ff969cae416ac133f1d8151a2a923a94a497483096cf25a1d2db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ace5476b70c296a1f25ce2e86db04e73738e6ffba54adc4299067108aa6a540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bd6fce9ae74dae4b3022efc904e901468cec4a7212330c0543ac1865dd183ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a04d506e54fa8492e3b27e5329f73a46bb4ddfe72e24374ddd7969f64c4cdb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d98947000bdb5e8673342a7a22389915a84304b52c08c610440e0f007e36a73e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d51705f96863b32184249ecd319b14e030ea2ec5e236dabd10dedc69850ffdd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc15d560629d3fd4c267db0bc01c4a86bb598f21b20930d0930444dd0914074c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b1e02ec8a886114ec076a65df3d85f3a7c84c43e1d361bb38cced8a0eb8feca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41f7711bf2e5354be4e18b14b42d0f8a01d2c72103d9d1175682377c7cee52eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3f3130b5ba3dacdbb3337b362f85df623b48608264cd95c7b0c874bb4f2b3ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e33a151e3194bded419f17956f5dc984e97b3f3dff02a726396b1afefada6281`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3118c54db37f6bf61bdf097a38344b456ce024413abdbbb028b78f9312a6bf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8739cc757ab67df57a65c9f7d619bf477f864e704abff86afba7b0ba09fcf23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eedad245800bb40dca210a6a6d0ad7525c27304929ba69a1bcbe7a6108880f1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8232f1ae15b77c1451eb131e3888efdfbe792603bdd0dc313825e660fc01ecbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5bd90f75bd7f494467e429d4e9df669942516518e2da364260a2caf1ec3c975`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ccb3caae6b4eb3f5905a21f78820a671e92153305b9208011ee866f2975dc39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faa41b2d6cf07a2f447004151a9658e00f7f3af5a437dc29108382b803b6f46e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48b0073125095bc86516c97b75dd108fe9a276979c27591c87122c533090f1b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61ce1ee2ef50914840c9a09f8fcbb661cef2aa1246a8b93299247c252eb4718d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0844e1f88482b9ada09a1061da09b88744bbfa443ef892c384a38c7d3a9b52e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c475f782e9fdb8706ab9bc423774fd0a1f5a6eb35531cf141eb77691a3d04f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `836114a9c4d08cd5cb7ef57126a2271fe509bef84f7d9ac7cbaa4c07e8a7c860`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3d8064511b6540659877cf3f3d9077fc8ff5508b7ecf460899b80a9d75c3ea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5cfd344fb757fb27840bf3515dcb05d104bdae2ea4e1431a4f1da25a7586a72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08594f72a0dc02bd2c3453c9245bc64dd2aab7884844fbcff8dc8c810036ffc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce64fb17e3f731ec9e461cd337214c9afdf757f15d957567655e6e21c6274845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05e66ace32d833319fe2aa4bd44463ec568cb1523b2a25ebdc6ff940c46e7705`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `545ca6b43221ce2c4344f97a11f8f4386c1ec680b3cef1232c97a2b750b54c32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2f170b35baba4601d278c292fb9322a10151cbc3908f9e21e65770c34bf6428`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff4b887b24ca1b360a4e7dfcc74640727a71f01c916abff78ba1cb7d30e9261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7961e6c73f13fd25e50d3e19da1dab91efbc99b4ac653617c39b0361a1176344`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e0d9e3b9d27e5c0e91dc17c7742b5ac3978955bd9103751c97c53b4f95d548e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f17a9dbfa62b7f77533d7f2b6cffe0cbc161a92c04ee9008a00a9ce45cc91b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb6ed39abfb90c64a9fb3925d8d1b59c9208c1eb998e9591e2d483744de79244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8c44196d83ae506a671000891f1316babf74f20e1546173aae5ee9d06435bb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3c7aa3e60e7c4f7e1b1fd7c5172370ab4b9bcf85885e2db616f6c7e3dba47b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf747d020f6f90a4623480214cdc91407a22dc9c73d62835ceda82edfb01d4a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c157829e07529628edfc99ee8ce904766e144ea24e7e897766f4ee1da3f78b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8c3ce2655c7ce6e47a414959ed5e3070b6dba7ad404487cdd0e7ac77c20a85b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29f71cd97a7d851482469a1c11f1f7eff0869f811430f70795142e93388fc36c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fafe74defe61b6f3c52a2d275250c2b09852203ee5c86084ea446bf58bab1e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43873ecb54f83b24bccff9caa7f29382263ed8ef299c5b415cf3d6731cfa8ab6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `850f06787a5241f5687d874ebc2872528a8ec02768936b7747245f50113e5c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74234c6dd8b1108ffbb057cf9ff0b85bdc443120c1df6a4b064253567dce6885`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c10dfe3275cbc4c20e2554971c9a2b9a64255e5a639d4e01f06a4fd7ee2b5a43`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5deffdf57e119682f9e13abceacf62b653eb55a3ef4d84d1b717e3b132d1829c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `526f588d16d0cfc2357dc7a3ad8b5c84ecd3a858e6a4add6af30f825828d96bb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af894dfe0ca07fa1dad9b1b5c8175e82c864337a75aa67a10e7f20864705a4ec`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14224d158a162be0db533d52f94def6befd4d5516056dfacb75e2038e924821b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c25248ba4ad04ae6a36ff422cb12e5d7289f7bdbe25c4f5ea44c25432fa2e353`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9c961c18ce4697d3a8a812a3c6b9bd6caabdd43a4081bf43669a96f193ba657`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f29e18bfe0f1da496b3bb2b0982c2c2b753ab044c9d076301cdc17c8a6a530b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be22939143e115000a59505f21938797c2985daa73ffd841991af19edaf0d8c4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d68904297527e18f071692705540523514d941c00f41876cf02b5a52153d805`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cebb006aea7990be127582c20f2b6a7e7b4e337d50694ce4e8d23f7785c4a888`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2eb9b099aefaa0852695a0a00e21e40e8851b03d3fa4011403583b242aa6253d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29fe57cb1dde1e00bd4692e74da6917e60005703273c3ae7e50144e9dd575429`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35c28cf0f07d628909b11826a9184db446d8b0e3358ef39a76938acee8af3882`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47f16a4a46101d5ee70b16b0215efacfca7a93e7891c51f81837b31efb577163`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da823815496f3e35a30709ef15ade879c4fed6315462af2da818ef299ea33a53`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1e49f8296abc03d0c1d5cec7d15ce6a9f0b07afa4fb13089a308d4c738cebf1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4deb18db032208ced85a17ff2e631d7b77028216f8a0d46df21fdf925612bd7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d925f2d3f8921d4c75ad0f7803c10aa7f5386c701a4f39725d0529682b1b45d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `448c752c7195b47b67588afa1b79e1f37cbfcf8df63b30e6ae8f9f363134f084`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c752692a710b5d82bbd3840a5f7549d0876715ab5e7340f518983d3e72cc910`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca8a29274e4f686cea21863a6c4b33d95080d3adc2c38b65503db0ad9b97be36`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7a94129eee431b07a4347ef5994721af1a7931899e90bc7dce0194e0cfd4400`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb1075f0199b36ad0871924328fe41bf5bec6d932673e0db2a3a9874f7831010`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2bfda6b3dc13c2c8fd373d900bf34b051a30b3e2e59c8d2ad48ce72f08b2010d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f7c6da0a1a522f6ae4fa5de1d682c3b4011c7f93a0b0512b85f05314b6cdde0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a85a566f9f0b016dc31ac9ae90af1887a2550324244d5fdd6a84306d78bbd0b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ccdf7b6a2e90386bc046691953337d2a6ea9789732dd97ff93e0b9bd60a8a8b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad3572d92fb7e588f71477d9876608108dd7cf4e21f4d09c9aee74d1e939833a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1955695b84866429d5ed8b01519bb1f3d2a8dae99f892b94f9aa7db1485253dd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `13e17c881abf10e7f2aae864cc1e63d5a1f1a93e8e52f1702c9cfd72f2b99405`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `077f1fa9394897ca2d9db14271aa850c04a5b93b388af794d7a839f63ce1fb62`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `185714320c34ace546649c17657fad941422fa6243a48f0ebc845ef7bab3bb04`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7168f0da436a07819b3682d095f463c8e2ca491b8bba2f068460b010644f75a0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e6b1b7bd6114953892289e034206c6a8af7d122f9b4322f258fd57801d7cd690`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dc51d7ca324efc42ed3da55d391e50b0e4a06efb973b36b831fca5dbbc6a6621`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9aa1f92805dbb27f55368c2248af483c15a4e7abeb75ee55ae91904400b8254e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8a4eaf6220d1189cd9c1a985e316a129ab25b3b3d8eeee0e94960e46984a2ec2`.

I checked Go 1.27.0's width-minus-length implementation in `src/math/bits/bits.go`. The checked native uint is 64 bits, so Go Len selects Len64. The native uint32 profile is outside the registered scope. The Lean model mirrors the table generator and factors the wider threshold steps into recursive half-word selection. Its theorem makes the remaining width the minimum number of bits needed to represent the unsigned input. Zero needs no bits and therefore returns 64 leading zeros.

I ran `go run difftest/math/bits/leadingzeros/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles matched the top-down bit scan on 258 boundaries and 20,000 sampled words per seed 17, 2718, and 65537. Go's compiler supplies arm64 Len intrinsics under default compilation. Disabling them exercises the source length implementation.

I ran the shared `go run coverage/packages/math/bits/controls/LeadingZeros/main.go` control with both profiles. Zero and all 64 words with exactly one bit set passed for this entry point. Counting from the low end instead disagrees on all 64 one-bit words.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
