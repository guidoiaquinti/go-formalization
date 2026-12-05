# Independent review of `math/bits.LeadingZeros8`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the high-end zero run, including the full width at zero. The native fixtures distinguish the result from measuring the opposite end.

Evidence SHA-256: `44d6e0a1a1f12a60867198a42c443ee798ac97e072f937f93083984f35984b44`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Length.lean) · [Comparison](../../../../difftest/math/bits/leadingzeros8/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `1f16b33734a077cde18f0a016da9b8085d112b809270517a1493982ca7a3abd0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `fa2ab5a3d970690701387c938a7129b388d3cf7c96a56266104769d2c1f21baa`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `098ce4bafac9ade8cb4993e5f2f4232809d47768576ec16ed9ac908af8dfa0b7`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a1ab998e8bbea45d7a8291411794a9514945290aed2ed500434d40c233d2f133`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `99509d2cb543aaf51eee9244edf4be2cde7d560d782132a87c7481edbbf310fd`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `e5605a7b13a0879049deaeaca85d563c9f058ae10baf67283b6403bc90e8e55d`.

## Independent review, 2026-11-28

Go subtracts Len8 from eight and the Lean model subtracts its length model from the same constant. The length result is always within the input width, so natural subtraction represents the Go result. The theorem specifies the minimal width of the remaining suffix and a bounded count. The driver scans from the high bit until the first set bit or the mask is exhausted. Go passed the zero and all eight single-bit control cases. The low-end scan mutant failed every single-bit control case.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both default lowering and source fallback agreed with the oracle for all 256 inputs.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `f168fda5a4892e6619862c0b4aa5f4d349936edf040c7327bbed35d1f16016d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23938c51b6dcb5a1f89f32434fa37d549b7c9ead9937a03e6d3ed17a03e00064`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf431ec1edfca1f87b2fad822fda2257c9994144263cb0a7163d210726e22af2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37776f01f5ab7a2df6fb24242a353f696db86d3d6920d908ea9814d31de4c707`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbf09896a175942f358c2059d9d8b7597890ba83e744e83fed09569f107b3525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74de1b2c49bbef96b6658c1b03aa3898f9657b58a952fa51d7429435bca247da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `960e234dad7457fcbc3bd6a2d3dd402ec7f6e2fafc8e862130e17529edda1738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dea6e8e3ed1d01070ab7b2a3437f79b3b74ee4382aed7eb0f02a32f041f06c6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2da48e9c4c0be785d0c8ef62368bb6fbbe4227c50e361e819f51f378b53af05f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d8fa3b7d39b212969622761292ceba89484d0c99013e74022fc24cc1680085f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e34566b61b6798160e5c16636c8e5529f06c2d1422a41141ba21af866cf06a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d01f0834e8364e27b3158de01e3367ecd3c8850cbda5ec41f841b9719a6f2d45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5348b29dffcc7cb398e0b6c5467aa5c98cac92af2f62851e03769413f9a9d6a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fceff2701fe4fb571e84ba8d823e3b4b5b45edc5255eb0bbb08defa9805d2c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0a8cc49c94e683af29fe2c92f96d318d5b6cb09ec0267cfe4190faa51f2938a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d0b829a7a51f8a30b770a6daaf235adf9fedb30e247cb9f054417722c14aa45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c450d684ee767cf5c5bc5706c391714326a0f0bad9ca0e8dbaacbb1f2aac537`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93a4720530b6403e81c842cf0c285cf8a26c4bd7a12fa9e1ba362388e2fda9d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c4afca2792878301ace2d89d8dfb078dba4dc6cbb1ae6a23c18b52ba7a8dc5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `879595404763d860ea233609cb423bd608fecdc943405a7465ffafb971125ca5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1df5f085709dff45bd145183fad4bb1d95ee9805949a104b3da0cb8d4c07e1c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4e9f5d1f2d2642620ee1a480e18b44af7c2ec28bd41f4f723b18db8988f532c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `906deda5f239749316b3017053a06ac9ecabf4ec7ebbc8ced295ed87b8a2e661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b25b63119209b091f53549c20f467b0a46a58fdfa5cbab4066e81f3a83a4bcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8375734bdfffa7f9a510aa531806b78b65b63cbda20f63a0e58228937474359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebd7f77983b8f500e18beb5c13b2c430f4ee5c72ebc9c8bcea54bbb0d3f1dd78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6e6ac47d682280d484a7c4ad27fd7adad9e5f8a7fb11f7ad6ff77c31738a880`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c23508ed94f8ea02c4146c43e516f9d40a84965d18a9d7c80b46b8b240b0b47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a9f1200d404d26ededa43d886379ea173a4acae3f52d22a6b5b7a89e95fca17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eded60311408fbf73fdc0ffb9599c7e849e12b46392ccaf9f3ddaeccddf7d92b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5cefb8b229370aec62c82b1136c1310309f57eff8b47f04450d5ef7338aa076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `145fc3840640b27bc63b9f62381bf4c8169c163d9757657f9c7b10ec75a7dd0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24edf60026439c2c27bbff8d2a402f4d11a0e65c8fab18aa30a2c3837458d5e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb9c5c67774f9b83040dc16f9a06094fea2818c0ad9cb6a0e50bab35568c20cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3b6936eaa3c40435e852336971634793a0e421894ae4e818c3a12fe9a6750e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bc759caefebbf1f65b46fa24dca3dec7a33a2cc9959ceb0b4828d84f022264f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c37565a6b48bd8bb1913b8faf4eaee6825ed9118f65ada440aacebdacb821cf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa2ca047659028644b1d6d3122470d354940f1251b64704ca6da4e35d0d11b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `005c63463794b3897ebc1f6ebb9b5f5a02cf24294563ac016bc6f8c05978d496`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e7584a36f7d6fd1837241e5b47ebf26939d371db7598b6d7eba789ee6d7afdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6404d4e8c8eab55d38c4cfcf27619308098defe96375dca98c72f9b915144f02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6f8455a337fb3a25dc720489cef138b906c999a381389aea148d79109beb37c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83ee027bd6cf21304f6c6ec8593e781c2b5ebfecb710dc13f2300cff3840d9cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35fe9e9c2c8fc74519332e0dbc70724ff69a8085a68297aaa265ea499292d2a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bdaec61cc69a398f21ee003e267055a9fc83d53e77e1080bc64b5098e622206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c6409bb7716234f274d62144db44db70ed0bb212c6e75d1a762d81d2c317679`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `169c9085bc747c56c19f7e6d7c2b1aeaae81218c90907aa4ba5070a6ebe195e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8fa83b42131760e0b0a2b4ec7569c7c3b57dc3804dcacbd418922854435689f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `269559189e33114669706d8b49560e5a130c670373dd18ee1fb5ed578c17ff00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0832745d4bf7fb21783d2b72ee3a3acaa2d3f854958855a990b8d3acbfb2b6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db2e453d4da4a4d37732edb1637052063ef9cb09a3d1effaa5af830aac1a37d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a575dbee7824b71a89d7ddefcfac6fcfc6c7feadfc2b6fa3f5cfd1d4b41a5acc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0248a5d0b5a54ee582cdd3fddec0dea3eeeb5080819b229c29cdda9497d44a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deba4a04d60b6ea821bb300305be85ef06303696c6991f115fd84ca8af7f1027`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b9928ed4d2cc6ec366d01c62f5ea4da102ba4bd4e51739b5067cf5dbcca42a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4b3631a52feb5fe605739e07b71d77cc6beb0c4f2fa4bf5a6308b26e4ce7413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7987a7a4603a8583f8c411095a7711ca4e4618efac29d62a119c98f5f19e029`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0846ac43ed3d5511eb01c14bed3e5005ba029e0dc1845901fe3f78d26a06967b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4804e9d709d8c5c7e3a59763f506a1e4ecb20c6cca0afe0c9f095798f7810136`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07dd030c5416c3ad0df6761a7a1bce3c68bbfd1de7ff323984ca99339f5a9164`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59770630ac653e3a2916c2a33013162a139ddf22482aa6a63e202ebb96945a34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34bfdbb921814d76bfe70ffc8576f01811d3ba0a898c954357c1b52d381ae314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a988c910a40a426e8bfedece1c19e19a39dc0c463b808e6106f167b053fe70d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `506b9c88d4d1eaa4d7e2cfe8b471da25a0bed134a0c035d86b68dd5a015b7774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9189fcdb8984a5d49ea44b67270b014a05352a7071c78f57fcaecf46fd3d3c2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4443e8316120e93f18bc654f3d8ce409eae7537f7f7e36cfbec03531240fe274`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f4098df247e412a834ebb262a71c7158a993f82a28eb2ac7420b286483e0cb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `179d9c4f422ea51f9a88847e94a707cf45f23093ae169d78210024f0fd0fe155`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eb68206cdcc9cdbdc35fe75fa152e7b52b4f0bcea131b305eb729d51bce705a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6d78efb85698dc58e2eb999d82b8f3bf944fce0eded2ef5092e50531339d586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7981a3d14cda6819f03f85e43d682c94a27b1c69545fc51360b3cdfbd3d75a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `453d402d5f8c5e29810015e6a3947cd5c37ab9216570bb34540baab3cf859074`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f7e59e020537ec067309bdc8c3233f314cc56c0fb9fcd48a21a8bb17523ebcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `480c784799f585418baf156a02be461614f214fa0552426e9fba65395aad2bdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d063d9c2734823098db4852dc0d327c1b3a2352a09831fdf4c50a716288078ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9317676785160d0a16ea60c46b18f3b801e74813bb5390b732bde122b55d699b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8d10aa44b4a3c1bba1781aa90eeed799d4ebeefeef0c4b0a647fb787cea1f4c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a8f8d115188fc7cc2a70634d329656ffeb67dc271be945d9e0a903a220eb796`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b680e8a5fcb38eae708b911c0da96740e75dcb6678541fa263fb36fc60be871`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8cf42728284e5b001c5f688ee9e8d3b7ffb3580ba897e6618dfa5e311b22c27d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3aee360a8c58c2285e1c9067dc24491b76558fa3363f0d714c434bdd8d47b4dd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55d51109afdb4a5911f2653e5d8383eb80a129d00436ed32a27625bdea37dcec`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e252f9ecbca35fb837d8d7fd849e5566bef0114b5586810065b5e4aab21f8a97`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2eb05115852e692495c76a4ec8ba3698fc23e09cc12187c8f66dbe32c890b1d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6dffa5d849b6556091678befd68ca423f3a10073fd975676d4fcbab27dee27f4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23fef3813d46b5f26fe40bfe722a8d98c0e08afb3fccc40c4f08864d8daa9a03`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2be6140a87c2bc7c5ee62140f64a81e177fa59729bbb73e4f2c5141ceb080beb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `773525ca008947387661752ea776794d9ad783cdbf0d0ff43984e647995faf61`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6681ad2f5072c6cce0fa29c0631bfd88ccb18b2eadfa5e47bd6d5536a9fb0025`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7888b40137565194ec839cb35de9243d52b4feba62695783a59e2000a11ebfea`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af2c86810239f6470689abf1aa08973ca0e6c1b59a8c5379b52635ce3d7bf66d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `046501152e7f30b1850bedc490db37c8ad6f0f0dbc4077ae76bd78b8b2a061e2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6be2cf8029a7a206e15aec4482a368c1bf8ce63ecdf0dd4fd2ff731c2f30f78b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84c397386c80e7c0266989e764bc6b2128c37894cf6e23213bf7ef999a90e748`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6422e1e1a5a7db14f4f734e2aa0ba1f0778b755bbd907a20ca6af5a83c126e1d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fdce3bbbe7aa2466556041b534ff066d330913c83a1f77459769bbb6476f3789`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d8548c1d78835e00265b30e9112e5f139d61f9168d8e3a037453074533663e4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bbc0f7ba73b780bf326499f8a14230b45819c039ffae5ff9560444056bd078e3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6d84f5cad36ba88cc7d1d6e51b072405dc20e24bc3509f0e5650c7286f45ca7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f397e0cf57abc09034971d85a259b2db05c6249be89c860e262de0cd55dbe2f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd2f0ca92c3b5b7f7b5e3d327149f7a50a0050b33cd0643bf6e2b35d5052597c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `755323d827cd1e97ae90182379c0c43a51249188ab681d46593c5ab61bcf1fd2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78ae4e1b9e04cc3baa41a811bbfc625a001db1643f9e34aef212f488c716c19a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0cfbb97f91a7a383dad907c66b235d2fd6e7a610d785b2384560f7b93861762f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a38d6ce2b9d3c4f397b49d6418612aedfc2f460f716115477daacac38b95dca`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf4988e00cd538a3025ed5a2d24eefeb21d3238b6d2474b7cdd09617a432f4c0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4aa7c1ddc66540dcd778ed8cc07911696cb0e0e145541099bafe6d144db3ebdf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `240fe08b4fcd695ad8e717e2cea766eb50de5ce1699764b5269c012aa495da35`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `176ef5eb9b7890c8fa7c44252b2bba898ef91d039d793df6c2227301eff81558`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ebb97cd62943219d7bd4235bfcad469c0623eed7a41890e10b6ce4f820bb71d8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4812368c9d06a19e5c70e4fc39fc1d24e86b56a3cd9547bb5da36d28ae9ffaba`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f39cb031d3172435eba68e0ae5b3f13bbe7d22e4871e0278da245aeefcfd546c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c9ea74fa4e15fbf52571baf92303711fd34bcd0dded13ffc0a39eaf37084ab75`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `45b217ebfa1e9c6100385843223b6e775203aff3bd946888445904a43980c517`.

I checked Go 1.27.0's width-minus-length implementation in `src/math/bits/bits.go`. The fallback reads the length table generated by counting right shifts to zero. The Lean model mirrors the table generator and factors the wider threshold steps into recursive half-word selection. Its theorem makes the remaining width the minimum number of bits needed to represent the unsigned input. Zero needs no bits and therefore returns 8 leading zeros.

I ran `go run difftest/math/bits/leadingzeros8/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles matched the top-down bit scan on all 256 inputs. Go's compiler supplies arm64 Len intrinsics under default compilation. Disabling them exercises the source length implementation.

I ran the shared `go run coverage/packages/math/bits/controls/LeadingZeros/main.go` control with both profiles. Zero and all 8 words with exactly one bit set passed for this entry point. Counting from the low end instead disagrees on all 8 one-bit words.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
