# Independent review of `internal/dag.Graph.DelEdge`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The source deletes the selected key, preserving the row itself. The control detects assigning false in place of deletion.

Evidence SHA-256: `5a21d8811b701b67c5990494a7eb6e3b1fdea32cb8f1c4cdca11457691207b68`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `65cc999496b1f0cf2c2a0461fdd3469a6b3d0bcef6588342bf9da82608ce723e`.


## Current independent review

The model distinguishes a nil receiver from missing or nil map rows and filters only the selected destination. The theorem relates both row shape and destination lookups to the original graph. The control rejects replacing deletion with assignment of false, which leaves an explicit key.

Go 1.27.0 on darwin/arm64 agreed with the compiled Lean evidence on 492 deletion states. The native comparison (`go run ./difftest/internal/dag/graph-deledge`) and the independent control (`go run ./difftest/internal/dag/review`) both passed. [Model](../../../../lean/GoLean/Internal/Dag/DelEdge.lean) · [Comparison](../../../../difftest/internal/dag/graph-deledge/check.go) · [Reviewer control](../../../../difftest/internal/dag/review/main.go)


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control distinguished a deleted key from a key retaining a false value.

[Model](../../../../lean/GoLean/Internal/Dag/DelEdge.lean) · [Comparison](../../../../difftest/internal/dag/graph-deledge/check.go)

Previous evidence digest `a61f3c9e73b7a2ff810a0d5a01165477876a1fd84038544069ae3663c7bf763e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ab27d3432ab3c6635d138bd0bc2fd4a2e1e519dbcbc7faffb9075f386dc2970a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `14ff49e06e9182e7f22fb47a9d031512ef190c1246d248d768b116acda055a6c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `bbfab86c60053b7a6dfbdfee7d789c5c866eb4caef15ca3ce5bef91fc7f5ba06`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `fb2d44b2704105d97b59e148145efb1adbc7684a3350873e36c9798825317166`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `1b02fcc352b0d3b1b107036a5edfd6143a8461e1569cdb80609eec92aae192ac`.

## Independent review, 2026-11-28

Go deletes the destination key from the selected row. A nil receiver panics, while nil maps accept deletion without a write. Lean uses option-preserving filtering, with the lookup theorem preserving all other observations. The control rejects a false assignment as a substitute for key deletion.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 492 exhaustive two-key states. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `0d4d81e699ebce6eb32312519ed9fb6289dd4b81797093bed5b35d7458116fe6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cd36155e9aa98b3ab51a09cf1b84375390d0f58020f46d2564609b26e344291`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8941ac6fa5c3390fe49e53234d150b0f5a5497e503226b1b75393980713731d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89593585dbf255af9dc81c8b99179cc824897f7c2c3e1c8d0297f0bb49c2e906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f2330ca2d54aad12c37005796683ed0cbe4bc0e5b626d4126e29d536a7fdcfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb03de7fee102260df99409fa62447acc1518174221539b17b71b19cc9a1f00a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22356ea5584c4c8a5d10220f4cf29254c6468e7125f537417ac7e81d8fd8b702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `524686f88cbe7385c7100500734af8d974bec156457d490c8828955f2d12843c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60c2f1c26a459b146a02ceb68f6785ee4c76ee7508f29a395fb35698da37fc4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0ad0a7adce5b26fb1fb0044f13200f4d30011d0513921875cd0ee3503b3d0d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff63bb83d2030097306916781fbbbcbb2c6cdc37a33215564103367535a75b8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b1bc8dbce430dbc82d0e564fdb904845387c0c18b0ccb967c5a398b29cf332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9cf701a1fa704ed9662fa414ba6896dbac429e2c7dab2e7fb8f94650a462b61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `618b08cfe03e17ff0577baf1ae0d32e3bd46430c0059feb3f43aa112af71452f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb782ee631b23fc8e932c7ceb972d73783759455e9b44e61a272be97f5e9dd5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03efc3c87eb9f376826baff71a4cca3b97d87dd76f5d059b433ed117848ddb50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `401583cbdbf9bea4c81eb1ac44f663c155b21bcb7792b9c1214ab6ca3e8a535e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5e471a6e7b2f7f634e05622309258c9eba1acd1773ffe254455a133754e4aef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e9c55fe4aa4186b89a37930df3ed5bae8411dbc3d17e32adc3d1c385394be99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc452795356b52e3c821f4f74846b2e5fa7afc0e39f43e44a620c48381a1b3de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75e25baf9c02b3f0b87b3dc783375ccce0aed8d7ff56d86552a41c5fd229d9b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dba6a4e5752acbc528f9bdfed6f62bb4390c61006c61f483e6059e1d3e023ece`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ca110c905944f2640720b92f222986090707cc99f204910fe692664d98aacf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4700ff97f2ff4b5fcdc3aaabbb7699fdae91ac0c0fcb91a1e5fd97116b0e806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71bc435cba996335f35f00d0f92708806cb4d60b1c6c9f5be706e4f24fe6b760`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59a77a1634b774bf357295e1f313c95b14fc68e899f7504db20c1ad5d9f602f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c02eb2138901595c3942c7ac230d71b1f44ec7a2e53d6d799fa38cb89b5712ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28568bbeefa738cb6eb99af3d53506506c318211213b25dd0dbed8e9b7f306bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6de12df3d87ec3382649fa5366545b714ba1afc26470b5abf5f434c1a5717177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3f8a125aa1e744b21f02f7f331a0d19d4c5797427d046c0732bc1af18c7d9b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbb021d18c39e30ce1ca5edf9d14bff05808e576d4f0148f48be1f14931c6128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f399a1231b1c9ecf828619e13d46bab03daafdb40350118fa9f9d0d9592feeba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c6e727430ff4c23f0e694294b5ff96a6eede069a869758b39d60b65bc65fa48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb1e2edcd2558afaff704e8236396e0f9901f0077709eacf2c5e3479945125a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa8e3b591c36b4f1a4e0b978a678a293cd19d64e8f233d766b5c879619b85092`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6e1bbc1f3e4b9de71a2dde76fd39f5e40b8c43fcb4de791fb8db1904d4230f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e94f23696ba1362fd212a3bfa6906ca13e4a63b9f07cecdd4fcf216f520600f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13beb20abb9e9e0f1701886c97f4d3c84b341be5935cb8f0384973eb3693c3d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1af2ddc7f341af33e27d652c4be64d9e3b77c9da65b3f1e4c6177abd2ec1569a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac61e9ee566b8a1bfcdd4113e900e2e0ff61fc201e59b30789ee3aede06f4bd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e71c567b843f4d370970e2876e61e10fac873a6dac6c3f86b199693a63b1f76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e76510106b7e3c4e067fcba3587499af1a18e581553781dc025bc803d10bda11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4402bd91250a883dbbd4855a2fe59cb19f2554a6a26e18fe835ab12757a58085`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90ccb6609ddd74a8243123659621e42bc9bf6910fbeebec51c1f1969a717f62e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1de1047664dd5a385c3aa3264c2b854b071bd026da5d1f018f097cbaaa64effa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d79cd4275f0ac6d2d9ac44028f941c7cf888ad97fee5c8116553f40965a0e323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8495b084afd35052872f92c6fe2c49ce5ebe81420e1b1680ee009f6aa8918769`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `238150c25040d31c8c90c048875a599c9b2a164d983885ad59eb5ef22c6ac7f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea41e7062a26250a632f865a7781f28477c6756720f29650bf0ec9335eb8ac01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82aeece6de14f9b0bea25df8665af2d816b42abcf7ebce4cc720f36f30dbf764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12efa0785fe44dc7b89b7294d053cda8af6a5d10c13b973a3a975f35c253d5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8c463fd7c2317c1758fa6e3d1e72b874de569e3a27c410e61c20221bf69bca8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04e6458d9b5fd791b0b03281288291fd4413f4f19607462b7206eb76d1da1f34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `426291adec31e3ed99058809399a0b97f68343950021147faf33fbc574f2cca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25655d17b7081d9a42a129242e310db93f5e9aa5f26b14d43170cdc7ef7a9515`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77ae44ec7e851daf9d11987e3502e07bdcff1f570685d25482be7b5858cb3288`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38f3e24b4859041377292937c3bf5924bcfe96005b464734a75a0d1dcb59685d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c256c47cbfc13b55a6c899c34703d6cf46aba4f7d2064450d97506d20786c0fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a08efed91f399304808e3c5a4999cb777903d56685c5bf0e0cfc3572a116c82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a6ae48eb0b74a98f4a74c217391d62742914939b94bbcdd72a23f5f6bdf7b61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46ffb7da6f7ef8f165c947822137f28a8f1e8357dde0ba89788d5884b7e16477`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7549505ca5ab282f17907fcae15fbd3809ff9275e5a21625195e58efec0f92c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `027d94e4c149d82998d463bc620dbc3aa046d3f141046c720fe93033b8f364e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1fa90bc44e4644ee6a40da2cde09beef98c990e70ef5ca282ed32f221259ae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf80c4d6346ea41d5b92ac65261ca9f0407bf1436be674e2b68c8871d480b214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d02d9cce025978af9615662e3f65ec5d63c59180dfda971fa74b7064e42a202a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33979b903f43df391d4fa4cdc1f9e5c3e0254fd6d060892aaccd876b1eb3e8c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20853238a7436fd975bdf9d776454c62b6b42d94a0c1a5ceb17ad7c2235b2d96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8d2f199e12f67768d16b12a7565eb4744eb1a4df71f89f60c0623b38c8ad921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `789a547793cd72af5c070f915bd00b1f16833a26baaed65a6f44c8f8f0ddb6a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34bfad1cbab1ef9f3842f249986c7f1d38d6dc6ce53d7eef8e7de5101d7db062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb23f4702f5b0c1fb24182cb4de1651b885a0cd728f9670cbf7c2658e79ea7d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd1efe1aebd0d162f36d466cfc84a1f6b1035f2304cf5caec68c891c78a9c5e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `309b17394982c743031de77c71ded858a2b32b762aabc50191ccc109da2ac3e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c05522d1d2197dfaa11439f439e4faee3ade1e27538d340e13f02f2dd6ffae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eede425aecb4af6483748ef38741de256aeebdaa3e9e15ab531dc18ea60558d6`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `297fa3e5d7e2bb9e58db511ed2a5ce7d74ff3e06540285c8c9df9f9a35cd8243`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e21bb75e9061d5127f8aa0343ced920a3c26e6b0180502294ebe35cc5118b70`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5bc0c7c00c2fc4ce667dccf42f975535a0a0624612e95963674b78f96aa94233`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `881e95c847ffc48dad2bc47c6734fc081b48b660f9024590012c7e10d8f2479c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aeb2805a6cb11663968e21b940a08341fd27fff881b11e9d83b8042f29506c68`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ecfa3b327ec64c6107b3f0ef9c0cf3281662eb6149d7aa7824b8210ff0d6c15`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7fe4127f3ff5ccfc3eaa23a2f7589593beb68ff7f1d88654688d28ec2b256f19`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `748ab52b212b2e32c2f2f296b64cf9f1aeafde412158b854aadf95db33562ade`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df465d5715ef69f4754c8423178b46ac272119add4d74ed6b33f7538daa36b50`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e459b62a9ca2d889cbd40670c7a46441c2a3cf5bd1e1220c50c203966fbbd42a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd5bc2e9d43f3d3893be8ded0036acb76fdbe7a0c466f29bef97f281e38101d7`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `264f6b1454a77a6479972cde6af5a66c1fff1f4679322109fd11167f8fde48c0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `728d601fb2b35aec7025e85c48beda38af8cc5f107062564a2498e8a55290bd5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `897fdd346f553610bc6aac76db17161813578b45781284739b3684e4223e9795`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b408c75c726ab2aa1ee426ee56071ff4a4a499bb7f903747424a4e07de85261`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d5813662bb42a5c092437b6424a8ca73b0d1c68fde41c59b4d8a49d36b7e012c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f086dc7caea01f78d6060635d466117bb285f5036c05bb63a57abee9dd3af046`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eee9282d4558e9f053367a3b2aaa125cff4183734587ce242b7ef3e9b83bcb31`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98ae8e532f19f7c6a99c337238c418edcf509494b3db490810f648baf00299c2`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af6a80288144c6f177b08ae24908b05e53152659a77542a356999fd72af80e68`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09a33552756c59077f47bee6b7f58961b7c0dabf4aad76ec5fe8d3bd25787e83`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5bef8be0546370bde875fe52d2d9d243a5a1ea6d1eab3f2c6be99ee42ffca9e7`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4371b2b795dc6aad13a023f512f6db724350d34b911a507c51ed0e9f96fbd133`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e56d23f6ceed7cee418d419ac99ce157873dbd958a79c320c3bd44a0cdf17d9c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b076004749eb66edc32222766f8bc861be9fd2ef07f8e01ac17433a62417e82`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41aa3525c0f3b754193532afdefebf660d7f026f297c4879f87376ddacbcfb1c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6af89129ec7f098b95d44b663716528277bade9058a053fc75a276cdfcc88f18`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3949b9bdb0e16d8358d13538199f471638b137d439ea4a56c1d85214c04f703d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ce1069098151d112f1bd5734d512016182a9b985e1b9fa071022d230ec419b8`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebdf0d0ff3713af04843a05b47b33c4619fac962d0c0570aa38391217511d70b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `315d2ea280d26c044491d3704ab36644235b5a6fef284bbd199bcaddac40b89a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8bb95959306a92a08b258a25efafa882673ebd49e133db135ce681a84a76b812`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f86438bb0567ef29fca4c53bac96c21e46e3293b6b66cef0b0b6cac8ac98d3eb`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfb8edef2f9308d22f57fe1c6d675d6ae373d59cac0b40f8d0cb10f6bb823722`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `159e210bfc479de6e4cc24756b95f324dbe9133be45e70a73b122d345b5da532`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aa743b904e1d3de9af2836d2f8eb814647849749ee744483b352ec47c53c6458`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b10838468ba54ef9a018047d2d8148c5484ccef89381b8d9740fd48bb640a59e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `55ec03890345c09570104f55aea4a8048c2bb4da54960e8946da134a666bcef0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bfb032d26a4a136d2a6603ec504401f60dc40f7cbec5f1bb414c4bdb5e5b9a0e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e5c3ad8a55381e087d44b4d8ca654798e71ecbff1777908881d9b025e75fa212`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `66e8003c5fcd6f976f0c297697179912d5d8769735a97d6947d314dd29bccb7b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7bdf7fabe1010a911d94e5aaa10f495ee2f2bf88486db5398c13ab5f7310887f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cc07b1b3245831dbf1a303ff0875acaacc6c898e77339626d0f22e19aa827613`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4f2b1261e772465ea670df4078b9f8fd18891b6b831079f6ce98a39c0c41532a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5bdadbd05481fa1b614f3262a3d522a0fc3f6e6b694094e27a74202ea3904056`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `30a5b070f1bfb66cbaafd882191eb348779cfca11bb69939c5535673ee64ecc5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2101dc6ec04bf513adf81d370a6857a26d0a6bdff4c3941a44d85838feaf306d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aab5bf8d2b1f557e344bc5dacddb4d30bd0644f932978ef2e098fe0a89ea5b20`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5f52983a17acd43c2bcf40de172d2b00976d662031557d68c3c84bd27843b65e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f62437764741b4859d4c70549b68b6702b070bc3cffde4c1e79aadb242578220`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1d5e3db5d331e527e4025a981f0fdfb9e67c6122b21dcaa9ca9addf8aea3674d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a75700813d3b52ae16997558931769fbca1da42d4f28851b0607ddfb467b3ed8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `021f831eae995564317db4b7d88a52b691a08dcf106d5f2d29301b86e9f0f6b6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `abf48c6f064b9827622dad4c5d663ebd32b6fe9bec6d036882c3d58f7475250e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2efbedb3b8c8ef369551c63151b4b1543fe62924c9eb62b7e70ca4521fd009ed`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `f3411487e42efe6d0b3bf9f727cb0636757f40a3075c788210f7b75058d713f1`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `fcdd21b623c36b60ced7f5ffe0f6633231e2ca9253caf8cb1f2693ba1d093f6c`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `d046f5e1a02dd0bf15404a3f08df87ec50e68098a5c44bfae378b70b5f0ea8ee`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model follows deletion on an inner map, including a no-op on a nil inner map. Its theorem distinguishes removing a key from changing its value and captures the nil-receiver panic. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/parse.go#L75-L77)

Pinned Go and Lean agreed on 492 representative map states on Go 1.27.0, darwin/arm64. Removing b from a row containing b and c preserves c. A mutant that writes false for b leaves the key behind and fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `c438bc5902502c5c249988c1049be920679d58191ac09cac398b90604c75a6ad`.
