# Independent review of `internal/dag.rulesParser.nextList`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The source consumes the terminator and preserves name order and receiver updates. The boundary theorems and native oracle check initial EOF, typed lexer failures and malformed list cases.

Evidence SHA-256: `4fb66551d931a7dac9f02b4a850ffb21bfb6bae97266739246162105b9c77df3`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `4c5eca9a6b32950e032e98f6d054c628b5121e33a7e488e867b41fada54d23e1`.


## Current independent review

The kernel covers the empty list, leading delimiter, immediate failure, singleton and trailing comma transitions relative to the lexer. The native comparison checks complete loops and retained state. The control checks the multi-name case with a consumed delimiter and remaining bytes.

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 1,133 boundary cases and 20,000 each from seeds 17, 2718, and 65537. The registered reviewer control passed. Both ran via `make diff TARGET=internal/dag PACKAGE=internal/dag SYMBOL=rulesParser.nextList`. [Reviewer control](../../../../difftest/internal/dag/review/main.go)

Previous evidence digest `e1d44ec0f509405638c749a3dee963d334c70e20a60e80ba835cf466a2eee526`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked name order, the consumed delimiter, and the remaining parser state.

[Model](../../../../lean/GoLean/Internal/Dag/NextList.lean) · [Comparison](../../../../difftest/internal/dag/rulesparser-nextlist/check.go)

Previous evidence digest `9d0ab44a8c7dfd44d2e084cbf6290916330f6996cdc2d910d513f2c45318f614`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d51d0e27680a9d434685356abd87f5d3d7349b66282648b99798d01deabda9b9`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1b800c8e0467b3ea38816068a1f9d8f00154031d769bfb2c29ab2f1bb2e31d4b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4d022d1e47b6cb6a37e9cc574ac30d725c3be7460344a69d2b97cd38be6edb83`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `4571ca85c09ed2be1c34fb9a2886b38bf4ecdd151940ff779298f07f00bbeee9`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `268eac8926feedb6f20689979e7033e0ad89c5ddcfba6dc892f0bcfe9ccbe7ac`.

## Independent review, 2026-11-28

Lean mirrors the two reads per iteration and loops only after consuming a comma. It preserves the lexer state on each outcome. Theorems characterize initial EOF, a lexer failure, leading delimiters, a single name and trailing comma. The overlay observes nil initial EOF explicitly. Reversing name order fails the a,b<c control.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 1,133 boundary states and 60,000 samples. Samples used seeds 17, 2718 and 65537. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `62b5f4ab9c35b7369ede0f080efd71c5274a684b525fc639c0f54451c980a4d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fe44b173ff0d79560fb23692b1cb088a90175c916fd59f2358ead8b0ca1d738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34026f190d51bef1d1e4788019abd7fac106a3fc6ae8191f91094f205ba6ffaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `969428f636435643ed610bde2cc0c334afe1b5b3140872ccb6f146f5aef3a913`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77a0ce417c318a860193e66485909c248baa8e06543292456b4b391c3c7b5d4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b452b71c296e983a750f8c0df565e5ffff0d0b50dd43d0fab2e6fe2a55cf1d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `860bf7b468bd4a138e87146ac521eaf4ff697a237fa61aa5648ce578f3d8dd8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b57c24dcf5842dae05f928a9bc5c785388e5b39dad0d1d197e05a490f672c93e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2dbe8f735848dd30e432c6013611c9c492991f8ec37eead93e9d2c5fedb7217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5110e0e93f04f9a59fc3e0b2cd3d87d4f2a25fe30ddb287871ade2816de7c402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e392b492a7925106a4e22fa89117941156461f8c35d27d3f467eaecb3130ffea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96e8daeef3ed224d81629b230f0d8837f850c6855351ead4f4d68d3e7781a52b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e60dc5d3075c8e748769fa230df72554ce13e6639bd6236288d71291dbcb8b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7faf57c1ef833f5c77b69eeac9e91522df2d4ce6c121ae6cd141717fd0b29c22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `648c4bfe014c7a7bd3c7acc76f6e2a7d01dd174aec2c6316e074853a1b41978e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8d527cb518d4b7ea469a95a32b58048cbde44c35944b7613910fc84ba0610b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `869b0af6dd373baded65b677284a9847ffe110809007718f25e1f659e8cf9cc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89e0b41a64d8eb2ba55a254ec56790193ff9e4bbdb75931e873d35163dee5d7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f74853ac0990dd1fef5f94b41a01dbe546b27f196b17ba4702c62325b332ab4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35ee66cc8ee048e682c78da7d80a8acd3a26b2bf79313fcfe0a63dfaf3618702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f9800af0a8f21d229ea4587c0b979fc545b71e9563d479e01e16e83dda28afb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef1f8aa5a1fe55fa5f7a45764bd01e1de18922219bf2576aeb28fd726509182f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ec519609430579c11fc2b07ecf957b1da8dbada4c8a5135dbaccef34d1745f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `520bbfea251179ac36c87f84000e220ebc9a4fe250db2fac691224e39822994e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32fba52d1c8381d0afa8256e5fe0cd51f3c77ac5b02e726746b602fa45ddc1e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f689c475ea3653c8a1bcdb125d0fe2abd551c179ab22f7f07384b5bbbc14203`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `427ae0c22807d05e2e4d50138e16ac763d300ac6a3a79916e7d3d8caf64fe116`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2440595ecdcca26129fb35993d2073d1fcd64415c5825c13c966e467033a13a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dea68bcd1ef1e09b11ee7fea14769ad39331e7cc72ec53d760a2e96b22f89f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36e64586514fcb469a12f7739f0eb580c80cb864d903e69d935cc3f4a028a2f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `581515894c1851bbb82beea161f40e77a536a7be2c1e11f6f5fde89e8eeb7f88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a35ef4d87813fd4def9ece7eb9d87c70b3f5b00d04194349cd4a6ffc5c30b49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f6c60fdbc50a0fbf82ea1c0d2af58d19f2faa2838e635aab109c988adc7e139`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76eaf7fc7847632f9ea334de40782e86690e888946cb8ec2411fc1253cfd2fc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27ef0a810538a4b988b31990bdc21e5158e9edd8a0a5a3db3392ff6c3ac0881a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57ce76a91b80d949ad9c9a27dcf2dfd59dad16e7fe98aa5b72771a957a49c608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50ba080d9b3f1e4b9e3b671d6e5754e2ae863af075411db899c69f166b3a5844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a81e8ea6845387ac792e23a9f6a9dff4f2c0a6ce37d9c85ab4475ad9eed2fbb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `101349c92672af01dbd6e9873e56324ea8213eb6b0dd20d0a1524f0be98e3664`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28cbaaf865a314e15f9a396a6cf9ff5beb9cc03dea98f56590f96c2e553d3d52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24a61e31987e4aff3379c430ca3a9d30fb5ed3b1ffb67d6ecfd235600385e266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b22f7375e13027a746a1bf3d0b64ca7b9b9ce5fc59c8269ad2867b84984fcae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de4c6648abd56181847a38b74d68d1b528144864d18926d17faa63cf396aff18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `638fc7bfcc7526291e1f0d275562f3106c24ba30d082ad783d931235631b4a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `def3dba8aaf3d4c0bad97742e12380a97521077bf98718c486b5fe5dd0adc062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ab9bbfdb5ee6122a194e3e6e11f2b1ab4a4ac415df2f771dad78138818ff59a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8723532444eea775c3b4fb5b883673cbf35759e9103d996779a91c83d49339c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `480657aa6eca3466ddfa31864343c0ee88e9068902b9363881e223f469238837`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3cb80cd419a340431d49573cc3ef1c517cf90b7c7e0969257abacccc904d57a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26cb317288a17f7f4f84cb6d9555fe1e7120958dc7cd53dcf8cbd901d3537f98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f30e1df31428cc3bccb41d6f27a21d16e0663f57bf3913ef7d1549c15ec9224a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe39480223e6cdfb8edd7003ee73978271be7fe49d1e0fcd7715742c29d2ba21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `220610972034a3df4e4d80a9fb227d92371d0d6b7f7abb3826bb59351625cdec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39c93bd6fb1b0f6721c6d3744b21cef817e905300e7b5ef42958cc7818050302`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39245bbb57a3c65766721a95207784db69a3842d18b6eb5a51162451c909e9d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15a6ba57306f63adda50d92d515495bd714e6718ee46624ac87d1ed5af1a2fa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7db1c9ca206c25deb554ea20ab54facc3e79eda4e96901e516fcd977d283a8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ee16623d06430c9a7746f420a4cf802b0f8115f798bc2772ba89cd74fb70718`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8142b0b1bd7ca6f54546387e8f62ca339b836581c920c33061d31bd414a9c691`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8bb7c81d35648bceee28c14d1ee3e1f2c259249de4b08ad89a1b64675ffc1db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `033c9c9d0a9af20f102ca68def7e79a2b1a35560770a2cd5ba3b2e300a42befc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa1d3b217b968149feb1f5cbb44c39b6708c8084441e87e6d19abc04012cbb6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b24b28e189cca63b7c62b91222928d7a55d59302def3e4b46ff64f6eb65e529`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df9d623e0e7c2db425702d0358315f11aedeccc0210de904be1f7295c0269fac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66524abac221c136cea1055f857aece380578a49543b5c93cb8dc71a1f1b923e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ca08731c27926b99a1fe5591bb285ae352a070acf8b3370e75753fb089ef3f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a59e510c9fbeb6c85933e0d7c8aaa0e6908533cefc84967c8eedb44a38f20edb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd9f6d096477f3e02812ecd244623dfacef44b1456d46a4c08ec8f1f33ae2195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `202ae144655e8965a9e1f12c610189f7a556e1cbf540fd0c5294591c1e88088a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79a488dd61c5deca58a3a2231cae90cb4276f61d4bf127d8208c923f36757d19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39cc720d150de7a4fde9179a0cbe83c9e94c73e8d00c335a92e0356bc0f4f1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4888e6630f5d14c1c09f2c77406d63b4030a53c224a6d8aff9a755e8c295013`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a086e029aebac9bf92eea35498650944a3eed2d63999458289bfa7a032ac46d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `076dce24d86a451bcce13f9a6fb0a02ab5f56e50eeb07af2ef917a8c5f72f356`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b988dac850ff2bab27c9aa5bb8d072e8e150316560d837dca89669bed1b4845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b4a936baf3218d9cfa7e12b90184f2c55f5f9da1aff812f09cada9582ad15b7`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce318fdf4397e849ae9fb8cff6a54722a790946087b19bab7fda88ce8c4cddf1`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `04e08964fc10f88cb7847cb53e37bbe9c9285aeb7bfd0596252d33d3aa39cdd1`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a06fabafcfb568d75c8d6c845efa9716eef28d4ae5b7a72bdb25ffde6dad2a3`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9dccb68937d0f3669e9789933934d45987b5953c16426ce326dec17ea44163d4`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c4b1152d4f4bac048806f25ed4f02d5bdc38d0ae7364477aa3ba7578c8237ad`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f56714c0d623bcc376aad2cca64e19bc399428c54ca5a7c08fbc8308296d71ae`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc132b5f51a60dad28f4509a0dc34b5a576a2544157ef0ce79e45f236de95ad9`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9de30d62552a6af2dde6d952a31dde369189c1a5a7c76417c773590d130c30e5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d4a3dc609aa74e88e668a927032eacdbf1b5377e9f9fcb8746aaef2c698ef9a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f020bc6444ffb71a61f0b12d3976447ab750a86c86ee7e6da79c8629b926e2cb`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d92d37389cde89ac1c98d808d6b94d62317da9249e9e84bda003d335d2f21b2d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f16325091b492111c0a2d8365571c2f0cb8e75f7793acc0905c3084c7fa942d0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a3cb8021846beaabce4c663e8d87e671d7e07f0d7bef5913e296801fda1cfb2`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f3e00176e893d57061c0470d6f3c60246e5eb94fdec92f3dd95ea68a83f76fe`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b57a25fa68a18bfda6ee659eaecc06f7ef07b2165795f90ed2801725c001bee`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69bcc6010a21d35c3bdb95b3f4dc642a88791118bdb3d136610b62defdf08a60`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c1de353ae1f9d810dec56328441abb399271e1e1f31d0a8f1e85d5e6e8a4d0c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6dd829101f3c7bb6bd1659f305730165f5873457efdc4788b5b2fc05240d93b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3bd339a053a6876d4fd9c9c61fbaa47aecb0a6e47abca4f941d0ecbfb22ed6f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `993a1551c6f46dd1e87f9c39bff93b5eebea6f4f21fcea49d3c2030c5358cb84`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20b99503ae014fc60078a736e4dccf8bf453b523b44a1f066455d1e32cc6eaac`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d9727b64a0e3212f3bc717c793b031b711446707ede442b9aa4e2962194790e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52a306650c81a0dc7600b81338ae3b2492f3c0c7fa67dd4fd696809b335c22b6`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25482bb21f83a3868af9ec6cf071c4c22197a34b41f83e8e5cf4cc98c52086aa`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `890a49b2b2203a1e19842945cc9fa311258d2c83732fa8c5508ffbca9a2cfd93`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e5bb14a56d48fe908973b707cc266d422be11c7ccbb02f71ea49c8da4f5589bc`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7c79fbe6183e4b88eb2336e9166f30be30148e633c8f501c5df69e276c1e43e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd7e00b8fea727d199da1cdd8b10f8106c70f23d6c465bb704add3e08eefe237`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06cddf07de8122489b2ef7770aa0b39bfaf49a538dc14df05835bab98ca60f3d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a63c167502b9834a200f7e795cbc7d04d6d60912395df9ef6413d11549d6ab3f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b75cc6a83703caf064c262b337b76843cbf938151b5287e255d79474a893a6cd`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28797db187f324fbbe68b2b4ed2d6260d879558cd2068cf48342b620bd8ba2f3`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5756961644726bb8db1241102a90ac67063399dc9a4fcaccedd5f01ce6d022f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e704919279a1548138810b8fdeec3e1e6f595c3d111a150ff3f6964854ddc0a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4d8b078633a0571aa50d22d6c40eb454738e5a1fec9eee83c40acfa084c83878`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0072e24dce31d3ca9a1f063d6f2cbfc0574e6ef7aa3917831a0a3dd83c12df20`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5ab1a09f2529c6650749e529dd1ef7605b73cba2ccaa15720bb8833c9c85041f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `55136aaa152b341737f1938fa9885979212028d065dde4c5f98b2c5d34ca93c1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a334aa7145598f735c43d1b7e4269af79246eb1b29d4fe6cd61e8a1843504782`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e3a00b733667941fa405055839bc20394cad2ef1580460bca3576d77eefd6ea0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `48c0ec9237158a033c0a78205ffbbc41dad6ad4bb53056f1afa44b778b43a364`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `00652476fda06bb9a654aaa6523e3c2f93e9c0cc5596100fa9e023c0d9b9c570`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f91499e7a60f262a809aab53a3d9e2af7838347771d65e8e40f7b1494f296df9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `11ebd33ed5dddc25f6c1c07613858c641d9f6eddcd777978756b7416509e918e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c81dd093c250ae67198d792439611d5efc63d526e20a00acd944b4d5772b9f34`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fc769c292fc14df110a3b040cd7ba0d85b18e64a515960856a8ed5ca9cabf078`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `33375ec8527b2becd222b8202463f3c2665c9f8a9450912563505ef1aeb0c099`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `105296a9a70e27d3078f2d8bcfc3438533dba3f0a27fb65b2516437ff4d84626`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `93b3938d06ef5bcfc8b8507f74f82f2aa24a81bdd28388c95775a2107c1c8f2e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `91deecdd8385bfcdbe8c1ab6058b08337e5d9d4669d79d73a38a783c4c6fbafb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aad9913786651461be726c9c57c762942262e218302530332894dcd3b9f063c5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `64af1adacb3564008eb6f2bbd22dfdd2f05b73ac0caf53d47fa564202efb4810`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a46e6ac5134e2ac391a28b702ab721e1edc3e601c81ef40cf9253c917ce6d635`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4fe9e7d1c42d16e31b41293b595f1fd2ab3413afcf7c7b338b11e5d0c01f5647`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5f7ed97dcf65fa1059b91fa9e6e9a575fd53b5a5ed004ec359a932c516ea2495`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `18714d11971ca19153f57009264b95d3f814793c6c893246c3aac685c51b004b`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `c4d754a8e45d69ae3167eafa7be883ef6d693a3929c165bdadf559601d88277d`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `917c23aa32616741c5dd8d04286c27a93860cfbb18d027c2cbe7e04434b0bf1e`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model alternates names and commas, propagates lexer panics and returns the consumed terminating token. The theorems fix the recorded transition cases. The differential compares the full parser state. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/parse.go#L250-L269)

Pinned Go and Lean agreed on 1,133 boundary cases and 60,000 sampled cases on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The text a,b<c returns names a then b, token <, and remaining text c. A mutant reversing names fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
