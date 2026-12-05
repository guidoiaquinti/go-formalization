# Independent review of `bytes.Trim`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/Trim.lean) · [Comparison](../../../difftest/bytes/trim/check.go)

Evidence SHA-256: `8019cd64ea3cf839a574fd3484e696f63cdbdf5510464c2859d33823c7602b72`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e70318ec6e13f2019017170d18622a565646f84c80417228468e5dbe2a24f3af`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `10ddae32eb17ca2a1011d1cc902f780e75a64c9002420d4f972f6e8c230d8c2d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `42faf114027af3fbf1d6923d8a1ebff3601a1bbb6a95b39b1a2dba0f1a1c6287`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `25ea4d9a5e696f5267374cfae3a87391d4e67a1a029c7cfceece5c5cf7a52c3c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6eb3e3bf1c6ef1324a9e5a438334d6f6e27472f2c3ffa8ef892058f6bc50d871`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a16faece482e0e91e57fbea1e2a4a65ca5465c2937e4c09a33b5cbdf69e1494f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7649c67a6eb44302e0367435f85d90367e5689ffdb91832fcd4aebb1aac30206`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a7dd4c53fcbd333e610c8176a520d0c2767102c6148bfac990f6a20ea21a3d74`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `9193227b720c1023e7b44eba79c02036181ffcd957a40fa7b601efea4fb51a87`.

I independently replayed 5,317 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The isolated model and check match the integrated files, and the registered control passed its distinguishing fixtures. Previous digest `ab9c88dec05c37120d41ef6b1447496e2a495972112d692ea8190f2c8720d72f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8426cc2280238b038d1241647d579e3d33c4bc67435fa7201c471157f2d34f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e781d25897accdba315e17bf6c5773fe7fc48384b009e29563914dc7022a1cdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e6a4634a9841860897bc7ffcaa4e2eb9c3f02747b121b26d8ede0169db42a5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ca800ddbc152caec3177949aa94dd94589a058c47e645bf9c6872c959ca0bd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93be35f63164e03381a392b47e2ba56cc2dda59e6e2d2c7c5c45e55dc5c5347f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8273b9b723ec737cc3ebef7842e771f019567a1aaab1600c7c3c04bf96fb12f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `291f1145cef3aa1761974e0c1b7bda476b9a37d56cff2cb848f09476c7b8173e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5cb4c92b999d88dccf1a7d9b1d04902df64f01f7f73b7d0d3235ebe2ad6140e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e99b139f6e16372184404a0532600422c47d0433f245b2bf4e9c91504c87ad9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdd77c7ac838592e83b776b3ee383db4cebf17ad246d58e6c127ced9582c8ba3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c06d82b425ca0bf5fb9ad0754f96f726cc28f9f2d1cea4a2dd7c7e600c199824`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a2275574a5c3a55e8d308b0b9a14d8ed1988e22d994e4e042f108ed62452479`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a058cacf1bd62eeedd8c03a2dd5c7ed10a6e6a4e066b56030bd4edc6d02fba3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78f0f53a4162cd52f65221780efd99057a09844a7322eb21fd61223593006b26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3269e691a4e614b294d3427abf88e43b7f798b9b7c52b421f13dcc8b7f6d224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `759a1fab66271c424cc2a50a2cae43236a9b492b5d742b1cc6b90fda5a80e567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3e04a1932ab1fde2d65b2238c964f3434b102c5050d720779550ba12c7d1054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a66fa8f3c9fe431b442d3abf3408ec0f0eecb086f4672ac4edc7a3384b2b07ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4508308dbf5e2eae23ae698c1d4cd36e804932ede219db64a2abfdea4224c6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ae73c5c7e99546b8dd47f4fb7036eaaec00f168afb27bc06f6a138b8350d5be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8561aa94d77a910303a451ffb82f4d179dca61e7d1a23b058b6c6d7e61c628f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cefe4a49b551b51905f1e83a501411470a407d2a11ee06225536a61ac4fc547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d984246ea5fac9b8e36398ac0b4d28c773343904e024bf345da6113f1149e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d8cfab53522bb558c3f7beff1c5db8669f871309d75bd32814eaf603d3d3acb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f89bd28c6789a37f922356590e5d403ea9cc275866c7e87946228c4217d271a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3df4b4d567bce11b3e603b39dede8941c0ed6957830d34168bf84bc7de7cda05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb55c1fe1479b62f75f76abf3834495f4083c90c4c27c8a885d01f5cf7714d0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02270c903ded81b64893a061f014c489a31982b76c23d5c26fdf4c1953150aa1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff75c6afd0f0ae7e126ae6f6fdb1e77e0f5cd54637a53813b1666d66ca67cc54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `126edd1e50bdfef9fe26c2f6f6192c969d0cb9f1d4362015c46570d4792e2e2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b83769c7fefbd9eb83273ea60d98705005a03fd134ba422807fd611a4990da59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0981eb637b0e459bb423250188a2078ced13f567e0d0dc0b476e5621e3bd4de9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74429a154b8fa71b72511c40db9b251404b2f78a0049c5ce047b8082f30b2cc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d89de05ccf32ff2ec7b50cc790e974ed0b04a9b769fa1144a56fbdc43b034204`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ae8c11224ec55170485569f3bd2b692bee6245661d0caa68a656d3153c4da8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54fbf057577142ff3ff97c866582dbd2dfb92883b9996c9ed5be3bac387169eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e2062e0c1e6e35529dce5dd7b059294fda8437f0ea4b36aa9950dbbc182f711`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7433ecd212d32bf4081656450782bae6715fd6ded87662b074427b0923214ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9234b44c45708106b804bba7d1893f4223b214996ecb71db6eaff8347be62aad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c209f283135a8fc57020ef53cd1f324f8e13f4770590fce7a89ac355147151ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `716778bc0398c06ba7316b77eb1b798ae70caca24dada73fbfcaf885e7469694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb36e67e91c5ee38e36724f40e82718d3ea20c7098d88812600def37517934ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `525a0c54160603f3bfa5326db051e42324559574fac4b488a3bd794dac791f43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae7304ff49611672981aa114c9b193f002bdc69b62be2ff93635802267bf1d25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f35230a02e60c3dbc3438624de7ed572899c4795f4e4ec8060a5b7658a986b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a38eeebd98585075100eefaf5dea342d77203722f38d3fd51c9d0ad310d96a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4831744b45e4b8164d5932cb4b13a4bc47d97e57f1385fe770e9eadac996f9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9f39f8a9cbf1dee22cfe2a3c5e84dc87b0431ccbbf60beb537c7efb7ba06a39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a870a0283825aead6e1c42524a4d6ef5e964f1c95e74509e2430dd11fdb576c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14fd591c3cf320fbaebba8c181f4010c092fe332e59009438d5ba51ca89e2659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `214d12333bc8091359d70436314147637a17cb6b01ce22e91249a0972c7b07c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `363b43d582b1c2363780b7e0acc0b8568c7b19ed7c802b0991e0116e4cd9a645`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04f52d5d1f198e0c79230e7142c6573154dedd60b466a0196a82db85e9b52461`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad1ba3d4b65079ecc35ecab715ff1d1223bda37d3ad5117c4c1d246e2245a49b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1523b19566b93bea3f35932ba3a19ededdcf7b2a816b7444c2ab1dde6c39749a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9c31fa55304f1c88e3ac86711fdc4ae9bbe9011c965c1604c45105bb4344570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9d55c56844af64871ca62d2ed7918f838997508f856db1b98095566646dbe68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e17ae356b9a8e0a6d50f265b90615441f158dc6ea277f864246c3bd23f1bfaec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8291206a475a543aae54b650e645b558f11286eac671938434a70de7513bdac4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6752f929ab3a8cfde05e2fa600977cceb436c4723bf4ee12d5a9127fb64d0e20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84f4fd6062c611cf9cd691751c24ba6f5270f8b6b1d8428fbe0dbe3b7f6289f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7babf3577380dda1320f82576b8da7b7b1c5c2107d1ece5f4848c82e1579c065`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1fbb0b8a59a6cc4c947db6ab6ea8b8cc7ab38aabfaefad8aa95819323e86f7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a1d5fe80cbcabb6b854d73fe5c1baf68fcbd8356d1a4ab0d9b82d0dc31e923f`.

The shared strings Lean file gained only the private trimRightUnicode model and its proofs. The previous model and comparison were preserved, and the full suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c13e4989c83875b1946b34b182f27da7cbc9ddd1de96f7945855d226fb23404`.

The shared strings Lean file gained only the private trimLeftUnicode model and its proofs. The previous model and comparison were preserved, and the full suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40cc660876840c4460846107b9848f6cdfffd32e4b8274314504e769c6511d7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cbb87eb13d34833fa204ea35b5ebb2deb3aead7ee8387dd10519b6023c81015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8888b33cd97d4458d9af1befaf4c1137ae1de81d2cfbbe5d9df3586206f4f683`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28a8180ff12b31ab18b4de670154353f35a86a0c12250bd45ccb569dbb1111a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ea41aff33ffb6fc4cee7a539cbc5f9d67fce35350606b0460d699479d96bcbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e58f3be09fb7a6e87f6790562064f8b25bd090c4144f1e634dd33db6e4cf4c8`.

The shared strings Lean module gained only the TrimRight definitions and three theorems. The prior comparison and model were preserved, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91875105dc53b34e0a4c356756dd04201356ef4a6cc14243b9f959324b539cae`.

I checked the pinned Go 1.27.0 source against the model. The empty-input check takes precedence over the empty-cutset branch. The model reuses the equivalent right-then-left singleton ASCII, ASCII-set and Unicode trimming paths. It represents empty results as nil, including when the input was nonnil. A retained result preserves original bytes and has capacity equal to input capacity minus the discarded left byte count. The model computes that byte count with a forward membership scan; the right trim leaves capacity unchanged.

The pinned direct comparison covers 5,317 boundaries and 60,000 samples using seeds 17, 2718 and 65537. A forward rune-membership and byte-position oracle checks nilness, capacity and exact retained bytes, including malformed UTF-8. The registered theorems cover empty-input nilness, the empty-cutset identity and the relation to the reusable byte scanner; capacity for nonempty cutsets is checked by comparison. Backing-storage identity and aliasing remain outside scope.

Eleven independent fixtures passed through native Go and Lean. Returning nonnil empty results fails three fixtures. Clamping capacity to result length fails eight. Trimming individual bytes in the cutset fails three fixtures involving malformed UTF-8 and valid U+FFFD.

Run the control from the repository root with `GOTOOLCHAIN=go1.27.0 GOWORK=off GOENV=off CGO_ENABLED=0 go run ./difftest/bytes/trim/review`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
