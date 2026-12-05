# Independent review of `image/color.alphaModel`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The native controls distinguish the applicable word extraction or weighted rounding, and the same-type fast paths preserve their typed values.

Evidence SHA-256: `57f2fcad0da06394b927765ec06b3bd601cf6432a2b65623ee3cbcb0e32af42a`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `5c77ae411240fc3c94c5a7643f2347498a62388d0994c3eb40d50bf337e816ef`.


## Current independent review

The source preserves Alpha values and takes bits 8 through 15 of other callback alpha words. The theorem rewrites the shift and mask as division and modulus. With alpha 0x12345678, Go returns 0x56. Taking the low byte failed all four arithmetic controls. The registered theorems also cover the callback count and both panic paths. The differential uses a same-package overlay for the private entry point and checks panic identity for the callback. Runtime panic diagnostics are outside scope.

The comparison passed 1,794 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/image/color/alpha-model/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/image/color/controls/ChannelModels/main.go
```

[Model](../../../../lean/GoLean/Image/Color/AlphaModel.lean) · [Comparison](../../../../difftest/image/color/alpha-model/check.go) · [Reviewer control](controls/ChannelModels/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked second-byte extraction and same-type preservation.

[Model](../../../../lean/GoLean/Image/Color/AlphaModel.lean) · [Comparison](../../../../difftest/image/color/alpha-model/check.go)

Previous evidence digest `85e27fc16dc3ba75da79c63e772d01f6048370e701a9cc3cbb5bd3d47d43066d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `dcedcb246a3171880e87bdf841af540d5deefefd3f46b3d5ba62d99422abbb0b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d9d9a71c54c403798b41fbe7d4065e7f0b71369879f14899bc437b14f09d32a9`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1518e67fe4ebfc6679416a38ec527bd60b8f76c7ea5f14f14e4c743c3d427573`.

## Independent review, 2026-11-28

Go preserves an Alpha input and otherwise reads RGBA once and takes bits 8 through 15 of the alpha word. Lean proves the matching extraction and call count. The comparison uses 1,794 boundaries and 60,000 samples with panic probes. The arithmetic mutant fails all four arithmetic fixtures.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `dec791527e10527d7b6e010e3fb09735300f1ef381073621e913c204fb271b79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d41fe485a8ee737d25affc45c1d40d1873b78be6e20ad339b9f7f27acb4b3991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bec9de469ee2b71ae66c984aedbe4a8c9561686b5dbf6b1478063d060accae46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f17b6c7b60e9d9e1f07fdd91857352de173b751e3065eb06f7c661d63bdeeec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fbba7e85fe166cdbcdcbc0e4413f4197dad9826218b34a11b41988f209809ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89ac9b870e3bc08c3c1a81294a4268e2df22db5b63a2c50fec82973e128b8e84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b8d2bfdf1125241d7c6fa966474971f05bcd485114f4c8d60ef1ba079492223`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05fe3f77d71a62feb2b9658736b120906b991380b6bcd64321810936dfb574ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `865da2e1666333f29c2001db3c15336835edc2e29963fedd8133139e4d47c315`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3d84f630ec6524e419d667dee7d0a9bddeca956da66db9964ff8da96a5324cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4649e2ceebce6c958994621ea62ec5873f1ec336c0f7547b8e075060a31bf6ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a648931363e014f305365c1758ddd98dbb6abd92da632a90812a2712fb5a3f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14af387bfe3cf6cdb71dd9393afa28a42ce810fba9db12bae471c1bde6529e70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df632162d3657d62c9b6f1aa755073d258e6b583112d438d0acd808da4c36937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06991f728a0040f182470224cc3bd6a26bf9eae719859fd01383707003aa6c51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d56c544caa27c1e6cd9843f38afb9b973f1d143d7b80a96326f041bb5e09dcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73eec58a58fac5aa7d4b293592155e6db9e266b73106f7952740e092c3e166d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6139e147233f66c7e8d618603f2d15fb4f4a07e847ad404991511d936edd4cc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28d5dbc4383f6584945277ad6a18ebf50331089167a3bccbdfeb1017ab07acf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69c4aae4acffcbfcf9c9f49ec5dfdb1196018135a0726afc963b6369b47ddea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8efc8ea6b92c3cb232e862532dc420d1171b0ff408889feb20b3ce4d3ab095b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89af37a982ff6e933ba4acd0fea3b88ac41c60eb597796c5b0b037331d7c1f55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1710672d2a6c4df85b26f763e1f1c7b779f4326d7f0271ad5b72cf9a96d08e96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9671a5b69b406d4ed733a9c82bc47f885c29ca9e3d9f19eebaadbae2211542c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98d15e18c1342006643a570448e8b48bbf092f872c7eea280f89331f8c7f00e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb08ce08d378650f356277ab5a8732ecffb86d4b1e778dd3d608a31e84fdde6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ba4f88bcd5e0c0013d5794b001cbeca229a4c683cc2ca9ba68ceafec3c54ae2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e840c1a499c87907601532f8c8234e071a12ef3619d97fbe08fe3af39a5481e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `862aeaff418ecad57f9fa92cf830906d0149451e6d5d5f198a64e571f330d0ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a291eaf5ed6f2b134efee716d29cc95467bc3cffc864d2e9b84ce143f18c1bfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `366877ce0b545853cf8f2d35d54b52bb6d98440622643cc46577ee1cf996a8d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b16400dbf504d4d45549aa69155375c3f91faffd4fb4b8b88fb725e750b8e6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67faf2a86db3493f6d1a46c1de49427b081fee10e7c43e9a12618dcb2b5e2ba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `458784babdce9c62fb66c7fe8025403a4701817d19bc9cff9f7f7c1a18668afc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecb328b01b78bba7ceb169bc1ebb5a88195512b5dbaae97b4ff629ec2f4d4303`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaf774314f0b7686bcb78f19353514e7ca2092653126c92c1b929dee11a6caca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6c87970b13f355de05459a6476ee223638cc143c355ee381083bb538d29716e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e47acc18ba8c455df791cbbd735228668de57c63c2d16ba83c2ae37df64879e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16b9befdab33608096f2849fbb4e1ed6ee8a43f963db541df8bf49f318b57d74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02fb520ad29b34881ff7babc0097ba69773321810245d967132f1c3549638668`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6a37278a6dc5242034fefa12cfd2c57bc9bb524fc9ec09b34cf7291f67332d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdaa2d2a152a222139d7a91e971cd3725f1084b4afb8596f56e4e87a7b10ee00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adbcef7d3b4d161c91b9fa2c0f4adae40a71e5383163aab3a219baf0dcfb7b9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9ec8cc60f7c40e59bb23720676515eff07785cff47928c30445af8207c89bf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08749d4eff78a6732ceef1ec726e37b4755a0e914ed6b3cf6f34d91f9e9ec76c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc46ef6378fc97513b9324fb727f3c57081b9e995222f495a874e8117c6aada1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1d9beb0b06639c25adb3e7eb94400dd45397a4a75b508e9c3abc67a784d8d5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e99049a1651d40225bce6e4ce72cdcdd747d38107e178327584d65a778ed4778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2314d81165ed4e2bb47b60feaae4ed29e262292e5d17d999a277add0b0afc95c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5d287cc8a103d1f081cd0893043ea3101d0df9146b6e0a3b07ac010c879bd11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80b9804506aed754be1787126a48976bdad2b21033141ae56ad3f2e86d419cbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abf38ac06751017e6981b044570d27f955a46ef3c21dc35043b0bfdba105f35d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3d13dfe5a91dd38b1f400ce73c341f292dde25937f6150fb08e5c353eedd820`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64b6a2e4e7ef486f8fab9a58f8526a6a9659fa893ebf90ee9e1731631aaf7474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c4f475bd2cf6f854f80726ed90d066476d96f728f650cab27b718b394cd166b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08a2517cfe3d2e139981c7e4f994957c46eeefe57d12350a40cd072dc59becdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f132f9d14e47d5c51a9d98d26c329942803d5078acddc05550b35ff1bcd381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee59a9993f7e479b35cd738e693627ef8d75cc80e3e14060c94448fe24d020d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08fb63203945ff0e4803b0f1fc48b5b67ee58bb3abdf86a668a35f1cf5f6350f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7a1927dd2503bdde8abab62c5f9887850247bb29b94fd8e0f87317a4dede445`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00404f3d9e0dc23f30a60475b05553f74e733d98af4ae88a46c55a21bd2877f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c62df1af2159789862158614e260f777b64c82eedb8244cca6b88217e02ed622`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2c8c1699e1e609c8d5ce90229d06f16caa856b8514ab0462999ab98510e9968`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `644c585e37b0e640e3b0a00e59b68ed6093a003f3be78b03275454fd5995da0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ed3e0722ec0dd6da4481758685d06fa667bc8325ee323402cdc17cb229c2ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73e562911d08cdb4caa45179efec361ae5d2289847a8a5ba1644aa92705dea46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e133259f21ef401a3c92f8aff91e74a68c61eae07378bd31476874bd084b785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fae1c9fa70ec9a0fa99024c620b8df2efc176e4ce6a05f2af6a0a6a8ccc708d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `989e3bc584ca3223573b10e871312020150679c2bcf0fb5f984a3a26e226adc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `856311c440f92af8001ee844c76c75f9879d47855f67531a909ad2517c1e8596`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1ff13547b9785b8a7b882f8de0ef0f929cae506065d27dc91b97df89d41c1c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `659a17232fb43c52146abc96652343b3c3a4841a3ddc9f0e214ae0515b7252e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `089cccec13857d682501d8fb1dafb86e110a10db286da922881f7dd51741233b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `941f051069f82e660811058cdc3f24ba5412b37148c8d5a562eacd4cdd1c11cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8592df6e3ab2598e28569ab6610ef3d1e7695e5537132818f1f82bc1a9581bc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4fc8f2bdf8b6c0f9acc9562babadbb9dc3bddf9d7302c19fdcc02c31736b9c0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f9a8e6c50d2acbd7ae4e07d9a1db81c6c8439fded0be2cdef76d88365cde1f7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a88e20056cf559ace8947a8c47a3e000fd0c96cad0271fa42163b81dc8c1b175`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d3f52c83983418f44572df93d092fca28f5eb9af84069b2e3a33629ae398a90`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbe9759c1878a3054340d98e553af8055e1a76962e9e9dafbdf65efd11a48b3b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c51e5d4aa0b5abc8f7eb511d47a08dd63cb21006321e12cb8e9d1effd79a5440`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3e9c65ad3bf1074ea4952ec2780997de7cc5dfee0eed4603693252c06c4f702`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2751026fee2b06b7b7b82d9a56b2eba9c520e0daab4a2c6debe53392ef1de95f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `024b3ed4f2e5b4b6cc99de2da04c0b710ecd3fe1fea19dcc5ff27a76f36a7844`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fe1540754073dd10f4f779ee8dd294b9c81435b896acd8c57a4ff8cd039dfc4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a581c76e86df16c49f1aa279c0e7e36ecc1f5fb6589f890cf726295336ff7c9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `673d82a56f3f950c7678e11c81288d5e35b26a0aee030044cc83a1d08ca21e10`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8846a00b67a0ac4f0b88dd410cc2338120a6ef8df207c7a9ba486b4449459b25`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5fd8a8b9f1179650dcdcf9d88b504ac860907af94d9970be96dcdb49fac52f0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0245ef2fbf6e5f819076b3d4182fa9c3130a561b7527c2167f8917805a32f90`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39201459257e09727bf8c532b0fa4e7c1366250fc4b099665265b763d5ab80ea`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6f9a2976e680d6777669cde8afe7ad4192b5c74e2662c6988202e165d851382`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6006ada5d9e5804a4a189c200b385d23861d3f41048b4bc961c955515f181084`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28600c978b2d12fc7fcc7ee684e753445c8f77ee244b5331f128adca6f11341d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12090c10a191340000d02707f9642d4ddc542dfc1abc472bfed1849758fb38ac`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad69bc8953f1bb62efcdd9072dbbaddb5f9de8cca9aadac648f67a903359b2c2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4648a802bdb9b40163213f36c72142ea0657deb6999e6c863f49b6398f244f2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df719df94a451702cef8b0acb6abf049560428cc55b3a3d63f55d8286d5cde4f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ed6ffceb81f64047b600994780cde98088619c86016acd83441c698bde24f11`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db768ab3b9b48e8b67f2e11ba81912666d33ec63fdf98b45ed2820d26b626285`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a984271de3dec8d84545745c68b00de33d8cee3f874a1309a96b884e9b3ea461`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5f8f639428229b78d917ba2ffe4d49cbcf19920f24ec1d3603d8187819c4c94`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dadcf6d5dfc5a762aa026db4dceaf31d757c7f594eee236545c7788954d56f3f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `73b6f1cd875ee02b03ad0d6bedb30ecc94fe3a133a8f977d06ae7c4e17ec6e04`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb11831780b5031c4d86ed7bd8177241f25001500436708e393076431a1a1bed`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6581ed943859c3cba753f2eb8cb14756f1e7fc1b0d7a3b726843f8a7f27d9e2f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `189e3852cb1f93bdfe2607cdab5015f88352e004c728c4f31d0cb93ec86ef60b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42d023748b986acbd3e02385b809be73f91531b50af880c9b796da0fe0706cff`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2ba43b111025cbff49f171004f443942d016bef490a30dd891400f4db2cf916`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce9c7169f4b2c57c40016c9c5c6cad12d738f30f8aca877be14845413336591c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c17663bb280b782dc17397ee9e2dd353283cc43aa3c9da66b186c537b2d5657`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `663e1beb06438d80881ced07b4d68c12ef40ab8bbece655af6c9df6ee91b41f7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6169d44654f99245d487dae5e667ee72453c3837d0063758ff21a76ba01705be`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7aaf477af3be58ef859462aac88c625e1b97e6542306894d6223715ffcc3e1aa`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30f552a8b5b8876bcd6489e4c416284a5b587fd7b9f3e16ec31f8ce119634093`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b215265b925a676e112e939e735364a71bde38cc22867e8d0ea651f4800fb0b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6492267a10538cc6d55f8f3d87cee9be5551607738ad0a1b7e317a09e9b9b3f5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a215c3f0877cbd3dc9dbb2c024e98af4767ad0b0e2f7e51afcc3a13f7f45981a`.

The fast path returns the existing Alpha value. Otherwise Go obtains the alpha word from one RGBA call, shifts it right by eight and narrows to a byte. Lean proves the exact digit a / 256 % 256 for every word, independent of the RGB fields. The Lean panic model distinguishes a callback panic after one call from a nil interface before any call. The Go fixture checks the original callback panic pointer and checks that the nil-interface failure is a runtime.Error. Diagnostic wording is outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L228-L234)

The 1,794 boundary rows cover all 256 Alpha values, six callback placements for each target alpha byte, and the callback-panic and nil-interface cases. The direct same-package Go comparison and Lean agreed on all boundary rows and 60,000 samples using seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. Run `go run difftest/image/color/alpha-model/check.go` after building the registered Lean driver.

The shared control calls the corresponding public Model variable, which wraps the private function. Each model passed seven fixtures, including distinct pointer panic identity and the nil-interface runtime error. Reading the low byte instead of bits 8–15 failed all four callback-return fixtures. For the word 0x12345678, the result is 0x56. Run `go run coverage/packages/image/color/controls/ChannelModels/main.go`. [Reviewer control](controls/ChannelModels/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `ca6929141061facdef34d06ccbb2ea04d01bf09c4dabc210d1344d49c8941f69`.
