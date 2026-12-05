# Independent review of `image/color.Alpha16.RGBA`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The exhaustive scalar comparison and control cover replication across all four channels at the registered width. Returning alpha alone disagreed on every nonzero input.

Evidence SHA-256: `0368e8124b12eed323aeb350f1cbbd3ee67652b19de768a7e81cda10d7d83be2`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `8168498e027aadc33c0158890efc95bd2590cfad24d89b2bf5965ca57ef4df39`.


## Current independent review

The source zero-extends the unsigned input and returns it in all channels. The theorem proves the identical natural value in all four outputs. The oracle, Go, and compiled Lean agreed on all 65,536 values. Returning a nonzero component only for alpha failed 65,535 of 65,536 control cases.

The differential and registered control replay passed on Go 1.27.0 darwin/arm64 against the pinned compiled Lean executable. [Model](../../../../lean/GoLean/Image/Color/Alpha16.lean) · [Comparison](../../../../difftest/image/color/alpha16-rgba/check.go) · [Reviewer control](controls/AlphaRGBA/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected zeroing the output alpha.

[Model](../../../../lean/GoLean/Image/Color/Alpha16.lean) · [Comparison](../../../../difftest/image/color/alpha16-rgba/check.go)

Previous evidence SHA-256: `e3e48b32bfc0316244912f98b6a62983b3d064b83ad1f984416d68a141acfd14`

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `900c9f76edfc13d5a8a3026fac6d6ad70094663a4f5b42584866ba246be36af6`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `61606b46e943eb1879e2bd2adc601afcdb070d4720c3a3403a475d303863e6aa`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ace032365f810df25f100064de7cde0ffae9e9e7625410df180408ff43e07908`.

## Independent review, 2026-11-28

Go widens the uint16 alpha to uint32 and returns it in all four positions. The Lean theorem gives the exact four-channel identity. The oracle exhausts 65,536 values and the alpha-only implementation failed 65,535 controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations.

The preceding evidence digest was `886b1a9c4c86794c1c2a71678e6e2ed575ced339e08fbc2f8421ac7baf7c35be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb4a835f236bf1b845ffd96642efead9859c333601b77431bea4ab29464a33b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c8a42236badbd2e7906bdb443365f2f570e93869b10b57f8d10be9ff992534b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e37babbeee014c118f8106f38f8a60ea0d79b12c6627495b4cc07fdc5ca6508b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `130fc56ab023b58329ac180869c566d9445d3f924e1c0673948271756ad8ed61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24d3e6d4b71b6565d41b54215ac8e7ae89f25398b784aa2b2d7c15033b103be2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ded53799e5c782f5bc81895a2032d9ae37deade947d25bb17c61387bcbb5f4ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6229fe739224eb177d4101c8ff9747d03b41dc90f8899114d7a1cc5c87ec18ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dafc39476f2e7c056f7724a2eebf8f95ace4533460439c4fc0b00fae8eaa09f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ae7b012b25ead709075119e7c33fbd25000ec541135fa986b6155b4648a2833`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7b44718232837efc7198da98b760844933f0972cea967ead61df03c1571affb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb51c3c59585408550318099832ff5f4fadb67845e17745d9d32bcda0edbe683`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea03fa15f3af50a91b32f0bffeadb5b6eedaf4b6b9da7aa4ff30062521a062be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21a27661fe7da0038b6808bd8d639b9df5f2eaaad56ae51f190a5627c2978f55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fa091a740024cd9007a9170ec661507eec5885fcf9533990749200291926d17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `704f5e4757155ceb1336fc291f16615510ab6d44f8dd711569ebd46a5e73e8c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b18dc9b17576074aef4dfd11d4497808ca567bb1c2ed912270dfebd13b91de3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51fb3faab0dc553646cbde8108fcdc35e5edbf5a06f3ef1322ce7da441c1be3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8f7ec40a7ab8a5939fb025f755296fe56450d69cda7b08c0c178680e777da86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `075337405eff3d7f67820b39d535fd439d355761967e02171d9ff41088f00fe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961c292e2ee99cec3733e54d5dc155860f314655996bd23e1201c3e4f71395ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53b8dd8c3daba8c236d68cd626a04527bfb4a2aaf01bbd272e862b7e61ca212e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddc4e31ebb922cd54b8ee02dbe927aad17859df6fdff7caac662988c2d92e2e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67f3f14ff57914263460cde5092ef5cebd91e20aca8f23fa3ba53e0acceb98aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74e5d77b51ff476bfd22f53c44be5c79301a448bbcbad6903fd881eff7e02511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1efc370306233696dc9fd870f25e53e4414faa67bc71b4f4bb2ce56ec24c273c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c22d7d11f0c2ef3e383de022992ac8da51a40a539eee9b49326f7872ac24100`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1730856518b61f2fa5c9028e7859a68d893c9f2dae261cfcc0e679727aa9ae8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2e51c7e46162c9cdcab150866ee020f34209458760ec4aa954d0593604bcebb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f32c242707546351c41be7fd7c9d07d31f2b3ae307bbf66f734202b8b9bd400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1393f91d1d508ab0416c663775164a73b303dee1841364b6c336959764c13e1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65b86dc99f281cf24fb2d7b6bada56e849bd68740ae9ce04d3a881221204a566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4be47dea1fca7158f9cf545c300bc6cd2f2f33c27a2bde751aff4f863ae44a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8907ab4fb2ea583866fe67c4b6b9a73478e5d934398989e3850021b22d16ab08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc4083c1aea31e9c22b9a51f6277c3a7b6211bdabd8c94999719c09996f95bd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5b4967c52b6ad3fb9c85c25412b26059b5c7c2687680b4248fef648414e8ac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aa9a364d94a6e1528b72fd32edbf21c907ce339af461c6581b36311a765b62f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2110e3ba049c72f7e3bf0c9a1803f84c621226b3e725e6458044bc39418b23b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aedbb57b8def007bfa5a0bab042de4e15dac671933f6e5d22119ac0efa88d2e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47f052c6360731135bb317f1c98cd6ccfba2dcab5eb19d290a2ca1c3a96f809b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0564cf2c1b1d52a8aa8633b5701c4443b46cc8dc5e7f00a3fa005c15288289a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d52a1006cfc5c40c6787404161d812b3cf3db0c4a96beee831c682e14f4f92d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e155f3fc47f4c509b06f60af33dec10c4e7d564eba3b32e79e6ab6df0be1d4c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a01921a0bac06de4f152c9ea66136e4b987c9a2e80f734e1f276d581b5fda2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e40732f18091e5ef308a046e29e52e793d4efa1762f32fa2065827f95bdadc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6cefad272588acb0f108a8b99617c46cd2b1b6d8a1864c3cadeb87206c900f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29c6f3148d8aa06e306d3f02b6136249774202fb00478519259e5bf7af35bf54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e1081fc5356c1c5b2fe25ae4873f44ccdbaeb33c006764cec4f95aaa6b91165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e5ee8fc86a5aab662adae2d8feb4b5b4411c0db62b092a41843fb04d6116149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7713715e376eb7d5aa9af3d3489cacd372c644661ad93940f59749e9e8492c86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d88f3360c85ce1b82088751c669e00437089935e72cc6c7ab6345424d5d870f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88e716b32b0fa8932ebe08197f78954ba2473c8f91642d7a77c1c08b20e21b95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78544c78cdbac291eac9df62538e68529ebb360a64c126f9f0d4742c98c94f98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b1860d4d28db619b7989b977d7ba302880112e3342c48bd0cf5f17969216dae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81e7762f229746562b3c1a4c54928031f1360d9aaf4d51ff04ae81b1dff64287`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ed26c924fb6c2838c376e66132b69d7320488296d53ff74d9f266e1b67c9cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03ef6293858cb3248816e2f7bd9be542e0257d9302e781a11333df3a48159fba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f7b648c7188ea6e9f576662fe097b6592abbfe740d21a8c6d288836839de435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a213f0f335bab9dc5421364e48feb4cc64e7c6b996016e039f3e2b30145b4c10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22f846a3a6f42e4bd5bf1ef46e05616c5f554d4ebeae775d0ce68b422d8a2c7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `595bf8cfd1f813cf7a3823283a007b3f7818a215acfe862434baa87a543e80a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fc6a868f3c56b8351c660d43d502c441a050b9e5c9426ed8d390537525e0208`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3441346b3e9da7bf454db9d85d6530ef07469743cef65ed0a34d056d851cdd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `724fde789fa5307e1c44c96b03476feace78daf6c9ac2844a85c5abc5b021a23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffb109607f6d307619a4438297f892be29c296b4f87997603f214270547415ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48acda33f9edf91389045b1b084d90ee05444aabed834cfc73c54112f8d0dbe5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8e4ff556ff539910fdb4153cf6225107c75b3ead38a37fe3c6f7d3490f81e24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57ebb319cd7a73a01259b51da37d009f269fff7364e7f18668e4a8485d64949a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aade66a27207c8f1e8fd68672ea4400913205b5841029afd06b875252162aef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6cb40978f285346d2ac7fef7ebcf107a0ecf2ac1a2e2215d33c64605cf6d1d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `473e0e7dc3e6429e6a9d016f02aed008cd313511ca6b56ae2b1a53fdf1d3501e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d21941a9535b6bfc570cc601af368bf1f2b85dbe1324357d9532a7b375b3520c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db07272074b4982cefb57ac8029251d7b34ce37baa550dd3038de353dbc66063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33b20b7d9384324823968d9c5edb62b86a01489d9fd9c8fe2a2cb21c3a7cdfc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da678626e9bf52f0a4fa792fd1c3d9192b77c6867068adbd6789d6beba6a04a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7f9ffb1d60e5a9fd1c9e64db6571fd1829ad6d95891e5eca31b05925b87a355`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63cbbc30a1dd851aea7592a97cb8fe7a28f8126dc568c3afc8aa18b675543984`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `759d41d1a7697aba9db7d87b0a7d576ff689def77d5f39816af255a92aee4278`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20771d53215f16e6e453a30cec07282c212e314bb82ad4e3191a617c8bb2127e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f91944f1a4e8e3023542fc86de808a3743030d03ca1de19ef223c04ee16d672`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1b1a7f235cc53e42d7f9d1fab5b38ca20bb2ebd8cdf9e92e5343244130773d1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4dcd8aad4da9ca2a16b756e443094875fdcae37d32a04692f9ce6fea86e3afe`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a1ff58da5be59d5698cd19c0816a3ed29bb03a5e54f17e70f69e5cc384ec6efb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `65a495ed37c56dae253a2b4027ff2c641dafcd305c2a6590ea4b4672a8212ef3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6cff573a4d0e0c83953762a18bbad8a967b6fbd2f24d3e2231958cc457e8a5ac`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70f481308b917ed51ffa4d4b95e5334f351f7ebf53a9028c2a68205e14b739c3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9fdf64237a9c74254396b6419c3bca8ef2c7e62c747efc7ac254dc912866802`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1fac2023a554aa615f4d000dfe5e7ae150b13ab98b9ec25f5389d9083cc7576`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8da57cff880ae36bbc1b5626f6424b6846fa193b1f1deaa1808b2c860bb6d2e8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ee9ef4f3038cee5e74c20fd1cba4563d53ff0e2851b74cf16a9838ce5a212f2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8161967a6cf7878993642e04d4f2d408a8fa1fd31f9c526790c249830a556465`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6cf528192b97d595f20ced0631769bb4a129b40a13cc3e068cc7ffeec490b04`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a20a2f139186b0e9188a68c3f60150fae08c8f13aa88e28aa7396bebd39f6be9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fe1d6b5535c81e4810d90544e257c3653a9c7d1900fd5bab13f11b21fe03926`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64a80f13d71791f502e86ddb789a2c7c51a7f50223abe43a4f2b2e8dca4d8d94`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f41799ce4b1e2d755ef5bd0edc26de2ba89071545c82537244c2abbe1c5142a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a3378026beec75b2b8d81bcb818ee492cda4d265b97a2079f760ccd8e76e9f6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa9859d9e367467c425235225529aa3aca40cb93f59e15feb54fc72d252912fd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb54c4405a9d91756f5deac59b43d0f0fb931300a760ae85700238921269460e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bb0c1b213e67c56baafb363ea6801495fab2b1538c2c4cf71b452778d4efd2d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a9e8ac56b46a10e0bfab73d53d8bf0b17a5135d6784c5bd1c974be28aee475f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a73f65ece62f76f7369abeec63bd2cf8ab1cadff2dd0e75edc7332dc12bd40f0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a3546e65694b7c057ee5599525f527e103d45106acc2b58b32a062261cfe0f6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `905321fa95294dca250df99fdf8ac4a429c407f7829d8c3cdf01737e2093ede0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fed613150b174a0ffb3e2992e3293d78710fa2cd2ed1dad929c376a099a08eb9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d9e03198e0a3251561f490fe589c6a62f07d257847b7b64193bfa227b568c62`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2bbd8e3c317874227b4f06647b6f93eebee1ddc44e77df762dc0bc07b5bacd72`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bfa54c7ae55ec83643120bcab07ad68c625086c79dbdc8f46f4f79915d62d58`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d311cd3b12c232616162b840724ca18d69df7bbc24261655830c0f6d729b6d3e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8bfc03c3ee615aa1bca3454f87debfab36d87400a0e6c9929235d2761dc4a28b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1e6a0c33f054c85eccbd752ea92b9724ea8fa6136b7fe214447f33b05cf5919`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99aac9a73781eca434dcc230356f67f7358ec3c7ba8c98e35b1069ce1ccf5abd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5cb84ac089761a91b6cee04f370485ef6aa65bfc5956973e9411ce4ab04bb0c6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e07ae4d0e524456873cf82ba1c2cce54e347ea9ce0b367f1beb925001b97d82`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f2d1a1eb40673b425bc9122c3d6dfddfbf024fa483609308a811dfa48c82b39`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `add88ff85656f33dc48b0158b3a1c5f6001322955b3d47da41e893ac401649da`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `168113fc66b7efcd89e9187bece9b9902fb30f969d2890aee2c3676c8b537845`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28e7a09b246b94b40fb27bdddc0da6b0790d225e2df187f85ca338cbeeffb6c2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dbee278c6723614895fc28dbae35644ef094a93d1e66db87c8d789af95fc74a6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f611c1af1099d18502de29095cc6aa23e5c7b8e37265185e2b35f1445486ce2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91e609365d3c94e4c000133387693e1026d396b20047a69db5b75590b4bb678b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `04744a81e60a4fd16bfd7d7da8fd6bdc45f3d830b6f1932bc13c2e13957ef42c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4e6972e0b81d63d43cd5357b686eb895d040f02ff43e16747a299d1fd067975`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `73cef8c107773168eb0d981133129b27e56915ffe3cc365e88213d03358b9240`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c3ea6d3fcdb109cd7510e31665291cc781ae804ff28a7f42e5bd9e0c3c3ce39`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5649e62af06f119d064a9fe20fdd214eeeacb15a4742680e0d5a754ef2d4eacb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ae27413e3d654c9d1d791300154e7f766ec0fdfebca93ba892928a9a5361088`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64795b11664efd1debf74ff1b362e46c8fc291dcdffb139934a4e51a0d8a18fb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `image/color` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `430a0dfdf40a9cfc1b1bc654e823f32ff41278a16473023866afae695852fda5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7347fc8ef9e0ebed69603588125f3ce6ef311f4419828c8f33f99a4511fd21d`.

I independently checked pinned source correspondence and replayed normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `1375fa3c9fb5e294d160bbeada01fed222c2e5f16b248b3e68045f20ea0ff6dd`.

I independently checked the pinned correspondence and replayed the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `494d8f1ae6bc03882bcf16390aa0c07d2a5c82a6043bcf882850351339a6762e`.

I independently checked the pinned correspondence and reproduced the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `a11c16bb95e997b8eb385fecf75864fd46764c7387882d6eeeb4894234db9b34`.

I independently rechecked the pinned correspondence and replayed the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `97d42d3438a35a2f9866439e6e2d3c0d81eab0fc2cd6a79663d795a2c19c249d`.

I independently rechecked the pinned correspondence and replayed the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `1a43dd66ce870eddaca9539ddf29b12844ccb669ebf2919d3e533767b674602a`.

I independently rechecked the pinned correspondence and replayed the normalized `image/color` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `4cdce77557d36197c2263d31b490962c1419cf5ef7b5aab076b9cb9c258af58b`.

I independently checked the pinned correspondence and replayed the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `a961065c33f465a611b4ae69993d07f5fc1af6abe969b736e1721a9731067753`.

I independently checked the pinned correspondence and replayed the normalized `image/color` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `8f7219b6bea78049dcb700bb9a8a981e530ec0786c481b1183893d572977f85a`.

I independently rechecked the pinned correspondence and replayed the normalized `image/color` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `3ed1fffbff8e984b7b012c24a9467bf80f80bcb442b12df225c4f4fc2562dfa7`.

I rechecked the pinned correspondence and confirmed the normalized `image/color` differential and control results on Go 1.27.0, darwin/arm64. The preceding digest was `321f13feae8edae5775bac472537a5a59e3da151798de784a03d704449ba5a85`.

I rechecked pinned source correspondence and independently reproduced the normalized `image/color` comparison and mutation-control results on Go 1.27.0, darwin/arm64. The preceding evidence digest was `576f0f6138557ac0609ec6b1a7f742ea26d428bc2cb823c5458cc6ce079434b7`.

After the next coverage batch I independently checked the same pinned source correspondence and reproduced the comparison and mutation-control results with the normalized `image/color` run on Go 1.27.0, darwin/arm64. The previous digest was `ca4dcab1ccba5d0edc6a7cbf665f0da2f447c04efd9ed9b501ee1a8dbd51e4c2`.

I independently checked the unchanged pinned source correspondence after integrating the batch and reran the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The run confirmed that all 65,536 inputs matched and the alpha-only mutant failed on 65,535. The preceding evidence digest was `69e3bb50e4d95a05e604631f42939cce07363418850646c83f4505340c8819fc`.

I independently rechecked the pinned source and reran the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64, after this coverage batch. The comparison results were 65,536 inputs matched. The reviewer controls reproduced the expected results, including 65,535 alpha-only mutant failures. The preceding evidence digest was `ca564a0bd21680c92767d6849b13e82cb2a443bbe23003d90c6a69802efe0b80`.

On the next integrated batch, I independently rechecked the same pinned source and reran the normalized `image/color` comparison and control on Go 1.27.0, darwin/arm64. The results were 65,536 inputs, zero Go failures, 65,535 alpha-only failures. The preceding evidence digest was `37ec8a89ea80f3524d4f92f2eb6084e78bfe6b653920e23d0b56ddd9113d9b33`.

## Independent revalidation, 2026-11-26

After the next coverage batch, I rechecked the source correspondence and reran the normalized `image/color` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. All 65,536 inputs matched, and the alpha-only mutant failed on 65,535. The preceding digest was `d4897f0d392d47279d4a0b27ead95bf866d327561a38609a9e36119ae8ce2ab1`.

The shared evidence fingerprint changed when coverage was extended. I checked the pinned source, theorem and comparison as a reviewer who did not author the model. `make diff TARGET=image/color` passed on Go 1.27.0, darwin/arm64. I rechecked the uint16-to-uint32 widening at the pinned source. The differential again passed all 65,536 inputs. The control reported zero real failures and 65,535 alpha-only mutant failures.

The preceding evidence digest was `fa22ff184a0b5cec600e9549a8fd63c608a90f73d0b1e6aafc64eaab4b79bd66`.

On 2026-11-26, a separate Codex agent that did not author the evidence checked the Lean definition against pinned Go. The model zero-extends the 16-bit field to 32 bits and returns it in all four channels. The theorem proves that widening preserves the unsigned field value in every channel. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L109-L117)

The Go driver calls the method directly and compares all four channels, along with the Lean output, to the theorem's conclusion for every input. The comparison and independent Go control passed all 65,536 inputs on Go 1.27.0, darwin/arm64. The control's alpha-only mutant returned zero RGB channels and preserved the expected alpha. It failed on 65,535 inputs. Input 1 expects (1, 1, 1, 1) and catches that mutant in all three RGB channels. [Reviewer program](controls/AlphaRGBA/main.go)

```sh
make proof
make diff TARGET=image/color
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/image/color/controls/AlphaRGBA/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `b899cf87927f8b3e702b31dd03b20503a7a9c0d648be44ae08e9fdc2a820c93d`.
