# Independent review of `unicode/utf8.FullRune`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `12ca6292754339f5d7251fad256fee0ba102f7c122ea4013eb99645709c6637c`


## Current independent replay

Go 1.27.0 on darwin/arm64 agreed on 66,296 boundary inputs and 60,000 samples, using 20,000 samples each from seeds 17, 2718, and 65537. I checked the lead-byte table against the model, including the narrower second-byte ranges for E0, ED, F0, and F4. The empty theorem and the false-result biconditional account for every outcome of the prefix check. All 18 controls passed. Length-only checking failed six fixtures, generic continuation ranges failed four, and ignoring the third byte failed two.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/unicode/utf8/full-rune
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/unicode/utf8/controls/FullRune
```

[Comparison](../../../../difftest/unicode/utf8/full-rune/check.go) · [Reviewer control](controls/FullRune/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/FullRune.lean) · [Comparison](../../../../difftest/unicode/utf8/full-rune/check.go)

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b1220a1d2ab4b9d84673924f7a64e6feb7987209a5c5a6cd1aa83a9f5c935e71`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c1d68faafdb443f1c45256049c4bb176d52e316225571f0dd174eeaaecac96f4`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `732900f844beb124440be4975389c955a4dbc769ab6fdf2a8f6c250df8ff0542`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `ae5016207165ca0b057d72f72e0029cd936769a123da7018c7e6622d23d12ae1`.

## Independent review, 2026-11-28

Go checks nominal lead width before asking whether known continuations disqualify a short prefix. Lean's lead ranges include the E0, ED, F0 and F4 special bounds and the theorem identifies incomplete potentially legal prefixes. Controls reject length-only (6 of 18), generic continuation bounds (4 of 18), and ignoring the third byte (2 of 18).

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 66,296 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `ba7f6fe78dc4108f96f573be02fd7f5b932723125c9395f1dac2d2186c647d25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fe7364caecb92bebf01f80504b2c93cefb1cf9f40d3afddcc1763e330364254`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f26a228a0bc45f4f40b5b5272a6ab20461aeeea3a99c88e743222cc806177e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab4fbb00b5ed2d47d650b19e91d28d426fe6845f90ab79a8bd02ac437e3a353d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3dbfde2905b777d9f49126b92dea5e1a3b78099cc22ba2ab2eefaf0671f9fe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5d6f6a0c6f1d30df57bfc026c750d2eea7d696df7af15623d0c1e7ddaa5e46a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74b8ca0a34dbe66ed36475513a553c80138b911ecc99f31a4c631b569f991e93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a8e6935cffcb23f1e5214760725de8ff5a3842503eb2dd0a14701968b45664a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1728f15be211526998e5df8ef66b44cb04b6191fb65b0594b82825b212ab1c11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d5d904c0eb79c05fc4ff03cbae07193daaedc4b8abed7498200cf29be5070b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a510fd53199ca8a5e4d5476a0e80d71f3a0b78b47aa6154dff2cbe43c6d809a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd0499a49b0fa231ac2131c138c16108615cc63521e5f14dca6593f38c232d45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1064bc46d96fc4cc7facb04a899cad458be8b78879246368e4dedccb3315e78f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0292e6324ba872dd860b5ca0885dfe4705f20f99dc105c5f8188aa924a69f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd61aa621913c461e2fd7d6a02eb7921b2f034c262a60b7c07c53e7695d2d24a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce06acb67de8ecf0ecc330e996a6fd83758b351d0ca9db51f26defd703243a32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3809c819cf6bf3dcf9f351675fe405bdbcb5efff0f28650c6a02de3539759774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b30323bb0406a15803584ff760e2c6deee51dc738d5d6fbab616cda954ab85b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f009321543d8114663bbbfacc48529883255ef6604cb9d4de3165e12ff25136`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a99974286939256faa6ba374a2b9f3bef164a6a8fe05dce6636fa9153c1b94a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fab0c0879972ced6d0579da3fc304df9e92141e63d6ac7cae43f4246b0f66318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e20bad73246bee644203460ce7c4c59e63ba570bd0365ad30260409ed8ee2ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc6117ce8758de2171afc1a2011af52337c19cab5841faa3b86d0f1a542d59a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6023a0c8cdb486e0f2c2648d2a927c23e6f1dc224ae6b57d2a0a722bddfc4105`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dad31fd7a812f4307abdc6308aa016914b2b94b9988d4abbec95b290ddd8ae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a82fc7c3b8140b1c69539dbe346fc1a17795f1726ef2c4b0a677817c8d01fc42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa25a0fc001b57b6d390983a9a1d3cbc317ac6e8bca8dbf3492853cac4f19ef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c054148c6a0aa901c2396a91faec8fd961b68dca9162de1ee49f1639efcee7cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c88ef468d74f24c7146889422dc99e82c0c2302e8b64b49c05910bb92782827e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `166a9ff87979c4591a85de25ba0e073b4666a87561ff471fbbbb42936e485f77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f8814aac0f543fa85972b836dd855c75ce2b71b2b85b0597ec81ab12573020d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25ad70f51dafb035d6c591e456b3f177eaf07167691d0db44c1ab04b3be80b0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a38ea4d9b51513ecfdde36197f0979d67635ef54cd000bcb6b4944f02a8acd4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `344ec0b5d1222a1691debaa4277f80956a97c93c4cfdaedb5b0837a45398b5d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `964db9bdbb8706020c4fe53b78de09241c22d21cdc6d28f9d4cb159ebb8f0ce4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a1d10d83c7eda282fc137298f90ea872520ffdfcf0b29225ebe794545751bfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c81f6b2cc1504573016870a9790073d265aaa09a6f4e975811d489c1be15059`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `880a3571521daf9fca33363002c014a6f79a14be8948f8189ce0efd7fa653ce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da15a8ea3636005018426635a279b278daaf1b6de5dc242a13c6d23b7c4dfcdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fafe21991d06f94b211f2ffe1d3d58fdec4c84d8402bb06338e476e2a7744527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d226a698638ea5c2b467ded880df56dc91f5c9d8c86491dfad5bd623b330e2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cea85af7399109eb1451567c45297f190e3658b64237538deef75ab921af77a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a91684365e2aa958692f4581814d2d70ec7f91e367f51a1c702021940703f360`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f77e1aec7700daf30389ab967bfcafc78babac4ae527e9e9d84205679d7cfa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4952472ff0520631ff46f03e0518ee26f6569696cc67c6a38f136f90902d6646`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84ce5105ab7dfc2960751f62d30f892facbbd1bd343cc197fe92d2ade47689d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71ed0fa59a140a6d083aa9914a6453d951c5f83d6aeb527374196073a6de27e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c0747e2d6e9a6d604999503276ac89ff2207d776b14469a91308349694c81c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9641faff78c00cd44637435a0e170f7e8d78e0d0e61bcdd5dc35e44a6966963b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03eaedbf6549030f58f68ec5b9987a091b033a42a31a6bc988283b747fac2e32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bbb60aad8fffe96a707ecbd074b207e7f4a0db6cd62d7425cd1a7e2697baad7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3033c13ebfe39c1f28c5dbffa4b9c1af2cfebb36d07b7d63b7b2477a663fb016`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5cc06807556ec1b335baac84fa3af648380813ade96d2206cd32d5e521c8fc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b37cb0881ed1b95b2b5135e32ae9ad41e7d03380ac70debfdad625b3e061650e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12882f72909b6e6a893d1dd229dbcd9736b23b5776a3f951be3945407f462f30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b66bf1ebba33398cd7edd36867e3e028f593a587ec41654b116c4f589afe23e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8649f1295be22cead41f6fe464a19a62f5595ab4e3d58986f6c5673ab79c4716`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db3b21c36b3e62c4569bccb4448bc2980b5c21b5be074bc40be097ce53088d9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e4d2d3df2d995bd7edcbea1d8b576951cc08b406dfb2fc56485e15157c9451a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8def82a774ee1580a785d2c8265d472d772fe02a8c425d969d1270d60609a012`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `018236538c4a261bf1be3e4676fab03c2f23740c2c828170bacbc5fc874533ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96ac1cc7c64550d9051959775b3e2e1e70f14cd34443da9a13c7d6ffbf7ed70e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dce55dfaf2e76d9b57faf47b2faf9bb4847523c19b241176ad86fb086670439`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2682cc7f2ce0444743b4bb77c53a98cba82597f1d82c44c1d2eecd20be6909a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aad7261d7f9cc831f5edaa060aced0bb06832e4e982e3ff6f223753c99e30e45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a79b46cefc8b2a267553ca68d85f64f550a55ae3d9143788ad7c711edcafb63c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17554bc604db2df0c44c530da464c749abd7d8dfe2616dd1c5b653e8eaaa9e2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `048f4a7ff9db6b34037dc0e5b30709a91a42ee36c74b2af53a0d009fd5d63f5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88b2cd52382222c833aa345c72f257d916760fbe0dbf4a7c2129b771c830e7a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99c838c1086e258ce8242ae9b656aa166b7f2f522a5fce7c52f985d8c9592ad6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `057833e0420580c0a6f08eee06b209bbc1910df98b147fc48c2bdf1f2b9c124a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e7ad1c23eeb3afc77625e5257f7b0633377dae7e9ac94736170959dbfc51f45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9de5ee900e9e577df568f40ee81d5a3381caadea37e80a893f8a8ac1a2b424ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `854d0e98d6d713eb6ef208dad7606180bfa5eeba66b389dd9e7c77fda28d2127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `789f26803846c545ba780ab546ab28e6248ea035023f892efb3d40d3eaa88759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a7566d9b975caca2938b1c571a046d68b863ede6c97ad7d9ba11ff3a7c38484`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1259e6831ee70641eff6393008e9506be6090ee89affc5d554f6816361c9c617`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc0f8dcf738bd2e334d1a3c150eb7fb6ea7856008b6ac49c533d0d54a79641a4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3e5a9f1700dada100b4b62464b634fb9be733094e71a3bb062ef48cf2511ec9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4bbf3b31198a27f788ed22b21d01c4937b711cc8dad1badf49d8c0cef47b8869`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b769d8a22923fbecdb755ab3439bb277f2409c669787edc498de85bc79cf5a36`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f36dc58799e8a09b29245fbecffbec82295765af22781a851d814f38750a963a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5429d64febaa560fdb62bc6d9a64a2798a99fd87ff8235f3673215a1ffb030e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4e9ec3c578ec78b6e63e97d6e9a49d6910d3910dbee06c69882d85cacb695a2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b6ef29c7643b46cbd8b0e04839da3b4558f1cced0de30e80c59c3104fe82ae4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bba75ef835f4a26dcc19ad33a49bafd1ef1a7f39be841d2c62d7d55db78aec7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc30292b302d42357fbe47474595e14d104d722fb40de61dae3c936ad6023cdb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48a28011e9aa6f7f4c7a11a54baa612f57d4f3cbfe9612ae98dd65da2f2f4fd4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48a398c9a46504445a7662d09f3cdf1652ebda06691ece1ecacc7e3b0f14167a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50d6f930fe74e5cfa92a74c70ea0d7967f3c7bb68ff7151641e7fa0a4514ed2e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1dd6579b9b15bca19b21b722111830bcc1e628a5a4027421962981977c611566`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36270217b0be4defd5b4b6cbe6b2d93c21189d7a2a80f1ce97fe91353f6dea29`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c0ba89b703bfa7023c208a4f73434b6cf31e9235fe0e9bc038eeb63ece21b0d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79567730e9dc20a60a7f9f64ad48f8b354d6797033ec66bfeaf33aabb2889ede`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95db94d810c9c05b78d860d332ec58eb86e63f8d82fa4779dcc23bd571e05ab2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a9c8b117183f2f267baf2eb4e0e845932cce1ce43be8b7d86e959469fcf03fa`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a066912bd8a3a483b293bf128ad925d2f000f58dcd3884bf51d4f4222fe0bed`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81ae3f7781571ae42d7efad690cea61c1e7760e7af675bd8360ae4759cf9cef7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49590f9309921e96bb45cf80e05111ad4bd2368223bb755f3613896f9c401383`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aec92bd220c0c52aa2514d125596d239313ab12c7a2fb82a6b28d24a97564204`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78eca4a5bab48a751e9a36e2e36df7b618e6e665614ed9bb469530211bad6294`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7729cdac23ef72319bc2470ae62b4ec9da4b5b5742acfaa2aa406eff036cac1c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b316b0da67471279e9d8f1767371765092af62c8232e8cc2d91fec9a4be498b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc8c7f156073bcc9022c255a65b1f5106edcd8bbf3046eb8b39d9902156625a3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5239f7e1c48cbfc36e2c0a54ad4dcbd445c5ce762edb5dfe9bcfd8168edb61d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea31eb7b628777149f0a48318aacf3a35b6908dce47b8c9f5b9a182641258ec5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0a5563155726b3647724bcccf4571f1341d552ad21e9dd432ea54c1fd2f6ca0`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5075d5652af2170472551d994e0ecade11301d9500f1a2bc6300224a46c06920`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9231184927886b87aea93708d75b065d4dfe4b6e6dfd089d91f57882aa1bf6b7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9dc4ad686d4a75ac853952c4e2da95666df070925b3b409ff8b36e0ca0edeac3`. The width helper was made public for the string model. The same Go driver domain and oracle moved to a shared helper, and both entry points passed 66,296 boundary inputs and 60,000 samples.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c7259a2dce85cebcc490dced8dffcab3940499f42a5edfe3d5ac33b5562d979`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a430945df36328105093c2319c53947d1f75dd15892e8c6ea2bff5f9001bd857`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2ce6371c531bbcd65c8ee72b78eb81d795a155725fbdda7138cc0083f8c3462`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2556e0f6d0cf4ffcab271e310b0ca6b90aabc1904be02c5eb8b9ec25b0818800`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1b5fc3ceb0cc51d89a9606b51033857010706e3a7446a0e5c9fff1e1398aeb7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4ada3aa2d00b8359b399e6ed7dc898fce5d0c2c8842c9ef933783ea870dc7a2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed75fee2b7a32d4d1b5fc3ebe9526efee4ae2f9a91475c8b2cd8b1a5f5288c17`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64fec868bb521a064b01494aaac668eb3c1cf3bf62240f78a6039d235047fc9d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70847173f6bc52f595d2837e99d2bbed795f899dc23bbc2be9d45c984318d01d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `854352d3335f7366ab56f6a07864e0969c138484e589c0106f1b83537496c7e9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f504eedef9ad22994d0a71d37470b8f81bebf094c81188acb1b2ccfcebd28f1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94bdc8a22ab03fd17b55b202b954dcb4f9907aa3cd6087f4f7572466d25489cc`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `22dffec444018d2cf699ecf505a5e5ca0b895d6a4f5bf57f2e72d16297600fda`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c7bb6fbc610224567b9c4c644b1bc34e2324dccc08347d536c6ccdf2a6c8605`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3431fa5d6319f57ef0d789b0d42f6d35030260400b6bea630cb091f460b45fa`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `349adb33ee6675a3b4582dfba324f6e16a8065f2f5f862253b699011d811da10`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81b9a79910bc7071b5ca6ac29d4404f1cd53254ae326a824a3130fbdfbb1ae78`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80b5ce7d63b82ecd04578ba0a325ad6f284785adb7bf8a3fe442edbd38b11d79`.

The Lean model follows Go’s empty-input check, lead-byte width, and continuation checks on short inputs. Its width and second-byte ranges agree with the pinned tables, including the restrictions for leads E0, ED, F0, and F4. The theorems characterize exactly when the result is false. For a nonempty slice this requires a short input and every supplied continuation byte to fall in its permitted range. The bridge restricts the input to bytes. Slice storage and capacity are outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L48-L127) · [Lean model](../../../../lean/GoLean/Unicode/Utf8/FullRune.lean)

The differential oracle computes the interval of scalar values compatible with the known payload bits and tests whether it intersects the legal Unicode scalar intervals for the candidate width. Go 1.27.0 and Lean agreed on all 66,296 boundary cases and 60,000 sampled inputs on darwin/arm64. Boundary coverage includes every one- and two-byte input, both empty slice forms, and 502 longer cases. Seeds 17, 2718, and 65537 supplied 20,000 samples each. [Differential comparison](../../../../difftest/unicode/utf8/full-rune/check.go)

Go passed all 18 independent fixtures. A mutant checking only the nominal length failed six fixtures. Using the generic continuation range for every lead failed four. Skipping the third continuation check failed two. For example, F0 90 7F is already recognizable as a one-byte error and counts as full, while F0 90 BF is still short. [Reviewer control](controls/FullRune/main.go)

```sh
make verify TARGET=unicode/utf8
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/unicode/utf8/controls/FullRune/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `26869079fa6846dce907625d82e9ad6329c7f9f46953d5d39754743e03d694b5`.
