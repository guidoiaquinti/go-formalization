# Independent review of `math/big.Int.SetInt64`

**Verdict: FAITHFUL**

Evidence SHA-256: `3311bbe442180da428f24f49691a8bd0bbb26a95a1acef1939c739e9709df3cc`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a04c85e9daa18a66f5a8d313249f0d53129808899dd79b64ecb60afe37113d2d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `314fe47926b17ee5ab704518028e3061f898b49a6294f9577d3f58198691fcfb`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b8b2fddfd7932579e8b64172dc56a0614c8c922f65d03072a241963c2091b31e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cf37b1f8ea15618e8e495fe50fa8fdfc46eb7f4b4839211141ae51379b7b3d58`.

I independently replayed 1,428 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The Lean word-layout replay covered both 32 and 64 bits, and native Go exercised the 64-bit layout. The local models, Go drivers and controls match the reviewed files. Previous digest `c5baaf86250ab68900e409a777062cea73ce5c58d8b866f7cf6733f7f000c27f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43093c11b0ab56bd2d87e071e6d0fa7253952758d66ca052e680ad5824805548`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbc00009ba7c8f764f8aca2ffb3a3d1f8359df26b7f6c38434b35456b120e3c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `629e3c66813fb6448cb53676100b7b883915007e7dc10947fe3009f896b5c05d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b461d37328b64b426b46f8ea87155b389ce7aadaef229f36e72fd70a5fb88d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27c50696e05d9e6976d3131b3dfda1db2faee9b1a46314aae59d92e2e57c4e4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6765a26f73f0895def4fd14d4a224e8c63a08df100526a78ea25d8c7d1ca0b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67ad61092b663cecb7a959ac6f90fe3629c37b1fd6df504c19a435da5ab97571`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bb9a477805b888008968cb8af037f6a1596724d9305e656996a8f4739b61330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3741d16067d66e38a573829209bef0077fabdd299fcfae4b9af1fc33d2cc0646`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eccbcea8125fa48eca3177e58a9c106fe3280fc1da84309a17af92a95049b35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf996217e98ceb74d65996ca31531177066ec104cfbfde54e717a2b0c29ab406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9487f046aacdd5ba0b273f564a701e58452e0cd40ee9111b774a753db9429c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5403e837262db98b9a1f656f2159d0de74ff7667f27400e633b0ff02987e9968`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecb8c098992f4a597bc51e638a84878dc4bb6842a8af174eb3db456d27ec3266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `979f88f1af32a88bc0d62cb643cff79c87a51010bc1badaa17243035540a9143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cab0ec76f71d56d9fdc614548c92ceb221ef21362b4617c7d54e12e552a61c9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe81d83d11d615340ff1c74bfafd4fa7e16edb7340f4b25d4dcdfbfd83156ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00a7358392a0a97783a8ad04614b6ee9d639efd07b9f6b3c92619c9e64b6bc35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60320a809a5ef39a15c575183b7b3a8191044e6c68995278ce8abf278ada12fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `616e1f75ff212e3e1707ff11907f1e0a27c95a863a66fe81f0b1df83a5493ef9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1b6b50364fe97eff697b40e22c640cf7ca6d9bfd551320ebd262e9563b4d762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eb539e01b8f1bfc4b595fec8745ea27be2b63098f47c8cd438aad80dc4c1009`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74596e72fa2ac7c0db6420f58320dcc2abfcb3679aee97378249ad11da77de99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fce2fc4136d8c6df84e950b12f2edf0c980d122d3be4a20becf54fd4ccd7a55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7145248aed2390d90b83c75615b758bdec0fed9d25010f095b1032fd393603`.

I reviewed evidence commit `4a6cdff` against Go 1.27.0 `src/math/big/int.go`. Pinned Go stores the normalized magnitude and replaces the sign, returning the receiver. The 32-bit minimum theorem checks the zero low word and high sign-bit magnitude. The native fixture starts from a negative receiver and verifies that setting zero clears that sign. Storage reuse remains outside the model.

I ran `go run ./difftest/math/big/int-words` on darwin/arm64. It passed 1,428 boundaries and 20,000 cases per seed for 17, 2718 and 65537 on each modeled width. Native replay ran at 64 bits. The independent control at `go run ./difftest/math/big/int-words/review` checked five native cases and five Lean cases per width and rejected ten incorrect observations. Magnitudes are normalized. Native 32-bit replay, allocation capacity and timing are outside this review. [Independent control](../../../../difftest/math/big/int-words/review/main.go)
