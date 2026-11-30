# Independent review of `net/url.Error.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `e78fa8b646b21157364ad625aa7cee6382b38c2ff654d66146fb81c4b996af87`

The pinned method formats operation, quoted URL and nested formatted error. Lean takes nested formatting as an input, and its quote implementation was checked against Go on raw UTF-8 and invalid bytes.

The current replay passed 3,325 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 5 fixed reviewer fixtures passed against Go and Lean. Dropping Go quoting changed a fixed observation.

Previous fingerprint `324a6a129bb864b6557a03f1d5880c0ec22ecad3c33895351016de5e52427314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb735f31b619698cec37d8f3b6e4910a5a9ae4f4efe9c0e6a3f5493654df9f0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `449e3a0749f61d9a755187c48405ca56857bc13247af4f8574991741e9df7472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da8ef6798b79cbd1178bec89ccb4c20d552781a3f4611b36dfb05bc1c2897366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97f0d4d5f77aaed3f4da49f8c5b0da9d82045a1aedcc47473e38b57d10e429ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53f0c8c0c4ee937dc71d921e3ceeed891116b6b340dc987bdf163e72e341f3a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f14e8aabb236832575a00958bd6ce4d934aefe389ae94dfa64c7dc3c7ca7d408`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `351e07a62deee001fd9ee36d61821f74c0becfb1e2bdc519ff0efeb5fd1fd7d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9927c5b6dfe1fc17b0e1c0677f8a0232b9d78e5d402814e789a78d259b1e8ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a07fb95f3c0b67baa09961f607c19705d89e72a64795604c643852077116d6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dcea7d3b17350ab5f1df47c1172a11f959d6a030d1f12389a1dc607790c0ed0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3d8ed2813c3ce2c85b5c26deb3e4fa5d0aabdd3bb9f8f9b26e9b6f8dfbc96f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e04f64a86f618fe5203d18cbb7cd0cd541948b234fc24f41ff4ad6b80df2a6a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bab96f5bf8916829dd28c2d48d4efa857ca74e0404a99a5da81d96df90ace6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83c7488b8dfaf0d920c33a8bef02a421c6cb310100d8e74d66dfe2f51299e838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4b18c4b4fb2fad6ec054844045454ebfcca7110d1cfbd1cb95b69d8da1831a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29f0f58c8ddbb5c307b685920b3b312d4825ada94cbcbeac1dc11b84e401140a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e6a8091f4241e3d4d06e20845216d106df6755939a826cedb172bddd849c985`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41f20984c0004c51b55c8f5a8d39f330d25770fea080eebc9627d0dd096478eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2d48ccc5fdc79a7ece1eba0e2e72e93fa68c2d74f7cd32289f5864325f9baa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dd0bebe5f5e783f864273b7f37e09d263803d6f0fa623ac2f40e29829b56618`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c89616dbcb2745b14641e73ba978dbf1d667cf31b5b8f0c412c857b36e0c258`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79675b93fb970cf2aa9793357583fa2d67da1374be43fa4dc9b6f3482f1468e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca4a0f1706d7d24e7b3c3f6cef438407edd62a42293528a85cc8892ddb496b29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `681cf273cf093c6bc9b8cb325da510ea191bafb13ee52eebe7ea55d7b91b58d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79c0b86490d7ebb62d19267dd11028458dfd282de8de03728152f301748a4c28`.

I reviewed evidence commit `de25499` against pinned Go 1.27.0 `src/net/url/url.go`. Pinned Go uses raw operation bytes and Go quoting for the URL, then a colon and a space before the nested error formatted with %s. The Lean input supplies that nested rendering. The native replay checks fmt treatment of a nested error callback panic and nil or typed nil values.

The pinned comparison at `go run ./difftest/net/url/error-methods` passed 3,325 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Five independent cases passed with `go run ./difftest/net/url/error-methods/review` and rejected nine altered outcomes across the group. I regenerated the Unicode quote-print intervals using the pinned generator and obtained identical bytes. The underlying pinned strconv.IsPrint and unicode.IsPrint agreed on every code point from 0 through 0x10ffff. The scoped kernel audit passed. Nested error rendering and callback implementation remain supplied model inputs. [Independent control](../../../../difftest/net/url/error-methods/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
