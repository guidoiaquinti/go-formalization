# Independent review of `math/bits.TrailingZeros16`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the low-end zero run, including the full width at zero. The native control distinguishes the result from measuring the opposite end where applicable. An extra Go-only bit-position reference agreed for all 65,536 inputs.

Evidence SHA-256: `471776e0827259c5ad0a4c91cfa1c3cd8821a13704c2079cb5f0a6969a586e54`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/TrailingZeros.lean) · [Comparison](../../../../difftest/math/bits/trailingzeros16/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `66b04385debe765921ee3992ef74fe39dca6d0235d793b42f1552bcc3d88029d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `93ed87be45d493520763ab8f8d8af2ec867ebd8d7fc1fce0453c926809b21213`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `99b1453a0e9f39a4cffe10b0c71ce5ce595fbedba38a13bf4148aae850e58314`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `508382efa095f2a6e9d47eb7361c8097b631ac4514e4ff208d073113bb3b17cc`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `d27541efe15bc91b8b9a4d9cc85055a6075fddaaf39ceceada5ec631678b5933`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `1bf383a029dc42760e7fc66a71b598748cdb6de3306e4d0ed4c0455832b5add4`.

## Independent review, 2026-11-28

After returning 16 at zero, the pinned Go body isolates the least significant set bit at 16 bits, widens it to 32 bits and multiplies modulo 2^32 before the 27-bit shift and table lookup. Lean preserves that widening order and uses the matching constant and table. The theorem states the zero result and specifies both the first set bit and that every lower position is clear. The driver scans independently with a position mask and returns the full width when the scan finds no set bit.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Go and Lean agreed with that oracle in both lowering modes on all 65,536 inputs per mode. Go passed the control's zero test and all 16 single-bit words. The reversed scan failed every single-bit control case.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `17df87477a5aedc352ed52a10b0204b67407a156adffeafe317b6ae4c4f1e0bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57dbe231377ee3b6bc4d589079deb4c010a074c127f3952004f9477f8a8c2972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `641bb85f6efc0608ef9d6d8ac7a14628166b0470507861710c2902b40305dd3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fc5874a567cba73aacbc863b5579ee6c1aefb59b74aa157c5e7e566870c8b46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48c62139b26572319210ba1283b979c7961560b2f10837fcab3bccfbe981c44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f350e4ef7197fc372c37ba4abba6b28a73fe6a93ad4ee1438e7fd8f9a7e9f32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10765857cff449e35e949d5f721b9858c5f858cf855738c9f9bb00d9dc542a35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09dca9053e15e0a927ad9f3e97a341b22c3e9e3a6d697ed39af5c947d52bf8f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21b27deb276a05fdd1180027dc584480adcd3d08997e6ab317a36fb8b6bd026c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78223e5bfa823409398056be6660ca64e7cb29cd2be8f4f2bb8d275c0ccc3c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdbb05b3b8b7353f9a447e6b57d71b63eca0d9e6c7e821df27a045b942d26cde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8129064ee21184cba4a3a39ef0697aadee8246c53e81bf97056a28b70aef4b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71ab0582b433602bc86895c02eeea69e8c05be2298bb220a628b0e92ffce6206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3576c129473e5c7a02e99a986c1172694ad02d6e6d01648f69fd1335bbf2b7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1173fe1923baa9df3b14a320d072f439979584eaf88a5d673ca4747f58ec92ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8f33f461941fd185b725bd124d80564cd999530d02dd56614458b27b866d972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a77833a4361e9904b2caa74bb2e856aac58453279779e6250ac15bd5f17ab54e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3510d71c3f6a9fae0be4f522455705a5dd9dbaf6f3b6eca12cdfbd7a162ea14d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `976bb988aa5aeeb704b52761d880f83ac2fe015c60eca9ae396f3404600a64c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61f65706d851e2d310054acb0f95b125f41f7075f65832e0e12f306e4fdc09b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `677e56dae77b903a287d4eb68287ed0894de8713fa3cf185a4d9c54e1eb0a59e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cafe1e14fcb6f3a561b1878e2528ac159e1879902a0d471252ba3fe4544d3798`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19859cf81be773041dd67eb445515a3beea27ce2c37808d25e4b93f29fa68592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `390af71ab127d2cb333947c24ea7824f1f343d8b2fbe160091f48e89556e460f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c64f24aa62954bf0770fd1135472821148249c66fc10e90126e5ea9f5b7e3719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `210e07eaabe8088aa7d02f3683976d2d78df9c0a1cca54f1fb00ddfb38721fb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9623acf21c34930eac51a0199a36f2c5b842fc2005c42905d07c3c4d97a2a97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d907e0701a8081d1d687af494ca02634ee64665fdbbe6ab79b1f6aadccb4786`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34299f642dc37469434c09de4702abcbfeec6be8a633ee554e77b40c75e251f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bd68f2f743a951e3f8df07ce085221f260454d8ea1527826a884e9922dbc20b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5e985551df360f3766d6f3c7a9bd66cb6417c7f73fc09affcf01ce47d087b4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `becb0d837fb7f33f9fe0e4012c1f733327cfed553cbb963e5dcc5986dd00c3d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a49619f423e083695de2de8b7a3756b5e2754720c743c26272468d1cf2dab7e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad88a8a1c62eab4260b7e76a5984be85da52dc59a93cc55ecb2d1d27de77103b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f55b7dc73b7a63a798db8737b66df2357d3824b7469c88fac0bb45fb92d88ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb7ea1c64f896b2a60cb36be6938739769623cd389b3ce06a3dbb5352273256e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80d807aeefbb5c076e9b1fe5fe510313a1944951501a6e9fb7f5da9dda6d04ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `421bb3ae7f91dbdb5e701db5581f9eb451bf5c325437f27ce5b437e424342961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb8c38e9ee88792221ca85fdcee913c8cbe978476390dd8fbf929ae9334a6264`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c035f293f04ff57d7a519efc55dca2b6816e1327c8579df4ff7d2bedbeddf5d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f9855694a0b810f381ae384aaabfe99585d51c08734ba8358370716ae5adc5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b21c7d7b1c4f2e32fe8d0331193d2acbdd1d22f3383691580c4c156f88c42ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2c50e016b66bae3de4daa49cb06c0969feacfce691a9314c83f882faaa102a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0feebbad8cee6d3a15d4b6a693777ea6b2f0e43cb429d76a2ef291f27b4db3d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2725dd04930a20a4d44a73769c8846a3873a46bfd90e815ad39cdfa4105fca2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60b23a91d7bdc539625b0fa76c5bc555d813531ed7e4f9afc9f3f41d9ed4edde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96d24d8ea3d720637de5be6f65783e662fd8f7733aaeb123c990ca1c150b36cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bcf8426ae30ab7ec0a90893f56a1af0618223494fe49598d1ad3de0b446929b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `134e0e0c0b1764091b4aab8a1a81c9d2abc6722779e49194235a6a9c6d1a361e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b063f5fb06e676725f6de45f76bb0b9f574e6f34131e46834e83608b7685e3be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `498379dc5e87dc57117be0b740322e209b5ba062b8a2ac1acf135e2c0aa557a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2c301fe15458c23251255ef4632a91b364fa567236cad9436ecf8886ddeb018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a5e437ab46d5e532f21ac41f4f8c1590466a500fe5bd173bd3bdbde31f0ada7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6737fee71f1a5f6aa07d31b1efe529acd668ec190a37f9ac1de9e165204b01ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb8993899eeed5027252661d935791855e1433d2a5a6ca1e5b6f73edfaef5a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6e093a8f56bf9dcb9590ec0a51c24c33d549a859757755f035b7f1a34f1e597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d0c9f47abc0d646c2d19f58731161f8d79f6ea79abd19d0f3d865e78d364e1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a63fbefbc3ab17d97440a2e5548d6e134a1550921f5454a4dca56b397ca0614`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7015b530917f554ec1d2a90290809ba7ffed0a68bd0e2266152828ab108aeb19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70970fa29098dba794171b9badf3d21f9095f60bf3247b3f7cfb7a67a7f30d04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `353b88642c52513a5c539c056a977472724779e78861a5a0f3e4d3de0e269108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f861675f101fcaec4f8caecf86164546166a04dad06f35467fe7d3077aea6e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93fcb20f6e17a2ce020e8ffee0b739312d4019b60734cb91cbb0f8fcdee37ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95e6cfa6d4721c589003270d75a676e286275e8060e77985b4eb3ebd9478c7ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92383effc0d0345c4f0f3ae6216bbbf0f0f2be7f94a7fa70f6558d23bcf7a6dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6932d547210ed07e4c5abddcf0dc9e591907c17cb775958d18637369a8f46dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `382102bd769b715ae9ad50a051d8505a9c908f1749a4b58025a25088f247109d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8aa1f160a475a95c1ba35e3fc1b438d5ebdf076f08d9ac444dd22bc61a3de8b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2346b8cb4875b23f48f3973fa09b0de3dd0d2cb5240288c23c585d2f7214e49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cf7a9770ea374689d4a714266797478b3c40967a145e14f4e8e31fff8b5cddc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `239763ec333f42034b418ad30e1d8985932647ad171bdc66413fbe0d2bb3efae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5ede66ec5296679ed9da77a41f374fee54528c53e84ecdbea6f7f41d16603e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6877a6edd4a09703e3697e30fa9f6829c9157c57ee498e0f7bd1f10437882805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d18d8e44ccdac220692db8d442b0bcb92ceae5be779626475c3c2e0f6e8b36a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a56aae10696f78a69059e1744d47c79e2260164467a8ba563102502a2781870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa5f49f61442cb557faa1928b5e3c5f3ea1e4a2a0c7d911de05aafec0437e3ed`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f2cbed25c7a37d2a1fd3448cc9da753ece1991bcb0e08b6f23cc9090e91a57e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96bdcead58d1a0b9f3bee6a4f4a79217a9cf66af40b5c76050ab2ffd3bb35c2e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a1c0979e9bb787877217ef8446463ef7591db99f62dbd25df8700a85c000b880`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60f3d6323f7bd66c3b53dfcaef293c6d6572d6bfb6750760ff8e9ad58b4a0200`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef4d837782eb6e4a830503c17357d020ca49d03a4b03e19d9bff983548a90baf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5db5b0d0baa9d253e3ce4ed1b3c8ef3db618c036f59b923e722b9cc262bb79dd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f2e034c8ecb171af60d87d57bb6374ec13956c1eead0284cdfe5e0830a81e3f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad1a22450315a105f961b6dae9665a6904deb39ede6278c201aa5d8e3880ae9e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d480020b131e9f21e61d4d0ac5e317b3d60be01f02bcd32abc343df0e238593`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7e66aa0f441ba1c43a76485319eec064f5d10bb621ed28d2c018a590808e465`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b41e70c26e65fa9dbf244ec98f1ad0fc165340e88f2411bbf4fae8072e43d298`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79b25e42cc38f0c26b477e21e9f71ce5a128133cab212332d5c4d1e7a11f0276`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64a5a4cca682e865773ad049dc48e4fd73b5282d7b3c8e6505f7a7e72683110e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c303978061dfd1e49ed5fa768383f7696709d6d510a3f298f17a56fea2d5657f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8c970666c253132efdbaef17c44aeb51cce8f081b9acfcdc52e3e2a90e336e9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `943af0d7ba4b3c838ddefe79b5a6e7e3d1c13ac901d0b95a898bd02c1a4f81ed`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d337b03695c67b6696f8b80a461bf2b491d365a275cd03fe6d96d8d55e7770ee`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3fe4c1392c7b3693bd6e4c2a54cbffac0cb8a0162d2e5a544c07c9a14e05f5d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7028cf05b91a5657d9c14073edf3cd5357965005b88eebb5b316ffb79f7310f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e41cae90f7d851d62b992e0385feaafbca55a65e4af2cff7778fed76fcddd6a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c37949cf09cf5c7d7f749fb19a5e9cba09b289d2f12021f896c527e025a0352`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b40760859f0b9f0da2b120c1f46d1434fd1b896a3fba18631e4f56e3da2f679d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5df13be80b1a962ea9a926eb136c10c721d3c6b270ca226247b32e0e98d9903c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `626116baa810c38becf6ac8a36f074b00cbcd7e8f79f1b32525102dc767efa8d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1ad0283e88f50002c93747ec2d2378bcfb6305e282ec34d837f8f7207437931`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef415fd7e0c733fc919b68dbb05488c794c912c623717cff757422fce613fc77`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1df1bdab32bb56a963d547e834f50b69e7c953adc81b4de402f8a86ded5ceb24`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc1e19e87e6443adf0df49cc8f2405658570f8cb3f42ef040b3f84ff7ac61950`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df53bf58547b781b1888e70dce70f229446809f61902c73eeaaa87646a507afe`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5ff451059a4c9ca8783ae86475da514c20937eb55214d729f7b126a6181c707`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7016a679e73ca574e24b22287abc89330ae9496df7c070a28aaf00c57a22a886`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `562ab74bec20cc0c4f7495f02a087aedcc9bb1a4582c0b564f7184f06b73608d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df487ecef86462e4a4f47f5fcca16ed3538f26253796ce55f5ec0fa50cb2c055`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `87653513f1ba123cfcb31260dc4282e776dece83f2d38264b85d6122e7bbf437`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `70df84f57a7f0324c9fafba098c21323602ad1a58d963a5c775afe3ed2c96a96`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dfb71acbcd2cfb8dbb592c258e84d31b4da8ef6638fecbb15ef18ce869797c6b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fab5302df857ec4254570038fd63e4a05abb4cf4618013680c94b559c7e677b1`.

I checked Go 1.27.0's zero guard and de Bruijn lookup in `src/math/bits/bits.go`. The source first isolates the least set bit using uint16 negation, then widens it to uint32 for the modular product and five-bit lookup. The Lean model preserves wrapping negation and multiplication. Its kernel proof isolates the first set bit and checks the decoder for every possible one-bit input. For an arbitrary nonzero word the theorem identifies the least set bit and proves that all lower bits are clear. Zero returns 16.

I ran `go run difftest/math/bits/trailingzeros16/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles matched the low-bit scan on all 65,536 inputs. The arm64 default profile permits compiler intrinsics, and the disabled profile exercises the source implementation.

I ran the shared `go run coverage/packages/math/bits/controls/TrailingZeros/main.go` in both profiles. This entry point passed zero and all 16 one-bit inputs. A mutant counting from the high end disagrees on all 16 one-bit inputs.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
