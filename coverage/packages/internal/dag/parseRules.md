# Independent review of `internal/dag.parseRules`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The kernel specifies representative success and failure branches, and the native parser oracle checks rule prefixes and typed error messages. A temporary copy of pinned Go that cleared the output during recovery failed the partial-output fixture.

Evidence SHA-256: `6194d6efcd198e5e3df2b9ea296aff59ca966e08cb0bbb4b9b94c675ccb024fd`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `cd85859e47b45a35777c3db3915c7a1a92dc84d9655d264f89d1cc7a9903b8aa`.


## Current independent review

The registered theorems characterize a single completed rule and retention of that rule when the operator after the second list is missing. The native comparison checks full rule chains and syntax failures. The typed-error control uses `a < b c` and distinguishes returning an empty prefix.

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 538 boundary cases and 20,000 each from seeds 17, 2718, and 65537. The registered reviewer control passed. Both ran via `make diff TARGET=internal/dag PACKAGE=internal/dag SYMBOL=parseRules`. [Reviewer control](../../../../difftest/internal/dag/review/main.go)

Previous evidence digest `3e2f51079c2df58561e9241856ba1fcabf2aa076a91aefd9853b4591936325a1`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked that a missing operator preserves the completed rule prefix.

[Model](../../../../lean/GoLean/Internal/Dag/ParseRules.lean) · [Comparison](../../../../difftest/internal/dag/parse-rules/check.go)

Previous evidence digest `e70921cc1a9911d6606075e68ba033fcbf7be706aef02f4ef8bd11016eeeebee`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `240ea8427869f2d126b22991060ce694f72385d75311232557c98e8641dbb434`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a7d02cddbf55b26c1f1e3188346901475bd6c8c7d92d2f8b442e0f7207da7b26`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `064ca8d6294bc59d1d0030fc95dcf57a8df7fa53784de7ad9d59a4bf3dc2feeb`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `2db0217fe1e957529717902a40d98418b7ef9d42ba0ba21bd8fdae1f1acca86c`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `f1ab290100a5d8cadc01253e2bc5e9515b768a5951e8a24c37e6aa724911b8cc`.

## Independent review, 2026-11-28

Go checks EOF before emitting a rule and retains earlier rules on a recovered typed syntax panic. Lean mirrors the sequence and reverses the accumulated prefix on either outcome. Its listed theorems characterize emission, propagation and EOF relative to list reads. The control rejects losing the emitted rule for a missing operator.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 538 boundary strings and 60,000 samples. Samples used seeds 17, 2718 and 65537. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `cec14edb44db756aecf187a5cc60bb26847583d79172e2e1403801d99b7cfec4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c52cd7b6889c02b3aefc8ce0a30482786dafd3b03b1e5fcb1346dfd128d5ba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fe757cb53cc2782b8e9f7739489c3cec007515895cc92bcf7aad41729cd464d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f59d3732b4c7c7a4463518f1f73db6c51752c2e505be2d8ad354b79b688885e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e8b0139f8d28fe1253313bfe375199cb2d0a40739b1bc205bab45d958f6f111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e524dcdba54e9bb22f64c9a1821fecbb20fcf2af0a63bb5b4415ac5540bb3a88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e8e0d3382a88ed47e682f6d5c267a833b61b282bd3e26cf1b2c23cdd6b2a5ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f6f55e327f6bebbdc9101218f697d077c2390c0458776778cdbecfd8a9d1c4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfea451df86753e047a9cb81660e9f4b1dcec7ab355d212b16368708f4be8892`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f7d107dd6a9803e58b2e2a571132e753eb56eb270a9ba1862f27cba0e50048d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf1528ea00554dead6891726feb0d8f53f68e02f22633326332219f1d4bde7a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21ed35f71f6e33c034b943ebcaab22ce2c277e85dc7a0379d99afa69e639561c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3c29cf97c88af1a9b5ae1f5fd20721bfc80dbb21cd89af313f628458262f92e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `444096518ac3ac99de9bfdb71bd7f026f02b6911588c6faee6b987d7d1b60f75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2763e2d378886275b8a9645c2988ad3fe89714efce3bd5a6b917754d7056574a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09ba21595cc6794500f62af28f207618c4b18588823dee06bc4cee8e8f450e1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2f03d25ceec37592e27c45b0f051a0d32ea4b9d979f4c3f439a18fe69df0e00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d5543a59dfd01ed7798d69542e133f9b3555535e4b29d178100077e9ff4321`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ff47dd58941a333cca6f7899b2997f33ba82ce86b67c21ba2bb8a086a95d5b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef5a5e4e01a30d1040abe31541fb06002b037e06f6eead2a6eade55a0bccb6d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04d3d4da52cdc808bd334fbf82e95fd117a647f463abf92513693ea91bd52a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6114d69385c04dbfe099fe707cd2b5a5dbf53b118afdb9b9a93af05a9bb94100`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b35410e671969e9f58580fa633031854c5a337d53ee9f76f4dd6400ed66a6a44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1fb37e5e85f2bcbe4c8a6456ea1d6033088b39776f03cb03730f28d150a0460`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `920320bdf26318a47e059ca044862e564dbe301fb4c10ac297882f6dc38ef4f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf63f14fe7b9a2b376dc9a39ccbe784315bdfdf6bdabc268f2427c6b63196cb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daa5e654349dc949e03af67fcce4ed44166a6eddcaa1182bb68331e30854e3b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dfed42000e8e8162dfe58ef73df0034d5f38fcd6f00652dcb67d75e41ca9b04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3048cef4f4002b812f0654cf425114933e01397799d771ed3868c930e8b50a5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe500f490d8da823139d4de44146938952098721f5698dd1dc6273b27c2b99ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6f1d8c8c64969de20de2655e19538debc1d16e332e60493000c38e711aa1914`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a86879cc1b64303f34e7782180152d2f60ff33ab435f833672c071e0ce6748a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `584cc5157731bc08eb06afddf65fc9bbc2320592edb5d0f66c0985b473a6e866`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86ef5d71c52172c58fcfb710ae67817f2f0e68eb3c914dc8beac981e3e612937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e06ab2c93c1bd15ab9dbe1a18f603337c75ba38859ab9a806b954a07061ef700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `330fd5865767e8fe6bf25bbea228bde8b9ea5b5cb3ccca1656f7952329f6b023`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d81e7d2d202bd34e98b441df8c735dfff0c991bccc31c944626e8acdcc0df09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1e4a87820dd57a995f0e824d9d71ff797c28eb62d7cbd8a4b92aa8b820e0de2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85532a504879aafcc50327e47f3c927aa45439dbe3e18b6a64ea6557e8f04eb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `724af7efc6fd227ba5eb3129b7d6da033bcae35b7de2512f3f764aa233b39038`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76fcdc43320e84a6bb419649a5ed867a428653487b71586b9b9f9e51a4dcc31f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f05f402b955fc6c1d4c2230673d681fde1e64f44b36c8012035339627aa0a071`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccb91d4b97c5d74724ac7651b8ab875fefb1ec9bb686113a326f439e239c2f7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fffe59a3685f8e91dc479a1d5fc6b4cf53a3e1217aad8fc66c85269a3c214d0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e323476564cab66b3c92f9f528e6fee745a46c0fb122d49030913afd02108991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88d766c3554c03b7d7f552725e05f44d6735dde55d7e2c659f13b45950cef324`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78fea330debdb56f5a77fbddfea57c3e469d6cb451bfae1435b1bbfd14b819e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7c93d594ba34ec94261857dc19eccc547b73b8233630da15e66277001218085`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bc94e200a5dddda7c3e09da5738cde9bee6192cc3cee0e0de076072cfad59f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44db99a91e94c8b9ad41595d11da2e3be61e9802d8ebfef798c3dd8b41527626`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caae4795ec92fef4fa905480c1dae497d6dee075204dcc6ae9cbae837d576e49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `948c43f68b75d7ad6ccc069dca411b0b21b0db2f0286855679ad3db550cdd1b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe2aa9af28e2ed9da13ccad0dadea1238a0ac3d6bea979454a3c982a3f041f8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6509abcc1950a740666190d60ff5f3b6e1fc9539b32a1478b41891b8d483d211`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc5a764f5b10d7b112764f3be186adbb1cdde4ad65a3a9af7f3b4c87cfc58378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b22ee18b0693f2b90c54a42e925644da57da0f46f45dc1ccd3c33cab9004e915`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d99f00b5fcb9f33245eb7a2a557b11bbade77a7870bff00de7bd44b726747d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ba1e45b065ed10a0f9c4c8eeee20b8c32272665a89e48502fe71d4eaf01e900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6d62f4412c0e31dfc34555b9f6dfd4b2149fdfb52eb449c1545e626f39825b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc7131b624453a28853ad5816306b95579f0ce6edf520c61317579ad7470d1e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24cce5fc6521046e26bafaec32c33bd6394e39a8f6e6ca28abf89f029b95f0cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1d8b404c9fb48444c3256cd2dc40ec66983f17a4af5a87760662e84be91f099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e52ea66024373600b21ade5c59587ed3caa9e71430aaff49edf8bba3a57ddf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64823f9add1881eee7549e4979e3d590ed321967b152df563543a8329e0ab00f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e594c5ff132edfb43ff0076b91be27815600b6d09cd332505545330a409a3ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de43ac1b4f59636ed83da76736e04755f9535a288990f1b7bab991dc6ca015a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43239cb91a8053cdd6a54101258a815799bc208bead40767ef53c208d6ae0f66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `460c7effc2a7820d3801f23aa459848c34b6da5abf443f6c5f781aaddb6b1420`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcde1ce157d2137fdc48dd6cf29b0ac9a2ef5f7007115f66e744f6b4b78280dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd6db781feaa76e3d43bedae9ac7087f36a08bb9c6dff9404fe27cb398988315`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9411ad12a1f606c84a7e50cdcefb8df6901d13c0e84b57481ce5c50a95715ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b53056b708d368ba3aa64f868f9b189c0484ec21b762455065d17103848faa46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f74d26a8ff0bce4b1224424cbaafee15655ed2c09e85e4c0b12fc0ea5285da3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fa47719461d86bda4e1a492f89d1a56456170113efcc1e08b5df33f7095f045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `146f86cd055ef93e3d7fa83de0c2dea42acafce5f123e99305fa9b4ed6a00422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a797d21eef8f5dfe91c8d6f58fa952504ac71b0d8e14b2cd08447ae3c3dd002`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `26fb3d7962215adbe9f3b9095f1aeb93e82cfec0ce985f2f7e125bae6adaca9e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6133efe3f5615167ad16d55723ec2bd60191d6aa0a5245cad1fe23a555dc931a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7efe2c688ed8c2076490fd50c458918877b060978a8eb97a94404545043375ba`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fdabc80af4cef4c87fa89b2a9341b3c9c72f44454791f1816b34bab7b1c36a0c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6d7cd6db2a454503957403621db652887a1a5c7a3b15661f18dc8162abd2f12`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e026090d5cfaae17667a0324ff8590cd21c8e0f8d7f1abae9a186416f80df2a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ee2f53479e12f001fdfe41bb1937f4d24cd923221ff8e99afcb2e4c12fcba18`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08b71f444d0c89de2f552ce0711c1d3db60a5978480f18ef5e9c0c446b078058`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2271203f81d1b66ac3399b87d5ca094275d75a7e17cc6bc3ec4e99dd855a4b9`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8159ab292af73417c63299d189764e108f325fd1f5d650b1a283cb3d314469ef`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44596ebf9d3bdd273157e0d243b889edcf2db8fb3df160865d158c3a3125e207`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `782eab10b3134a6d05cbe2f9e141eb06d27d0afa37cf1c434428dd5559c08e5b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `767138a85dbe7ca4491e11ff850d908602e34fcb09712ff2ca4a9ba09693a65a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b30fc5998d08d19016360ebd8f902e6275fe1a2c14dceaac50404414233efd77`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e0b576eb5746f9821ccb7ad00102a8924ec2f24c47f9da2856eaecae5118f593`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b01fdf25f1959a826615b4a2c7b168911ffe1a388ea24da4cee0c2dad98ffafd`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe73e76fb6eebae34984b16134a595535f5173c64dc8bee85c592fca97e79a76`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ae28c65795aa62c5069cec0ec10fd01eb2d4cf5c6b49c9686964ad268aeb11a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `958a9a5c956a6ffed9091a8a08fb895f098523ff24f7d3ba2a1fc601039e7acd`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8aeb1ee60d516f3a86d158a7595370e45ce72d9a92bc3fcec5df989252cd5264`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5ac7a09a96291696633b6691d660b2ea2ab024ec25f7b8c6734b404a7d0695c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57af3956446db413cb13ba39ccecc5e821986c86a4ee3e9fc34b7c759fc3f2ec`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89400bc18a8bf0d0278465364bf882c578d6faa0df186b55a1a5b74342d09b9d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a8487b0cedc3e2a58ade594ffe1c327aedcdd8bd6b0c9d21fa64c25bcba8679`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e222c345bdb0278af16d91f3b59cf9a04f729f8a7e0e04dd0a600429256cce6`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `efd98dc691a9081521fef608cf59311c48c7ee6ff163d94216ef95d396bcb2a5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3eeda42e8332828ddfb681fdfaf652615ad9a5197d681b391729f176c374185`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `166414bee81648a1b9a584c000075f3956bbcfbb94dc4291ebb7dc41fff1c430`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8505bbba36287e5f39612f8d7578bb28be4af0ad9e2fdbd1e411ab3ccb3b04e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ba7eb0eb94a5f46c18dc8a29b64cc9000786b4349514fae1f84b1f2cd02a0a9`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c751b415df75f4eaa87ee492f8ddfdd936e3ece5bf218b9ba39791cd93551aa1`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42874e97a0a090b13420befa54aada644746f017607862ee5caf8beebc5a9227`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6c525b6ec61f0b2eef875200dc75f433bddf461dbe2626c24a01943802ddd21`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50a90d26f31a4b2db536eaea74d4b034a9eb34b50f9fb481995aa3948bbd2428`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9284345cea29c8c32682b7137202483e1832d7c548d2be829b6be0af223e23e6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ef67eae539a20939399080e554ea9a94bd1e84817f554303d4bfa27a5d88236c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e4b88bd8e16347a8bbce4ae1c31493459cf398724314f3c3c5f136ffab29922c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f26acf56f297d22e24b6d232bfb37570f4b5bd9f3ad6dd417dd00261a0afd644`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dc04879894b3ba0fc70aa0b87036115d19ac5e713e2391e4b79764b33241f45f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e490f1a6306d39ecf1d42ba57bfdcf4ba709e281f6e27b889f9b3a50e47f48b1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `40be43490fa02c4a13a2ccf080f7a9d716886b3357ab89e3d0e28a7e0541037c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0765a5bb6ef8bb862ca9e27120bc0f8b954704f30d8bd1d2af0a95d5538a683f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `920c87427167cb3f9a9def44a4d9a4eb09d6f03a1d858700b681ae507953036a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dabdb870519bd35aeac2e3c55f80f823106d07436826ec0ecb0800d80be20613`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0c31f6b2affae79693b92cb6cfa9b7cb0ae982800564969178bd9de5d2eb314b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ef76a5aaa51c931f6f665fc2e591dc506bc8c1d844630a07d48f410eeb315dcd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8b625473bb95e24821cf671862f4610c6aa95018c889ba5e9bac70c5ed30dfd1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `42e639c298e253efa676a7d08493ac33d67c2b6a8a627ed4a12a1a0f6fc15595`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e20e410b25c9eac35b933bdfeeeaf5a12024defba1c1cbdc79450d57113f6e37`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f873c10b598499ec060875c4f1ee07ce0226c7d0066e1ef8fd078c6073819f4d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ff196f4ce26f23baa0e0f60d0361a186de764da32b7d4cde1b45f8c61c09af02`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b21c0b93df1f95aa7273006433a48fb0bfa4ef7e95d755fd7721b38de352fbf4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3f1058d89ed149f10758ba670aa72f4e4d1ccc2a09de5b73ec4c918cb861f923`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b2b47306c5e28c3d5f7f4104759417af2950baeeda0dcc98bc5ed066e2e99a86`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f3b5fd62a2b4936faa39d4a90814517b33e741bf74cf94f25967e5d3c859cc31`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `67e9796064cdb49241a32126a2f895804c0ec7d8ef41f03cdd6e8d3b8f72e029`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `7693c803c5729bf640c2ddbff4ba64b69ff4d745b873a1a2b1c0e45d714b415e`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `e658c2d7c77728c515bf7046a2d23f2f84f35c998feaed881c02371ee9bcafbc`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model resets the pending rule at a semicolon and emits a completed rule before checking the next operator. The kernel proves the single-rule case and retained output before a missing-operator error. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/parse.go#L181-L235)

Pinned Go and Lean agreed on 538 boundary cases and 60,000 sampled cases on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The input a < b c emits a to b and returns the typed missing-operator diagnostic. A mutant that discards partial rules fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
