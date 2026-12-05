# Independent review of `bytes.Buffer.Available`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferAvailable.lean) · [Comparison](../../../difftest/bytes/buffer-available/check.go)

Evidence SHA-256: `1f995448b97d78f79bae8031778890e4c5e7e49c3ff1b72016e3c9dc083c726a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3597a3e75445480e6cd7e5475727c0a59ee17bc541ec4252188d02bde73c7efb`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `582a40e92462fd8921faf6abcf278d06131e5c08c6fbce0872603014e2bf197c`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cc96a223df33d36fb76d7563f7218b2d69ed0d6fe1d969e61b05685664781eef`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fceb778710a40692380e1f043e7822a310703d10c0976165e22e82390f957b51`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5f5ae225ed5d8324011296df40753f883beea96d029ead7a82b5a9f0e659647a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4ce4034b667db4d00b188146977186af39dcaedaa7a5929ba382d030c16b6622`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6704c71865e350eeb388c46363d25e2ebc418cb0cce46a8bdb1cc45939d31ac5`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `469f025d18c18f439d36b4882e3e797c0bb020d439cbe5c00b8c15b75dd0b26c`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `5f05a21da2d911d4a0a4370590021cfd1b84a294ee35047e344e155a0868f58b`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `2c515fafebd7fda0ee188cbd4a9d7570a69e9ae49e5a71dc5f0f851f97cbe60a`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `908486a92d3051f8534e519d0f522a21d37e6d83c2394a86a173bc1d751ba7d4`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `86379747a638329aa6b7c14e6bab19eec50c9d37590d16524c8372fed72735ee`.

I checked the pinned source, scoped Lean theorem, differential and registered reviewer control against the earlier review. The replay passed 12,290 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The independent fixtures and their mutation assertions passed. Previous digest `123a1861aecd9f216445bea608c9093ddd90a5c8618dd8e407688c237765c0d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f85d053c735a0edeabf55459810dc3b5154875496e17507c1dce2dcbbd4b1a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aed1128cc1e96b87c1b3336ec3e54848b06560a7e10f57afc17ef731fe0a0f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a603aa05b937dcdef55eec764957f916b47a98c1e88490b2f4474e3254691ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d471b5a2c1fbf496f7468a66aa11a367ca0e65c7e1e7aad61ede3e75c8773558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48167b294614fb3cbf0aa88bb2e2d8e2d2b31c3d6bdfb90e98beae92ed575148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77f1193f897ff389ac95ab13216ddcc177eed6bb626d515c34b2b05b4a222624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e31f8b1c948e64b5bfc1e35cc1f728c1ab739aada50c1e00b450bf4cb46c059a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cad2786565ade9bfbcf660a27bd54b6fb87d84b42c42e0428b759981c8281fdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7911af35395659719f7696708cddf451b680fbfd1c2430d47136d11c628402eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7978fca1f74a66332bb505eda619703a602942c3820f101f82bae11d5f32e2c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `522d09fcce50e7e82a87be3d5fbf12680b2a4fcf84e8886b17f8933722779a26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f827833305da0b9cd9e309217bfd1cfa39f03840b23b9cd7d4c3a0dbd2650121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67e78d6baf71970b1f3e46e47cd5477e1ab431915fdfa1ade67184dd34017c8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcbbc1d66c43540568543dd212dfc1799000cca8dfb3fc0db2cc453c2eed1cd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2fb01f869844317a564a5b80f75447d150d33f0a7eaed61055d83a6f0a32a11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d83e32b443b0b63046e03184f7426f104c843dcecbe6593b64dd9a4a8b75951d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `352cd24f7e246f528888a63d5e6b9c9f7bd011d3afe4908ef17c3f27a4472da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c72c3010337cec55e163883294440de1c0c6b014f5fb44f78990f93e57d66fd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe4f1bfaba3e37fd4b26fae8a0a5e5b112f8ca2fd45ec89056df26b7cbabe3dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79a930d81f457ff0c0f46a67dace2d1a731704ec876625843115bd7fbd620be4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43c3d726d5081f9982119c5acc13a966c58121acaaacd15b856ed903393e2caa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c939b9fbbf804188c349a23957717335e8fee62c14003ff7ba5d102a47e961e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd1a8f646ef8dd2b07204e5b57037d91f959ca5be2b2e0bf518ccecb745385d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2204a749f266c45e8776568a1b073acdd67f93e1f017d2df30233c1ba0bd465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5867424dae9fe7a0cc85df25496777c178f53d91af687f9c424a71bd55a615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cae06dc742840c62792e24b24d18825bbaa2c3f508940be0bf06912d4ee8f34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d88e0f24097e07fa6f0ed22d2107c44a47674e7554289a5250aa5d83e7f3f778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f27ebd810427012119ef33974dc65ca43a1901ab1ee63d990bdea886f91643f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ac0aad025f616ad3d63f705b8f54825a05dc4d3bf39c2137345b5cfc86ea3e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e583fcf7ee25696b298ae920e031a1392691cf9cefc3f039ccd98021fc90982c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea730247ad652a7d810f8333881e9d0a6da04aba850f24ab860fe12b35a6283e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e3cb8332e5b18e231b4897fec3e452d3696b37e49b36c4dfc7534ebe296704a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e5219d4b05e6d37ace3ae341f1c90345d9ea4ae07a5aa7f5861d23796dc10a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d46f66b75db8d940ac075443c56bfd46e49028c85bec5b947410cfd974c9d23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23208fcd92129b9a7dda4b0093b2b5a47252ea2903d9efc9515289f07a296d92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cae5d1bdd27cbc52219c2e32faf0e3a0fc04a6b40ad327ef6cb0aab8d5c85b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5624a90ada3e476a928b291f83a4b4387973ea1b9b1c05e2ca28184709ea325d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e8e4eaaa612d29e299f3394daf8c6b8a3396914f3525c3a7f321fd5c79a72e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d66969ce65dc055b687ce381f8123e983c6dbac9d2a843c9c17d1d38c404b05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `643b9d2a4285f73c56130e4dd7d7e613f8f4f3660426f7547f9351f99e6298e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d981ef8e2cac4e4f413619be3c868e13bb01ab9d765933f02f7588e033139517`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d227184b93a00c53693ddc3a998dbb4d6dbc5ce8ef77b757c9591dfc9710f4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efd25bc33ada876f5fe8a16d718978feb7ff6efd673d8700a20d8b2b0fd1cc0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c6c9237f74f12f4ef6bb9f72b41502da2a1150d87732fdd7378c7e8f72ebabb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0ee612035622aa4bb82b995570e55266093fb2fb2ee487f7130c25ebf4b1aa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd5bcdb2868b86886ddc727e098a286f30b9b5174fabe6c15348f32e8189631b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3885994b609dceeeb02d3c42f71ee24856f6026952c50e8b6b39658c3b80de71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a7edcfa0d978ca685c3b1af1ac561a1cfbcbdbc7757b548a74fd19a34b25278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ca5669215a4ea328a589f56ce0b4900b6993fdb5ac9c93e9e487311477a8213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `481bfafad0ef800a12d91f8e0f824dd70544b55d4c79325e33f31237314c97f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d327a3698c1f0863ac96b3f12b1ae684e79bb1d1266961b0cdbf8d745e438d08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cbaf30a6b8b6452c26826afe9f30249ce646ee9b7e2a1ae6018e3cf5fbc2a52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d4ae5824b209c7e33595a32061eb7a8f60cd78e79ef29885a1901b81e9ebf10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c155b363faf2fddd95554b74fdc5ae6f4fe2903781f7249a7ccdad13c9efef58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5db10e1a6872b0bcc0ce46eda5aed0078403c8a948fb178de2287c02a98cbf23`.

Pinned Go 1.27.0 on darwin/arm64 returns the underlying capacity less the stored length. The read offset shortens both the capacity and length of the unread slice by the same amount. Lean proves that the difference is unchanged for an offset through the stored length and a stored length through the capacity. It also specifies zero spare capacity for a full buffer and a panic for a nil receiver.

The author comparison passed 12,290 boundaries and 60,000 samples from seeds 17, 2718 and 65537. The independent control checked 11 Go and Lean observations with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/bytes/buffer-available/review`. It observed capacity and length through the returned unread slice, reconstructed the stored geometry, and included full, partially read, drained, reset, truncated, compacted, and reallocated states plus the nil receiver. Subtracting unread length from the total backing capacity failed three fixtures. Returning the unread slice capacity without subtracting unread length failed seven.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
