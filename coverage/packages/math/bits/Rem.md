# Independent review of `math/bits.Rem`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem requires Euclidean reconstruction and a remainder smaller than the divisor, including cases with oversized quotients. The native control distinguishes a zero-divisor panic and the high-word contribution. The source-shaped model handles both native-word widths. This revalidation ran darwin/arm64. The separate Linux/386 wrapper is part of CI.

Evidence SHA-256: `85956399a07bc29600246037c86da1bbbb52ea6b44995a5c57ef3936f1c25dc1`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Rem.lean) · [Comparison](../../../../difftest/math/bits/rem/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `ab621c9d1fbdc8428223721d4dd1727c5e0e31b2f3cfbcd8cd0722c2824fa5e0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4d59da3cd0e178d888314fba617c1c0fff9aca67523a2348f58284eb40082d07`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `cdd63b4e47499c9a9942b3d8c6b1b83271a87df17134988759613ee00e2a0cb5`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d17a50ba6136d95b43bb70a2ae5d9a86ab22af708d2d733d12c92eee0ee5bcbd`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `27e03adebb4ae4f1f66d1059112697190d0502fe39770982004e9c89eb8d163b`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `f7170000604be8b74985cf50bd5b8ad4465c752af125703ae87dadbcb089e325`.

## Independent review, 2026-11-28

The pinned Go wrapper delegates by uint width. Lean’s 32-bit source path widens and assembles with OR. The 64-bit path reduces the high word modulo the divisor, handles a zero high word directly, then follows the normalization, two quotient-digit estimates, correction guard and denormalization of the delegated division. The model uses the leading-zero count from the divisor’s bit length. The bounded correction returns an explicit exhaustion outcome, which the equivalence theorem excludes on valid inputs. The arithmetic theorem establishes the original dividend’s bounded Euclidean remainder or a divide-by-zero outcome. The executable emits both models and the Go driver compares each against the independent full-dividend modulo oracle.

The differential and controls passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 1,728 boundary triples and 60,000 seeded triples at each width, with 20,000 each from seeds 17, 2718 and 65537. The independent control checked 1,728 triples per width. Go had zero failures. Raw division failed 792 positive-divisor cases, low-word-only remainder failed 756 positive-divisor cases and a zero fallback failed all 144 zero-divisor cases. This host exercised the native 64-bit wrapper and the direct Rem32 delegate. The separate Linux/386 executable run remains pending.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `5f157611388a098c28e4ee31a309ff939e24776dea2d08e7b5257c8a6ed2d58f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f4cc3acb22e56c47b1a16d156a5e22994d98e011e96aeb04a528976c515ce88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa3cebb711c615aed76682ce0cf255f4be13997cfb572cb35b81a434ad163d9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ba5b1be1d00276d6f5123ea0056f66b2dbab7b148d8df53cd39076ee841d3a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46a6d38553c12e58592d70d9eae5aacc817ec7640730137fea056df87da00b61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7d641aa4e455eb057a47c97e4be93255fe982ee24580acfc044689020a6b3f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef72c12980f1a1ac73d9eff17d2ac5921c5ca865eafbc6c41566814ef855ca4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74bb87808b2884ba83e9d9ed0f208594096cb023397710e7447cae84717b4087`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b280522c84da99386b0eeccc7b58c5be5ec399b18d4b62fee862edfb0b421f1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84e50fdd4b79b727ba180cc1c288cbb3fbd2884dc17e9f3a7f1032cc5a392ee8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2efd44b5e1eceb41d0c900470a0ce48e7917e3b81aeb90cdda196ffa60ad1174`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00bd43742e2ad2075387409742182688a6225157854d5d645013be9109876165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `311f12f869bda38853a1eb27ed3631707e1363ab2e061834d243b16614e1e899`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a2b9bdf855e573c89b08332337ef3b5f94aa936c558e79cac3479f2d52f87f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb5b35639878a48bdab70e903d748dfc784362d81694e0e9cfd7dcd7a2604e95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58e6cca7314c43519c9496587988a1c6c1449c46ecb8a84093d3fe76d0ebf5e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d4224b479dbd5ce186aa23d25ac2742f289ff9612d358f00d7286505740fae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed6918b87337057884c0da5b0218aec8deb072e5d4a344a0539c552bee00728d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94ad6a846adac1ec198500cc0475f586d45a7fdc46d5f98b242e23acf4405629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77f8b00514340c8c3ee07e20c874f867523e27deb439f83a2dc46b5efbfa119f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d0107d7e63cca39f0afd84590bdee08ea5d5341c7d8ff772298b67846322377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec2c8821f65ae4fc3665dcbe5bf524d7189a79e1355236db861875336465fa1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68abb86330805d32bba037a2262013bc214cb7d83e5df2c715bdafc68514ae74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab13742c003c08dd7c61ed1ef6f827f1f3ad62b981836909292c9c135aed1a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16236171fa6f2de0a379198895eeb9c43fdc8cf97399f3f67f8feba9a2ce09a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79ee8f93ad627259db027bb75d1c96d3afa71fd8f33eea3476e352ba1117de4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0dce97ec82ef97c09db1c8e71d6e3470504fb6b400aea4b7c255f275b1861a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb7b36455cf20d95fd00538b7121f23b56373f9a1eb3d3540472c8dfe17e5dca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cdfb796985dc9dc5e1868c6398228cba02d5b9d90917cfd4bba90553cb85735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a274321f3e39ce05ff39967fecfbe741660db2c04c12745c6074ba2f714f2ffb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92cb545c445b305cf999556c39fea76a27a3a1b833eb60d491255bc9c473ec9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f4e253fe902e0e4c5d100f0ba304d6b704fc242827c70078a69a4a988eef7db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa3a12ba2cd05eac8e2d46b98b855f765c506f3b73895cc054861806d82733a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e6d66748513c2c95bd67d50fe14fc72a2040ea57f46c043a2a1fe8d4724b8c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `788627a7504d21f867b946b1118127e9458158900b8897bfb7b433f385fe0bea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3583f7f7977ed11121e08d0711661d3e0eaa4d6fd7d6d34a164c4ef2dace6d90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14bcebd014bb22467a16758836ff643b494f68bb1455e6de30b5ce5e4d179dff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `333e977e9b5e89db6e3e2f090fffe2110347159d59589b1a1f9293297274aaeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8236dbe8e406c03f403fbc98acf2cec6729a7dad39b58e6f38ebc4fae4b1f814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3c61a59f03209dcac9482df66555114eda4253306e445ff30bedafd38abd540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e4fe8ec9478782b39b2a87857cac458766c24c885c0d3683ddbe727995971db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b48151038522b9b12ff9c6e2b1b947670b25ecb89fa0b055bc230c74317e8314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a273e87711f11926205204753c18aee2a4cd10f9974af2fbaade5f5e14588fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccef10cc2a05eab8107e6ffe876810d11f116cc2d4d7384badafe8dbcc2fc55e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `490987bdb8e7bddf81499418229048d7eae3b5a78721367b43191827b24ec4d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bf824ba735d709e8d25580a59f13c734e5184c551443375f9a141b5050772db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8804ff8d74564a4d3ecc9bbdb634498ce582ae73a85301bccab714fe8edbe87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7471786ecdafd7b8e0982cfae6c68e749e43e1469e9a8e01255ccd284a849485`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdf050af23a5764fd91530164b2f2b64dd846547e01341469b8b57998676b5d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b69199a1e5f800cb7ef4e249f7356b5a26110dc760a83f197ce30578ec593b02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cb531f651fa2c45ac6bdb55c77d9825c70819c5a2ae4588f6403244c5a51a8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cf05f0977d30b13d419c2499f5dec78ddbe08b999d6e57468128203c260d728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb2b9ced33776771f7289364385888cf798c56423025269298b909ea4de1774a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e39123a8f71e0fd2a8494574aac74aaed8035199aabee19f82814543849ca2bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22a84959fe9c7f03c6b4eed076d433fdbe9d1b517bd14b1597554e1761c21ab2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b19563bca5fcb95c73cb28379fdcc2248b87961f198917f3d18e705634153ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f658a705762dba7692c594ca42ced870077850f0912c77fb39523929c53a23d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c60d632605c3e01b136a7e894031235a3c7ff4b347307c7c2aed3e1e6c1be066`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbacb2dcaa343ef033f4ff71d7a9d494ae28903649e4ad31cb9f0a78beee98e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e91e04afcb5c112eb927451c2e3dfbb2c840e9fba3556344072e7a0e900a47bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f957190d3b812641cb0ae163337cfec5a4863120fb84bd17d2da734fa000edb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba3ab0cd5f75e4e726dc3d84665e9521f32d053827e3f113ce8cb6ce38c58f28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b244553e4817ea0d556ba79a893ea9ad19175a13de0f34717d15b6a5ede62908`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c75704f7bccf9ebb7a2838bd326f1fe79d4f02439153afb1985b0aeac489a39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71ecf4ee20cb581ccb443b3dd4db791b8d7982ccabfe9e661151f6256b6c2176`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21ddf768f5932530ef4dda4049b6d552e2d5f6a0f301c4b704a0aa8274e4bd87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a20e1f15e4553d612506f2be2be3be23268dc7974aa6e2d91fc1f222b918352f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ff9d48ebf0526aa51df62d79843c6236250449b26cdcf7550d6c205f43c4c05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01b58a5ab930970cca82484a6ac0bc58857dd9309d846b0910756f45b0e5ac25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ebe27eb02c6ba6016c69648025744fd16fef941ec3165d4227de7ab0d5eaedf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e226aaa499bf17e2f47fe638186aabb356f7a4b5da20a5d86903efcdf960c8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6688cc6786239f51907edcbfe8ff1ec9ab32ab0e2ad2d83e0bf5f0bebe00774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c49081a45dbaaa79e2642d13d8619ceed3074438066f3792d7551b4d787e0cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42487dd4fcbd553f42f12f7cbbe50e87c1330d7dd92b964f892d2d097928d6a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3a6a09507f3df84478979e842ee9335e95391785ce96eebd0d627996fb0dca9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8289221887d82de39631ebd9505b52d3254888ca4bf47f3647ed63a9e99ba2e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16ef1c2b5b2b9464305aad1e091990ccbbd6ba695b28652a76bff6400a97a3c7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90b234714d0e64d900ea9e84e360497b83d07a86b00a437fc6b79439df065fe1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e262c68397e40978576f4961fc3af428d6ccbda84b487a85b4434af0093653dc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94db4235f6de4bc43db696fa873d988e81b56ca4eb000edb880220d1fae5734d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f016bca04fe3e0f199587decd38cfe83175f0aed00012f83256c1ef581e19319`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cdb627b0a75eb7d2aa1175db70f3972c6b4de556772bca7f47a40c6abf357667`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff523a94e19ff531d3ed2dd3b425570bcc67c550f066a16c2572e00eea423ac3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db739695e1416ac211e59fc645fff777fc65b6811b39f2d6436c3cc2d917e77d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00e58b5f1528e8ce2a4b005be69f6f767ead91afcd568978117f2ac428363f65`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15be31f1e6f40ad58e282064913a85b5d9c9234a9a04efc7c9f902f45c69ccee`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3363e463d677df9b5a561ec9ae14da9028aa0b71fa6c57fdadcfc10a50a1f604`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `674a00951f5959eb423769545d4fd8adfe620590170b3651096aeda29c2e9d10`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5294344a6f7e0f5ecd182903cc6f81330d6c4d0de0026feb01b4aa784c7020b1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de90b90d0446ed8986a9baf0afc0b760f5fedcca672e72cc95528fe777754385`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f60f4e1690ad3adcef17274f02dfcdf3903956e1ebb6fecf46c77ce2328337cc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `319f1b1b7b2616da0103f78c2b001e65ab12ff0f38ad382a293f6129b1e7fc40`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0f58c82b9efe524586a53325a9cca9a59956d1c10b8c962cfecaf5907447608`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7080c8c1dd02b3479831795a3b146cef1e5764124a0c105d41f6f1243a5bdbb7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3faeadfdc992a19a8ae19d7d0f07c92f388cb208699add86158c40620a65b77`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75499bd23e904f6af854fa63f2c72e6e92c1acf3a7063f5f527614bfff136167`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d68bfada5ea9a704c6daf81bf810db50ba97fb7a239bc20785e5fc73835827e8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80a050463f57843cf1858cc886cf6bd62db56e549b6440d97039d11435d8349c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e05bb2401e8c33ff95fc1752c19ad5bdadb06e108ec1419c36abe3cffa66adc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac317e1399ef16c7f9c5bc48427d9cc280add727b1935dce231701442abe73db`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e71fbc3a52183d8aba3967e27f167aaca8bcbd8f2bd318ce18aeb955ad1b874`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `67b7eb308b92f7298c61ea55274dff0be91327b2172a056bd4adde9c0baa9660`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `437988a9761e40ee4df40fee427fbe10eb768fbe227b3c297921d5b21413be96`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eab9cc6b7c1bb4fef2c50984eb2d0ed4da771b7f0ea0d593e002520a0779182f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `821117729822fd02911d8efc367b4192f32d5d0c7b85ea3ee2d7efd8ecca0bbc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8f9704d94b577e0c9a74b5aca2fbd57bc85d207d7fa42954437d4f5028d6977`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49d26214f71aa52fef5c27d6dcb62f05e93b993f2035c7f3caa5f9dc4803a361`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff7ddd18c929408566587a11616083e3faa48fdf1b5c67b230c4a46118732e81`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59f3bbaa535958069911cb3c3024b6c52a4141cc87c4494849caadc0c31eb2df`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2065c4f834168d3ea652b9a0b090d7832cbcaca2b3146bd7636996e19f6eea09`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1755b374b3d368c79d46864eff72b133175d84060ab4ff64726fd6e530c70736`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `70cf030528b5be9a6a7c17b90af36b0372818a61dd0830f7fd12794086ebcced`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c03dbf1c526106b86ba25893c9ec721c62e9650d69659fdf4a669fd384375708`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b7bc3ea531145413cfe813d48535c5a2d55b82066b8fec90c56d900481d53751`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a0273233af67261cc1ce4ac91a6eea6ab0ad553fc9c7c7e0c764b445e2e0b752`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b9ebbab5f16b6d5d76f97bd5c014345b8652ba87bcef69392ecceebfc9d5a067`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1fd343ea1a90efcb18cd771ea5efa6b93e3484a97a42816d9010065f6e2ecd11`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `847e08dfc8bd25e310350721d6593c16dc59effa1617a089526d55d3f0b37a80`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a32aae8a841a1c9b1b11adb99b3f62ec7927164a55feca80b3d7cf48939c77e8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `de74ba7bd04ba97bf1c9925804532f6bab8950c972e84360e5fccdb301b7b90a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `34fa5498bc427ede9584fd809f44daa6a0eba198bf39cbc0d0e55c8fd7dafc6d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6f012317fdcf1b1c2216aff8977bbee6671cccdea63f2a01a33157f5343736c5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `18dda9ba7b1626db8cfd1508efaf4fea1bf38e8c993d383d67b90978e467ad25`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0b3f45f939ee2cb8bbd54375805807e76cbab53a510afabe0cd0bcce93497d99`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `24457969f1d7561a9a0484d028de7db3a55ed57babd4a9b3cf4954e6f5a2d3e3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a66b5c14e7a0bb40489cff44b90b78987fd51469a88960e9e72fa3ac941d41cf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1465dc8c5ff33748ed874f117537df015822c34814db088099c1cf5b5d50495b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `12e08378edb3a46bbab062204d165ddd650360524d74654cfd064b179022cb64`.

## Current independent review, 2026-11-25

A separate Codex reviewer that did not author the evidence checked Go 1.27.0 and Lean 4.35.0. The reviewer ran `make proof` and `make diff TARGET=math/bits`, including the registered controls and both default lowering and the build with intrinsics disabled in the driver and `math/bits`. Hosted CI execution remains pending.

I checked both width branches against the pinned Go source. The 32-bit delegate widens the dividend before taking the remainder. The 64-bit delegate reduces the high word modulo the divisor before entering `Div64`, so a positive divisor always satisfies its quotient-overflow precondition. For a zero divisor, both delegate paths panic while evaluating the integer remainder. The auxiliary source model follows the normalization and both quotient-digit corrections in `Div64`, with a two-correction bound and an explicit exhaustion result.

The kernel-checked `remUint_spec` uniquely determines the result for either width. The panic case requires a zero divisor, and a returned remainder has to be below the divisor and reconstruct the dividend with some natural quotient. The theorem proves the arithmetic model. Agreement with the auxiliary source model, including the quotient-digit correction bound, is checked on the sampled inputs.

On macOS/arm64, the native `bits.Rem` wrapper on 64-bit words and `bits.Rem32` on 32-bit words agreed with both Lean models and the full-dividend oracle on 61,728 triples per width and mode. Each set includes 1,728 boundary triples and 20,000 cases for each seed `17`, `2718` and `65537`. The reviewer control found 0 Go failures per width and reproduced 792 failures for direct division, 756 for the low-word-only mutant, and 144 for the zero-divisor mutant. The direct-division mutant panicked on `(1, 0, 1)`, where Go returned zero. The Linux/386 wrapper's hosted execution remains pending. Earlier supplemental 32-bit work is recorded below.

## Earlier review evidence

The earlier verdict was FAITHFUL for the returned remainder and divide-by-zero panic on both Go `uint` widths.

I checked the local Go 1.27.0 source. `Rem` delegates by word width. `Rem32` widens both words to form the dividend, which the model represents exactly as `hi * 2^32 + lo`. `Rem64` first reduces `hi` modulo `y`, then calls `Div64`. For positive `y`, that reduction puts the high word strictly below `y`, even when the original quotient would overflow. Both paths evaluate a remainder with divisor zero when `y == 0`. The model captures the observable outcome and uses natural-number remainder for the result of the delegated division. This review credits `Rem` alone. [Dispatch and remainder implementations](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L570-L599) · [Div64 preconditions and implementation](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L514-L568)

`remUint_spec` covers every triple of words. A panic requires a zero divisor. A returned `r` must be below `y`, which forces a panic at zero. For positive `y`, the theorem requires a natural `q` satisfying `hi * 2^width + lo = y * q + r`. Together these clauses uniquely determine the outcome. The proof unfolds the model and shows that reducing the high word preserves the original dividend modulo `y`.

I independently exercised those clauses on darwin/arm64 with pinned Go. I used all 1,728 triples drawn from zero, one, two, three, and the boundaries around the half-word radix, the sign bit and the largest word. For each returned value I checked the bound and used `math/big` to check that subtracting it from the full dividend gives a nonnegative multiple of `y`. At zero I recovered the panic and checked its `runtime.Error` type and divide-by-zero message. I called native `bits.Rem` for 64 bits and the delegated `bits.Rem32` for 32 bits. A native 32-bit binary was outside this run.

| Implementation under test | 32-bit failures, positive / zero divisor | 64-bit failures, positive / zero divisor |
| --- | ---: | ---: |
| Pinned Go (1,584 positive and 144 zero cases per width) | 0 / 0 | 0 / 0 |
| Call word-width `Div` with the original high word | 792 / 0 | 792 / 0 |
| Compute only `lo % y` | 756 / 0 | 756 / 0 |
| Return zero for a zero divisor | 0 / 144 | 0 / 144 |

At `(hi, lo, y) = (1, 0, 1)` the direct-division mutant panicked with integer overflow. Go returned zero. At `(1, 0, 3)` the low-word mutant returned zero and Go returned one at both widths. The zero-return mutant failed even at `(0, 0, 0)`.

Reproduce the property and mutant counts from the repository root. [Reviewer program](controls/Rem/main.go)

```sh
GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off go run coverage/packages/math/bits/controls/Rem/main.go
```

## Review of the Go differential check, 2026-11-25

I checked the width dispatch against the pinned Go source and type-checked `remUint_spec` with Lean 4.35.0. The Go driver sends each input triple to the compiled Lean model and calls the indicated `math/bits` function. For positive divisors, it constructs the two-word dividend with `math/big` and compares its remainder with both results. For a zero divisor, it checks the panic type and message. The shared driver helper enforces the Go version pin and the exact Lean row count. [Go driver](../../../../difftest/math/bits/rem/check.go) · [Driver helper](../../../../difftest/internal/check/check.go)

On darwin/arm64, the following command passed 61,728 cases per width using the 1,728 boundary triples and 20,000 cases for each seed (17, 2718 and 65537). It exercised `bits.Rem` on 64-bit inputs and `bits.Rem32` on 32-bit inputs. The reviewer program independently reproduced every failure count above.

```sh
GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off go run ./difftest/math/bits/rem/check.go
```

On this host, `--native-width 32` exited with an error identifying the 64-bit binary. The Linux CI step sets `GOARCH=386` and uses that option to require the 32-bit `bits.Rem` wrapper. [CI workflow](../../../../.github/workflows/verify.yml)

### Supplemental 32-bit verification

A local Linux/386 build of the reviewer control exercised the actual `bits.Rem` wrapper on the 1,728 boundary triples and reproduced the table above. A second run exercised the wrapper on all 61,728 registered inputs. The local emulator failed while spawning the Lean subprocess, so this run used a temporary Go build overlay for the shared I/O helper to forward each batch to the compiled Lean executable on macOS. The registered case generator, Go calls, and outcome comparisons ran in the 32-bit process. All four batches agreed. CI runs the same cases on Linux/amd64 using the repository helper directly.

With the renamed Go module, I checked that restoring the prior module declaration and driver import reproduced the original evidence digest. On darwin/arm64, Go and Lean agreed on all 61,728 cases per width. The run exercised the 64-bit wrapper and 32-bit delegate, and the reviewer program reproduced every mutant count above.

Earlier evidence digest SHA-256 was `3847bdcf59364c0e0428599582a422049cb5f75c459cc80fd218b03da422249b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
