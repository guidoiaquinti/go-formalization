# Independent review of `math/bits.LeadingZeros32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the high-end zero run, including the full width at zero. The native fixtures distinguish the result from measuring the opposite end.

Evidence SHA-256: `9b944ea009daabd4ad3057a9c3c552f6b02953313b6589c60866442e1b26e79c`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Length.lean) · [Comparison](../../../../difftest/math/bits/leadingzeros32/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `e468d81d0875934ad9ab516b644796a523c7fd304683bc26321ebd9d4c308fee`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d11bbc228054528d48716b196e9056094949952686f055a499a6ded069ca0c23`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `6c7dbfdd7282bc30eb63529cb442a16908d01434a12c0028ae9dd4cb5590ea48`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `62126f4c43d5d4c29f9570d4699224fdd56b6db67b2c5adc6213b3a91c91c21b`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `4ad977efd82bb52475565d2099875992d622e2587213f3b9b96fb87dc4da2933`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `403aa55cc784e44da882921aabee6f192b0976d69bdfca5ec92fe1d3c12cd71b`.

## Independent review, 2026-11-28

Go subtracts Len32 from 32 and Lean uses the same subtraction over the reviewed length model. The length cannot exceed 32, so natural subtraction preserves the Go integer result. The theorem gives the minimal width after stripping the returned count. A descending mask counts zero bits to the first set bit.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Go and Lean agreed with the oracle on 130 boundary inputs and 60,000 seeded inputs per lowering mode, with 20,000 inputs each from seeds 17, 2718 and 65537. Go passed zero and all 32 single-bit control cases. Scanning from the low end failed each single-bit case.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `d2b8fefcaffd0ca4e7423ec543d28a2f57871a810be3e6ab553905864d9f2cce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48fb4ee772a424958c79b4a35ba2e6b10b786f93b2cdde525ad9746c13e3a59f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f05c113215bb5a39215f79cc5f31478d864ac9c83cc8510ae8a60204dfbd412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54a5c6f063494e43d771530295bcbca242dca3aa0e31ed6ed5a542fa106a45a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d998f15362845b147bf88ce2147f401ab238e5646ad10f78da4d41e660f4e14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37c315bdcfce74c70af7b52c4cb40ab968141344e17c7873875d607a6929f11c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9c7957aec0a63122d07c38b8673e8b5e6e44b0e12df7af94d15a5ed42e80267`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8abbda655bf4ab83293d2f59cf65c20ad91e055d1f93ec7aa1f7e78da9d3f48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `635d6fc87247700482430ee6223ef83636b7ba281499f8d20496625d04fd0f00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53d444d4382a512bacb101116edb34074e3e6e80820638afed21181e32f25181`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17ff03ee7c432f7625f41b9aa28f446e31ff6a309fe5d7867414540483eca74d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `198325d7e04ef05ea93c48bb074c066bccad399895fb285d7a1a25b70df04662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da452420a9a415e172afe022f04c68c3d21399a67e15eb0473e37b7acbfb7549`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a1fdc465f95bfd1b0f103bf95144740a970e82c38d49db63925884b91526148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed7907d425bbe7a39f6f497ba2259ec20cc0ab13a40affc39ecdd7b7e47a57c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d99fc6bb816f543850fbe517c53401f3471e28626a11077ec34e8fee2df616a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0db9323080fa056bb510c0871433b7a188076d87ec1d49665d56856e94d4a6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `635425113c56158213e03502a5b33054b0cc0617f2f853dd3b22dbb84680251c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4d09294d14053d4e3d40dd1b10a1b5a66cd7d2b19b81799e70265b8e1f16b1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c70d3c9882e598cefc19bfaca89e30d0d8fcded6005a536fe5deb7626d240d01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e332108c4d8d1e2e7d9797c4cf499365bb843c1bfb041ca7d5cab0a85779710f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdccb921108e5d3af5821f1c8de887f56923865d25421b80a822b8c9b12fe253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adca586c7e12f2436230cce730d6ed76126df3f766633b629a3ad520e20d7923`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `310ca76020f871baeeb53ca02e2f1352286fd4e3f7dae76beb00117bb6f87796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `868d56f389c0f4800f5407e8a7109079e04b5964a42b43e97bf43558287766c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ddf3437d3cd399ab04c337dd7cdf8ce93661948610865b266a8e24bbe54110a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474fa28246bb4e45519b9d64c7014be861e83054537b20d0a5fa51713c4dac43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f44edca8e06843184d0df41c7bc9d52fdc4ac08a4fdc22b731000031e11da84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8669d1be7a6baea21706083ff121c46c5f065a7c5393ecc330f754df1c53253c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `955d3324cad6f7682cb86c4d9d62a1f459f235db84a1e505402fd2ed70657ae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72c7e4b832ceaf465a46d9e3fc9be12e29bc69b6880149b124583208ea677cb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `832ab85c9c100848bdc8855d19f16ae3c96d63e0341d37e6f4473ea71357496f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae3a1c753a535b9456b1a213bea320eadd3d02c74b0a32008ab96d4a620fdb78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `973e0aaf539c1045866496b86f1e4bc907fec6fbb6b5faf60be6b9b3d038efc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bc52dcfe87e09c9a61491f5f2c1148b8623637ec6b9046edcd76c2ab4a59463`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d178c85155248c9fab6ac7627a36716374f685b67e2a96041dc330055502b0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25bd456ba4530864df604196c609fd5e744deaef9da8fd64dfa156476f622329`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b20dfcb2afde04039a3e449bd32ae571eea02aeb2f631f6dad6708926c2d83e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e7f773ed54027a14cfd2c954866a7404aabb3c057ced689385fdeb928cdbe2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a5de86453c9741addc68953fa4c07fd1677d7a82c020a1f7eac859ceffc2316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `659f74ac43f30ba6b3ee619582511a863593107aafc7d11e69d461d8c393fac5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34de7eebfbc81fa8739075f0153204e4d48941fe4b0a2835f1d49b755d679feb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c45a117552799043a195955a7d5dad27ff7f9cd3091b1fd06dfb630b4130c28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae164bcdb93a96d83e97cc0dfc7bc5761240cdc1ffdd9acd724bc5e532e665b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ab836c1249985d572b25ac09cb48130364c8e98ff4c4d00b30673e5845781e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa0ca4866c2c79e3c0e5f7c42da9383e120c4994d2a00b886b941b738adf83a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d23bf82cda13be9ade58587786b7b0d02b8276a42d6fcb1f541882b7bc1d5a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1d60ff18dde92790ab93186ace5e18335af09029137149761a48c53d92f5f9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0537686be5664f787ae313eb6170860e35f1697625f1fbda09ad686c02e77f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6a49ed09f109628b667450e88a1073a7c46ced0967eaf5a52a9d7ce2810f838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b05de0dc395a09ae95ebe7fd0b9523f920db529b9117a84cad5ea6cc148096d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a8c9ab7af30165035fc3a55354ed07d60820505b5e448ce61099a96ca5b74bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64bd0ad41f43931af473197646a417ccc4d87a3521a7c67f5fa340e611a2b4ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3fa66617441b46591abcfa9a6da81791f2df003e845953fc5dac68d97261c6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88a48b639a1cd79d12cb7840106e928e035dd6718940ae8f1e7eb30965d7eb0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceae92f87c6f84506fec7cf21702f5b5a848e607566d65ed383aafb8f598976c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79b55f133f3d3291265261d46759ea2b74084929e00e2fe35762657b3cc73fc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fcc5d5d4cf511f184b070489d31b91b87cc8f93f1a9bce3715af4c30f69d938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05cd7dbc36fac9c2710eaabc8bb1a8b4b04cb1c0408c6c3ccf2d59287c3d0010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c62ac02b41c73b9fc5e72d4197f728cbb40fdaff14ce565068a792fa3204f294`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af147cfdc97c4313d0f17602c1a235cef2132a3814764aaffae7db9ca5000a46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17a894cd7888743bf767209b667da336cb4b5d8c42bcb62060cf018fa8eb0ee4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f5ebb16faf1ed0841d8de5f2181abf18bdee5f4d21cf9d78c6977be9af32b7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67debc361a77341aef4963b356006c4f0367fb4ca0e39cdf90b9534ee04a061e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96c944d28a91bc8c45ce7d989fa93daf23c7183f8847b4420bcc83101dc27127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `212a4b6ee7d417508b5cb4a987021fc673552cc247cbd704269861eb48561556`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13052d4583e6160883eaa6043fc5e27e9d7895ef2f6106318cc173ced883e866`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df2fcace0d65b158e5e158dec37d4e574e276753a53266891bded45416edce75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5824032ef0a64a98086115de6bab820e6066355f8d65bf9bfa082525d3f10e17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `595dba3fd0897592b0eee9fdba3a42a0c382a9ba4781dabba185b84e74a759c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8decca2dc17721bfc024d6e1cc6ffff5c259fcb0756879f24ca107ad230da7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cffb9b9b0e77def557005ab5f53dc127d434ad0abdce421ccfce34dc4d48a015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfb642ed3a8ab8ddf2315ca068fa8508ff02b9898fa79a36948eee8de26afcb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50506aba8c35f5a021da7ff0138587355cfa7c8105d2414925c45c25c0ed92a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b648d092e2048550919a11fd9c2f672f42939032fbede27cb340374bd3a21cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `444984034fa9543c2fb420f16c86612ff8006be773e76358aa3f47bdc5f8fe86`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `408ae5df844e8199be7729fb5608c299bfb4091fd004420001c93e4c51403d94`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a889a6c38f407a0578dbd63c4c540f603d7e8fc20121ba56e4bfa40e8af9ba0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0e1defc38472f32e5824fc98e1ed5dc4e3a1696bd853fcbb989700f3bc2da24`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `26e90b2cb9302b76726118afd71da4ba7de3cd5eca01a2bd7ecdf0c563e6a79c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4135bd12840c74ebd4bc441a0eb3ef702bd08eed18cc5c3ba28a5629aa80700`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `edb0b4c8f2385b2c572486fe62481cee7a5e5aaf664b7a6c4d789c2118140e04`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c12052fb5feb58eab8b4fa09f9af1b5cd1657d3eb828c192bf723a16c908a9fb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be7fbb7487b2c91e7af23add6dae229b706c13736fa00eb4a9bcef2b4702e72b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0afba878f014cde9d4be862ac27493fb17082d2d9f0af851cd4ff218fb991be`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `599a14d784a130d56a8c4ef6f45e560b8f81c3dfdcc5f9b734407bd6cba70660`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8161b7111df545370020872dde1fd0e7432fcb1c523a950fa0f495593180633c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de781b0a91ba4bfdc3010bdcce4e2086c0309f4014996c707a0a3a2f888c22c0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1131d07896894ab578d817b55667d715187206aad1b3e813a822fd4cfb40acd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa29362ca52ce9cb7f8f571017dd7094802104aa7c08c95b70ce908a7cee2c6a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23ab85224f978a464bd9a1736bae2b940ab7d3052f4cf7bc3fb7ce4fc7414aba`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f3b9046a5cbe4c3f3399b7bde55311a2e4b161057c808626cd90e6e61c10616`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `271fffb60a968457dd3d598cd6069191fd1797e1b7b0966087b468a83b8c42cf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f703a46eb20bf7153846cbffc3bdd99806e680a51f2965413ff5eeba833c84c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a35b64cd2f9a4db116ca9a5f49fcb93f8a1ea26cf6f7237136baba81f4a84d7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fbb2b4a0908ac657928f3308eef090ba5ef4b68a49d7972feed96028686828f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37df3cba95cb52642e1fa5f583bff7c41ab79cb6eb3e16c586999a3a3c2ac541`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53db4d67437aa11c327a600e4a84b9271218ba4926935780a32b3e7681bc64bb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `618b5a0e7cd8a4cda6620cc28f1fecc11e252ae11ecf1b11d8527f533eb0579f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2336c87d10d87c8aded992eca7a61c0586d6e2b5cb514d8749eea701dfb0a05`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1bd661aa1f9637cc56384a144d2598fbbd47dcd3d1d89b1b60d086496f29d67c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d541d92243baa1e828506495722dc38bb280d5f60e49cb4972df87e3dd77a161`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57903dfc3421e872c7892f90a99789f671ac129426ddac28e16826e9f44e2535`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3cf6dde3535f92ca2acb834a3f0791a6bbb8abe227ea679c7610dd372fc5acf0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e982204f7c9d68fb2cac10855a099abbbb517d5e5ab70b47df321a4fa37c687`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d0fb9c6b67dd9bdb44acd3a54c093a8abf4601dceb44113d49fae3a108c6ce3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8932403c8de925dd9ed11e75fba2cef33158a7bb90ae2dd0dccaaa7acdc5b61`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6f362768faf51e957293e34d4ac8bad81f82239aeb8d9fc0b2dfe7c04b5715e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2129c353cb4772ac8099fbf8e0793bf02d2263ea88a9b10d5909361cef2df87`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6e377f5c6400085e8cdd60d2b6c0a73618caf67dd7f54fdcc3173ed12e89fc90`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `95548498169159a9e8c10c5f123bea8bc9a5627f1ed69f844a3a0ae19e8c3bc0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a68b6a66a48974ed2e23bfa0c853d8b9a5b90a04728bab4b756fbe628fdc5539`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `26b2635e1af7570e36a995d87f74440579e007443cda8914e5dd68dee5055f05`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5f45bdc472a3963e78d995ef87b79d4533e8d94f62ee9abe239d06de0a2a2bcb`.

I checked Go 1.27.0's width-minus-length implementation in `src/math/bits/bits.go`. The fallback uses sixteen-bit and eight-bit threshold shifts before the generated length table. The Lean model mirrors the table generator and factors the wider threshold steps into recursive half-word selection. Its theorem makes the remaining width the minimum number of bits needed to represent the unsigned input. Zero needs no bits and therefore returns 32 leading zeros.

I ran `go run difftest/math/bits/leadingzeros32/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles matched the top-down bit scan on 130 boundaries and 20,000 sampled words per seed 17, 2718, and 65537. Go's compiler supplies arm64 Len intrinsics under default compilation. Disabling them exercises the source length implementation.

I ran the shared `go run coverage/packages/math/bits/controls/LeadingZeros/main.go` control with both profiles. Zero and all 32 words with exactly one bit set passed for this entry point. Counting from the low end instead disagrees on all 32 one-bit words.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
