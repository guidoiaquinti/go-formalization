# Independent review of `math/bits.Reverse16`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps each bit to the opposite position. The native control checks one-hot inputs and distinguishes byte-only reversal. An extra Go-only bit-position reference agreed for all 65,536 inputs.

Evidence SHA-256: `76c3d1c3d2b68cdf52c3738d5b55cbaa9d31dea011cb1474d91b0e4c7efa40ba`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Reversal.lean) · [Comparison](../../../../difftest/math/bits/reverse16/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `f22569f9b3639c5214eccc3aafe3243339dd5b8c74712d3fcbadfcefd37f5695`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `faba2e45788eddc27748fcae4519fd7f5b79538325bfc70e592a2f657604961d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `3e5d2d44252ef746473c7ff66d68a52bd683c44452a8e847c81705e54764c78c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `06beaba30ad0abf5acd26fb87bd15c7f80647c3f750391268eda6ed0aed55e2c`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `8a5b13f9c581c8ce17eea8afdc0276469fceb6ece6d593f9b9aa5b98ded6ec37`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `d2c074117440e01a9b340f7a6cc2f07bc648fc91ad784fbd9e5caf85412ddfef`.

## Independent review, 2026-11-28

Go reverses the upper and lower bytes with separate table lookups and places them in the opposite output bytes. Lean uses the same modeled table for each extracted byte and appends the reversed low input byte above the reversed high input byte. The theorem fixes each output bit to the opposite input bit. The independent Go oracle sets each output bit from that exact source position.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Default lowering and source fallback agreed with the oracle on all 65,536 inputs per mode. Go passed the control's 16 single-bit words. Byte reversal failed all those cases.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `2dbb97d14381ff60b55fd917bc2df401cf76da1149d6e08920271c14078e3a9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b992a0b4279fb6baed2d82864b6c8effc20352a3cfb9ee5cd950e2e311eeed22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `294c04696b5fb39ee3781d590797ac36d1f3fb350ac626ef375a6b2229447e8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbfb99ea014d53a7fbf16eb6b6faf542d86fd715d279c9bd6888d6f83e409ece`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `363d1d187715074e559593458b91b2f9aa6a0c680bc14861997bf11228f9082b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df26d3c08f4016635af6860ffe562ee2470bbbcefe70607eb9a44431309df674`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `343102714a5423004a39c258803346b92515e22f4962d8771c6e445c80da7e5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2936096da58d9f55bcb7832c6e627fe004072aff19060da98bc2428c12502eda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9f9c62e061270655fe3b989b6f2f7ad997b5eae30712b6f5d8b1f6cb7d1f4bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14894828edd01c8ab3e0941460530354aa2b1ed1d38acee275a7fc5c014acbed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54d10a69e0ac97080ab690787ca3061e2434534c5af3dd32e1ec7ebf6fe99389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09a1746697e1684cf595c57ed4e13fcd4ce0679f4268891e34c687135a4af6ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3662b64e3e77c79e34d4733d7db5ee2e1fd2c245549ea3539cc5e14053476355`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `932dd369c34adea6b83f873d5eb88fc2eff49a35684ef6685ae56c514ac3c25b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85e684a612d5fbdc82726e62e01d33475563ec4a3349bf8cddabeeedd01cd93d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7d7033ecd4d140e18bc0a034dff2a16a00abd1685789d7a9dd0e708eadc4fb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afd02e7819e39a803997979327245c0729c3805fe64796dcd1c59120b442c1d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29b17585c64dcb3c2123f3f18136c43990b9567ecc8fc587573bcf11792ef557`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4c6b5bb445de55f6fba1da13c831862c08ac4bc62ccc5f8f8614dcf9aad92c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a58b26f446e7701317c422c65ebadfc77ac1c00d5879abf35f489b05491f42e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `869f33f13ccec88a0f537e2e514137680ea3a7a75834893ef511fba5ae42e48d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ca05c90d1381e9f2204258e70f0ea7b1bdf0e551f5ea0cefb57598773cb5d55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8170a6684f1a6fb84522d8e39e07ef07cc093b8b85f47721b48392bad02bbd39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68382b0302344f12efd0621f308b668a09f22d8a7ac51e38cfbdde0deff25d8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3dc8768225c424c4d809c20adbaded57f9eca719d49ee33249ed5d4e2979cb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d78576b12f0754ac0d30e18e962cb26e12cf21fa15c3970166fa0168eb3cf0c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5be7805d8e4cb300154a58c1f460dbd8176a077e4a2b96fc2702ad5149693c18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82912eb440fcc5a7e6b324779c92580d475cbd2d6109c4836a82be36600a8516`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0713f3355b37d58f6502887ecf1a73284fb24c11bb85145c1ebc391d27ff4c37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fb2554fe17d494967f667e4c77a95544f14b1cc4b95c78a4e958bc943761bdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c7446fb51e7788e17ccccfd345b403c6b626b18a03ffa917c259b7fbfdc82e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e421084dd27f0928d05753d26a3dda887d941a6fe5f2f939f10d3702b9ba68bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `677e59e93371c3004177f0ce4b90a9efe01a5316b4a5c11cf30dd9ffc19c10e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d86680bf8502c97f57eed119a23de453f989eedf351c3e9bac54adae8931ace3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1891476ad7d55773f8b3ea26e3d19eab603fdeabf6885d9328d2eba8b1e5fa20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ae179b89ca008a084d263f1a62341e281e199aa168d5b631ef138b40b88ebd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c963565db996f67f9d6d34ac739766126eac574d07e2e983907b2ff53b4b586f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9027a6dcac18beae69fca0461e816014b01d48fd6f1ce62e5b3d72922d1791c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2ff56e032cafaa999c05ffed786649d111c6f3fdb8fdcfe3e1c9d91dfc77443`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57cbfde5a473b6ba752968c4ddf9f9948d4ad42d2d8b67fdadf0566e9fb25dc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4261f78ad7c74cee6001f8623d1b4cd16c209968be95030beb655749c7c03657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7301f952535a85bd571b0d30da1fd3ffe30699537e4126e8fb3ac6f9a7e2fbda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f66d65024503e1f1b139e777f0477419492619650ed49f2bb904865c8516b208`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b3d9ccebb001e6dce0cc4289ed82f5b813ab86b6ecf2d2ea6e4129af077e15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1613802dd8e98ecd495cf8d74088ac56c31abf722f5315321db4f7897c114d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `699c2d778dde3532eeb52a8e53fcba9bc635a21510a8e29289048c06baf7852d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a8f65d08ef7683b89a94f80caa7fda84abd88f4155a6ac4c82063baab331314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1af626b7d92ff74fe42f739dbe4e083ae4e163eff7b3291ee50efd8607639f6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2f586b7cc5c64dcf32884cfcb366d0c892872a4b78dd7443183f63d17eb6213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47e177d6108b2eaa2ce11ef70782ef4c853ff924db32bc3a95d5d93b720b27bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8dc346c811050bbd5014f1cc76b02ea82409e6a4e15b9b91dc3f730a5b9c52a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2defb3c2da5176f158c35cca01a0dfa51bddd35993d037b4f9170117043f0f51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `964d966d9fadb5fed6a090160ee78c5d2d0803cb72b042936d69da3c55afbaf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `283b1c35c3726eb86413dcdfc1c97a3e200a55942d9c19f49ea17548f2253e6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e36535c0e9b36159085cb93fc9937abf631fc5383e5f6a3144370de0af05867`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7587160d6b21979b53ac4c30adea862823ea622dc4ed5bd3a415ce35c7ca428d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98e39d1347a14f5beee589e37ee4ff89be95fa5a3de41487d56a8668703e774b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46a5f2d0d0405e1743afc60a67254f5a001cc6994e0180aca06a200b26399ebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c1764ad1c29eabfe7ad46263d89285adb7537b2f0c54f792a3b1bd089fe4c75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `960df4c764e0cb03623a5c4adcf0f03b70cbf4f060f26a63d716ad497ec51295`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c004bbe11a4632ddf02357c91208b7a54fe650d4711e83d078cb4c51e27088b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2063678217ad363f82b8d1d99a84ae8e5e271869075b9bd378f4f72b740e09c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fac8b066b2ef3be93d6c2eafbe4c3f5e208c4d0925b05e340155c3d066e95ae4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15be3f8cd269ace06dd53baceda1659bd086071d34dd946686e2ecb04206025b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae6cab13cd1122249145b092ef7c6ebbe2b30a4385fa0b1625a119817589a7cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0beca43bce4ee7e05d6d5814d2e7291e5f28824670b9ce4bcd670ba7cf105276`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c714afe97e2aaa2600d2adf1e82a81e9f90c8d3fce3cba1539abd49758649aa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ea9ca3ffc2a9727a179d5d2d05bd9c388b7b8867a91deb8fa1d079c2f876381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65de6d2394e10fbbf117a9f28106529c7f1320e01f0b5706534700237df6aac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `073340628867730c0cfec2dc492e1b98959c134f47d1661ce1cd60bbb4950fcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b5c944da7553c56e06d91fe2c445026d3c5ddfce89c7b2576d403ca919713f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c4c347b70428523fca5953523ba55af9233a8dd8e86bb2bc9d3af55b82601b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d70d6c481b2028de6ef3cfe6053a80dfe8f0981f2b14d9255e91992c336e4f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3109fc2d5affd3ca867bba78fee166124b5c62639ddbb86cf5f7aaa8accc99bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95eb61196f2835dfde34c2d6ae9758c8a30985ea59f7311cff3b928b38ace9d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d782ab411acae4d9947b5c35643093b0933803f0f5e6e9dc3879f4b496168da`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a214b7331be894f76462d9121f9f40db7a2994978f641a25ca7545e41f8c049d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8cd2addcc7d99cd83df01f13791e7cfc65cd2211b669f8b92dfc1885baf7b7ed`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8349b14a2a9159eb2fc8412cc3c3d1b7256d27ef02fdc61398891427540ffe14`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4cb5c384f56d3b1153bee6d59111f20879ea4a104b8b03a710aefdd941972e27`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25b7c294cf427883ca8ad729f3e21734fea959dbe362c6edce0731ef51f2a630`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64ee20c463fdbfb3f7820a7045d7fdc846d9f707e6c14a0af53cc3fda6bf1dcf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79067c9740097b8914f4ca48245d2e2cdb124d209957941d02ff1c26538fcd01`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9f30089921cff637c470b021569c4b409241c9a1cf9bcf43496f6277dc73918`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23550f77501db2508ea70dd35abb8b64c0d3039804144c5c239df6d4a19e6506`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `528424d66276ecc4ef6d4fe8a17343b62ef7911e528d4eb44b443086b10ea727`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24c7c26917b23c842ab07e7cdb8569dc22bf84f8bf10abacafb06852d43a9468`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `add17e2c2dd524537124b1ba2e72b74ae66ba8ff2696743741692ae4fda1fd54`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ffe39d6c00c383b140a35ce591c096cad63e57fb705687248fbbf3a7b9586686`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61ca764e00610e3a828c2569a1a0ba953d0327efba3a122c38149c3efda5c953`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `298c8397b21ec5b8f02f5680d4e518a2c487f0d9f8dfa2a8d275be47f434e686`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c9c6461ff05ba6829610c3176d46628f4e5c5087638650372ac18aaec88c4a09`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc6356e09a24326de28f6754825b818f75211523d117cd5993539f739c664a56`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2acdd56bd3003c3c44f42a5d42677d89834743dba77c37a59baa33fd6b69c8a2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `778562c859c10c370dd81b32878a0413ec3a82b866758d791a929c9c3dba46b5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42b44aebef35b89871984ad0e327c99e899edfce031158f8f37f8f402bd03364`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a6ca04884a8a6f0afcc874e1d6feb0a9056dfb90ae7318518bea155ec28eb3c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2c2d506a86a48654f4ba2a4e56adaddbb00f57695b4dc68a3ecebe6d818e9e5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f100504c8f5ad0d4de217d155bd73aad553ad9b86cf1df9327e6863db2440424`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4600050b0208b04a41b7ac5ad35460eb93c4ce72c8ce3fe579575387cec63a32`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f223188ec82ff058a0d7a3f1a21d60f8f8a51a0ee3fa7aeb63a93ca60fcc45d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72b46c34f20e14be87cc241f437ad8819cebbcdecf866dc0ba02cfc341bcdcad`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `feef555eb4beae85f05de61f84905374bc9d8280e5525cdafcd57db3592d589e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4563f73c6cefc8ae53a2ba5e5253d2d071fc5fa933540dbafb499e9988d02c7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1037e2150807f3059dc38f7bf69ef8746052e4cb78ba675581f6c8081364b198`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70b07bb2af1577c69ec976d81da1659c3fb831abb90d330e765ac29ad88dd53e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07b983442a0a66cd642fe83d1c83dbb0795a4493952d753c10810eef4d1efd42`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db31ef5be57d7d5da93ddd81f9dac2512081479207a1b236fea197aef6afe5db`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4eb61dba5050f5cfb6aee2152f0ebe1851cc7ea029524af40b2afb01596a1ea`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8acea2ad8ca7f81ee999ed96cbcf56d1ba4d91d2e29f6c805c99facf9aa204c5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `af4e0061c0615f68f7c1ebe977f741e793ac3e420fbbf9af7b56c50131d566f2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7bb5278af4fd90b3298353f15c6b8b3473d5b6d195301b79c79afcdfeca153a6`.

I checked Go 1.27.0's fallback in `src/math/bits/bits.go` against the Lean model and symbolic bit-position theorem. The fallback reverses the high and low bytes with the generated table and exchanges their positions. Each input bit moves to the mirrored position in the full word. This evidence covers returned words.

I ran `go run difftest/math/bits/reverse16/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles agreed with the reference on all 65,536 inputs. The compiler flags disable intrinsic lowering in both the driver and the library package.

I ran the shared `go run coverage/packages/math/bits/controls/Reversal/main.go` control in both profiles. This entry point passed every one-bit input. A mutant reversing byte order alone disagreed in all 16 fixtures.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
