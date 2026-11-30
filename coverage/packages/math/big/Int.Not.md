# Independent review of `math/big.Int.Not`

**Verdict: FAITHFUL**

For nonnegative Go inputs the result is negative with magnitude incremented by one. For negative inputs it is the magnitude minus one. The involution theorem and native round-trip controls check the two branches.

The scope covers normalized nonnil signed magnitudes and feasible shifts and bit indices. The Lean model abstracts raw limbs and allocation behavior. Native verification checks receiver identity and separate operand preservation for successful writes, including aliased receiver profiles. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,584 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed across three native receiver profiles, alongside direct native checks of the applicable algebraic laws.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-bitwise/review
```

Evidence SHA-256: `4b30b69e2289bc118b0f86c328a768e03787526a58a7d5e76b79bd8a165624f4`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5610277c4cae7a66add43b03f304c16ed837fc0da5b228cf4eeb389dd3c62078`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8fba21cb87f1aa603fff42d09d33add820fea1d7051f031728f5234c3ab02032`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aa200d33d40232311614ccc659ad79d196146848a6cc3ebf07dcc66df9009291`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7a2650e1832e712dabc46cc01c28fc431a173efc85919991d96d3b261bcdf25f`.

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `4a045635d2b92b291ad3061aae2995f55091aef34a86dcaed2498216ba2496a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8855c04f455f8281d5286c9cffaf9dc8471db4f9b877b646d1f7a9ffacef9b3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd42ebd49eaf52de7a4c4fe22a6d8d1e98ad245634107d121b1d8699c26f3d6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9912ee73b1aa3897c7199f6eb9f30ae95a65b76cb5c0f9af853e1edf506052d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68acbe3fe4aacae19a94d0c2cb3df83f749de5d8c629bda05169c22002d80e1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8452be369044abac45adf6f93830bcc4b06d7dd37b42bbdfc9135cf345bc12f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `780691809695d04ae1756604a9dcf20504e28334e22cf1d8f1426e15bf7773f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64d7bc1303afd8d467b91ee66afdbdeb59d7a2ba32136ea32b94ec2675a03aef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6b95a89f7a8ee667284fc634af5dc557c3710ec9eede0a81313a27d3b45bf40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `830c6be83d86fda36cc36db66bfb261d98c7e052ac6a9b9a7d22d33ed024a98f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a6af21811615dda22eeac3f9457429a5648d1282fb8c06f0d73070e2ce1578d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbb3fb5d52fb2759c21b96960b9207335b865cafdb73ad159c900dd91e56e46e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `974b08707b9bbd25fcab609e88d286ee9b35e4391a6da902d79796686f3634f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48bdf0bdd5829e2f84adf0761562781ad86be3d7760162474cab4b883b67c12d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2e988c2bbac2db91e76bf7d91bb783e478abeca2233cabaa8ff9d43f519489e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddb2de9f55b1b486eebb8eb923f3eb0e2a87c13cc1e8f78fd71b5e3aba37d288`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d69e60d9962cd293c99803892fd67db1bca7af0fbae04052adc9e3483047e40f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be85474baf5a74771569cca56bb9a3071bf43cae49f34879fb2591691c094911`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a99ab8df269f4a5dbb0a2c4960ccf53a3a9b4cc4679a2b2ad17c8788fc5dff62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15c54ebe63de4209713e802630caab37a7e1465f9f318d990afde5992f224c31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fd71f6bc0bd99af1e78e3b9d528832c648060c8591686d128f68d691ad767aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c6e53aebc1e62acadbeb2bae3e653eee2a8b07ca0977245276094664c628151`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc6870a697a8ac33d496c1bcf335f59cf372a622fa459a386706aa69199428a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffb182b42a80bebf7896b7dd0c0bf4e183bb75de31c28e9ba491df300d354043`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8ff98499956987abb7186d070eca0b59ecfcd44a41aab31523c5237d9726116`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a6af8d2ea5503f8c424f09c3bc69af2305158b51efb86a67501e31b67e2b689`.
