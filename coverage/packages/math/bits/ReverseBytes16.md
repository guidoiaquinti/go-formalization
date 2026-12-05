# Independent review of `math/bits.ReverseBytes16`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem proves the byte swap and involution. Identity and a lost output byte both fail the exhaustive byte-placement control. An extra Go-only bit-position reference agreed for all 65,536 inputs.

Evidence SHA-256: `c576f1ac02e7375957158357337f5823535ba714284e2c469360798fcc71d858`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/ReverseBytes16.lean) · [Comparison](../../../../difftest/math/bits/reversebytes16/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `3ec31f646c152ab43ce6d5fb78b9f9ea2867ca8d47780d453c91816dd119b8e4`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `6d1ec6832793a7a90006cf16dca9811180cf80d49b09792dbcce7d02739bb18c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `11602908d370946b93a18c93254fb3eddb7f84d18fe8ef72fe176ca0cf0e6b51`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `402f228e3dfd64690c8df66873d1e08959c53159568226acacda073c99b4f4c3`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `b50a6fb5eee752c881942aae64acd688383497dcd06134204e4af57e62baf996`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `51ae10e72ea55858643b9d94569a038da757145203df41f843894f2110671a75`.

## Independent review, 2026-11-28

The pinned Go body uses two unsigned 16-bit shifts and their bitwise OR. The Lean definition has the same shift amounts and fixed width. The first theorem specifies each output byte and the second specifies two successive swaps. The driver enumerates each word in ascending order, and the Lean executable emits one result per word in that order. The Go oracle writes little-endian and reads big-endian.

On darwin/arm64 with Go 1.27.0, the driver and control both passed with default lowering and with intrinsics disabled in the driver and `math/bits`. Go and Lean matched the oracle on all 65,536 words in each mode. The control independently checked the byte equation and two successive Go calls. Go had zero failures for both properties. Identity failed the byte equation 65,280 times and passed every round trip. The right-shift-only mutant failed the byte equation 65,280 times and the round trip 65,535 times. The existing commands below run the driver and control. Add `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off` after `go run` to replay in source mode.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `a4afc2df4554efdae1774fd469004331f5f7fc4055283bddb6bab3367f8cb115`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b05763558d16646d182db2b556a79d7d5ee9e8543a14deb79779b19dd1e9bee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aeb420d94149cabc67817e4fc3d5ef5633df204eb2fcaf8de7347f9e1298449`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8942077457d9a1592d4e46b5f5e343c6cd1927deb29fda5d4514a8eb63ebbb45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b66dde9f81ba1baa7713697a1a9058745e5f7ef0ad0680bbe3eaa0f8b93124b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd10b6eb9b29f226f22d4e15d72c2dd3c62cc2b2fc84dc3ebcf650c72664c047`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `131fc1150eb34cc2652258549eb6925e6c94b3706aef140a39ba2d597096985d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0b0b2d63b180161b08fd77e676a0f3ce1e77708cad73388005e5b08c7e0be1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `288e2c7f525a7177a0a2a690fa0963e26ee2877836edfbbfad457f9631f971bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac68d8f6c931088466a5b407dcd8d346f6c2ec47e3afcb6dead391633921c67d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `302615f8267096e4bad19bdd9dabdd3892d83c3b4a80420058f6786f479186cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d2410a627adb608a1702d90ef2e4e4785f4ac51e15cecdc892b0a90ac40610e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `346b7aee725daaaaa5362b58736608d092d250e33d49818806df5d0ef9fc111f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87c852535254614ba1348ea1fc215e51c37e359516ce27cb9ecb6b4f801a94d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5aea109a80f4daca5418d8ed05c856660270d9685691bde437d7155a22a9886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e14671ddd710e43f480c4c6ebf70408b7c61093d765d35884aac69ed81046da0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `536ad069968dd002460ca48351b17f11b09c8bb9c64d2c514c7b0f99b81665e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aa04c7131560b250330fe855760f30de7e92c0442631886e44dfb0c9c2084a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `499c3fd6d1af12922bf27ac9371cfef4a93606a918dfbc834130de696fd641be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4758ffd26fa3dd6a6071b56e97cf665a2c77626845c5b07cf06afb805ed9b60f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b05af0d3e9a2180b6f7217508416e984d0c2a707d4e34755ae847a53f7c0a460`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fa98e000afe380de2cd1fd16268b520cbeed1c2cbca48027e070b2c3c47deaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97a9c07bd186867fc59124e2d6cf37960f402e85328cb3f73a6e92e3bd515c81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc8277c48e54329fcebfdb40a7c5ca1523727bafe2866b895ba9e63f215778e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c52a4b0138eb68a074a24fbf954990dee26788f161461d96e2de928429d6ea3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2760ef2c57e392dea49f8936ce82578e160fe8dea17b9cbffb6f16c38932c814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee18ad0fda3341b25e02ea5f994c7143b8ccce0860f5902205d6789945b6a362`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f663c95a9b805a06aecd1a4fabc09bbc265a62eac393aa0bac61ac47c51549c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `577062230b6a9f09f005fcd99949caf1c6bed78eb9947951566590df21710f7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f942a3fcd9ab20846ca42f0d28d70f5fd1eafac1dfdadab1e4a82f50b3ef9ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `692c39caa2978bc9d981445a9e3888bbf78ef39f5c86cc77413267850591c852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1905067dbecbd8e37c5ca0950857f59c404935fc57db81c63d3753a91dbcdce2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcbf9344eab94bd670eb2f374e8dff5b6cdae95fb8dff5ced14cf5d46ba04eea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e858151cb82ac499ff451270ee63ac9a4cdcf1b1b57a28e9f3d74fd641741938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d02beefd16279e590c3d10f3ce35ef59d00035807c3183a4fdc1c350a0a31fa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bc0aeddd1cb3bf18caee9f18c54e6dd99023f0a4224c0cf6d1e11b174c04d35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f88de386b6a4498c408d78e7aa00594edb4f156830580fd209bffd0e7cdebc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbfed859016055db59b2d13b1b4ea92a7f44794d9477d48250354b6714315b87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a4257ba9688512754d2236c6196cce9883ac61fa919874c7296659d46813675`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `203ef7e357ed8cc80d1de84ec175ca70115d197ef73d0dc837c317b58ba6d5f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e943633fd0ad3fcc43f253e5fe5f67f8dd97d3488eea1c2d2d00ef78c4630079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0bd958880efdaafe7fdaa73ddad659e6111fab3472500a5f469b0bb925bccdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1f19b0d65e8e17f3938f8360b168d763146ba91daf4c36bc1476f28f1d02fd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1fb804e63f96e98aad2f480bda10636d556ca17b194f15b0945b15e46ef5cb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ef3feb0e6579d1b13f79981343e72a1293c4ce459c1659fe6b4b21c610dd028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c21edbea356530ca2ff308bcca37f9b9150164e2bbc7cab08a619ed1d872621a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08014f44cead9076793e670889e9db91df2b3b95a44a804e61b562207098f31c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad54c0d65fed9e8f704bfc713a77b67302f9a94ba24e479c7a8596e6c51da7eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6739aaf3406b2125ae9472736ac1ca1b5d332b825c8251ca5e3336f6706ed20c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2b145c23f6b05293ee56f9332e871f747c7effe5fe80b2cb7bc0dd982eed1ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c20784c963a5e2d9ea07166c6e0f07bfe14db0b4984082bed4ad3940828a20ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b380ee4093c6d42df0c2ebc2a0638041f38b12cf5b431f5f76db1b2f3f73094e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7deeba9a6900378c9b593d985cd8999a7fdd2813b16031d034ecb8e5b134253e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58307639d36d080696e1b915d55a92e944be53f3701081b1ee137f20f0363127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d25d182a807fffb70a8fedb790a69897531f3a06a971fba754cda7e4de005ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65ae45315b612c18ca2257450f3bd51b4567cf5f7c66d8793234ff848e104ee7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd4a6456777df6caeafe598310f4841fbb147a9cddb1606bb664fd190f03d02c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6163e423324fcbc511de24b3a5b22292c2cd4fb7f8de2a0f8ae80a70584ed2a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c682e1b4aad116abffcd6d264bdf6c4bcdf774c09bb6b3f4ab9df2655b2d144a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63535a85abe877bd1d3e6a72128150679eaccd4ecfa49a9843fcb94e973b5b74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7890ffeeb9ea9da4ae6de1e5fea49690db6fa003ed8ee209f06651a186c2b15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d31ecb456a60960aa676c58e78c239a95bf74c889d38ed073f4c81550b2eb8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `482564d1e71194fb41ffdc04324470963fc0cf3d697ecb57b1339bfc6ac54358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d161c4a6ef30f542c0777e4e4aa63c1650a3662fd58f7c610b0c98bb3acd3c10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de176b6f5cb03b3b47aef5b8d25b6f0a9c3e63fe2c077262638d0639d2a51962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7b0bf81d9ecca80d14ea6d9fb66ac0ee8e07529f52b2aa87a1dd87d5f94913c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ddbb827b9c8dc8fd93eee8958dc35a6a2b30bd6295a2b99a1db8b1aca53fc54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed84606c96b817774c2470823d0710583d9d0f03463e4f562e5e152c4b31d006`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa69c152e71732581e43279eebe7e6a9e8c947bc5e15f93f7c7c7938f144081f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d71e308a94449cfebafa9c0b9050f2db85fc07f47d87dab005eb3c5d41073417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b5a4b364462d345fa8e095886dac15af91082a7433cb66475dbda0425a8568e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4245960dfe4afc5927f83ab81b3d852fa40645f1eff4af2075d49967bc0a9aa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41c61eef1dcae817fd973ee6dfe8f0adb1159e3d517ef247ac8e3754243e7d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f646eb8a13d12140acea358941619e62dff06d3d34257396a976e92bb522acfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb6fba7cbd688b0e1ecb982d387823db754fad28d41bc7850679789d76f9ad3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f619aedca0c769ad8ff563c3be0861bdcff98bc5bed95ed8377d6285e8d859`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b42d5fea02e4f4366bd34d5ff0636f68f06b237d64e939645959ebb36b181e5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `186111b2cba801b1401fcff5774a53f34db7ae751266cc850f95f1e70f016ab8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20c1fa0cd79858340d504a26f35053b065016e7fbd2ff1e6d9319633708c169f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27cde6ab79c378cfe4b81886ff7c41e32d3a3f3d9d31b70ada42d61ad9b79fd0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47b9f9f5021b0de1479acb2d30d2bf5fab2f82181c97ca8cf48b83f9b7d38872`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3570d358dc7ff5ba1428b270d199901c23fc981d7d7a7ce93d780eaada6fb5d9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb480103f3fe0abd663f95d2cfe98019fecc94fd064f7e4cf960d3ea61469536`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62780b5b00503c6605cf606ffd2fe51027e2190ded94f53d42115e79b43d657d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50d99845c635a8679e7579b23acf96af6946d093f495b912a73c5b4c3da65368`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b24e8e303c9d180a368d5c6b0945fb407ce44d277a43f131ff3358b5ad3b929`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f8113edab2ed93957d557fa62df087367830edf5cbf5af39078f370645d9b66`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d269d7ce44e73e3d31f7dba07cb57106241ff19a66a808176895bb7f93c794f5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fca554b43ec600306af6cf242752768b18e908d68a6fbc479c36166661e12a1a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4ca7edac3c7336780bfbfcc9b3828b7d406045165329a337568d3bea1de5d54`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `059b9e3e6559f703169e475434d367959503c0950aad265bfff0b26955b4c57b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a897a2e5e6273f178bad132722b1ac24019d91cf71c7e15c6caa5a5b06c9b77e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f75bf7948697b6f9b7a2f5b611607e59f2079a084e68de661b31889d6b3ce3c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `816f7a938b5b663a3f713d59416bb1e980423a3e4f79c8edc542e1873ae6ef90`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8cb7babf777539a079722c55bbce0e8b357c8820a09a63af074cac37fa82fe34`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64cc79b3290bc2f1d7c7e0fb6340faab4093795465f67bca44e07d7bae7ad367`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc417419ccb8ccb08d56a7def940ed3733bc46b41db605d02437ce7e366fecad`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d80347a99e24813d3ccd451ea72e20c8c1c0e0751b656680d2cca845b951f97`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d92c4b26f4bb34e3136c87795d840adc68a29541fa2f622f72a5855eb895cff0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c77a77d8ef49960733b19096dfc0770e4493c1fa3893bbfa74bae2b34914160`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf871bbe7cf8dcb7f3dcd35d3c441997f26e2732688fd864918e45e0ad1cc6d0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d206fa2ff1a882e5bc77ca82e1543cab1e3e31e037a8a6527f3b322b1ead3c31`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96fcca04dc2f2e9c624a8af749b72224c71c8ae7761ad190eeaa3ea8f116769b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54e35a209b7c0cd50359e9b5ef9cd617370ef756297314cf98bec89782b75c0b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bfb8cae469384e685d375ce357ff2baa26fb01e5e945230e5657099f3907631e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5dafe3a41dabbe61f124c7eaf5521f2238d349f8cd862df205447abd32689774`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1fb889090a4c006eb6c659cd46709c5aa84719042123be9ac41652d126c5c6d7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3d8304ebbe61a16c1bfb934ab4b4b51983a558e44a59adf58382b68bb71053e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b28823d58263732eb457d99d2be10ef1fd1d7b2a32b16979b4b25c411c27287`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6c19523d2b1622ac514e6774e19598799eed3dca5b12d653b0ca1935483d10d6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3db6261f290c66c6a95cd5502b39b79285824b64c89d652da51696e611728599`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c8586d125eefb460b4a1907a7ba42994ac7d0fca094274f1ab03920b60b870df`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ea75721ca975871cf84f569f7b76b12704bd6f1b50afca1cfb183f87527320e4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `81d4d8a1a9389d982731a199c715e2ec072f0ca06aa6be057003716517d4ff4d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fa470e53d97f223449ba245f720b6c7ae6c81f015721929c0be73c58205ad550`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `98183ef5c721da133eb319907b4a22b6c2fefc36edca966dda6a92dbf2945f4b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4e4bf09517c132fd29e94a473b084ed3ef223974ea596a11b8a50e0641f3c5a7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f3d1a8692aa32e701e48c2c29218800f773e276bf29ee3ce853b5fd07fbaa78d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f951a266678ae830bc9b1c55c491dfbb94f4d979e37a0e6e2359b7dcc619da0e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a25d6215ff8c17fa441819f939cf5084f1c5bcef9b79fd3c9e3dc13f2321851a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ffd4e9e80493584a1ddb4d76e024b07f6457e28a1f1d2ff17fcde3faa5c5383e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f3ea6d33368f6ccba154e5a8d13b71539b0d2cf7c5b0d5f0f57bdc009cb0ce41`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `97ab25edd611adcbb2d7379cff9e7714ddefb85fc3b079fc03ed5965e2f026ec`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d410bd5c78a90019855eb73ac98b097d5d7a0f6d837b2a03c1e4cfc53dd45dde`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `35d1ac63083fe283b38dc4cb7aac386297cad6a73ee7c41ac396ee1754ec7727`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9a58af5cfdc22f4696f51bf78185e4769a394eaa4e7d1c7da69f172cefcc2a1d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2ee0539150b471440678c289df8ff84bf25f5a4d37ec28dd3a085f9526e72dce`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ba0b3c16c8862d684871ea3c35cd3df99797361e54ad33815045e4ec880e92cc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2e44f653a3155b9cd8192980d91e8ba3a00181837b88a1f47b28c09335b7d5d0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c111a381f86a6f6860cc5179e92384a9ffd23366f15380afd45b0e6b98b3907`.

I independently checked pinned source correspondence and replayed normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `ed951654dcfd48ce84145bf7fba4f8642384fcfda8a1a98630874f9b05512f7d`.

I independently checked the pinned correspondence and replayed the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `ed46ea452122de5ed277268ce9140b8268d3db8c90fcef3b1691b2505af2923f`.

I independently checked the pinned correspondence and reproduced the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `665fb2dc8949d36c482c0e5e64d361c5bef7bb838f97179116a67012507c6941`.

I independently rechecked the pinned correspondence and replayed the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `a6af9882f61c1c9bafe52f9e0fa6b50b1f8a74c2fc1f57f5050785cb83847827`.

I independently rechecked the pinned correspondence and replayed the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `2b52cda5d6c5ce2a16109f7d19b1d81c99b3083f7320e07dc75b249422b4d142`.

I independently rechecked the pinned correspondence and replayed the normalized `math/bits` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `08caf7e391b9678d16d566ab9ecee9f27d9852e085eae917f728bc02848c3c6c`.

I independently checked the pinned correspondence and replayed the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `1912f76f78719e5d4b7bcae104b918c55b1fb581d5c4f56edb88a47d75bf2fdd`.

I independently checked the pinned correspondence and replayed the normalized `math/bits` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `614cf11e25d2e5df3012ade7613f0c404fdcfb3592e66dd8c45f3a24280c16f1`.

I independently rechecked the pinned correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `fa4cde1b20838904ff66fb7173021f42a755b7e06d1e5608b95146502b4293b3`.

I rechecked the pinned correspondence and confirmed the normalized `math/bits` differential and control results on Go 1.27.0, darwin/arm64. The preceding digest was `a5bdb4c7964eb59b9f83776f93d00c317d80ee6b2742465f4035aae5f4b2f819`.

I rechecked pinned source correspondence and independently reproduced the normalized `math/bits` comparison and mutation-control results on Go 1.27.0, darwin/arm64. The preceding evidence digest was `ce0f666e59793cd7f8bc4f68633033de73bdcc9103851a210d910c1435e32f9d`.

After the next coverage batch I independently checked the same pinned source correspondence and reproduced the comparison and mutation-control results with the normalized `math/bits` run on Go 1.27.0, darwin/arm64. The previous digest was `9743691619d5840bbab914146a47b620e763d2d48b7d41e037229586b289b4f5`.

I independently checked the unchanged pinned source correspondence after integrating the batch and reran the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64. The run confirmed that all 65,536 inputs matched per mode and identity violated byte order 65,280 times. The preceding evidence digest was `545d0e8433589e0443934c10665a1d5c2e439c2693f7dc1a5aec8949070cf30b`.

I independently rechecked the pinned source and reran the normalized `math/bits` comparisons and controls on Go 1.27.0, darwin/arm64, after this coverage batch. The comparison results were 65,536 inputs matched per mode. The reviewer controls reproduced the expected results, including identity failed the byte order check on 65,280 words. The preceding evidence digest was `58f89f8d0d7d58d49758c5fdad60d22459524b8343eb530a1332fb9e3fba4514`.

On the next integrated batch, I independently rechecked the same pinned source and reran the normalized `math/bits` comparison and control on Go 1.27.0, darwin/arm64. The results were 65,536 inputs per mode, zero Go control failures and 65,280 identity failures of byte order. The preceding evidence digest was `98a32f90a1ea4de6af347620f89688686f71b0946b5c168ada48940611a86345`.

## Independent revalidation, 2026-11-26

After the next coverage batch, I rechecked the source correspondence and reran the normalized `math/bits` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. All 65,536 inputs matched in both modes. Identity failed the byte equation on 65,280 inputs and passed every round trip. The preceding digest was `6bb0d0030d5a46d09c254a8b44b074d191e8b929daa08eed4b52799b69101b8d`.

The shared evidence fingerprint changed when coverage was extended. I checked the pinned source, theorem and comparison as a reviewer who did not author the model. `make diff TARGET=math/bits` passed on Go 1.27.0, darwin/arm64. I checked both unsigned shifts and the width of the OR against the pinned implementation. The byte equation fixes the output and the second theorem proves involution. All 65,536 words matched the independent endian oracle in both modes. The control found zero Go failures for either property. Identity failed the byte equation on 65,280 inputs while passing all round trips.

The preceding evidence digest was `f91311b78234bc2614a361ddad4c786cd1518ed5db49af4c99ab10923c3cf3fe`.

## Independent review, 2026-11-25

A separate Codex reviewer that did not author the evidence checked Go 1.27.0 and Lean 4.35.0. The reviewer ran `make proof` and `make diff TARGET=math/bits`, including the registered controls and both default lowering and the build with intrinsics disabled in the driver and `math/bits`. Hosted CI execution remains pending.

I compared the pinned Go expression with the Lean shifts and bitwise OR at the same 16-bit width. The kernel checked that the output consists of the original low byte followed by the original high byte, and that applying the model twice recovers the input.

On macOS/arm64, all 65,536 inputs in each mode matched the differential oracle, which writes the input little-endian and reads it big-endian. The control independently checked the byte equation and executed both Go calls for the round trip, with 0 failures for either property. Identity failed the byte equation on 65,280 inputs but passed all round trips. The right-shift-only mutant failed the byte equation on 65,280 inputs and the round trip on 65,535 inputs. Timing is outside the value claim.

## Earlier review evidence

The earlier verdict was FAITHFUL for the value returned on every `uint16` input. The source also documents input-independent execution time, which is outside the scope of the value model.

I checked the implementation in the local go1.27.0 toolchain. The Lean model translates each operation in `x>>8 | x<<8` directly. Its `BitVec 16` type gives the right shift zero fill and discards overflow from the left shift. [Pinned Go source, lines 273–278](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L273-L278)

`reverseBytes16_spec` uniquely determines the output by specifying both bytes. Its proof checks each bit position. The involution proof uses that byte specification twice. Lean 4.35.0 reported only `propext` and `Quot.sound` as dependencies for either theorem. In temporary copies the audit rejected a fresh axiom, a proof using `sorry`, and a proof using `native_decide`.

The migrated Go check writes each input in little-endian order and reads those bytes in big-endian order. On darwin/arm64, pinned Go and the compiled Lean model returned this value for every one of the 65,536 inputs. The independent control used unsigned arithmetic to compute the expected byte swap and exercised the round trip separately. It reproduced the failure counts below.

| Implementation under test | Byte specification failures | Involution failures |
| --- | ---: | ---: |
| go1.27.0 `bits.ReverseBytes16` | 0 | 0 |
| Identity mutant | 65,280 | 0 |
| Right-shift-only mutant (`x >> 8`) | 65,280 | 65,535 |

The identity control shows why involution alone would be insufficient. The byte specification detects every unequal-byte input on that mutant.

The 2026-11-25 review passed the Lean build and proof audit, then ran the migrated comparison and property controls with the commands below. [Go check](../../../../difftest/math/bits/reversebytes16/check.go) · [Reviewer program](controls/ReverseBytes16/main.go)

```sh
make proof
export GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off
go run difftest/math/bits/reversebytes16/check.go
go run coverage/packages/math/bits/controls/ReverseBytes16/main.go
```

With the renamed Go module, I checked that restoring the prior module declaration and driver import reproduced the original evidence digest. Go and Lean agreed on all 65,536 words. The identity control again failed the byte-order specification 65,280 times and passed every round trip.

Earlier evidence digest SHA-256 was `7bfd1db79ade3bcdf0d7db7b6790c9368959d38c26d9cde0cf3ae7f2f435d71f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
