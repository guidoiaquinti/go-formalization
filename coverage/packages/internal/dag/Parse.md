# Independent review of `internal/dag.Parse`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The theorems characterize syntax propagation, the empty graph and the single-definition graph. The native oracle separately checks general reachability and definition order. The control detects returning a graph without its transitive closure.

Evidence SHA-256: `ceb6c3405bfc39cd91d5dbea41178a91e5a1b9f4e1b417e605ad6d51db29e35e`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `c9e3be452efd77112fd9c071f65eddadc49fcbaa519756210f0dc3a8e549dd4d`.


## Current independent review

The kernel covers syntax-error propagation and the exact empty and single-definition graphs. The broader comparison checks insertion order, closure and ordered diagnostics on graphs up to eight named nodes. The native control distinguishes transitive closure from returning only explicit edges.

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 12 boundary cases and 20,000 each from seeds 17, 2718, and 65537. The registered reviewer control passed. Both ran via `make diff TARGET=internal/dag PACKAGE=internal/dag SYMBOL=Parse`. [Reviewer control](../../../../difftest/internal/dag/review/main.go)

Previous evidence digest `990f26129d744d7b7e498100e86387fd07c3463d1e5de3a8e1141879305d099b`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked transitive closure, empty and singleton graphs, and preservation of the syntax error type.

[Model](../../../../lean/GoLean/Internal/Dag/Parse.lean) · [Comparison](../../../../difftest/internal/dag/parse/check.go)

Previous evidence digest `30c5acfe8a8435340af9f978903cbf40b33cb5dedbc589c885c65965e7c7321c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `792d8e8ec652872e8a707f3f0d825faca1bc8335bf70b5e2e19c37df74302421`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `e1aede683a6b46d19d813be3deb33555880ed92927f378757b7e95c3002125d2`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c540965509061b73420eae6ed67ee77e2b132b10d566f73aa51a8bafda4acd8c`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `a941f186495e967755ba10c83c8fd6bb4cf266fde8e571230f22f62c0788e756`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `5bf93dca321c348715965939bf693fbc61909e53c61b835a209c27e0ac2e3d7c`.

## Independent review, 2026-11-28

Lean preserves definition and diagnostic order, folds the same closure traversal, then checks negative assertions. The skipped missing-row scan is vacuous because only previously defined nodes can be edge destinations. Theorems fix syntax propagation, empty graphs and singleton graphs. The differential checks the full graph or error, and the control rejects omission of the transitive edge in a three-node chain.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 12 boundary cases and 60,000 generated cases. Samples used seeds 17, 2718 and 65537. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `a924bf3f133c01bed2de3763cac471acfdaf8fea0488573dee66927b84620a1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7deace07bb8ffc8911d3a87d115ec462968b7ffd56f4ce6276dc8b4d50ade17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf33b00cb526d0ae55d6a1dba0bd261d90076102b2ad3426d0a929971b94366d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91709d5932d0456f4d7af293ae7529dd0ac909866e679bd52dbebd6288c605ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d22d49474b76cfe4198beed778374399aac0db536e69387fd0a27d1c71fe4e2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f754883e49c14499650ab99f5d12a0aa869bb895fba2ad7b4ef777962e2e48e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9247c82f8b229e34e6eaf0f7e40eb7f70942a47cf984e2fc31f96bc01ab2aae2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d41bca3b3ed33c198a4b5f23a583d7990f454cbee7fafe4ed7f3f4ae4851f4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a58eadecd6c4deffa8c0bb7a3369509cb2fd6c6c43cb8da752ea995c86a8fb10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8dc56eed25f5044cb96da465d4261273786c868007bfa5b9f806b8ffd10aecc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fea9bc0e8b7ceedd12356082fd6994d548652e8bff938ff653b3a90aa8d9797`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f875fd7273b6d7861e4bfe932fc23651f840c8e8536e2675d9b1f8d11ba940b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721ac0953b5d4d0d800636310a6571f6dfd59202887409357e9de28c73fe3c65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8d2c3cb158c3176f15d5fe35b8dc828f290e12037f7bed512770bc1bbaa380e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `948fb78792ab2f56dfcc6ce0243f7142a17bce0d60b5e5e14586b85785ddc2e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d9d5105ae09951a62235027e3468701864843c22fcd1570e79122262bcb012f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4839b60441c91e71bf3f92ee3925b384ee4d210adcc684237930b1400d79108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1dcda09602fb58d599c2ec6ae23bab8bdad387c11f541c2c0d59700e748b00b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0074cb3212125a13b360366791f6a8629166e87a36cb0c0ae76d5f1a508d00e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b86a1e141ba0a15b1e261b76808c50e4ddfa596c9386e211c24f2c464416d78f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64187b499f2ba7baab99ed84ec9a8479b2d09cfededd618b6d8d61660b9b1297`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2be8d41a85d3e1cca64bc6b52e911d8803cddb0fdc56e95e7efd920e303ba400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c7b8da638b82caef5015dfb2633ca0b20a07a48b9ec3534cff4f43eb9fecce0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe3ce3a84436b24e9914a7843bd436661f8c307c3320b48397ffc057a1818b3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3127411347e2448c4bc516971d78c1308dee12a545fbb14ac1fe17576b73738d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `661c574ddbca7894e44ce745b4df8e115e690f607dc8676ea5326a7c83406cd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27ca7c9fc388e3a2d1fef1ce914d01b69a980b1d08253f131c257415bb95224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1afdbb7c560c312ab74497da2b37be95240319a84bfe7f8a6a8931bc5b142d03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40cff3e6712cdc2266bc043a9e98f1c5d2782bc3e9dd21ec8ab05cad30b43500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b7a5b68b1664dbeb27014b15b0075cd6f244d3124e59445004d253e6aa6452e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acf373c0a5a35800f6012bc00920824354aaef2ee81e93b7809634d1d3a1461d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45a6d3330e5c1c8f4907834a4031c6bf5f1029868eb18fce25fd8368d2ff5b85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f126754e69ae5517862b05425a13e30914bb2a70303b90a9398fcd287f20c467`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `041f2feeebee7f3ff2f1b8277a808d554b35cf1424d8e319cca8623e2781a5d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b29bdf62120ffe72d4b3c576a1998f16feb08aaa4856705554f830787beb54bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a01ab0cb96c1e72a0612d6df323e014f57f1c3e09fe7f137954787ec9ecef3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a40504ab0a4ee5232aa27cd069f5b11f277644956c9c4191b70cb3ff322bb96c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8863713781e3dbd1651ebf02edcedc991710210e892bde7d988c78ac5cc9c06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6daa503b9022b5a41bba8f03a205eab38c1331aa4a5957706e7ceeba5fc3988c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22233d4a212f5755294276d9d375cca637aec7f6781cc0dd35a4f6a0d3c813cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `056febcac6ff09fd9cb25d7eba007ca858339928f9b32dce4b17b53712246e35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52eb95bed02c94a05ae02f533bef49fa44acb4ffa2e1303f69b39409450ad785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faf24402b5c624f43152f63f471412354dffef187b66c07b0f4dad841ce59b60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fb8efd4a0edf77737a180c67c587f6e282c8ff947a934d08882bde02b7a34e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94a9ce8c4b024fe70986d37899df8bbfad511d5d27127e918e35748c5f0f84c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43fec64b16ec5eadbb07e80ed85973fff702f82148d56c47f8222065f242039f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `049261bb86f12c195176d86e932296cd30a155ff77cd1805015628ff197de4a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eb592b8bf5ec74505f94906d3cc563718cd1ab34281feb0b5ffecf9bfa49cd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98a6fa129f0b5df7184902d6a495a7d448cf6e75a69893c3b87d4821f9bbee8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d0ad3977451c282b57be039c9c7563032d5743d4bc7380a53fe7ce7e7d6fffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d03bca0c3bcc9694fe2e9078905e212011f52b20dc6c5eeb0a229b70ee35f72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f756fc8c1765edc41e3c5b5ef9be3a3c04568c8d96d10dd543311ff51a89771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `245c1f5f16acacc2e22556e75260836a0f1ed68e77446d517149c54cc699417b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4725cda7b598e412311f6a10d61ea9f74c7170a886019d7c4174833cce1db20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73a47491d1b789e6d53f72a6a45620dada61902d284fee2f59339f0a1ab124c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a90325f562baec88298d15e8387208c1af7e41e95bc2a17c524b603de635e692`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce5d2020ab20239e16d641e27ef7bdf8932cc6988652a81d48226f1a4702b261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac01d24ff9d92b9d6ca1967410b1607526ac13c6b47314b8f192a0441a041c82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bea2b54b1a16380b090115cc81c1bc7dc8ab0f5eb9ad0339b642a2ce6137a62f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ba635da73381f2e58ff3c1404f395b17a31b22bb4e8574154ae4a5f2e3f449a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9eaaa31211a34d5f6136b21ccbcc9793e44e55a94ba89e264723cb0bd3c75b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d35397087379f9b3e922979d3d931dfe37802c5abe30a88cd768727ff79b506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4d5f90ece9888b89d2306a0c0a0458125cb12368f920a9627dffdf97276d430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33aa58cab57525e409af2be34262bd7bb30bc1c32bd17471b23081cfbc8d59b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfc191cc25e71beb67392f18cca15634a07fdf399ace348df0e2b0c4433f465b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9337db3408f16a6f22e9ee8137c0745ccb8e4735a36ca55c7fd5565b52281c9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d52c9a5e5cce368802bbfa8d1df7b5c1d983652d7785a1fdb18052785f647b7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721da0d1cf68ac8f0505b30e35ac0cebd3b34e6608df215a671c0561ec83389a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb4deb076cb625676131572029ba0a94f8f66d7ee25e80cfa6e573389076fa70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d34fa19199fde8431597dead042cd2684d054e610d025259165d4d678b749137`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fdbd25840b2b9f0e647ddcf1131c43c4030b93dc38fdd532ca43ade057c6c4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a01aa5ba6740eb5842cccdfa096e5163a84d9541fc8fdc7623601e3784e7caca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad787dcd4e56096bfe77187d263b402d947f9ca33d31c7ca5d34055d2757d7ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `808e90eb606cd92a758e5489c848e755938f4da75f03c599f912383597788052`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d9b1a7a033d4262a249988352205b77ebe71b34c084b25419e9222baf5d7405`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `547c0912a461737be4d1976f5c9f8fddb5d21c0388426b7041463e6f95ee932b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a426778d0bd96f84a94e260a5de93aa4df7f8a2a450d04288408f5c9f3a478f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35e7d5978307060bc14f557d43f32a1dc7c338c6d6db2db508c261f77f380d94`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9bbe3877483a1ba53ebb09df93b4f9f4217f03f6036ae9827e866ba4f220784f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd9e809cd8b74e38ccbecc4275fde8f86d7dc400e29a7217b9809018b7145c77`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2994c526a37e2cb56ce763465eface4cb820541bc9d49a6c8ad6149cb1512af`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a822bc9b0d623ff1ae8300e8dd38e605cc12f423a9290474decfe0da3c58f57`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a33a1db9f1a221a012c7e22bd4cbdb7fe25d28d03a9226ef1582018b93ebefa0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d17e42541ac576af5a2dd99fe53854715abfb2d1540e89514cfdd8fe621fafd`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a2bfb3fdf378e88375059e00cbd1d95ba4c9d6bcbdc0baa4d85aec069f89c2c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5013be0fdb0a06c795db70246d669b52ca8f6aa37ed51ca570a19554084b5687`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1f036aae29aba2578b331eb9f37048046c8306fca7f865740b29543c1e63902`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20fb1e0c2061c92dbb0b69b424be96a4ffe806c89cbc0912912af427aa844367`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69915ae6ccb80889cbe6bb3c25ce163abca77a6355d925c729ac63cb51242284`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ec3d1d2cb3536a658d96e06f5e71ac26a33d296e746fe394c937cfefc8208da`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd93fa8cc21cbaa7133b3b7461e5443cfa950315c658093af25c070ce5112885`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c636e7e14130ff9f892ea6c6e7cfdbc07353a74b58e4b695ff75a410011a77cb`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1928add7fceb3fdbb3e7013fe41dbd855e9f607c6d3d696d1052f69430662167`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5039cdadc532a00c595cf07b7332616b4d81fae264fcbe8d7a50da0defcec93`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c7c01df4335e7dfda8fae958fe2ee7bdeb7c31169d766d147d5f6e2e66b9e853`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ab67f7995e6c5b38713b427dd084eb15578eeff5804e25fbc0380c0f3569eba`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dda8c02f5cdfeca8d478b0dc1e84c02acc76f3b6ae27b3d63254a527b9db6a4c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4a688e1cec659eb6c471ee21833783639c5a12a177bd9d7cbb63fe52e1df345`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78d20f530311fdbb6146856b759539ea1c48671a3a3c564fff61f7f2b5c26a81`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c02f03bda24f13024ed22f74c581d997acd95088047f3aa7214899e16c50f2f5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4dd0f2a8683249c17b8e69036e433ca531f01e5378bed2d1ecd88504dc691f7c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fabb839fce90939c62b7466460ebc5fcc3e389d2bfe925479ebaf6973fb64e1a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc89559cccda92c1b974faa7708cf1b3c21947d5460c2ffc7c443188a98f2c51`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d34986473cfa53a185cc06eecc270f2196f94496305009254dc91585fd5dfb6a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38bd975cb58d1cffa2d343bea6b849680fd6603c226fc02f1c327b27b7776d23`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f9650ad4429a1aa1c08d521214b151b89c5c076d802dde228c0994aee0841bb`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `71727c4fba0d2e33db99a3bc6d817ab2dd39ca4a792931ee7cad02c4b4b18362`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57c5997a4cd04d9021035222ebdbd5e7dc4375a2e784f5719c3cadb17be489fa`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1af6360b5aa2934895ed9b366624c7aba73c1b0148e0068c738c133f1db2addf`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8dd89431a40d40b0d1a921f2a3af57abb7559f186068623bffc7c0d63f7d5f6c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bb50ed0650b92e1b9a234f921a6ff1d97f086f7825ef9f0da121815f9fc9ba50`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cbb48bb131081a2c24e70220a7cb95add4a8d9cdd1f3bc84617b6c3eb68c187b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `20521e5f47485879d4bd49935e6e60c44c0b1ccb7092bafb2623c38ddda0375a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f4f4be34b83b2487581ac719eb11b7a515c0a5ba93c27fff7fb133ee67062ce0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a2bd3795508f15ea1ebc06aed3f3159be841bd7bd57d71e4a125541af912f7db`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b65eafe69f1c36b2b184cdf8d06b84119cb2b64f7d65d9d0a7ad81298bccbef0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c1e3338e80159ddc599f676278ebe69aef7b40ddd65b9361087553a91ff77a74`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `64d324f81fc5e198194002c305e95675ec88f3d7d3d9c0a2821aa60fc4c4b296`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0f2c9f8e7bdd976b10e631ea719cddfd3a788493167e29c261f7d77034ff5865`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `16a63ff217704fa413edfc8f645e8b7cde367082e12761f8824c0cbc6864492c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9ed746a2301a70e492e748b5b439fddf7f99eaf5fc680d22d90c58215ea848f3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1285bd77d54d8f92c56083acfaa400ac3ec71f61a7228cc2bd446b8bdde19a4d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d439d9fe46fad149622f6cdbea46872fd18ac93f956d2a3b6c40a33e39843453`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8c5856416f4038f8abe9d0e460cb95658cb5477cb00212996fb51fecf195b427`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b7faccb5070dfb7d2fe47d00be9ed6309e45a04c6cb48d492d63ce1de2246bb7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7a15278eaf1a1ef788c45fdd107e02fcd4991b645e20692a064f2e8484ad2311`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c6eb8d4e617f1af0ddec127c67d6e4d68914b266edc7fc61f10d8276844e16d2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cffea4bae3019d953aa1f8b3662f5e3268a0509acae21b295588a85580cb6628`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ae5241d2c1f5185a798a33b7254f22bdfc19228c743c39b1e6e47f9f88ec84da`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `776cbcbaa043f0f2558388b7f0e2c63d51bc65995a37f05cb9228817b7b631c9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `605fd3b4de3caa1aeb9c605d0c264452078fa8e0e05bd0654c4a1d59aedfcdda`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `cbf0d71a0ce2ec71220f19cc9968f1759eb9860b2d28f3a1e440246245497df1`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `91ecb76e97e0b500d4ed4c0b30a952c89fbb862034efb5a9478b762b7ba760a0`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `16f01b7f17ec8eddddd813a17572071fc957967ef7d70315ab611804c4acd68a`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model propagates the typed syntax failure and processes definitions before the in-place closure pass and negative assertions. Every inserted edge target already has an allocated row. Kernel proofs cover syntax propagation, empty and singleton cases. The search-based oracle exercises general closure and fixed diagnostics. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/parse.go#L94-L179)

Pinned Go and Lean agreed on 12 boundary cases and 60,000 sampled graphs on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Parsing a chain through a, b and c creates the closure edge from c to a. A mutant that leaves only direct edges fails. The control also exercises the typed syntax, empty and singleton paths. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
