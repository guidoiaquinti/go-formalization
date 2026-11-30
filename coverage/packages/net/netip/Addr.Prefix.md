# Independent review of `net/netip.Addr.Prefix`

**Verdict: FAITHFUL**

Evidence SHA-256: `c8bd8142b530011b444cf00bf4ead4ee4e607e1e355f0ec44442448e782d3311`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d377c1080a84a1af5e79d442f7e5ad12c8a8fe1a84b411adf044efc0057c338d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db1adefd96365bdd6cc0db6c95996d1f66b8df6c088da2159375b14db9d706ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aee171db3e8873b30de76c4e5332d0e787edbc4f52ac5ba01341d7d0b04d6ada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6671b2bfff7aa9b0844bbf46840ae2b7f2ee98bcae6134034cbbb521e4790ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc52306e153602ce3acaa77f9dc9e03e3e373a674f359b4ee1ce0a04da561ad0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3a80cd5ad446db0732485653a2371427c62d9a830b262235e40e638152d5fa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e4a397a6362736438cc205f81e05925bf2a5e1199a683dcce5c981b0f519e3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43fe0db6e21a4a15a71a8256a3900743eb73322313e7877fd2e4aac5159ff8a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51bf680e56ba5f66cec816d32bd1ecee48c3d9f58c7451da8986fe6a3c1d7332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94325dde179343663dd531abdaf930e6290e9207f9785936c8308c460fbf73d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721b79de3fdbbb88eb8d13e04aec75a90e2c9e516c9a50aa3d42fecbdbc2b4bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed93a75c0282a834ec291d7a7b44fb844ee5b1dc0d115ecc542c7bac660f3a50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8d3ce0a8ab1c5fe177f1fd90e2b9e53d15675d03ce825a460fe2457edc91a05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1735b34134d067e365436285a717f6f9306eca01a8f9a38f52fa89d62d976ba0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04f5ae7077b7a295f384aa9307e68ec5dcf44a5c76cda55e8d45058ea3651d5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f31642860386736a2238512a8b4e8109c3eff1e250e314cf33fa6376a85057a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d41a0a196dbf9de39e2a390fb9126a469f4d1d2ae0b7a15c7bdc5154036cbbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adf360c6ca9084a89eff296e0629bfe05f33123cc2d797d3a4a4bfddccdb41f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b6878510c699632cdc8a0276bb7b784eb826215582cbffbde2e4953d24428e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90919c3012c9778f2a2478da75ef3d5533813257501ffad3be245c923a8c7ae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b094250de6e2933edfb35406e156a3871045409e6ef62fc907c0eaac8277fcb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78f85bb77c3b78d4a8d1a7ddafe17537959bdd7da1354b64b696fd7fa73d7aaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e13f642b475568b6311590a79ec9de429a754b9c589d2933144bac01e566e88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ee6ad41dbda015e2934390db73dadd6f8d318d0ddaedb01a6d665c4da3f16dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15859a1f0ae7234608e6a859368f712443ac02cde4689e5f46b493cc1d18c452`.

I traced the pinned Go 1.27.0 method, Lean model and private overlay. The pinned method rejects negative lengths first, checks the family limit, and clears lower address bits. The prefix result loses an IPv6 zone.

I ran `go run ./difftest/net/netip/prefix-ops/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. Four mutation witnesses distinguish omitting the unmasked comparison tiebreak, conflating mapped IPv6 with IPv4, equating invalid with the zero Prefix, and accepting zoned candidates. The author replay matched 6,480 boundaries and 60,000 samples at seeds 17, 2718 and 65537, with a per-bit native oracle. [Reviewer control](../../../../difftest/net/netip/prefix-ops/review/main.go)

The modeled states are reachable address and Prefix values and sequential calls.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source rejects negative bits before inspecting the family, then masks using the family-adjusted width. The literal control includes a negative request on the invalid address and an oversize IPv4 request. The differential replay agreed on 6,480 fixed geometry and boundary rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `8711482787ed95b5b0c6aedefc817b582861c59c63e4ba756ed20898aebe0454`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
