# Independent review of `math/bits.Len16`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the least unsigned width using powers of two, with width zero for input zero. The native evidence distinguishes width from the population and checks high-word boundaries where applicable. An extra Go-only bit-position reference agreed for all 65,536 inputs.

Evidence SHA-256: `b06abf523aec2bb7357c14be4cde379c741a5ea01f946e6ef1f39531a2a6bfed`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Length.lean) · [Comparison](../../../../difftest/math/bits/len16/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `8c68b1547b0040a605c2295cef5be92acac0263d09f66de3a338ba70d51a91aa`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d3d3a69ce67e1c9a341c76b8d3667702c478c9c96594eae276e3f50262b4ab84`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `38951fd8a2238c7eb36ca45f1a6390c6ac76795dc2a7e4390fb5265b24aee88e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `97987ea8a97cf1bfbf4da4d60c585a6170f7b994a55fa6cbcc4aa8d54d552b65`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `dae28c589de12f86420b0dee5a2cfdc0cd44eeddc6d6dfe571cae402216180d2`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `68427ced5381772e49ebe8e512d14f28001dd2016a974d38f67cbc0d0a828c90`.

## Independent review, 2026-11-28

The Go body uses the low byte when the value is below 256. Otherwise it shifts down the high byte and adds eight to the table result. Lean implements those branches, using unsigned division by 256 for the high-byte shift and the modeled table for either lookup. The theorem proves the fit equivalence at every width. The driver finds the first fitting width independently, and the control checks the full equivalence at every width through sixteen. Go passed all cases. Population count failed 65,519 cases and fixed width failed 32,768.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both default lowering and source fallback agreed with the oracle for all 65,536 inputs.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `ca4f88869cf8d37c0e11c0ba71ef98fa36f9c0ff7e262b408cd4130e1cffefa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ee0b6ced8f9c493328aa59aef0990b7447b456096c9fe5de74235353c17454e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2a2d480b732b181f2ee8dacb228104a26f78030eb20db3892b699cb2341807c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8014845ffa3d11b4d823cfdc1e2e470cb4252510713ac611d0d83f5099cea21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1091277313b59b8295ef924e70b67538eb667a18324c4a6768b524c7d2061e58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c85a6bbf88e4f348a2f6dd3603e344d15e51d5fab1c141d324f9995bf9523901`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83bbec03b534a0927754f73eea027a86b9a36eead68fae96941d1a53d1e241c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `563548055e16faf59c066cd89c3c14d5975aacb371cce49b7427983d4de20912`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c749f9f5c64b760ab665c7f8da9ae40e6257a7c3422873ca50a298308b88b6f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff682cbb481667c33301f47a58b02bedbae870c4dc2d54770facfb785b8f2d1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed6262baa78b857d1c241cfbf5d0281704df3820072a277323a54579a3aabf8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `309af3b915835789a651a08a52cc05257056425953f9d236071188ca65fde50b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d497e3abbdf3532b9b9e32887f6097592952e8c9ccf337ac1074e35d7bf525b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0122e727ecf6b63cf4de76b62d458ac76f11dc9225a834e11aae6b62fc60c680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fcf2491fa251a8054f30573b221598cbc4a6136cb52b2c78af7222648d4cb15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `454e438b5871b105c5ba7888c584c2458c986639b384566e184581db138c2c10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `810a79e1659fb2c5419e18e74b9730b516a3a18d566ea9a8aeeac646d0543ca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97e410b7d63875f3294f5cd4d04aafb4183ca0bcd54c2289d5e741e71955e2e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62fcfcca0c8a9cd5fc5943c6637ca88c7e7bb55098670e13fc16d135be50adb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27bf3179f6c5c0e88e3c50f8c7bc8e21f029fd574b2edcfe72dbc8ac7bf42561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1998f8aab54fa9aee8b9f58fe5c5343d6f632bddc5a897f5e7673bd2eb09855d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `718ea31cfbeb6164f4957548f0b7a74cba1fc4c946d3b87bd9988247188b39e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f219791119a7faccce5a8c35062026594a914dc83421c44a55904a9e2708d727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `416b37f360ef6b4a50f83ea7a3296298846544adddfdab45d47da2e57fdf9cfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1303190f3881066344ae4c8273f962f0614efaf0beafc8e4866b1fa8ef8a246c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bb0118cd578c04b4ab76a7f6b0e4686f0e93fd874f1f0e84b1f2fd25124302f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d940388335806421785921fe7e0c563e53ebc1d12d1def3f662f95d2eab76cb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e6b1d9494ea90ce55f09a07741fe21e44ba60319f595e723cf01a4e8f6fbbc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c1d92cf46892ddd2057fdd9f9f8cd7270528d501cabc67cdaf130add6d1fef2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a80e9c6dbf7aa36bffc63dfa574de1ef733e1eed1f4b5290b889888e926023fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `164a2e673406819d46d4790348544d8e9426420f2004b6624d1cd4fd6c70faba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2bc53c019a1e1ae16b8d143f6605551cd5543a9d88781726d3802a11250b5fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dff15649aaba23e2b8063ee05f32951988564c83bc81937c5178d6fd78e6d87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f10ec8279a6ad146e644f20e0b4e6ff5f36fb9d64f953d2a270cf54120cb1154`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `009734ddd8603aadb8f053746523b962c80d4b85e866287449b21852fac1fef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49aed2526a93bdd7ee40198649aa9a7e3bc49c7e1f551d9e02b60c63fa0db1ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7629d158dc85554a24bdd206d5f5dd81a9b9972fcd91e05f7d445f2cd9676774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a6c254a12eb663f34cc58d0b5c11fe4b85f46645bf52bacfb8b6c2856a7c5cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cb645d5989115f619584b47d125b924496cb7378037bb4cd7892fb60e923ce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddbcaee72088af292071c4b40d585791a1cac9a0feb1159b22e0bd59ddc94335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6906619865aba40ded71ff28f5570c569548c1d7cc66aa968aacf14108f70d54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8c8143f3dddc6450948fd7863d2a325b2b549c10fef70909d3e5f02c55e7ff2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18ee62967346f7a37120835688f5a99b1187b8898a26e2c20ba8121993fcec10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58177977e298d1e66366b708ae94aabf5915d0b525924255af6485a5c4c51e4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d764b2223d4dd599f19c6a0dc639f4cb20aee8150de88674d657bbdfc7879d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `103825f8efa93b2489869aeada0538e5c897139fdfdcd97b0cb978f11e1fec1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a4445ceac1f62833ab626665bc8f1c37c45b04cea29fb0e638d118de463a0ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baade3545953459ffe0dd125bb16f5905e3183db3333d3a2526600a87a65e46e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `097e42b1b7985f08f04045206ecfe434c82b772b76c4b10a26eacdacad063627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de9bc6b381efa7c510fd6541caffcdd6704fc652872cc1fbb054ca82a9eeced3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6d7eac5463c57420b1b7725b9caf1c2b41b8f5650999b42e0c74500b73b207f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dcb2e9aced9b0176d6440ed3f574e85f8b074f26e34236d61d54eb02105b3f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a3cf4756e4483dbddef4e53f9662ada77462338bcad96c65bc03e81a14cf4c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15263129bfe00818c8c3f378313599cce0e3849807079f6f7755d34b2cd92dc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf0d0d0b1d66a5cc1442f5899c4c272513db3326998d761e536df866584507cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90f9e5ad8b5cb65e37df5fd0ffd14db007cc4cbb388a1a24fe3424198e87b3e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72fa55963a3ca4383576a9b607ed8e0beacb780dd61fdc668bfd43e752234993`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdd013943213b6c5be1d62cd23437ec013cb34e99e27bde5ef7b7ceed3f05709`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ac23dfad55457720f83754b03a5dba20eff2e6e09538fb68878ab4d86dcd17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ec41c0d140bc3bae88a1ba9744ce19959589569559b10e84705044313a80228`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81c3dddf694bd800aa706b15d83ff489e542765f77b99b41f76b462008c33909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7a7f47f13b109af3c2631da42dbf25500fa59075dac667aaaec389d355d9433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f36bee0d812dd8dc4f86fdba3fa2d89c7fb2fee8e4f2025e5d56f69b5c176bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb41fd2f72bc35f926bd62a9e21dc0f757a462139ea67b861b32324b290266ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7cf0eefe2645f081475a8dd662ecf1111d932121a8bb18e2e1e115cb506ee4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ab22c98ab38b480ff2e660878b7d1402a53d1e14325ca3f11150d42615fdbda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a83701ab7d083e10e3cf58702f341be497f6bf48cf43d60048a5bcb99d52e6d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ac7441e0c50d0055b133a77dbf6b750ee488eb6e33b7ab4676c044bdb41e081`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07983038cc9a13b9472a301e57c0d04f78956ea6730f7ece78f2010011fbf7db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc10b178f2606846ded8b2e501d2b0d2064d2031d73cafdf13ecc8e7ed16f70b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3879dd5055fdd590d5df5e8f27e508adfee18e0e708200e0a3fdb20b5fa7593`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0da87a5797b1db6a6c669a5d752d4a84df8aa4f57f6da4f306d780216765a63e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1a757370e64f974594f33e7ae1acf40eaabdcc8fa5d6f07501255781bf1b5e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71bca7552f5b263541cbb0a89ce7e810d9d81014bba92ca52da6113624502302`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae4bed8fa9147418fef728b4c594a29080b28355b3e201506019a501b497e8f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e006d49fb9a16727410d1409ebc901bfe089a0e91e1a91aac3e11a1c39c92cf8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc1dbf99c0beb4ad260db33cd4ab9f3788b7f8391b9a0ee481098e340a901d05`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `708b25c09e120465caae853f8eb510ab46de78530d17678e34596d4b5ec02560`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `769195da5266200dc529f08ed473975e4cded4c887b4cf9fa9aafd21b75e77ab`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c960cd8ddd313c6ea95a3811f0baad34e7d3f606ec7de9d013b7ed3790620726`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a765bc2405d0f7200270e6c5ea9308febcfb468d1b0c10347bdb1ea28cb873d6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d208d80eb3caa3228c4011fe7de21defae71e421abd3efacf1be2971b9bff29`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `13a880ba07c7f4085b067a983d0826961ab6c66eec24d7664247c352348fe46b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7382793e356e895f2ff39536648d59379fbd5e7351bb9904dcb14b5016f3552d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c02e93e19045b169d56a3c65e7c773606629e41cbf762614b182fcc4a5b365d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7be0ff405498a846c1f3f71597ad147b9a08bedfa764cf234322c67533dad8de`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb8040b785aa566f627bd65888e66abef124a289a985c1671be6d68a341b73a6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f60965104e5dd46e3836f39403fa2f7834a3d04880fc450bf1c3ec41bd9b273`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `321360c22f239b64277d409a4360eacb1682e57f60723c16375025bc645a5e7e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18c81a811940840de385b8ac36f38901720622cb360c4817de3f3b7e04bdf43b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90b7e29583a4b6a3d37cb61bad93d90ed95552c789a9d1e57a26dc62a159c893`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `996de2eaf62e7993e7d8f771d1cc1de7633323a189748771c17d19f27869e54d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3dd4d3b3f3504f9ac50ac17b335d230b096855a4d40b861accc548a2a080a37c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e776851178de0901dd2151b17bdd17f0a3c01de4c391b12edb8929972762e4b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `707c7e6d788ecd5fb87a14ee91f79d3847b8c720dc4eedc6986d79b3889bd544`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b3f934886f01c74a48431d62a46293978e1af52ef4906fabb2d2e3b6c20ceda`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `815550de187a1dd60b05402f21bbad9e599c1082535aa1f88b5e5b97609a126b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `13dbf1fd0b2ca89749cd08238eaa94faff231b1c83a2ee496cafa55d2d5b2085`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a5e3fb726ff234cf6906c4338abdc55a3008123c5b3b330461259c0a1d4ca93`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d34fb73a137034adb3095f476e93d66c1729882fa4f2595fa657368b3f7a0685`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fabcf587440bd2b1dc63935c43adf6b77e35c2ee00eebec1e34a827a272bb6fe`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da72cde9eb0a3213d8523a91ed3e0c57f49a0adbbd2e6257dce55ca7e8bdcf1c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b69de80868257f98125f6343d14af3df3439db237c3ab885a34655ab934c70a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `573b483ccbce560cc1dfa14e0ea425dc55d6770839f4f4ba57f35f1d10a7dd3d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cb217d3f171f72bb28f7da23cefc0dfb1ed0c4f1a9cae514d6c4f00cbe17e87`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0bba60c85acad04d6baeffa2669e3b8e44f3dcffd0cdc9bff7ea2f98d2a7d24`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f90d09cc87852cff5226728ce21501203312748dd6a56555670ed2853025b37c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29c82f2b95b2edb5dd63f02f1434e37d51d6d00674e1ad9d709f5f191604c9b2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d28c3f40379016374ddc382c86865fff125efd34859defe85b207250ff0e387f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cca3911a7efe46b87cce0ecbe8f5a70a8a61acad722d2ff32cc10243458f15de`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b23ca5e46e910d294ad5df78fc4381cae251ff092b8d9f176aa58feddc5d4093`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `762b3d8faee731155afad1ba95d06cdac087ef5928d5897d090eb8ba5f5c0c17`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3ec0018d45625a3fb9511b85ff7318170f108481ff8fa5d8c44557ec81f9ebad`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `591de9c1ddea8c8cac85b9e9903492b2ea4b6a793b51275077712d734f8b8b0e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `42f7a4c62c2f8678e760ddda77083ba7cab084c3c74d38e6eafac724d450b6a6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c203670c458aeede6075af62a7e0e5f289eeff8a336aaa0e98129c214bceb634`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `81cda1149374bb9d90802f9c8e6d9e66755bf16ccad404b13547837a887a867a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `de6beaffe4c43d3ccf1d7044da2570f16831afdce46a427328454942cd05aafd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aae49e963f51a57a599cb28688a13d440cc17fe74233115434a626de5e198927`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `75e7da2b3e2d16748d5d96978d4122a906ddacc1c0acbc90ef0985d8bc29eaac`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `00d7e881f78546d783d93436190f1a9b776afd2dc080d1c2069eff0e3417a862`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `86a6891b91926d139154e8db01d7551c7f69e914a6b08cc5a7318d592d8bfb51`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `19ee84106e197507b24651df38f781b8c29148df814ff45c22dcd34830c3c634`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `24542002688dba4f354e5a9517a7aced9bc5e1da7df0b686feaaf9f112390ce3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d18e75edaab4fa8e274d6bf3e8811817d1ab87e9499a1f9d66096335003111b1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `67d2368af47f68d3e64fbcbf37863430a6cb7a2a417be9904ff2358c11c8b1df`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7a2728ae7874b10f75c28ea314183a83adb8f908b9ffd24a4659de3ce4c55fc5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `42ef0e4a07f34c6b1d7bb4343e5cc2e2e23530fe124387f22f47670d6671b364`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `00ed0bde4f025f1e0e4dfdeb83d5c6a1d167847b756f07e5acebb713c357ded6`.

On 2026-11-26, I checked the pinned threshold at 256 and the high-half shift with an eight-bit offset. For smaller inputs, the Go code queries the low-byte table directly. For larger inputs, right shift by eight selects the high byte. The Lean model uses the equivalent unsigned division and byte conversion, then applies the proved table-generator model. The theorem characterizes the result by the exact fit criterion for every candidate width. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L314-L321) · [Table generator](https://github.com/golang/go/blob/go1.27.0/src/math/bits/make_tables.go#L85-L91)

Go and Lean passed all 65,536 uint16 inputs under both normal and intrinsics-disabled compilation on Go 1.27.0, darwin/arm64. The driver finds the first fitting width. The independent control checked the quantified criterion at each relevant width from zero through sixteen and checked the result bound. Go passed every case. Population count failed on 65,519 inputs, including 0x0100, where the upper-byte branch produces width nine. Returning sixteen for every value failed on 32,768 inputs, including zero. [Reviewer program](controls/Length/main.go)

```sh
make diff TARGET=math/bits
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/math/bits/controls/Length/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
