# Independent review of `cmd/compile/internal/rttype.NewCursor`

**Verdict: FAITHFUL**

Evidence SHA-256: `c3b0484ecad4785db0980b645208c93fa8d3a6152417c168ccc732a65ff0bc98`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a68f8f2c58eaa05abfa34b5a7ba446a420817628c54a51041787ae5caafd96b7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4619b7c35216bd5bbea34f41058342c73ead4297e8ca792dca523342b7f61dd9`.

I independently replayed 1,260 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `e3701b65a348b8f836db2e254dcd5496f05b390670e846e7c1d2d1af08cdc8db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `403010d61f7d831e188676decbb2e3d69123ee23731d8359fee0ff13bde295de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28f2e84c6b142fa435dc5dfd512d6c6d467887222f3d261da7a27a11fdd57b04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f44367dcd6048d1fd7c6725b8df519ca944383ac3529313e2ea375ce422af7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d9d8ea8479f273e35ec2958ee2d182cf01d35d78b48972b63c3b8432d059cd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61495608115805f0c09b8d3c7950bee0e7cb46eaab440ed01e97a534e2aebf7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84f418646f5c5b993e311b00364a100c49b5cf25803a0d7e5d743fbac43cf459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8762c8c41f0eef8468d37e26aa27f944d94048dcc271027422e3ce5639650659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e627006c9a2e12902342b28a6df2926568c8515dd6048833362ac6e5984d399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f03bb721beddc9516f7054e95a6a2836d452553c3c45707ce79e7c7fd35b3d66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `906f6448817e387b8ac3ddcbe9c616f143d60413293074e6fa19dc1851e7b9f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f39ac450e37319995477afb436224cda8525aa191b3134d769425c00ed5936b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3bba8332924ab4db1cf68b7edd02578846bb7c1c33b1827f266c870c951f165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23d98e1418164479765ebe26d113e2aedecbb8c8727ac56c1e8b06157f7cfba0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0260336b809b9627610edc2784aed53e4328e41405389f12a49ac43be3f8082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d047a2e02555d1dabc31d0a19a5dbbe146b9f90ab13a50bb77483fb5448ceb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `408b0ff432f897bc87341432daf9606b12fa1ee74205af56f86bb8183e763a51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `106693799c6c34d05379825745917702dacd85adb24570494eec7da48a9cda5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19f163209e9fcee88f0043d0efc37a090f30be70ff9757f3340d17ffe8d8cb13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f04f456f4bf81047b12143200519c988306ca2e51c693a4900e045ef921b9184`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0a79939311898d60d70d5c13f8f6b3b1c0fe84bc0ffc56faa5e1c1c7a94b2f9`.

The constructor preserves the input symbol, signed offset and type, including a nil symbol and two distinct symbols with the same spelling.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/rttype/rttype.go` and replayed `go run ./difftest/cmd/compile/runtime-cursor` on darwin/arm64. Pinned native Go and Lean agreed on 1,260 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor/review` checks four fixed cases and rejects one output mutant per declaration. The scope is resolved metadata for an eight-byte compiler layout and valid field or element selection. The evidence excludes cursor writes and compiler fatal paths.
