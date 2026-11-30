# Independent review of `math/big.Int.SetUint64`

**Verdict: FAITHFUL**

Evidence SHA-256: `e2dd5ab602e246e52eed00c55385ada5ec9ca05353b2e8e5a2bc878c9a61dfea`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d59d89808f04eb464559f8509d0489958c611467994723b231f0540d85cc1bd0`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a13961521563684fa1f9a32114500d1c74ce6f268c0bf64199c6a17d67ed8888`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4651aa09ca2266505e52e6b36950669559b495c38ac378c0b2cda89feac65a1c`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9d1438c38852e8977205ec78d37b74e214ef8248d8191623fac142776e14619d`.

I independently replayed 1,428 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The Lean word-layout replay covered both 32 and 64 bits, and native Go exercised the 64-bit layout. The local models, Go drivers and controls match the reviewed files. Previous digest `989367cb5dc596af5552531fdb509986325a887419572a947b80aec231e2c29d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67335678b9bc84203718d9aa378b06d52ea9cb1ed36e18cd176eb4f956022508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a16ed5cbc387ce7d14fe067de786fa97d77c5cb5b1ead5d3a15ece7a7147ed43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c664820bb99d677cfb547c7e3c6de6b51b9f8c4ec03ae4d3fffc7d2e9b212c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19c67f7123089d0ed395ac7d654ab9f81b941a463097278a035d46e890b11dff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `130a1f52c1b6bfc881e3b356f31f21081029b5d93eca05f38ac842c5b4535960`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `729715039d9dfa65676c9ba6088ad72e6a1f8b1cd37134b3aad4fa0624702976`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15aa56ebdadbfd3deeccdcec4f059fa2c1ec4705da4c3f88415e8a0c813294ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60fb72f07344fdbb76579026f6be766c99493d94bd7ed103e645bf683d57199c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9821f901dbcd2b463f10b6a8d6d501e84a49c7e287e1e8f4d95d0511b60333c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef19ac83f1fb536be4e606f82ba95d731c911d077ec828829225093fb83ba38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `935fc163d6c618a8791f794c5587318e2f7730c5693d53d2603b2aa3416e6f32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `999ff454664c76a60e1aed3eeb5962bf65d1062dd7381d63e4f573dfa02ca74e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c707a6864951e4041812751cfb2f2a2fdfbb38a2327baed78901b41bf7cf66ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d252675f5812ddd8b46c396846072124faddd733b19c35c8c8036ce07729f861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6f0ce9c447c2d43c5d0d141dd5374598b360d857eb7b1b0bac58e950edb4f1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09fde8415fa470d985595ded9ef087542c715cc730d52cf98867132c03df02a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f7103b72e9bf837765001cd68b6c489179bca18edd56e5afaab29f36c8fd0ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9452b1020a98b05c0d250ef5c2337532bdbf42e25016a2220514d528a471b0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f54df228d0f706bc1b8c9c9f01de1feaefe494a6bb4074217dd7e54eac2569e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0b1f4dc024eeee4f841d49e827efba659c3bb5729672e2f7462ede592ee2def`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fbebe6aaa1a24e20e1b3ace56cdd5325de305a5b51b8d8071c96643fff2184f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b9b16c568d34a643e1d1e6b7a798711aeee0776a227e505466ef35ada1092aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12fe66cd5e314c3b84a86a638a8be1b83158007e916d2f50b17cfa78b2fbf458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `554a2c55b044705005eb8bcb33e7e2d8603c35d719d6abe2af72ddf9ed6e6580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a387178c57796fba9522e8c74da12ac7fa4c6ec6ec454f6d00dfc28a83a51e4`.

I reviewed evidence commit `4a6cdff` against Go 1.27.0 `src/math/big/int.go`. Pinned Go stores the full unsigned magnitude, clears the sign, and returns the receiver. The theorem checks two full 32-bit words for MaxUint64. The native control detects preserving a negative receiver's old sign.

I ran `go run ./difftest/math/big/int-words` on darwin/arm64. It passed 1,428 boundaries and 20,000 cases per seed for 17, 2718 and 65537 on each modeled width. Native replay ran at 64 bits. The independent control at `go run ./difftest/math/big/int-words/review` checked five native cases and five Lean cases per width and rejected ten incorrect observations. Magnitudes are normalized. Native 32-bit replay, allocation capacity and timing are outside this review. [Independent control](../../../../difftest/math/big/int-words/review/main.go)
