# Independent review of `math/bits.Rem32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem requires Euclidean reconstruction and a remainder smaller than the divisor, including cases with oversized quotients. The native control distinguishes a zero-divisor panic and the high-word contribution.

Evidence SHA-256: `aa81aba09e934d4985b10d44debaffe3cda06ae59982b33a7a526a9ca29db445`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Division.lean) · [Comparison](../../../../difftest/math/bits/rem32/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `929e6c1ba6a6537719e1784795baa8861fcf0063260258d80cbcb08c447dbb9b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1dc81de4b79490d05dd5fb66039769b7c2f9050d3e51a6fa1051004f0e651665`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `db0aec4deb9123415f4d0fd52506c7a08b55cddb2c3dd00f9eb82a671de57163`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9be330c9520fbde40e33f85a8d504453b21939206d0dc1131669097f46037567`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `1b51edb651d6b4f04050d7c2c41703f5402d3537de26085604f29bcc579515e5`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `a87d64385298bd094fe5e133c2d545c6636117bfecbb9849c3bd44595e47f3a4`.

## Independent review, 2026-11-28

The Go widened OR joins two 32-bit words into one exact uint64 dividend, and the modulo panics only for a zero divisor. The result for a positive divisor fits the input width. The Lean model computes the exact mathematical remainder of the same dividend. The theorem requires that the remainder be below the divisor and reconstruct the dividend for an unrestricted quotient. The big-integer oracle calculates that unique result independently.

The differential and controls passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 1,728 boundary triples and 60,000 seeded triples, with 20,000 each from seeds 17, 2718 and 65537. Go passed all eight fixtures. Raw division failed four, low-word-only remainder failed two and a zero fallback failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `11a5c10547edad577b5cd814c471c13d65592701149812ce443bed079faf4217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1507f967086f73330c645170a01a00995357744c32ad17e22ae599e9fc172de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `445b4aeba2f63f3621f9e9ac863bf5bc22229c39ff68b48176de5ec06bfcc9be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5726ea8d2e1bb30186a8697485c7634f02c29d3f09d46bb28f207c05490e2460`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `743d9293de651536c17d5618a00db84bc50e8262e15b87a3bddc7ce9b74b8f28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61f7b2a9863fe0e2d7f2f69d46088d5262b38c49ca9ca94adeb52525c7de7f33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fd0588a55e5fc47cc3cc04b34e67e6eb049b9f104619139378a730ab77e79f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74674d1f725b4821bbfac2d95ff7896c12f24dd1e8f3b63c4ef06d12bfc8f131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76a5116dd166f3e857a2d8b5a445561aaa0a126f0b930cbb4619523f3b56cb00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33386a7671e2fb5e111ebadbed4a001ca7f21bd362d75bc3dca0e4c4d0c33b40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a85f6af73de8d342721b064d968f376ee8a2d3b9d66c799d49ecd69600759581`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a177df49e2f03426e66bf8fd3783be65add63b9d03ca8c6f9cde6a3f94af90a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf67648e40728a3fff20580e458ee4a293a2df43e52dd903ec71adc4e2b30299`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d21a5e426097d1fa51249b1127f01c127cc697c61caf15590f82955d94db9d0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57d27c83741de23da360a754722d36f9c2ffc6644192fd8b81e73e7ed5a3a11f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e262460d6b2d83d71bf3f94cac65502b5e3b7344c6f9b18dc4a0ed95e5246dea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fadd452f308907bfc7067f3135733303b3af49371966a55244a48d2fbf0200a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1058017b8682a16be386d5666b98f51be7feeb47bc24da724123f2f57a281ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d10e9753ee8e29858ea4728c0376e25a3867ad29e0cc927c921587071402e6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3ce0541ec95e6d68527dc7b167bab06b790a12b9fc8d4fb8ca4970a51c6784a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c0d13cff592fd89a0f2d95dfeca276a4827f0522b506290f0ccf3f84bf640fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ff47d3e96e16bd2797cff97700923da0d63430a7f57c4d43956e291e4376dd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7076e0ee01ded45f37616e9a75823f92d01c9c75e0efd2d6912daed00ed7508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fa3f3be833a6388d39faf9643f5fad26415173149ebaeeb95ca10bf3f02a280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4405240f065c81c5a6176638208881a0120fd4ab37491f12ad035c6e320604a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d13cb86d2098896073db8cfdc6fcc0c86993f237a7cc0b0ad129b27b4306eea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc160af36a7de97c31dcb2a14186b5a9c8accba1d9be1e7d27202b6f6571f187`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `014df52c32681f0d082e55bd2f54663a0b317808b182f1a0040c7340c0f7ee08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03f14254fa2a9bcbf5b8f6283b769d7818c76ddb1be335985164a74b7bc5b2b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75c4d1f2f6771a0cf5d7f52bd47a746447be5e510a7b5e062036c2cf9272a19f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a337e6a9a1db76af42a22f64b35a4f75f42007cb0ef42f065234faea08bcf71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3bb8db0131d382a3312551650f2b75f702ffa93d7bef5d86bd263b7264d7577`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `612ee4f4f3dbba829f09402c68444fd03059cf61e963b2112b7e47ddf8afbf84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82c4daf59aeaa3d7d3a9290b83cfbeff9b738f9d68c3c5f794dc1f5130d32730`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11db2f9f0e3a233c5c0c09989f4a35b9fc4797184f9b911892b380a3864525d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceb6258a9c35d77ccd5ac5210b8ae7af1867ef84fc998cd16502bca6ca6f1680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7cd893137685fef52a98eaebe2c98d27605520cef89dffc62c97d5720e9b49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e292b5dcec16bf12e9c8f5627408c8e82a1807ebc8fd665dd38f5aff14e0fc96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `947d6af1600509571e74c25be4fc1d9c80523f55cfe156f4b33b0c53b8c58d09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c19bfe7dcaa8cbf7bcf9883a0c467f0105fa50cc9ab4de53f6bd48f97aee4e8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88b7027e2dcf3dd87bddfe94109c9ee2c1bf5a00ea3031fd5355999d629862f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10c12d976127477e5fb6e9f9b92ed784b323a5f6dda0c14479c70d85e97f6d6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e1eddaf8a3b0f1f945b318f8291f44aca2a9ff74dbcc14f08ca8feaa4b6f31e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94ce5e17cfaf679541c0cce9ca49c748d922aca8c7a411a4be78b55d3ad73377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6e87b46584235a1de3065cd144e7e25ca53a6cb2b581fa0340d308b4d50a7d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a848e9fabe325eba442695839ccf50f4db1a4b9d25edf9f4bf01eaa3699448cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fd155589f7838a9e2ce0fc9539854139b5817e9a72c7ab58fdfa150e9f645b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37d0156939540fa0c52b26f42c87d9a6a31f42b39dd5f149968c09988b60b099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed7240faab6fe1c6c84e806d31b06c124f01c67a7826671c0c5a54eca8185e8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf50519c5d089a65e30672926e11046b000e5acd17282056bb8123e120ee9807`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40732eddf8c350bfb63fbe9d805edb506e3c66f9a22328eb24c98d1bca7e7a75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc72a726843044c2e96ee91f83eef299dad71e287e1180265cc10eeae5ef9200`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a28389ab4598f45eb356b8aed063bfb7949f91900f410ffabd165bcc22b0e9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f073ceca0ac8cbedf28527eb0a0d99977c377cce0042f2bbca82fc6704715e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b25b4c54e89b6228c7df890b2d584bec10fb8a7fc751689c9dc912ac44947f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd6aa5e55073c095d24d32b971bbaccfc6d3c3032ecc62e4676390c47e0c3181`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52e22d0fe3b8550f8b1f1a0b1f0a8a9ae956f447e41a5cb8db40430bd44ba632`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce37d2cdcb4286c6c630d2a1c7539889f95310335e2d7784ca293831cc946c27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f318e8ebb96627b8e28e99a0dc5a74f99c54a8b8fff1739246007a68e56de371`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02fb3e2b6e400ec75571fb6e9109f01b69efd09c64350e32e42c9327b27b07f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `414b4872d28c79448fef17addf33fe6ab893e1b8220415b18544aa6c6112e049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c647d3839e9646152e49ed0f49de606e0e98e4c14624ed82c25345d971cb821a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfc16954bf39814cafd3d1523bc08d76a0c1dded39136ae546241079924bb1e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `998ea38eca1dbccc99280a85de3576177fa195ac4d673cdf8d8c5af36d45b570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b974e52ae3135555e55a7625d7758c63352c0f566d94071760fab1560dbe3176`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21e3ff5d9282d523eef161d4a4409b10c2aaf390abc8f313222d8625d372778a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb3aae685c82b3d64c524488d57e7a8d3dae698cc978c7bb6c7eed4dd32c67e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1fa782fb410a34d5db35144b05700c26ec5829ecc25ce37066f9e4ad826d5a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04a43c74be748fa5d9a01b62aaa85bb72340223cd91def8fbfb10a26bb0c8a7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4d7530b6c2ef656eb2a95e4ae826a5e9642ee510a3999e7dae45611428e5734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80cb50e52feee81d99ce59112fe04bb6f3d975c59d67c917b56919dd306f466f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2057d389f319116fe1b30b2a8350c63fa6a2fea927570c86e7cb4612872b1dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d505a5f069a90a9c85a532181b2a305cbd4bb5d274f1bd9ff5e8a44eca6f2428`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbb4893949ef64be3aea46918b272ac1e62c753fde1dcbbc3542f593ceceea6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88da9c9f2d835a955f18f430c8225a1fb5da5efbe84dba8b238a03451c6b2429`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e42a6e4f5a750f36a4ffc91767cc09de6afa1bba729e6170c76fa36087b1fa06`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ba44933b29f680aaeae6acc782cdca4ab6f3f2214a56a4349e56768b5a4c8ab`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8684b39d24cef8586b4191ac245a49b17a00775e24d2697f00a8ea08145cf3ca`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36645761016500e58a325a2c7e80edf5d20616afd4b1b473dcb4a79c4cd249b6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f8936187a4174598d5c9060585d4f505f31f6aeef35c4d52dfefd6fc3d365a4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ea6dc6877b7c772fc7b593f991679a8d62b05a6207358cb9a724bb182ce3c70`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `962111f3e9338c3ca7ae86e9e5780f8bbb55e31e48f784b56f255e7b177adadc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `098635296db98230bb6d14bf34cc9b8e491c211eb88e32b755faa06a391b54a9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0811133453f7c5e685c10beb299042e556f0ae16b5107580a8f19027f7602a7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `570c58f93844d6571436fad71d8b0d6aa0f8e85ef2d30da8ab596dfaf2a29ff6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37acbddf622849dd948567d4cc8a6713054b22a08a9737e4b75f32894fa6f7fe`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `110ebf245265b58727ae038310ee737cd8861ee95016002cd4b5705045c9c175`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d55763b8deeab6a973b424175e7c73af60d0fcb23896fa1dcaf22d4b9573eba1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c86976d51ce906a590d9a55de3f9c9c3f64517bf9cab66c442968b1f6fce98f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55af6ebcbd2d713fab5e60ab77e2c061b4441721a177e454c5da70be29494a69`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53cdd118401807659c2a55331cc55cd98fa79a3b890293a27955c8483d08138e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b109bf7b92530641765e31597c3f62860cd1e61f90b875b62415cd07f56cf193`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f08a9c9fa1aa716629b246cde8fa70ed2db7d696c39dec992be1bade0c6b093`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47fcf32dfbf909aa3677fad9d29c37807f1ad61a1374d635b4c5757a9a2b5f89`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eaa5edde3a178ec94c2988afff1e14f0cceff2637fc847cafc0d87cf81691fe6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c721d5604f0c4158c294d3cb749568316443a8dc9fb3acb18aff7a791143d6e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `888fb63792c57b16a8c2a86855cb322e1729727587751effae4bb078d3484426`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f42fe9cda39093032ac6878daae1ed2508aefb9360d60a22bdf3d3128958d16`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `236a732737fec6e88fe18dc03a3e47a73ff7635dce4bb3d78cd3f5906846b67c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39ccc70ce680e895abd34ea89aad97fcd2d643716f9b1b71dd5542138cff084a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c3e60444fb79c07ec071eacb30df2d32fbd8053a8f432cd8a837a7eedba4cbd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33a62c65afa248fc70250dacf9f82e4de2e8177e77c0a6b2188a0b251ac03037`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92f59c72059bd9248edfcb65f86c159b3ccfe25ad1c01d4fc3750a4b2c2392a2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72d5267b1c0d42a03ee818486cf76d689b0887e38db2694d2c4507292fbb1369`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1af0f59b76d9936d8f8ae7ef2ae9ff279f2f0a41fa14e7ed4d788dccd3401b0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f8eb7f197ccf52ff767f77606d6edebc6e5b79db44c00486b7d35e36710b539`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8dac303121a622c98bbdd8f323a345e44a3fc43255eb6474370885803b4240ce`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f7adfba1034449607b2f020341e17838fd8a9b478cce580574758134f29e99c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0e746c6a59016e7906c109e5f37d3f88f4e6a0074460c667cfac81b1c52bf73`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `25df690688d9881e3306ccc200449a74df38f2bdad257f5057dbc6bb545c0b51`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b3298605c921c8d1294939af3fe7a1a8cb07b15bec492b89a99a9bae78c10bc5`.

Go zero-extends both words, shifts hi by 32, combines the disjoint bit fields into one uint64 and applies its unsigned remainder operator. The low word occupies exactly the bottom 32 bits, so the dividend is hi × 2^32 + lo. A zero divisor triggers integer divide by zero. This path does not narrow a quotient. The Lean theorem covers every operand triple. It proves that only zero triggers a divide-by-zero error and that every returned remainder is below y with a nonnegative quotient witness. It excludes quotient-overflow panics even when hi is at least y. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L580-L585)

Go 1.27.0 and Lean agreed on 1,728 boundary triples and 60,000 samples with seeds 17, 2718, and 65537 in each build mode on darwin/arm64. The direct check builds the dividend in math/big for positive divisors and checks the runtime error type and message for zero. Cases include hi below, equal to, and above y. Run `go run difftest/math/bits/rem32/check.go` after compiling the Lean driver. The intrinsics-disabled mode adds `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off` to the same command. The pinned compiler's dedicated Div64 intrinsic is registered for amd64. [Compiler registration](https://github.com/golang/go/blob/go1.27.0/src/cmd/compile/internal/ssagen/intrinsics.go#L1277-L1287)

The shared control passed eight fixtures per fixed-width entry point in both compilation modes. Substituting division for remainder failed four, using only the low word failed two, and returning zero for a zero divisor failed two. For example, (hi, lo, y) = (4, 0, 3) returns 1, while raw division produces a quotient-overflow panic and the low-word mutant returns 0. Run `go run coverage/packages/math/bits/controls/RemFixedWidth/main.go`. [Reviewer control](controls/RemFixedWidth/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
