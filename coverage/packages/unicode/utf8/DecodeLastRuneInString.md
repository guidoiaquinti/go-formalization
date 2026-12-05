# Independent review of `unicode/utf8.DecodeLastRuneInString`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `0f4b24c869301ef7c3ff044fc6e6c918cd0357f4593086d21955142d10e3160b`


## Current independent review

The theorem bounds the backward scan at three preceding positions and requires the decoded prefix to consume the suffix. This follows the pinned loop and its end check. Accepting a partially decoded suffix disagreed on three of the 11 controls.

The comparison passed 65,806 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered control passed in the same scoped run via `make diff TARGET=unicode/utf8 PACKAGE=unicode/utf8 SYMBOL=DecodeLastRuneInString`. [Model](../../../../lean/GoLean/Unicode/Utf8/DecodeLastRuneInString.lean) · [Comparison](../../../../difftest/unicode/utf8/decode-last-rune-in-string/check.go) · [Reviewer control](controls/DecodeLastRuneInString/main.go)

Previous evidence digest `f2598cd675c8273e15edfffe71713b96e986c4af56fb4add32bbf8b30dcd1dc9`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/DecodeLastRuneInString.lean) · [Comparison](../../../../difftest/unicode/utf8/decode-last-rune-in-string/check.go)

Previous evidence digest `9f385a00ca797b8976ca622f12346c8ce803d3420023e94b0b90fc6ca7391d83`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `88e6a047780c2b3fbf3ef961b463fd379c7c56d4d8c9a4a10d6a33a7ebf7ab1e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9be38cb7c5663a61c2c9fb5790189248e947b96f7c07606ee6d07e6758b75dfd`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `2deb91bdf15d904e03e70121e01b23c11caab1080ffd42178c589c55c470f77d`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `fc6558ec5fdb53d5b640428d6484015e1055b2b1f797fd8c6d616de0fba9fb99`.

## Independent review, 2026-11-28

Go examines at most three positions before the final byte and clamps a negative exhausted start to zero. Lean mirrors the descending indices and proves the budget and exact suffix-width condition. The forward oracle provides an independent result. Accepting a partial suffix failed three of eleven controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 65,806 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `a6102183ddd0de539bd660c1d700c2eedf12768995007b2831f1f8a96567c8c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bdb60dd2e1d2156607f8bcffafadb9f1a0e58d33f88e6b81749bb3c2ff5d9b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9a1f409c36d61a341d4fd8587883d5c403c56fe02eb71305f52f45b45e0dcec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb9091057b156b76f1b7fbf1c5e1b7aa96a6675dbc8505106bbcdffad4f79c83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c363f69cc1a1473b3374e3b22d0463f7f2d36db8fb2c8c30e95f6670354e382a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a1bef890b9fb4c8f9586bcae8405acefeccc542515ea689f64548076ef81cc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b31a4c622eee7f58d2c940fda1f09f28b11026e8a83de221823ff581d98bc5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `017e0d6d1a0d0dd266fe8e4ff761f3c4c56013cff5343530669413c1fa562441`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0a3acbc71bc8e1603345224ce32290e39f3aee87fa971e707b8af5bff9d348c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43176b74e677343b297e988a43bfd8911900d8a254ae04dd6d4b7fddbbcc91ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48cfbd21ab93d885b7b8970a04c8762fe391b648ea3e9e3a2f70f8d37accfe6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ed071a0e1f8007bc78c4e146a029672b0ab888eae7d15fdcb337f4aceaef655`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `410ba45a2ee15e35acb7d4d3d8137f90110630aa38d75e853a77cb56c1596584`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e839feb01837ba7d807962efdbfa1da1e7599a07047056dd2a2842b5bc26ce79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33b853c67c9eb128a40ebc4ee3dcd0a3c1343a8ca30fe3c83a68920ec7b33158`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c9dce749f6de5c6eea2504fa083f7ed22736903abe53cafda0306f14fc52370`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b356c552119c2c7c60455eda9475f4eba075719a0a029a8f503b923378245006`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d87db8df4722d839c9e8786ad160f0ed9e464532fbeb075b23ad50963c1553be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39fa307dbf0662b488ce39ee80baa1d8e40287020f021a195fe468e8dfee3255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `986c6b9dedb85324c086e9eba9b5579863bba13aee3d52378844ba6622a00486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3445813c5b2bb91b8541ba5b8a91415f0c594b5e90121637eced2002fd0e6e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8974f8e9550a01b5106e6645b7aa119630d4e79bc1f0e086952f0f3444147e72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c8988646784b82b6551b85609b3acb33ead6158b26755010c84ff21a05149c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1275a7a5e56892cc0e657d59ed0d3378dc2df31b2c30f7d2227c6487ed400748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68103c3639a2ebf65acf56e75d443e6d5190bd1e50fec4d0b710ab8d20f4d0aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43fe38f645fe4dbfdf3dc100f9037d5c5f35c3bb4a4a4fb5694e00d1115c0922`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `871e29a6df3e54d88abf3884eed63702b7786fb23a21ea7f19c881f590c7cf10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f7414dc0417c6558385c2e8df6da587835991905e5519ff7c725fb4d9db2c0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc802b4831686a1b17784723f6c24010116daf66dc294dd7026c3f79cd7448c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c23deff6c67ac98d67c0a9d91c856e7eab8d70339780560a08a1b4aba8d387d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6198b1048fc1747aece5039e746013cdbbe8ecf91e51973b536bb356571b4a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d5db93e3c29acec5c9f7e31c15c30144e4f1d49b2f1aa6fa4fb200ea14bd38b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `371ed234e63f13de47bd30898ab6aadc6cd4e65cdc233c0dcb91e03150a3233b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f93b77068ca707b8ddfe5e3a6f3497a04394483f914e01fa9b592bfc63a65c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `285866dcb372cbeb828021ea249f64f76de8fb10154d2dff0265e9755837e487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da45238b0de424e29acff6e711a1155785bb441bc64bf4b7ef4bf745fe7a4dfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fad2874b06ad140a60abf29c49143f86448743efdd0d6de0fabe95afbde6be7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa89c2b86d325f1839d6f1bb4332e1b0a041d1f993aca357056e632242fa6abb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92dff391782d190a365cafc630ce57f2457a30d26956b7f8977cbb50c5153f79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff7d938677948b8c0e8d22b54fb603e8e35e04d427b0134f72a32e1fd170d59b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `682c2a18b2501fdd34968513d72065f769cbaa010f20af68935bce3a0cc40f55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b570902bc44290db50712520208699395c801f898acd05e2b09d66d339ff4929`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a29d5c82ac8f1124263a7e8bacf6783311af48b54bb5c6366bd0d69965181873`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76d5b27d2c25796cea2ea5b91f79a787796cd6e546bfa9db105039507a5bc149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0f5bdee776973c4d20adee4c6ec29f207f063a65574882489f7af14bd717c73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3ef1cd6bed60e387209db7aa307d0c21e4bd0fc427afbf5f9a9efc163aeb792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `513b614760b41f2c55f1afb4eb1217656beeda359bd956ecaaf8bbaea3cf41a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feb566e25a3e93067b059f7d9efa7dc26594d8d217a8fe2f0d7cc9ac33f87099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b816213efd8b7119f0037d7173b8cdec783dba999f55f4e9e191e97a97fa93c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88064f07d15ff9004b173e82bbc1f7c1a375a4708aa04ecd2482a2eb44ae4339`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f545d1c4930170855b0411de3e0decc5b56cb4c8be50905b58440c2c653e1fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5a19ab5c863c637a6b9f7eecaac2c6ceed3bae5d3d50c6640c087fc4b25771e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `301c5d6de9f6dc59b0a3bcf135c6db8667821454dd2c970123677755da7ae394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f73e1e788beb669380abb0d12f15a0393c2ee9c16503ca399a8972cb707eb3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7b81a5909d54e96f7eb4adcbe48c3ffdb489f99d017b4ae3dcbbdbf8380f14b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `314a092695b7989d4bc1b63937a6b4d3b3ba5739ad41c67e95f8b9515a0ca5c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cbdeb2fb5b226210d99262cf289fc160eb4674706d38a048c39cd53a7717744`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2192e9de8631afd168ff95c7b49734f27366ee11660ec04dd72e3d4d5883b1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7996768add838ce1258ef9abde3aa4a7d187cab2b1758a4ec6cc4d9405b59d39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bdbccaf92b63245d8370f120debca46f8f6674270a0deb9452c184a17030f32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b92349b99c8703f455d4e0c07e95b5d244786223ca4f11cec5283aab0f997fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3aeb55e165513de3ca53f7344b21b660a57918d429c461d31aeddb9a3433ec8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56b3f8d56b08705765b688806d4c969d00ddb81ef9705103b62830d401b60349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bf7c5378fc6a15341f8f9195e5ba63f90bf38cd571ea3fe6540a4ebc24e7ba5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f61820b66236300ff4c5eaff7fabd8a0e0506ef2988f2a18c5b380ab8f1b195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46cacded65edcaa4d8c1a9875c4d24a3f5b0eeb6fe74c599ee02dd17046b4657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04168efde2db57cb9370ba81885efdb78864e4b9a13ad06143f6538b9842d3ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ba9cc36abf325acf417478bf6ce94e3f4a9d790c41bc36d36a5dbbdf6616487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7c5346ea38a882d7ef0219f6385a7576b6d0f65bfb88a73074a83d312e71513`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1c2b769fffc1d03b08e71c8ca84b6831cd091664e0207fb2c1218be40152605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `638c6cbd0e0030163d17de21e6db9fee6018d8278aee956b681bda0341dc1e1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9b256cbf9570b97359419ea318e38988e49ac4808e0264ebb72a72616ae6aa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9655db971289ce7cabc123d178088559ef43e68dcde08c02f10cb6daa3fea059`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5ecea0ecbfb1baf53233aae421190be3ec71961b8ad36d52441c3266eaabbb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4887dd236733b7eccaa3a051c178d0024e2c3d8903aa3e3c5d98b965b802faa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd8268ad995fbb8368a331e0862acb077e8476cabffdbe894d55219e232555a3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95d8291df94a85856ab449afdf3a80b1997bf5db19f32206d2780642067d2788`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa54a477e3789e75d317626d4e6e4f2e2b4345cdfd3f54d86081a5e72532a805`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5da436c42e41ff0e13d3ff4076a1ffa6ad4c361f2bd90b41c473febe00f2b31b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `510cf8c3593d9fb101a19d6447b07f4adce87479fd469e188291b9ada08d1e40`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2419345b91a19e55b1b9e18fc1713c2055a444272cf990fe7f050f1ebb1db152`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `120948c78facbff8630ea62ed3a96ebbb4b737f789f960f57a59d76a5a9cb12c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e9d0195be02d482021f11dedb9e96d8b49184df72ac3c553473992406dbbd3b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a742d88192a6092ccf0eda5c55df5b9155184e34722ae2a0d62066a511eb974`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `841e39dd4b7e46eeda90e591941c7a76764eec5b5dd618ccb1b0da5381b87d54`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27be26a359cc42ed93c2fb9bc4a8c94ff96df7936424e0207afb27e2b4038c03`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce3ed74d3db211ecc70bc20722e212b30e5c019c16f7f48900e3eba5d876af8f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27a458c46187c9d7fe732e48f464012750e9524478ce810ad53783b20c2fc915`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c36fd80c99503ddcf4622522391f79a18718a82e2f368c9044a83cc16a8aa699`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c87568c90d022673b0915f1a0be1dfa862f5d1efb839156e876fb33363786d20`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45a842c60b4980d6f209aa2cd877295b51e3d0b2be0fb3910010150215c95a8f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad326b96e442acfeff3c7810a05715f0d1ba5d48e9bf4b87c4b9d49d5551e730`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cfe691ceba51bad99ed95dd22e5a1c9fa603ecae8dd8fa51ccfb07a262a1ee92`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e8c8b41b33c972e9c1786cebbd56445c63f925d505e2727e4dcc4078ab74666`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3023e1de2ae4eb2a6ae1c55c6903fa875e0ebe7cf45dcd854be92945716e152f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83058eb37a511671066b8453b7e12e54ea6e854814b603fdab3406b75e443dbd`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d307326bef00317d645bd8bb901578dc8ae835e640075b0aa030b3b36b312e1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a934e390b08e4dc98665c53d5c91863b5f5ca66c53f338a697e2db693b7ec35c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ed7e97752462e99235139fd1ea1b3311412e37475626da18f0aee7362ebdd13`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `402a0836e60116e0eae58590caa5963e72a86b2a72ee75de1883d5ca2ab235e2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc090b07d4eac662f24d7e6f879fde4ab6ab70eb82416f47304f1e67192bded1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5cb7371fbd958994a7395e90a45ff1ec012e04815e1f0beb51f91b0c0dd3b1b9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `818d86706b395ec39a0a4222f46d63c8c5feb88e1301d85dcd2888a5b6a84fe6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `719e5fcf12d1771de6d10a3fd986e673a673cf0ff8f6c2cee3d5f3be32e8702f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19aa4c4da44600ce140b3f1cfcce72952baac372a0bee5fd3310b404f2bcd645`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a16a8a253bf09da51a28e0d2d809f931df5f5660515d7a2714838c750252681`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ab53dc60987a83ee01c74f627e627d3e803e79d710bb132d9705dc306aca941`.

The pinned decoder handles empty input and the final ASCII byte directly. On a non-ASCII tail, it scans at most three preceding positions, decodes from the selected candidate, and requires its width to reach the original end. The Lean theorem establishes the scan budget and exact suffix-width check. The forward oracle checks the returned rune and width against Go and Lean on the comparison domain. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L316-L343)

The native Go and Lean comparison on darwin/arm64 passed 65,806 boundary cases and 60,000 samples with seeds 17, 2718, and 65537. The boundary cases include all one- and two-byte strings, valid multibyte suffixes, and long runs of continuation bytes. Run `go run difftest/unicode/utf8/decode-last-rune-in-string/check.go` after building the registered Lean executable.

The independent control passed eleven fixtures. Removing the check that the decoded candidate consumes the entire suffix failed three fixtures, including a valid three-byte rune followed by a stray continuation byte. Run `go run coverage/packages/unicode/utf8/controls/DecodeLastRuneInString/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
