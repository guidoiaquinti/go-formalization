# Independent review of `math/bits.Len64`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the least unsigned width using powers of two, with width zero for input zero. The native evidence distinguishes width from the population and checks high-word boundaries where applicable.

Evidence SHA-256: `78c8ebe64c199374f9cdc3ee67a9077a267340464dc767679607a095a9b9e0d0`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Length.lean) · [Comparison](../../../../difftest/math/bits/len64/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `a796193f1c5019931c76947f287e550345e65404194ac784c37094c56d0f073f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9f115ef000fb649d90fb787cb239b164de9692e72a540ed21ad672bccc170393`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `156fa6d7a32dcc321cce30cc27e1d1b2b2da802c7a39bf8687342164ae8e1c78`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c7493ec37c56ce288a71e8310eb4e9d994c0d68c9270d41dadaa254639be070b`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `9e8e9b1aef67d3ef6748ea067d528ae72a3a51e2cf99297e0f202ef6ec75afd5`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `c1ecc0b9862f150f95e8cb20c829579e45b06edc67c03827a7048cdc45de3981`.

## Independent review, 2026-11-28

Go conditionally shifts by 32, 16 and 8 before indexing the byte table. The Lean recursion uses the same thresholds in that order and adds the same offset at each selected high half. Unsigned division and narrowing reproduce the right-shift and byte extraction. The theorem gives the minimum-fitting-width equivalence. The oracle repeatedly divides the unsigned input by two until zero to find the minimum width.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Go and Lean agreed with the oracle on 258 boundary inputs and 60,000 seeded inputs per lowering mode, with 20,000 inputs each from seeds 17, 2718 and 65537. The control casts no power-of-two bound to uint64. It checks the equivalence with a right shift, including at width 64. Go had zero failures. Dropping the high half failed 160 of 258 cases and population count failed 189.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `6515e64059abeccc27da707dcef1477ba03a588c27b727352e31f37acbb8dba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68fa4fa78ad46af88be8152aead802cb71bdd6ffe4409f36e2d274ffb922e163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d4e0c1fc1d51f629356f359b8302432bcc13b2c2a9e86a2c341cd5bddbb50f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd2a4826f86c55fa8d656758cf51cd34dfd478e065875e20875f80ee5b4cc9ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bffd220e5c4c0b34b73d654dfe389726064e1397504ea98937490ebb3da97e7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `261fc97d32dbf5e09bbbfcb3e6c5ed519fe310d4d4e47b2faca904e0945cb13a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dfb9ff971b0c04281b5055353b4ac5ae460f2dccf7696dfde35513149134f3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00bb4b20916934b9dea7f14ecbb70ef79fb9659a3a25c00ca79b16e081436787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15a6c89475f126a68787ec43c0eddab0707878feafa286c072cce46f5add2825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb77fe82d920188f6a5b61b47a81779679e7945ae1d3316aabc3710d9c41282`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dcb88e788d05e8721cd140feee26897659c4ea845e9bf0d749559dd3b6e792d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07aacc70ac51d243c2820c46de84c0f8e50e1c7d280f5493ff85316cb061a99c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90da218842809fedd962627baa2b81b6e25e20356dc2d8b23809d2e6dbcbf845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `926f0937fed8387f8b006f4082f08a2bdcf3adbb4448b267c7945ca3b1639e8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `931902fa6192d72ea60202b452cab6d7b58a74e67494e1ebd2fbcbd3c2150d97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c7b04ecaea3993be9b8f34f243418fcc21484d5d4000266210d3609b75a3d3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db63ee9e6a4356626ab6e5ca805c9b8dd135d6a6f3061547105019bac3c09ace`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0fff66baaa742188fbb6730921d2812f9be8319e6aa059190af3576cf2d7ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aebb5265330afcf51928e3503b97116808774f4968c936918891f906805c0fcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d9ec0d1bfa2ca9cabd9c58d8311a1fa5fd5afd8dafc6371083c212c2fddcef4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4451a8ee619803c092d1539ba34c30a7be6fee14a7821f53e1277601eae56098`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5f3c667dd1934eda73d2061d6d9bc6154223c6cce0fc7bfd6c4ef71dd05fd61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d10521c7dac26169dff9e5d493b18991e001bdce17b8fb6eaba228b1362ef6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33501041aab601547493c3e311bd9e77f7570064019158262d64f2ebb5f0aca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d41663d10d8261a92b1786c428a3bd40a95006c300e34d20370b6dfa631ec1ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb04fc8dbc707a80456ea64cfd023fa00ae84ee5283daa801adb3ef6eed71578`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49ad85c6c0c5c7a7382e55eb9602862d3d8c02fa6c0271a6768b6703502120f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f0818c1590196532b0517833ede3cbb7005e80ebd3ba24ed68bb48d04f1f48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b65bff377aea58d48b97fb8192ca6a012b3cb0e791ff9cb1a60ac0558cf6ff45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69ad6cc4a908afc0e351f947864e669efdd866efe544463d0b740b470f847725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69233f9aaf573474e56a7f3368bcbad87ddf79abe3544ff89c40c9d60adff122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b1fcb292cb7bc64dbe222cfd5c4180e4306361aac4b8595c053b3b67a3401de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fc183aaab1b14365b31fffacabe02aabd72c1ee04e84a49e373a0f5dafd7338`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85a541be826ae5e1fc8a320782c1b332fee0987dcea54174a40b40cd9ecd69a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01fe755073567c37f3b76da2b613b6d9707e5e5594335f2641953803ff3c0566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec6a52914e14184303b0cd0afc01fa63fb1c4a7ebfd6a52c5a737f629db59906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bc69efc38d3c4ae8d741c3bf03dc3cf12c9eea3390b2302d40031c51173bcfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf360114f77263f690e09134fc313db78b07aa0e21f384bb9e42c44f5e3b0fba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `417fabe88d77fce260aa01dd8581880bceed57be043ac952d792651faeba3712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `538ad91337cdbe9f45dc9f0ea4a2d26c9ea831f722fb91934ed86c4a5ee8ddc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9e8ffbce4c248a5118aa581197037a8045c89dae809c73778cbd50828b5d7ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24f91be01af76822a647629fdca648ff91b149030c9c5486ae0f1c5dd278b836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f5a9804afe95687956000e880befaabdd41740919bfcf4f5162ef9fe6a2ecd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ecad0e34311acfffe6997960a92a32248fa966a0c79acd4aac3d53328a715db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `613ba8a3421d61a3afd6bde220a020c2679609be8496704fb9cbd6970aa7a1b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f20157def8230eb29a1b1beb57fd1fb41efe8bafbae98fd2752fb7cfc40025e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f522aee2cf2afdf949fecc3062221b1242b4b0b4d969a04a04f85656f44143cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bbcc2a3694dd9143313662f4e390aef845ff29732040af0a865adf777512b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45e3b0dc29552dd0f55072d68bf07b1e52db58ae1f853d9a80155752dd341270`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1723a9ca14382c2f0ab67ecbf9963d0750cecfa706efebc2dc0c41e3c2e845d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd5c91fb7340da9880510f4aa40e69101d3d87a1efd59d6bc3c04d6c719e7dad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78a12e652bed1ce9a58e0be7a54629de4042603c0d566d8c705d9e77a5087347`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5947a79db6296dfe6a69844c26063ec77a2452419708776a9898768a1b03d080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fe3b865a508203bf39e6a13ad3f8e0859359e4bbba0ed96f355d490155adcf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f927bf71c1e627f3621b4a14321b4de218f5a2a06d28efc63f3eebb4101a48b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e17dcf458643ffe08ea8a05b8804edc31aea7e20917998af51bee93cde8cff6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2bb1047d630907faac66ef4f6171225fb86e0b699b87e0146bea5ac79c32065`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e883eacd857b8413675e0b3cc4d4327c634d032558127089ce0df157d21d81f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71c5531ff1769e1a00fd82b0faaf1ade5f645c63affe510018cd14a6738eb2db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f31a6083733c954c18b8462b5182a67b8a0fef2b19173fef0a34ecd40989b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3ceec14f796b928688a096baad3ade50b3a1b19a1e130e21323b26f4d72c533`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3ba1105c7e2609f668e6cdca5920891ff0a1a16ffee15822a322ad02c14bb1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `796ce50572cda67eb9aa0cae8a96fbf59d99230bbeeab16491f80c9823aa09d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a22d2191153cc9e89c091aac8c0dc77fdc9402919964ba911f51fe2e277bbfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a04ef7c1497105f583e82918258a76a8419b6138d62b19999f3cd18927f8ef62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4d1a638b1baead6dfae2a7dc74a96fbe36ccf62be1b6c498684be49d85bdb0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `750056fbf8951b1986726926ac28b2eb60937f9ec6899bbaf946bdf1cfb343da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af27117d053835d6b1c435ce16e8239835d806e77db763cbf3f95f9bd14de6f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11992fca3365594de0e07e7ad26bcd3442f60817e0d0314a56df9029240e09fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1baec8031c8d18c02dcfcecf3860fb59566d71246ba1bb8d1c6f27c1aa2e232b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2e09c68cf2de3baea4a9ff63bd3360032875f7dc3e4b64caabcf39111eb2e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7007b18e5fadf35f1ea88949b9a11ab8ca91941d3365d321e2db5a62c7781662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8af69958aa9e7ee4512e14639005d255bd2f94c7a1da97e8e548817c69452ac5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96140ad01c080b56eb4fe19c81c946597baccaeda757ea6d66e38c0b365cd3b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7bf4ab91ceb3fa4e3221d2d039f4f9dab5daeb3b1daa21d66e9d2ac3c5949e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55d0a80f850cfcecd77d938324d52ef54e2213c88ac1ae213b835bab368ce3b9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0daa4e984dd35939e2a0ecc4ac9874fb63478aea29798caecc3c0b015b84e299`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd98aecdd4b8d930119f0ada9f1a37982f53d7c96defc57776f8d76c867072eb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b42c395cc6d8b0e920bf3af8517aa1301c30687b17b0acf8ffeb7ae6ef7c6ec2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `871f5ef6f6d1c505eb66284658d9552ef6e8d89596dcea0037c7e653298ba2fb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59e89560d007f08d42a2bd2fba0f7333a1828a9b5867ad902d586bf92d5e6cb4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb045d50bc43fccd71e3e7ff0c36f0fd92128356df42b188aa74509257a55035`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae5f061a1d797f61cc3f2d6e83e7cebdc52a40643b4e7fe956f455e69ab7e748`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55e010350b801867a97a91d575499bcad20dfd268c2c4598f689a930d427d970`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a139024f36b50af0f527fda458ea47bae631a967147eff42fd6ca14dfa66898`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83b697e5f7f221da83f01076d7612341ffa781b066328863ff73f9f247d21da0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a381a8f85e83448a8d79c3eb45c2474824953ede660016291d7625f61956ffb1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `564665f5552aa8f87aa2174e2100b9529ab775a6bd58151869aa0747cf08c584`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0deffa4791108392d079f0e0080fa5f3812009f38c154dffc1543f7239db495`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f9c3089f2687e8aaf36ff2b5286cdf08dd32aee4c2df1b22b18b29f827303bd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e5726ca7dce7d19812d2d24084e40298acc153e2040647cbed25983137fd7a5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e76b479b0fd30881267b9563e23016042e0807a4848a78a4e1f7e7bf2dfe280b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d19e730d434f5019411ec9cd153670b48a326285c5f63706ed86ee0804f85ce5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61270cdc4d0e1253bc011d7e2f3bbe2047393261550bfbfa68fbcbc2946b61d7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2588eba7bc45a998833845015b2fd3bca2b2bec127a8e6da7237e231458e2473`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e708520e459bf3f5dd453d4473d44316b8875054fbf6afa888d0f818ffef98bc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d448fd77d40435e6b53b7c050e62e7a66259dbd203c136eed8476dfd4b031e6a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `877be685606a91a6c6e97218bf684b0ff0b81163247a97e4bf5510fb20e2446b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8452932d4ef17f927d4874782e268d9c721e887350879f0dfc8fcf5a2f5b0b18`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `447b8dedbf6d0d405f25652e5f4bf205e7eb4760fca893f97e06a9c4b8a8f96e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `093ccbbaa06bf6520005359e9b449c80084089b959f5745a063191297f1ec252`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7265f3c7e08919f61a26f36ae6c120581ee9be06d96af70fdb9b209bb2c7ba25`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d2df7067140dd47deaeb6552ce78f65a648a015c290ce2eaf356e3879323a2e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9dcef72e3df81d55da8a85629113ff3f6fc611f389f7299c95e32c85c4882a8e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed7119b66096987e878cf10d781bd29fbbb7532988763fa902d92507887724c4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8bf16414798135ecbb433019805a3283fdc72c971863c9acc48a095bac6ac650`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `554c8caa13a636a86b9b1a9f9c4e5bcbce1c1c796bcac59bb206a19315f8fdc3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6664b663fc826477af8e9f3107bb5f98b1b8b5c13f4b3a59f98d124f882cd7f1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `330720b7404d537475e211dad13570cacdbaae65a04178ef9397c12b38dcf8e2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d79b1f00265a6f02150d4241383228ce32466944ceb029386c0987849c138272`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `77f84366816d357de2735856223bd21ffe723510e6cf412ac413ad05e8ae4333`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b6fb1f4ae00124f9085b5fd6053afeebb124a8dc6b0735ac1b73f577d41e3030`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f5a3f2419eb157e0e71007123b8a4f5ff0185cb890e1aeb8a210aebd2919d728`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dc604f627fdc2f9c01b99daaf81e977fc834e4a8dd8da7b76588ec6787562964`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `10cb331b2044592c557342ad90ae2e4fac7c4a3ab93e5ae95cafe535db88569c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `90600891852ba0b3f955f28f4264468d6e2d64a57d6edc97523a561fa17b2cd8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `df6791ceb0426fc4b87e29a67015758f461f1649eb2a1359c54ee88535548364`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f39fc4b58e92cc5e972fead7bd11fa1f0e05ad8f2af5d1486d406b059e5f71c6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `16432a02c163d212c099d755fb69f146ca93fa213ca699a477f226c71e1bd5dc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `56b4159c6ad84acafa6a0b2d15a4f07db48850609b897793f9085ffc13165333`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2b67a9a13a9ac1265293324e001c715f2ac9813b7aa9457ba26eee6b9be44184`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5dc93d0c126b8542ed8a5dcb1d6d573bf50804487f5c4e2eefe468587e502f3e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d1915da99fb4c00e13b4724d4e1232d1e6c39710bd9edefd94f5500f7f127437`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fd29f29cfe1adc24640955d999b5954fec63bdd3129aa0608e8051507d7cc6cc`.

Go selects the high 32 bits when the word is at least 2^32, adds 32 for that shift, and applies the 16- and eight-bit threshold steps and generated byte-table lookup to the retained half. Otherwise the entire value fits in the low 32 bits. Lean factors the retained-half calculation into `len32`. The kernel-checked theorem characterizes the result by the fit criterion for every candidate width and includes width zero for input zero. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L337-L351) · [Table generator](https://github.com/golang/go/blob/go1.27.0/src/math/bits/make_tables.go#L85-L91)

On Go 1.27.0 darwin/arm64, the registered Go and Lean comparison passed 258 boundary cases and 60,000 samples with seeds 17, 2718, and 65537 in each build mode. The comparison checks an independent repeated-division oracle under default compilation and with intrinsics disabled in both the driver and `math/bits`. The pinned compiler registers `Len32` and `Len64` as arm64 intrinsics and aliases `Len` to `Len64` on 64-bit targets. [Compiler registration](https://github.com/golang/go/blob/go1.27.0/src/cmd/compile/internal/ssagen/intrinsics.go#L1010-L1055)

The shared control checked the exact fit criterion at each width from zero through the word width, including shifts at 64. Both sides are true at larger widths because the input fits in the machine word and the result is bounded. The real Go entry point passed every case in both build modes. Truncating to the low half failed 160 of 258 cases, and substituting population count failed 189 of 258. For example, input `0x0000000100000000` requires 33 bits. Dropping the upper half returns zero and population count returns one. [Reviewer control](controls/WideLength/main.go)

```sh
make diff TARGET=math/bits
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/math/bits/controls/WideLength/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
