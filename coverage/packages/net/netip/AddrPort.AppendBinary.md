# Independent review of `net/netip.AddrPort.AppendBinary`

**Verdict: FAITHFUL**

Evidence SHA-256: `622826a0d89fba61b28181cbe61e1f6263b06cfc9465418e1f969ebdba051bca`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0933e697055480a97cf3a523fb97669fe9f53801fa366093477a892bc2dc789b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a5e4ba57356a14614b635240e593c397e0ecdcdbd5fc77fc80fe24a355e416e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51a762aeb40da5b5e6d29e5aa8ca12816a83df752f5b8e82ecbf335db521cd48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a46c10e708c676803945570d2aec6e86207c73ca75f56a42f4a4e2e8525e1fc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74afed91c177a40cba8f94b611bed21bd20c24c1db5c79aaaab0433d035b9993`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2af10f87b2f637c4297f458acdf977f41c21e70fd7f4a5d9f3126fb5237777d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `433ae82a5cac6216572619d570b7e5fb7a3bfd4c57b01763f609a51c87fb13c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0278fd3bef19cde0e69ee5e0f41d3408013bbaa271457eeb0c843a628e76c38f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fd6e00798c49783bf048db08745450c9f74bffecf591309c9e2652414ccecf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `402a1232d3a9c7a6a90b5f32fb367dd53eef3dbc204d13a5ddf9d786c7f6699e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6055ae15a9c25e2fbf1ef16bd5bd52d281f7737c7f221276995cfa989905d5a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2c0774175aeba82b4256047e01439d7d96612a404b06a990bad3fed88987223`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8818c76c028916af12a7c533a617d7880cd12d0710874db97405cf38d403f3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1a8eb5e522aa8e0cfd0ab4c20df0d696b271e064456ba03b9598620c2ea4712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1f6051dcaad09cb4047bb62565df09b8176f44fa91dbc121fea240700a1742e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbccbb5f3d8dc4f7fe501164b320602fffcc29c3022edcfefc5cb73f4320da59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81c45680bb29e3db667711880b134e6affb42570c1e001bf3ae052e7db8daf35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `780d976d9943eb165ef1edf7bbd03d184c201c3b2403e0a581f5a9e2494a5493`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eeb70fc0cc4cbcf556bf5ce334b3a4142c7b57d94ef28b1fda2625b1ab9d46a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `268c9797610c00ab4dbd53c6993dbf586adc197df60766d1c60f9305cb7fb796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b198fd2d5b25bae8546fc80fe47270011b40a2e80b6cb7b88e3c7cc1f8f60390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d365e8f3cd5748b3ec16cdafb73212dd7e8f3addb1a3ebd8a8e4fd38762faaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eae286bf83697d67ff7679d1615f07c4e8f772b85c0f276f2c95e7afca21ec66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f18e5c1cc44e0a43c9654cb09a522d8dfdd0ae401b4badac4085ac14153b69e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fed161479c9af1c261f3998a559e48eec80201386250d448c15bade655285353`.

I checked evidence commit `b9ade71` against Go 1.27.0 `net/netip/netip.go`. Each source append is a separate write stage. A prefix plus eight spare bytes receives the IPv6 high word before the low-word append detaches. A four-byte IPv4 append can fill old capacity before the port or prefix tail detaches. The literal old-backing observations reject preallocating all output before the first source write.

I ran `go run ./difftest/net/netip/binary-codec` on darwin/arm64 and reproduced 2,502 boundaries and 20,000 cases each for seeds 17, 2718, and 65537 against pinned native Go, the native oracle, and compiled Lean. Three independent literal rows also passed each declaration with `go run ./difftest/net/netip/binary-codec/review`. They distinguish staged append writes, size and exact wire bytes, little-endian tails, zone ownership, invalid prefix widths, and atomic decode failures. The scope covers reachable address states, nonnil decode receivers, valid append geometry, and disjoint source and destination. Exact growth capacity and resource-dependent allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/binary-codec/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source appends the address first and then a little-endian port. The literal control checks both the final port bytes and the address bytes retained in original storage when the tail detaches. The differential replay agreed on 2,502 fixed cases and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `f839694e9f073fab20edfb67fec1d6502be4d8de522c992cd21ed04b3b185487`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
