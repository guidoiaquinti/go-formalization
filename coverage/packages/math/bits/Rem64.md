# Independent review of `math/bits.Rem64`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem requires Euclidean reconstruction and a remainder smaller than the divisor, including cases with oversized quotients. The native control distinguishes a zero-divisor panic and the high-word contribution.

Evidence SHA-256: `c76cd68e70a50d4ab52c6a59e383dcf0518f8e08e91dbec473f7a3580b74e549`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Division.lean) · [Comparison](../../../../difftest/math/bits/rem64/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `b4cbab1f1e7af017622544ce6785104134d72e0eb161adcbed053668af6363a0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d47e78210368dfadb40ea68faecfe6956e7216c0015145f6f5da01cce0a48c91`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `3e307ec29ccd6ebe0c052d6a9190f905d89a0b1a81f11d7a1a5d3ac80fc7e0ad`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1eda5f2bfa41bbfe9f25eb0165e8a9026cb14a6778623b662f6f7fbca211661b`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `470614308de57e8e44970771c3a6cfe51a1141760178887d760e5f245203e7b8`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `25236cdd535669a70ea19e652a51144c84f27f6051d6ad109a03f7a725cb1d42`.

## Independent review, 2026-11-28

Go first reduces the high word modulo the divisor and passes it to Div64. This preserves the original dividend modulo the divisor and puts the reduced high word below the divisor, so the quotient fits. At zero the initial modulo panics. Lean models the observable remainder of the original dividend. The theorem requires that the remainder be below the divisor and reconstruct the dividend for an unrestricted quotient. The big-integer oracle calculates that unique result independently.

The differential and controls passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 1,728 boundary triples and 60,000 seeded triples, with 20,000 each from seeds 17, 2718 and 65537. Go passed all eight fixtures. Raw division failed four, low-word-only remainder failed two and a zero fallback failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `319ab9cca820f3c172fd952f493b6ba43d055bfc4ccc952148e590d496042d98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3e5b777e0d6b2eea035586261a547490879be6cfdd1b34f4e6210f099a03c94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0edd9c774e2503edee69b97aecb1172617ff5b2c93ac08bd7e345dfe86363efd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `030a046e2a532a9216af9db8229ea6d43d656fc865a966b69dc0a3a022b11a95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad129008c3100dee0c248498121ad7563313bf8d76e30cb0186e5f1d19f0b425`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be45af1e92db63cff4af30ca773a8b05dd5be648c7f4629f1fa4bf7e83b3ee35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf749ec61178392eee09b8c655288b28b4f0769743a41c49ec30405276f37121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74e63e146ec8a88d66894b58b82c6fc8f0e24e752aba919488e6aa68b447cc79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `968b907e525918d4d3d19432e77fcc6b420df72743ba95bbd552fce581f6c56f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c265014330e9fa0af014dca8fc929c94a5c724c9389bfabc0a313643b7887d4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e9ce80ee4f923f1c3f2e3208df81fd993ac04af28bc00d10242fc681031d71c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14aafb8124c55b9b117e5fa1a9d46d8637af2442d526c21a550657a6986f0b82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c73231fa3d26967032431f6a8509f819b26a80730e7d59bdbe52f026418897b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a7f4b92f251fc168945b5ffd54423eb40fc5386b02c0c185faae85565b5eb00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4a888329621baa95df59ac28ca9e014c0a2fcd74e014d022421243f67f6e3ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90dbb2b7a6a7d757ecd6018310cec55c43d58a3752182bf9220e7c7f1ab8c329`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30334116c99021aa6057c83a0a26422e244cd1ff675f8d7f318c2196e7259c91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `608ec9d855e69259be3684317cac7b567fc30f5e025a6fe7e836276d7b6654c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b6b4b29c5ee2b9ea4f7c2a005edf16c5dbae0f642e2af8677ac2512c95d8163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a040ee53cdd3a9a736ea8986c398609ee13111599b624f0130df54896e722836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d750f67bf4230066415675f225a3a600779cc69bda989bab47f6cf85aa4a6496`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `604dfafbe53b861833a99f3aa438139fb422bc50669cf84fd6b61a37b7a01025`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aff9548570b99afdf661d8333e426902cb3efcdeb994acc854a7b14cf509fcb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3936c9eb672fd472d616244005f89a5fa20d87ea5fcd0fb2508acb12d5784b27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8e388446f3a04691521b2b1215d07ea2873e902a1947da5ba2171ff7f277692`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `975d6ceaa96d07a9976adcf033ca63cab513eec8c73c540f339f31fac3ff8d52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a20a58f635330f26bbed693fd1808ac22070ae249551a63834a596c459cb4e3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e83b774f55b452a340396ef2dda8f43841401ccad0fafc01834024557ae72f48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `793df88f4757807f36a083709ca9f7327fc22e11054d19ca309bd8bd2a72de27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6153f3eb265cbf1a0a6a91edae8ac1a28bf0bc07d4da40e0ea19c0febb73d133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `356f71af1374c1181b8eeed83494f3d49f92df4f0f4691af802923670892ae2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8b42f7865f0b55af34a03a01acd7d02f51eecea95320bf59780fd11c9345c61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cc1b89f5f37287904248764e7e8713f610bad3338f2fbfb220155dd7e7753c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7fe099877aa95c4f55a1ddd37334930b419ba430ac7592b1e37e76268fca2ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af05bd679cfa4ea9c79ba6fb40c1a1d29a56033a82b5849e5aa7e34096e7c06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcb2b7c8421a074ba3aa3a923434d11e7e0210d27ab2076338812e7d5e83667f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6f2d521ec39285a4ca0df297cd2526ad3f1ff6f6a4afd2017ac04f564aed2be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a231b1f38f990f7dd700f5bbb127e767df34227b2e91ed90841022c7f9952250`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc88d8c1c52ebd5cbbab387b5fe5b4b1ae209981a9c7ea6a684e4038c9b81623`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `277fbca3e36aba91d4925dc6990f7efc1b9bba25a42683f5cee17dbac6c383c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `591c0fb629d645d0a66a03bfa47efdedad73147b07391648eab5cbfb51deabdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eac510342f4534b7cfaa8f0d1860ea7e781e0a4bad0d7867bc76d0c088832f45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4783c9b391a6326f4c9ee678c735380fb6a59cb848aa78915b34bc410747ff62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4000192d694466127c64fffda2cbde35e89d4eb35aa22a92257e442a5167564d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `468817161dbdc9fcba7739cd33e481061faa327cab6018f33e8d50b556a85b41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `089ffb0d64385ff177f2a7ccf398e94f2d5ba1135e361bc65e86f145c929356b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98fca69e941093bb67474421ac0b7a09187ee31187d6db117842b7badbd55743`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06571c4e8f8d252604c3502e90a2f97accb806528541adb169a81f5ee46074b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `891896fb7a233e50930ffbce873611141841b43a88d86f67e3ff7bec4a4d7add`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d1a01d42f8ca9b050c01c8f0c980f53bbdad79662fabc69955b0e388da7cebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5c932277e972a9a61ea78b3f7fc7192ab904c34bbee0b35b728e5575148211e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7a9d5d3a2725d84f2bcedfcbf87750e0b55276412a3920ade0f64d0545535ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98faee7394b3d68ae7970299956e76ed493e7ca8dc0d709ac73b822ee45fe6c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cd71910db0525bee4965dfac0dba8f9988dcc2d93713b37c447b156c6b7d2e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbd3f0b08b52112f5c08633fb40e9ab2ea7826a5048932f5f121e9a5e0f8ba25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f872a094d700cceef64781d57c559e1466faf78ac252d62aa54df93b532b3f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afd2fcae870beba1ef1ad964560b0d4f6930a3e57ca78b70a62ea6408c03d7b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3995251008ce3b04d109a4574e3497295d19c4632e6b3921008eef88c661503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d56fbeecb743bddaa3a2a7d01ee98764a09aa3dffeb68ff59a999d65b1ea3b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b5aa53977894b53ecfe029de84314c0fec95c93022cc12f8a9ae8b935505541`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c47767a2ff8a6ce1307010c491b72bfebfce00050f72fc675d2eee5b1ef7da0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7536af24c916215f6ec3a16def7287a4fe97d76913098b06dee4a0c29f0d3a51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eedcf82643083c69478a8909be0dfe63b2a47c8561b38172cc64419557aab8b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a7fe9302108ff31bd9f0409384f7a79482d0624cc0815e7191adc3107ec665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fcd311a6951c4e9f20d3c0cfcd756af734df4788ec8dd2747e9f1762bbb2421`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3b11611045dfc6ecc83db25e207a3266ff8a1d0d0f7367e20123df089b04cd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a81a9577001badd6f9d05a52ea1610752a34df6140fa1b87c04bfa2475f9632`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46475545f12effc414767e83f2b321b7be0896112da5005e66b00b19cc6de7a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce211b1f92ccbee74ed8a4ff02e3cb46ec74b9f773de9a51add93d1ad496e742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e635d348f84d14b1b042dd30956e92c46cbe9053e88e22733fe212ddc2b2dded`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4842d5acc00091a988b5fb059655fe09a73417b65ed5405217a1783458228dd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c482bc31ea5ffe1f912ff581cadee2b73b9ed3642af2d056dcb4dd12598122bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8cf9d1847194f0dbb9ac9dd439fc7bca7e9d13c8dd431532d262cc547dc8716`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd8f1e109865dd9e7c51c9df8a5805ca24f2d9e7f7b9f6befc3e1b223a659af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0612fa3703e7d03b287d8d640bc1f56636564ef52ddf264e0cf2ae7ffec7fae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca674fa71639dc25fccd00d6e801a44670dc0bf85a88b043be73332284c35fbb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7e4cf9743131dba8d53e51933a82b51b6e024550a89db52e43453e6a1094edb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfed80a64cb6120db50815d2d87b1026e20eece7012d33728c5b3d268194ddab`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `640bfcc6f946afa5c2627b4b00346fb79d99ec810fe81f3c7c6c7aef47134ca2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `abe0acde074fe1641194b9f2e2260be825a751468710065d465c9a5429bf0a23`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ead42c2c372be2afaba3542f354797d3844ebf2cd6118ab40bde9f291f56969`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9202a228f7cf01fe050bd7b410ba97b779fd4167ec5410e3bd7833b296435108`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89dc6ca06b8a3179344365ebdc9df882a294e935cb88f2387a8665292997a7a6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9bed7de9d51402f13f8472cf015d75ff18a2479fe966dd72658cf80f9aaf50bc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48766385e596c299f03cb4eb303356237c3537e8b8f821f3b71c9f05fbb19f66`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `087ecc3f387f6bcd52ee43eb4916399d7a39475ea8bac5289915c08298db394d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02a1a4327ab2f72180ecea918cc44923cf08152c0c2f436b09a7eb7610c549e2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f726a4e673365d91c5d2b610f2a0afe9dd0982e0f17ce40fd0a82f3882aa6bea`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e50f6d188d1bb1325cc5f12839ccb5866b3a8e98bfa715823cc29bb80e2b35e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adbad9a1b2a14d68a8164fa2499e428f7cf58c53484e212376b0cf1785fc62f8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `10126778a2594284b57fde9c912c4cbae47c49ee5070da73e71fdb9963118c18`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6520aa61986d53c7dc4ae8ffc6ba936d11f96625463c77a15aa93d147f5f9e8e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `296bc2f9e73e5a4f9c30908ffb1fc95429b2285b8292e12e3ea51c85b13289fb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f98e4046d12c157224ccf020eb3c7a7643fe12c7eabc974e019fb602a93a2fa6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd473e2d36f175157a7cfd3e52879a5087c557bab674f546c3f11b82e67210da`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b24931cc711b0f88f81110e6e1b7980f5aa2ae4e5103412e6c3d06b30694817b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a6d0cd38b0d1239cb113d7eeba6096f38200971056aee6485499858487dacba`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `007bce8737eb0c7d2e8f66ec233b1f79c586780e754b20947cb83cc987506ade`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a75a14aa2b89110e5bdb38a74272d1798fbc139027b780f8e420fbb6c58677ef`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b8874c4393522d761b098e992ab6db777f62eccdaea317743c60d1c9471a8fc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4cda518cae2024330ce46c90e525b6d85510f179d180fa666ba708ee32d3e5c0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93dea62cf855912636ef155e2f005c4e2b7c8630263ac796b3af4c1640054706`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9fc5c7f4925fb10f6dabdd9568ff6b61e7606f6ed7821cadf5c21daf6e707abd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6ce79b18e8ca966c586f0b73e40847bf9b394e11d9b5eadd90caef4a7c8a55a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5b4636bc04f70ffef16ceeb1f1f628de3fa698274dda7ba0a100893d57b5e34`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9e8e83bbac3484d49c52b8ec9340f30bfa3906f10db629a486c6a95bb546f77`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8291c258ac20f5069beced2fe0b014339268151a4d5eaee3b280175b28059f95`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e92903cac594cc4c0807a9c76ca0c38b4d19334911f718081d19cfec07b200b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0da69b37240cadf69fc13230b9df29334d1ebf2ff1cc2909fc09828503597de4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bdba51f00a5620a89079b23ae03d204cdc16556a9a50e07f174562f759c38248`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6e21aa3249e88b76047e1716d2564b6bb63e68fffd3a00bd3b7d8a40b2c029b9`.

Go first reduces hi modulo y, which raises integer divide by zero when y is zero. For a positive divisor, the reduced high word is strictly below y, so Div64 cannot overflow its quotient. Replacing hi by hi modulo y changes the double-word dividend by a multiple of y, leaving the remainder unchanged. The Lean model abstracts Div64’s division steps and proves the observable result. The Lean theorem covers every operand triple. It proves that only zero triggers a divide-by-zero error and that every returned remainder is below y with a nonnegative quotient witness. It excludes quotient-overflow panics even when hi is at least y. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L587-L599)

Go 1.27.0 and Lean agreed on 1,728 boundary triples and 60,000 samples with seeds 17, 2718, and 65537 in each build mode on darwin/arm64. The direct check builds the dividend in math/big for positive divisors and checks the runtime error type and message for zero. Cases include hi below, equal to, and above y. Run `go run difftest/math/bits/rem64/check.go` after compiling the Lean driver. The intrinsics-disabled mode adds `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off` to the same command. The pinned compiler's dedicated Div64 intrinsic is registered for amd64. [Compiler registration](https://github.com/golang/go/blob/go1.27.0/src/cmd/compile/internal/ssagen/intrinsics.go#L1277-L1287)

The shared control passed eight fixtures per fixed-width entry point in both compilation modes. Substituting division for remainder failed four, using only the low word failed two, and returning zero for a zero divisor failed two. For example, (hi, lo, y) = (4, 0, 3) returns 1, while raw division produces a quotient-overflow panic and the low-word mutant returns 0. Run `go run coverage/packages/math/bits/controls/RemFixedWidth/main.go`. [Reviewer control](controls/RemFixedWidth/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
