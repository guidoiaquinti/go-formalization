# Independent review of `math/bits.TrailingZeros8`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the low-end zero run, including the full width at zero. The native control distinguishes the result from measuring the opposite end where applicable.

Evidence SHA-256: `2ed47c33ad1c228357dfca7d41ee87c4d4a488ff8d91b736d81f9440fbaae5ad`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/TrailingZeros8.lean) · [Comparison](../../../../difftest/math/bits/trailingzeros8/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `9295c270d39d3254bab93663e6bf7951a90e228ebde2ebe0d7916d82c30c56ce`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7aa963c7d1ed4bf24ce920625e5e5c37aa99232c56cfb332c15f2a73dddc904d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1d8dbac7e98e8659206784070199fca6087bffcbcbd01a4d4a69ed8f1c5d8cb4`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b5824e2fe60e5e77958641e31044baa9bffa9405e456e1097a50281e419edf7f`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `d5a16fac9136d4d5ce6303643fb69297dcb89c4bd3db5ffd8b2ad83d6bb06952`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `f96662ac1339dee726868170baf6e45ad1d078a7960c650d01154e6a24e64b4d`.

## Independent review, 2026-11-28

Go returns the generated trailing-zero table entry indexed by the input byte. The generator and Lean both test the least significant bit, right shift by one and stop at the first set bit or eight shifts. The driver computes the index by scanning a position mask. The control checks the separate zero theorem directly and the exact remainder equation for all nonzero bytes. Go returned 8 at zero and passed all 255 remainder checks. The seven-shift mutant failed only at zero. The leading-zero mutant passed at zero but failed the remainder equation 170 times, first on input 1.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both default lowering and source fallback agreed with the oracle for all 256 inputs.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `690db5c855b5b0132f7b55000e410febb55f7b0f83dd62e070d5e5521e53480e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bdda0e1558605c43832fa310e2766f7ace7ba2b340ec43a230a6628f9d606ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ed67ce7ba57e9c3356fe5ae6cabda657dbc1d27c79e55c039c45daefc1ef4fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20618f2f2d8ce9306b6d70fb50a166ff920f3d0e9e8df0b69e27a7af4421b665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c135005f1ccd245c88845578b9ec2a7842c8f802cee50b2b6870a3094234134c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6af99e8ee30613851068414ab94af7fbd04d8b6e203f0b4b4e1e8d2eb3595669`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ec2bebbaaeb5a9efb5bac6b8e83600908db0f47b921b8d91467f052e6a2a78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d565ad543969955ffc6f0674c8c2caca31872726ee53e23acd2a29948b18c040`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb10220ba705134afb72975f643aabddbad360fd348f58fd42863aabd82326df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5481918dac0417cd09b912a746ff54b2a0d116b9f218aa04c979f7a4701b66ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa7305eab473ad6a127d10fc81f49517fdb7584684dbdb225b0043a54899a6f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94ecdf0169461337641daab6b68a88110b4a406ef1eace8294cc9571872f511b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e10b60d7760b073cb27e8216413f60470a130ab52f6b66cf3ec844158facf63a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe004c5c83303ad2753f0e144e5906757018a85bc6803a889a5eaa982541592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee4fd04c5e694c8b80d82e2e03ca2fa589aa5036ee960e52ea6d38081e88c354`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `639cd26e2d30ddcf6de96de58981e04c15631d2344d2f379e8461857ae539b56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `580a269754f726d5d1a6f6cfd0b29fe00580c573288e397eb1d96dc9b7b4c04c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96d80e1a9ad92520aa164a61a2b721a55406cb8f4368c55f41b0ff0a12e2b841`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d8eed0f97b7711d361ff757aca6c14bef3372fed1b2aadb580e22d72776d61f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fc8d3da7919eac32323915fee16a09118c66acfe67821b45b30d62a0e35898c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8649aff2f6b659cec0dbdcd3d8b686d949ed1ab550349fbb753bc7d8b21cc8d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff9d0912f32a4f48650b604a04046d5f87a1314f21f379954c0ec7506fed5cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2f5fdcf4c3b6c0c3f99bd7ddc485b835bd6953c5bdd28fe7a861b0d23607f02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58c00bb4b1a089f5332af829f4dbe02b73bf12518ed790eba6d00a76efa95844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5660fe703a4914be48c9a2bf4d48f835aa095d37194b069207f55205a4da55d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `976db8e3afeb633daf0ccf238fef217177c02f37373d6eea3c32a043c9cf0f88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d808220d913f0568b3a45cb7c3b3c809cdbb2feafa4aeabe93a6add0ea9602e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b828e5b26385f98664a0921365eb5139fe02d7acf48d1f84f213d6a3b5673327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc725318a7dbcd574b0b6310dc1ca3470027d928ec76bcc3c5a289b3eba21964`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f78505e5e36ea975f451629a3866851be77774cab1c2388af26158f5abdd541`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `087a13c5a0f55c19f59a134ec0a2b5308cfebb721a09ba2374b901a0ef8a1cc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a999dd5817cfa9bc29376a2c97bdd0d1fbfdea8f74128051183afa8b2d657ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a8f1529a4ef366056ff4fe6606ad6cb6bb59e1add76bf0930679d3004f37d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee542e135d54a3e3c3f673ecc3b7ffd2784196f68f7664c9bc4e89025d6f6329`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8836a89e88b14d8ac4e852549f7504e2f125b9ba92cfd2e62949c3efdb1be3d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5444fdd74908b1d4413e5d506501a2bebac45f477fe3796af90cc4bb0c9e55be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `912bb7df8cf4caf403298ddedfb096b73392d73c1bec9fc5dbcdcbb16a894157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ed6c06fe4d7663528058bc7c61684af1db220a00e75add405c1956113e19db6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee0d77c5254d56a1e908d5dfc23bcf5954eac592cf7f4e6897763b486103845b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01318e29745e20c4b7afa37b59939f0fa3de04d055daaa986cada8c1e28f8e51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1249ade159e10fcd301c46ec8f5fdc9028596c715092c31fd945e3784ab54ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `066b049a9c2816c6488fdf12f169e19eae8c4b422ec0c2f1a9908c9166e186d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `063de2b75c5e7ed81e236710a4edc608b9d82afbb7ccdd712bc25e54afb126bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caf8da1768ca1a5dcdd3d947669bed4d34211a4a3348fc1e1175169a318c665a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f3121cd4a18ae25a195c97b1e4445351698d5c5eb610dc5f53f6281e4273e8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e67725937b3fcb8160cb53e6bd331f21c185a4bb5e9ba090e0e425f03e731b99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7008663986cd3e89b4b5db7c9c1f6f943612d00f08255a37221256865323ff8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3849e20b2242ee554be1aa634a6573abf5abbdfa56948b23f7df202015c68d8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c00f462569bd27e18f94a0c3f408c1a2544d353cb3839361667b43d481e2491`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d7b26fe001df5273470e08971b9b79d295872512f9da4b2f9d4cb1e0cb471a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be2cad28e9c2ed3ef58c16dbc11cce92928213612fcd0a13dab9294c8fa543b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c0573fbe642cb3634cc08577a5a67ab15bbd3cf3c0c89ae6a80f194cbb01a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14502759d2b4fcf8c125a338526dc0efff82149f4543062e060c89701840c335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a665dd4f9493539ae720fd9b24a12f1c1e1f6536f687ab46883ee5d4622f2a97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a69b6502ff7d174cc2e690e5db45107f735bafecd5e1d787c6045c61bab84cd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10ec31c8bea6bdfc38fa13d405c0ff49f5d94801e95e5041318aff1874ad00eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a801c1158f6d61e1a857eef2d0503405b50bba4b6d90c60e1e92b4cfd7ac104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdaa8e32cf765998e8c8f159c9628aa10e8ac94a99e8ad3dad949a08c6d06f0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a24b3345436849ce06d596d73ee93a57b1dd06b05953357d174324197a58258d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696b3fccc4423c76f30571d84e03c25e0725149cc4ea16ab0a3dee7bd4a52b47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `201e75b52f2b306b6e4cbdbb85ae1059f2c9c05493861685eea871ed18df8046`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `405744e42c9aded92364440a1eef60a811db7e58bec179df0895c87281268141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61f5005d08a0ea841804cd78404be0812145c52d64009ad661b2cfbeb3a51024`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7157fcfce7d247f92d5f04366789e126cdc62efa9f62af408e5e79c47b210148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7f9855ac72ca6dcb5175ee0d545119effc0a8d3985ee135c07b89e07e9672a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1fa6b9809a3acc818209c56366754f9080eae0a3e60bf541c64edf01b890a98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `501f7c912aefb9d62c35602d24036183a1db1d24f2284da26ed41e6d0ef62db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec1bb7327489866f4b0151da9890a47e12904f5fec6f39b9352af473e064043f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08022a2223f6d20bc3433b071e48ded7c0fd50eb69bebd111e7d5eac29ff1951`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `475f5f8803ea6ff7e3b89c5712b71ac203abea1cd5e1b350f13a9ea307f5e69c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c48e19a925b4628c11b912e51f9d0f4aa8a253671edea119be67063ec295d73f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38b07590692e0216a5d4c7f5747ad7d6ee665a9ca0bb04ca46f45e585cae1742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f16920b5795927ba20a93c0e66afe4fc3daa733e7196ccc4684379b3415e007`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f64d1cc051e4e1f76d71d9196515167780bd29a1fce25f0d03bbf72a1a04640`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `246f38733d7df59da52614133590cd131c1019a389e21e7723ecffaa5314cdad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18c3842ba77f5c021b5068c9ba683706bf8aae32d43a5ee3da96b512d7b415f5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb6e37e0451d00469c16f1f0860cdeeb3f8fcc436afbe810145c43b82a97038e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b70c89e5b597f37350d1b27889aad8892d1d6890969253d654e97833670ee99f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63d2c9796d5ada5651ffe267e5c92028b463e0cfe0bdd48f4311a80e10eff279`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6636a7cc57913bf3d3c3055b11b6fca907b58e9e7d52b6968820161f226c3cb9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f20e0d281575e183be9594d95d422deba81d01ca2c61a8ab4be5536177b6b1af`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f7be598f00c1bb809803d9c08aad149ac9cfc21ac4a15492302832c1a1250f1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e69faf7283f1fa062d248241e819ec2345b744eb25e5bbf69899d0ef2641a0d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecfff7a4f8e91670ca5ffb171dc0a1dd3788f3ec344c7d24a30fc400a2dc92c9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c7ce06e5fcc9532f1a3208dbb2922a3a90a4f3f7f4fc6b3eb37c26a009679d73`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c277c5e3ae6ee5e935ae60d2e6b484fe4d2c5ea975998114c5cd6b8c08bd09a2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `26354969b90c8467cdf8236de190b8cb3eeb32955d871a9de9daa006b8bf8c41`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcf5a8a4b69d7db2b0646a0d2e50861a7499aadd2cde33ecce9719e5865c65e8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30926030887a3a2b05ef6a05a7c49aeb7173d0b33eef5ecff758cb00379136d3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17b5d4ff1e19c91ed9b4cc9d8d1f3e6e2bae6883c683ccd000a69aba6aa04d4e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae8f5e2422b21a9713b94d9f84a03b1504ffd56637fb472ab1c9525038c67a2b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7010462f46e7bcb2333fced62653fd6f5bd9a55fd071156d7e3f874f648ee01f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2edba75de2149fea485f5da9c19e558b41d3b1a4a8a167e1d8b4b1f84a241f33`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3882360e1cba994b7f22005422fe60db71977fcfdec45c483146395b93482c58`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a75a59f391a3fcf65708dc9bea530faf62d553a239765f066abe69f1950df1dd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37a61c6474d666822952dd1b1f5707ab298a6b0aed8a6ebe2c36271c9e5d9dad`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7428a681611ef792d24e349f415c9a420863fc51db2a22d7ab13707d746ab8f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74242c11744e4c128aa50aea8259d19457cdd5ad250ec71209656c05db6ea572`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af67e37848ed07060b2b101ef8c6f50cb06edbaeea27d2c7a975b52ca777238e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aeaa75f95bc09019814fe74f6fbd51fcabdce758bc65b9b0abc77eece65db215`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3f7a05440af747531b496c94b84094eabe35551ec016548bae5bcd03f5dc5e0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9aa7db57b32d6eadc6cdeb2f90525992b570b1b03bdf41dfac91640c217ebe0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a2d235830cddb6b3f83a6fdfb8203efaf5ce2979acc8458a6d0f98fc8ac5fbd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5fce3e1c98e114949d05f1be0ba7ea8d2aff4df748837c2f419bb2e5900ef6b8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e85c309ebe7fece3397af3de6efcca27d3e8b8343d239a937cc6bfa6f105a67e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfacd601412caa3c8c3a0f270cd719885e524e3373ee63775a9babd1b24f7e0c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7ae2a7339d61108da36fedb88d6a341efe719e3d8955cf0893045c6be221b2a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `061af318f6d0897fda17ba587e29f7632155794308204dafa427f22499dd073b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bfac2dedbbb5b96f39367e6393c3041d0a9c4faf04833cbc8f8fd61a0ef4297c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `71f4ee893acd9f8c04097ec4b534dbab519a8f1cc00492ec0b2440e3d6b1c5ac`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f8f24cf8b2aa3596bfd27246a59893f69eaa9764f278b8462d1834866aca176d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f79381504ad939d82bee10998b13524d618216d3dca8bac269a88b6f89d9bf34`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b3390721d79fee81508b698b1fe147adb3becc28a51d9c35759a41f6da18fc3a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `784de977d5bc6f3289690e09b4e4bd6bcfd66bb3f3c9ee48bfdeae22b571c161`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bbc506c29dd9971311ef99585cbd9632345ac4d6506b5b9a5d4fc8048f93e171`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2ac0a5de0c19d585eaa1a682b128b27f174a9ac1a2eff8762ef5c35b271de049`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `174d95f4def0479203bec5b74fbff8187af6acb6b0cab35cca519f941323abd6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `131e5e203f027354cb8e9e2573e55f7718036e8f9b5badb9cd60a5b944490e38`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `98f5f15ff43913bf41eddb12275eab64dbafed9533b092346fce1055123769c6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6e1bc96241297fe27c89b5b263347040085b4f8b6365778fc0e0f0a083611185`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bab944ed0c996c0636b5b5663406ab619d6696cead5d2be5a5e0224cfeb5f83b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f92177d2e329d858a5f10d33e023e9887a9a7d2316d81313f07168170c7c2617`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9ba9bf1a4615498d961cd1e1ba2fed0e12807065162f677e3ae31bed2ea363ec`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a34c8e3c47c2258e10905fee1499ad6a85ef2acfad4a21217f60a4653daaccc4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7b71e8c5b60fb3f62f09bc50fc3331ff118653224fb404c1792b6c31616c5cd6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ddb90fb606f75c7711a46e1ebc18e00be532c0f06f2519e2c8f1631216ab4cfa`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9b462b837447862c8f0fb5b1c66cd83b9faa6d29444441896d4af032e24edab6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `26b32d5ee6ec587bba953487523ea73369c9ed78636ff4873d7a4249dc0b8e9e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `53b8cf379184ad409bfa930a0f1534e23e6e20c3dc9641103a1beed79e67f730`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fba44f848fb8eb9c3c68824524983c7e49d6cd00bfb745173b8069b750b40aa8`.

I independently checked pinned source correspondence and replayed normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `3fd35d9025c40e1adf26ce8e735756cc95a648864a15e7100cfde57b3408b069`.

I independently checked the pinned correspondence and replayed the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `4dfc26b64d55d514604901b12524b9d27bc43bbdb7a499504c8b1f0deedb8551`.

I independently checked the pinned correspondence and reproduced the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `0450b0d1eefd55d9ad8e162a305abf299899846307f573c743a7aeeea592de18`.

I independently rechecked the pinned correspondence and replayed the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `f551759a87b694ecae6ec3cae8de775a7630d0b947a3d89f76eabde20ae5f55d`.

I independently rechecked the pinned correspondence and replayed the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `bb6107e94e48d1c4616dd2b7f96e18f8a52ad689ecd01b3543e609d4c13b8589`.

I independently rechecked the pinned correspondence and replayed the normalized `math/bits` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `490842bfbd2e6dfeb9a3ed51b5849b1a87931bff3f981cb8e68ceaceb5fa6da7`.

I independently checked the pinned correspondence and replayed the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `1a82072828a46824c3c07f1f33f4b9988e97cfbd264e26339487d71a3c4adf51`.

I independently checked the pinned correspondence and replayed the normalized `math/bits` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `adad139adb193f89c76acbef3a8577e20deeef6cd2ec5aaa589c7221033c902d`.

I independently rechecked the pinned correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `9f4ea60ac93171ddfdb3502832bca03f85356f8c0fba88c0f04052bdecb11898`.

I rechecked the pinned correspondence and confirmed the normalized `math/bits` differential and control results on Go 1.27.0, darwin/arm64. The preceding digest was `69c9239ca60e3e046872df09d3e3997067489c1eec89e27c6cd77b60c6062078`.

I rechecked pinned source correspondence and independently reproduced the normalized `math/bits` comparison and mutation-control results on Go 1.27.0, darwin/arm64. The preceding evidence digest was `92629ccabd411f658f93dea16953ceac445a252fe63bf8b3507cc30d7c292838`.

After the next coverage batch I independently checked the same pinned source correspondence and reproduced the comparison and mutation-control results with the normalized `math/bits` run on Go 1.27.0, darwin/arm64. The previous digest was `9688e846a45ec71292f4125abd9eabaab997e623f538abb292279bedc5e2a244`.

I independently checked the unchanged pinned source correspondence after integrating the batch and reran the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The run confirmed that all 256 inputs matched per mode and the control detected both mutants. The preceding evidence digest was `d3faded946856ca24f8842dadcb457541181ffb95581f2a315381f1b39bb5dee`.

I independently rechecked the pinned source and reran the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64, after this coverage batch. The comparison results were 256 inputs matched per mode. The reviewer controls reproduced the expected results, including the capped scan failed at zero and the wrong-direction mutant failed 170 nonzero inputs. The preceding evidence digest was `9eb56ab4208446c95f51115654f0d594f0a8dc21caee4fccf60b313a23182638`.

On the next integrated batch, I independently rechecked the same pinned source and reran the normalized `math/bits` comparison and control on Go 1.27.0, darwin/arm64. The results were 256 inputs per mode, zero Go control failures, one capped-scan failure and 170 wrong-direction failures. The preceding evidence digest was `aab6a49cd18699d9f77c973ee7b61dbbfb5dacbfcb8188534afb75b666e20d37`.

## Independent revalidation, 2026-11-26

After the next coverage batch, I rechecked the source correspondence and reran the normalized `math/bits` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. All 256 inputs matched in both modes. The capped scan failed at zero and the leading-zero mutant failed on 170 nonzero inputs. The preceding digest was `48137cc9d138b47ac1834635ae5219289ea63db0e731b6d964ada4f390059e33`.

The shared evidence fingerprint changed when coverage was extended. I checked the pinned source, theorem and comparison as a reviewer who did not author the model. `make diff TARGET=math/bits` passed on Go 1.27.0, darwin/arm64. I regenerated the pinned table and confirmed a byte-for-byte match. The source model follows the low-bit scan and the theorems specify the zero result and first set position. All 256 inputs agreed in both modes. The control found zero Go failures, caught the capped scan at zero and rejected the leading-zero mutant on 170 nonzero inputs.

The preceding evidence digest was `de6e42bd79b28609b36bada3f269f7257ec3714ed01069d9faa491483bd7bfdb`.

## Independent review, 2026-11-25

A separate Codex reviewer that did not author the evidence checked Go 1.27.0 and Lean 4.35.0. The reviewer ran `make proof` and `make diff TARGET=math/bits`, including the registered controls and both default lowering and the build with intrinsics disabled in the driver and `math/bits`. Hosted CI execution remains pending.

I regenerated `bits_tables.go` with the pinned Go toolchain and obtained a byte-for-byte match. The Go function reads `ntz8tab[x]`. The Lean model tests the low bit and shifts an unsigned byte until the first set bit or eight iterations, matching the generator. The kernel proved the zero result separately and checked the nonzero remainder equation, which requires the reported position to be set and every lower position to be clear.

On macOS/arm64, Go and the compiled Lean model agreed with the bit-position oracle on all 256 inputs in both modes. The independent control checked zero and evaluated the theorem's remainder equation on the 255 nonzero inputs. Go passed both properties. The capped scan failed at zero, and the leading-zero mutant failed the remainder equation on 170 nonzero inputs, starting at `0x01`.

## Earlier review evidence

The earlier verdict was FAITHFUL for the value returned on every `uint8` input.

I inspected the local go1.27.0 implementation, the 256 entries of `ntz8tab`, and its generator. Go returns the byte at index `x` as an `int`. The Lean model computes that entry by testing the low bit and shifting an unsigned `BitVec 8` right, as the generator does. The eight-step bound gives 8 at zero. Every result fits exactly in both Go's `int` and Lean's `Nat`. [Pinned Go function](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L66-L69) · [Table generator](https://github.com/golang/go/blob/go1.27.0/src/math/bits/make_tables.go#L61-L67)

`trailingZeros8_zero` fixes the result at zero. For each nonzero byte, `trailingZeros8_spec` states that if the result is `n`, then `x % 2^(n+1) = 2^n` in natural-number arithmetic. This fixes the result uniquely because it says bit `n` is set and every lower bit is clear. Both proofs use kernel-checked `decide`. Lean 4.35.0 reported only `propext` and `Quot.sound` for each theorem.

The migrated Go check counts consecutive clear bits starting at bit zero, up to the byte width. On darwin/arm64, pinned Go and the compiled Lean model returned the expected count for all 256 bytes. The independent control exercised the zero theorem at 0 and the remainder equation at each byte from 1 through 255. It reproduced the failure counts below.

| Implementation under test | Zero failures (1 input) | Remainder equation failures (255 inputs) |
| --- | ---: | ---: |
| go1.27.0 `bits.TrailingZeros8` | 0 | 0 |
| Scan capped at seven shifts | 1 | 0 |
| Count leading zeros instead | 0 | 170 |

The seven-shift mutant returns 7 for zero, where the zero theorem requires 8. The leading-zero mutant returns 7 for `0x01`, giving `1 % 256 = 1` where the nonzero theorem requires 128.

The 2026-11-25 review passed the Lean build and proof audit, then ran the migrated comparison and property controls with the commands below. [Go check](../../../../difftest/math/bits/trailingzeros8/check.go) · [Reviewer program](controls/TrailingZeros8/main.go)

```sh
make proof
export GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off
go run difftest/math/bits/trailingzeros8/check.go
go run coverage/packages/math/bits/controls/TrailingZeros8/main.go
```

With the renamed Go module, I checked that restoring the prior module declaration and driver import reproduced the original evidence digest. Go and Lean agreed on all 256 bytes. The capped scan failed at zero and the reversed-direction control failed on 170 nonzero bytes.

Earlier evidence digest SHA-256 was `c5597b7f0da94ae35c4e187c75f5e4f9d3b5af4932c0c0a24136c769e6c42d16`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
