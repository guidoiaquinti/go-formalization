# Independent review of `math.Abs`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Abs.lean) · [Comparison](../../../difftest/math/abs/check.go)

Evidence SHA-256: `b071b64c321db552407f38b7ad116f2c2e99aa9da671fec09fbaa2ebe751c967`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `dcad8c40f65656ca79109d40b76c1c78cd9677ce9a22966fead4cf1054ad2570`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1cdf3847f6904d8c919e5a2bb653de0d6a74907a5206143ca43e3b17e3e97165`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5aced5ea7cbf53fec06cc438366693dc6f931b08e13485086cba505473ca55e6`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `06d3e7ae528e6d2820ec73ab4ab73785db2f1b8c1770ff020ce107b589642377`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a206199fd51b85717a3ffae2a9cb5a47bebe7df9c4bc072f0506c295ced89afa`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c3d11f0f2b8a29c2f0cfd507f392df2c6b32e6ef2d3f838adb1a75a39e7994bc`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `95a16d86280946a137aa4333c77261d26d91921d986b72a08c168d2f8ab0e949`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d332a2458508e5123fe11cfb5375faa8815d19249e659e1336d716100f1b6b4d`.

I independently replayed 24 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The compiler-intrinsics-disabled comparison also passed. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `4d29281fa0f719b2b1ffe678b65936a91de70f606180775626c6b92777216f9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50a3d0fb243edc2edfaa986ec93957b81be031487a9bbcbb86a76be5da3a42b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96884ea0308dbd07e0612f33490daebaabe4bb9c516d0e35d2fb9271d89cd597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ccd5e1e4e046f85d57e97d23910cfa6c1c92f5c6fd7016ec7915db4fe7476ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `517cc612a7f28fb9aed9484212844ad52b8d348fc0d3b817dba156e7affa32fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a08ee4b9f2403b9386438d7cc3bdcc5d79c93ca7e088823f55d1d70a75c411d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e59cac9c1c3b5416519d84ea83d9ef4ff2861c4209e70c8deffc02da9281f1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b9739a8932b405f430803a01e33016a4ad1f3a665c88f17777569a651efbcff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95fb96f6331f17520bb25a7370f604f7bbde78e6084820896fa769f722149675`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6956ab95f362a1bc718f082add7d1fb29b7cb3ed69c8f7fc44ac49a940e36fc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bed315d1a13fec5da01a59698cfaeb71bec3a314186df1433a78382709926205`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba49daad0de37d6f68408931470d2b8fa99afd5164686a6633411b930aeba8d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00afed92f531fa6b4f07945aea0013c02ff990c8f67166e66dbb7f3e38660d23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a664ea8ca82f44235dadd3b99c65ca00987d763e19f2f34a91e9d48e35045a48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d9e6f9e8546abd080daab4128e012b5d788aa68a4be71465e02bcf15a11d01d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b7d44012b82d4df14f8560e3334103c6294f4cd87f7f26ee153c657efc0d9ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80b402981127e97d5bf3d8df89e5be38e48cd55309b13d9cf9321c8da3765909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `429f443b61ac4bc97c256b6bdb2139b4125abde80d92449ca65e2d1d3a0a9e6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48a44ed4b6ad683431052b405872590b2e728919186482c7665a35cb5f55dbeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd7dbfdd9ae06ccf8c75a0837066150134f984d6712a081763b9a7ecb8385b03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `def23ec594a6204ea532e1b2ebfef68e2452428d74361aa471af862ce61df1a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84b4459e2a47bb333c6fceedee704fc3233b0069c334aa4f5b1d72b6d6a36147`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b78681d24c774fcf3e1c867f5703feb5e5f70ec1fb8b866f455fe5cd5168e754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `301fcc2fde44945d08f4b79e567c5e82a9032933ec276b5d4414023c8dc9aa85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7a04cb8d9aad09cfc9f70f1ea30e4c7d00ade7d4e6fe98584039906bb91b5dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a26260979bbbff2b1b3293edf21a1775d6984b0737f2aa1d880f355296ca8511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9994a10f91e272240a156f05dbd1bde6018061ee4f349c372b9b0f526cd6279`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d06b1310c2cf44b7275baf48f0af042ecfe0f3198375a3da478c920179cfe291`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daa44de7bd84ef8f3984e80c208ad02fb61bd1c633768d516dcd3268b72f6cb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d8c1abbfdf82812f7874700904fb15aeadc960badc43f61256da626fc460272`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c3ed3fcf07aaa358546e823f5a438d5ea30d2db145b59ceb64870ea5f8599b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfcef3e5a2f3150e5f8a31350b44e9da8b6d03075bb4504c4fbacbd0464b3afc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `947ae30bbb18736dad1b64fcc0f0a94ff84fdb0268b939f7b3d55cd2b5863901`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4c8bfd8299ac5fc7410d6f5057b19bb767d3fa99558c43178906d7e8bd9e6b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db9f44b1c66bd071dad39f059b4b6a62bca619382140c312e875a38dde38e0ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff0455927d108d6dcda64425d6af0dd11ee620287fb1a199d94b42791f1598ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65a72ac942888b3f73b6da9fb09c4198bc8b044f1c0305bfd4f35c3cd3ffd207`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb8b8944d3f84ab7eca6d5872787eec1b8f5bbe9a06006c4aaf74d9cf3bdd952`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1654b61fd2a0c3453d37cdee2e344861e3d6589bcd49492f69d4a35dd921a82b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6a7375205e090fd8a92adff1c8501036b82707c25fbbb31dfe7c43f19bade5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ea050a66bb8b56efb7e96bc12bcf5de9111d91bfd4428bed2cda9e70be99bd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1380b94d91ec852e8fca2b61f2f6fcc3f1c85a2a5875ec59c141ff0d23dcf619`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `977548ea3b3c3f86985cc80a60714e191d86efd807186327dccba240c856873c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `055360016cfff794d22c63adb6dcea7aeb204a5f9c00fa364db0ea07ba206d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a233018e64c34936872157929425df849eb671683d7c57bd0c60ae699df227e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b4263a5e27a0a825a77acea13d65965c21f5d3157d7be7e256d5895c37c3566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd0f2ed7cfcddbadaa4dbbb6a59501616eb973166d1d3d9f0bdd9d2847c3a42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee7770549dbc1d22802f31ca470c2d41d2ff5c8ba0b9d19a99736f6186c30eec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee8de7a40d3329839cc8d15c6ec355779f62ba02c5d09381b86423ecc8181f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b50bd18ac31fbc08e33376321060ff01c05d355cb2a33aeca2d6c55ffb8abd5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25d3cf0b5d21fa1df5ca1c3759683c5719546fa780cc6b3c70390536a853995e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc8a333a9e413a299b4bc9ac0f0cfe83e4c32ef6fe68efbe43d4c20957123790`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa9812bfaacd6fbd4684d7cb506f17cc95d4cd712b8e4baeb1ee96f0280af46a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1acf226a236a22b1dbea71167b4ec92af2d978715fe4e69cc01a161760e5d2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5d3c65b0f290abcfea7046dcef6c9b197013e5df4e5d78fb13b230011e2aff5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `871902a94da1d5b78fa5b297d84ac51aee04b53941c24259ed0099145eb6c96d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `451a635c03cc57d308c3be32c1ddb88c114e483875a492f8204cc880d6f958a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a6e256798d1879a82666adc600a59cc38fef6a505021f0da587bd252bd7ee0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4bc4cfbc9d6721a962687d281790f4a4c49ea8221ba659437c5ca85251c4def`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fd46f5a7a22ee954ab3aa5bf8a9d47a14c7111e42ee93b1ad275f6a9cae44c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb142f448f3e9222ed3d2cc8f2e651e8434093a97833a8e7e52afc3d1106d32f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3763a37f87865ab355153b79f71d61d414091423da453e93aeef2a44a12c83f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2ac304ec37478aa5d80b469ea93f8704a530abaf91025dc2f697e3023f39f8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2edf72155a3904c0842eba22b4ec32a933bc4681a52d7f785a89116c75d30cd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3005e184b78fb5de8ebf9e3ce5ad4cd437f24f1d801e67f28ba15982a06f0d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10e7b81f9d120003aba6074b4042558b045584a6b19a39bf821a8ff73e8ca395`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d29c111f94806a9e91bfb83e5783b61fd1148a86c2a54be94ec163ea62397e24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f37dd712377d6b0fc8f54fefb72fa9babbe863358dc1b9c0f8f3038d02e8279f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fec10df8ffafb4187469c48112d06d2e8fb4ddec218f2b648e281dac897f292d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb846319c98ea98809ef25ef2708fc709804c148fad3d4a3621c420062bf67a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `add4ad62c7dd2f75cf5aa25ee1b2fe9667758955598d4805efe456a32c2319f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0af6c67a0543175baad39d590f06c1d974a58e320c95c9a736db700a3e8549e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b750de75b082c6534648d426b9bbd2f543d6083fe04f2eaa7b5714a081130af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d9ce0f9467c8dc6f61bf440d6d62b61ab46e3a535f66711a3eff6aec8b3ec86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e02c4ef623d0c9614201d2dbc6f71799a25e41da1e01675c289d71d33963be61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `322297fc9ce6237331b7faa0c03c02cfa6cf99d9cfd5eecc8d6ade608f62af5f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `802cd5a3189a576cb21c1c3706644867f99fbf2ad0deef5b5f697148c7e786ff`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a40cf89eb4dc2cecfef3c5b285518f6753a46b38967954fdc18c2dafde66c956`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a78d88f70064f458a6e3b170dbef4e45c1b8e51ed153b5ff365333ed2d8db01c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b28fc76d5eb6c29aef30554ecf3e7b01f02bb5f9a39cd0b32ecfb058bf5f1b0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecf46d13be0bd69ef723565c5a873c8e110eb529d0420813926fe808dfb22519`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1cffbf61b9e85f9de6c38f73ed01463951610c710e901c2d735c2392c7a430b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc0b94ab774e126ec4890cfa70946d5c685c1611a6b4d8f565dec5b762929dbf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49e29145cd450e65c0cd4d2778e2d1cd375814f170d4b51eb458b45785a5944e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b91debc6b18e4dcc862ce6d41f3bc28b5bd1a2d5bd689cdf40c9e1800ab517e6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f4eeb9fa66618fec5339cbfb1186980da933f046c2491f1f4b77bd4c59cc5e1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a331f2eab7b7af22f41cc00a8fc2c0e9749d583e6c220ec5455abeb99857f727`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e5cf530e14132791d4184fa2d891527b62681e3a287425d2c1e1cfb8a970a01`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59e4c27d54cd473f854c308b76dfc334a72baa95824fac635b9b1a0ec0eae4c8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fdb7dbb17ee09eee3aae2394fa59b94e7f9a83667b77ba4bdeaa912932cde2a4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `134098edbd6f88a472ab39b0db5924b2abbca52bf5128c20abed8d75250a2de9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a302e490997dd255c4d65fb56d5c4f1793b22139a6069f484328e22e344f3125`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ae95d002f04e7709d940d12fbf4a1c9eaeae9bd7bb1ace0b9de121873d05949`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e411d00bb63e92c7db738f368b6b4bd30a5eaea8e8087286a49693c1378be6dc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16d73c1945e38157c3b96f453b96e877b07f2e2214a4650c64c872b2f13d66e3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0364fc3bdf8d1aa31fd22998c8c53c93919aec54213d5273f91b3387820a052`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d243587e0321c027e083233705c0027f3de1d7aa7983af0188d451c6cdbad7a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2db7e93b303d5394bde9572d24600fe22a87538f818163e05c3fc50d455ea281`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2bab55f9b2bac76a61b7b8ea7681e6f276c95a5a2d22bb1f7e57af3bfb8b0e2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c54fc8c0f295e1c69c961392c3d925a5941e822d0f3c3e50edf75e86f6d1d3b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2bba5a3cb67c4b4cf05d40905a8274dcd6648de27324b2d3ea9f8197c189b1b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3088c0a4291cb7564a9e02f1043ff8a310485abf986e6a8299bd240bcf578a17`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9247fa08fd3a22987bc2146b44708d675d8b1a686100b68838f6c9107eb37833`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6509619238723a45ace8441b040ee501c2e5ad5070878f8888bda59ddebd9467`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6c5bf3cafa2dac3d341bc91cc17e86e9232e7854d2c3a89af7def7dc3b9ea505`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80c29834d3974f9476bcf223fe51acf452670165c8cedb4ec726e9df1ce98bab`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0eabb80875f27327cbdd1dd393668c20aeecb7873595b912e0955b17442d3873`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `656060322ffea2c151c0711f08bf14bd293329cd13b7dcdde86c336f6b6fb07e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `510c007c45f5af11a8a957dd36ff1b2e6ed003fa29bbcc9c5f83bb461e565d23`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8d2db49a96a2fb4de8d8ba041fc1ecba827e95ad034ad85b784714b08f3f410b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `68c33595ffdc80aafeb1426b762434cd9a20b867fe2f9e17515acbcb21ac0d6e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9dbb119d3e3dc03561b9fad4145536680ca89b55cdb57e0d2b1b8cc6829ef77b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5a077ccaa164e6b7fb99417d53c301f9e5d855d465fd344db38deeec2a2ffe50`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e1f9d4788c338ba244cadd8367dcd5d7ee2ea464e7d219578dbb08077f2bde43`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6e7798b79817700ad2b95d276dc1e792d6232f9d4570dea534f8945814458d38`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c83642ac3db0e0f42f2b0b8dccd96b67d2339273708ff96eeb5edf24ee1f42c2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e73128c5d777ed3ee6fd7b18bff776e29cb02e828f0b0660521e356468b36eb8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5d8a43005324a6b9238183cd612db6ad10afc08e0af27eba75286b0d8ade22e2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `da1a843a388d324bef733c452dde87f3b54af1a1f3ca923c8768ffcd957a936a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3bc54f88af76d8e823d6e834b17dd70265791b8d743bcf984351ac2d13fdd5ed`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `378c1a6800bf5e7e2c65e2c4cf1d9cf7913baaed279c5bb1aa1c687d3725de27`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a74d33447aa21179d37c38ac22afca50a9613cefa37d3e77bf2fa00fb5e89711`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a272f1b67e747cd70c8b67d19f96c881691345f625a44d12156ff61520b98840`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8ecf92324dab43ad3075550116ffac8a847a3c0a13781d2fbbb5a4a7973ade55`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0d804e95301a87e7bd6fe6ed5445cd0dd950706dba6b96494f236b7670df358e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c79b7335b8d5ba97973832a00c144bfcd828dd00d1fbb43cef925435ed5b6293`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d2eab00910944e8027b9c1560c54d94e8a78e2d5c08440d3636f7f26cf891038`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `67e20cfcd8b1490de826018338e7c32ec2ea9b9472bfa648ed78a559e02d3f39`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `304bf84067975c9a991e133552c6710faf3b165385524230877e7bcf831f6e94`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0fc6c39044ab5bb701757aca5fbdec36f19398ec1c0a47e10f6d057df63e981`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `f94cadb5532b566632397f5f3f4416a89216c9317de2ce72234dccc545d48a89`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `1828e142795b14525b761fc3c54496df74073e52c83c439c93e3eb0c66398142`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `cb9c945b37db41ecd5cf49ad41b469a340fbe3255527a677eca3c4ed738009a2`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `6d098830d1e415a1a7d0ea670a5d3b0533ccbad85188d73ca770a0128f735e8a`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `3e7b23541528c9949a287ced20adf3f8ccbb86a36f8985ea8be4e4a5fb21ad70`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `e44762b8afd7f8a632f41e21cf4cc37f5be0959b808b27675c4d0f461ddd56d4`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `ae023b055a3726c53ce9a7c084564f4ef2e076055bc200657aac9391b69001ff`.

I independently checked the pinned correspondence and replayed the normalized `math` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `4fbb803b096d629190284251a7ae15fa02dd741a100deda03bfd04f12a01a58d`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `7ba993c721a3377e6307d0f2c1f90be9c62faf3e707b5e040cb635270a51e48a`.

I rechecked the pinned correspondence and confirmed the normalized `math` differential and control results on Go 1.27.0, darwin/arm64. The preceding digest was `7c6d46fa3785fac20333d3bfbdba8b310293a6136f8a761f113a8a09805b779e`.

I rechecked pinned source correspondence and independently reproduced the normalized `math` comparison and mutation-control results on Go 1.27.0, darwin/arm64. The preceding evidence digest was `74d8e77a7554adcf00b8de28ed6ddc36e20fdf2ac977fdb95726e3593e119360`.

After the next coverage batch I independently checked the same pinned source correspondence and reproduced the comparison and mutation-control results with the normalized `math` run on Go 1.27.0, darwin/arm64. The previous digest was `4d3aab34ff4f8a240d920a4b506a975cb0d9a8d5e13081a68ab86d01fc74132f`.

On 2026-11-26, a separate Codex reviewer who did not author the model checked the pinned sign mask, AND NOT and both binary64 reinterpretations. The theorem's remainder by 2^63 fixes all result bits for every input word. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/abs.go#L7-L15)

The differential directly calls Abs and compares the whole result word with the arithmetic oracle and the compiled Lean model. Go 1.27.0 and Lean agreed on 60,024 cases per compilation mode on darwin/arm64, with and without intrinsics. The check uses 24 boundaries and 20,000 inputs per seed for 17, 2718 and 65537.

The independent control checks both signs of zero, one, infinity, and two NaN payload classes. The pinned Go function had zero failures on ten words. A sign change guarded by the ordered test x < 0 failed three negative inputs, including negative zero, whose bits must become positive zero. The other failures were negative quiet and signaling NaNs. [Reviewer program](controls/Abs/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/Abs/main.go
```
