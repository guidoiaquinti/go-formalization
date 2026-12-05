# Independent review of `unicode/utf8.RuneLen`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `6a2197477d8d697979ed6444bbd725d188ac9241c01f5dd9d0dd1af7f5e1592c`


## Current independent review

The model follows Go’s signed range checks and checks the surrogate interval before the three-byte threshold. The theorem covers every modeled integer and rewrites those bounds as payload and plane quotients. The signed-shift oracle agreed on 65,543 boundary inputs and 20,000 each from seeds 17, 2718, and 65537. Returning the replacement rune width for an invalid rune disagreed on four control fixtures.

The scoped comparison and shared reviewer control passed on Go 1.27.0 darwin/arm64 via `make diff TARGET=unicode/utf8 PACKAGE=unicode/utf8 SYMBOL=RuneLen`. [Model](../../../../lean/GoLean/Unicode/Utf8/RuneLen.lean) · [Comparison](../../../../difftest/unicode/utf8/runelen/check.go) · [Reviewer control](controls/RuneProperties/main.go)

Previous evidence digest `ec8d82925991584d8cb06b774670b16e6453782d83be0d2ce17fe52c1d7be9eb`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/RuneLen.lean) · [Comparison](../../../../difftest/unicode/utf8/runelen/check.go)

Previous evidence digest `64f4c3f63f4976c412a62cd4fedba655ad81b90d79ee630eaf3f543fabde298f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `5843482e9403d77bea37983be7bc5d56a658339cf188c1939d762d4fb2b689a3`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `3e3af9166526b57b7f8c2af417f3b87d4596bb673209e90439d42a3bf666c10a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `de8c4eb5656a8865f9d013d98513ebccae2fccfa1f573295b2320b2ca6daec2e`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `c55f69e8d5c364caa618f28f28775a03968d6e0863a95984db5da2f24384532a`.

## Independent review, 2026-11-28

Lean mirrors the pinned signed range checks, surrogate interval and inclusive payload thresholds. Its theorem rewrites these thresholds as integer quotients by plane and payload widths. The Go driver computes that quotient specification. Encoding invalid values as replacement and returning its width failed four of fourteen scalar controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 65,543 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `fd39e57e2949a857310cbac7551c7921bc69cf842d52835dce1dd408a2279cb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c57dd56acf56d8b726748894fc984e410054c91097d3d07491a267bc81ff73a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4192a876d34a50908f812db17cf9cc244f26e7a44465b5a7745db83dfd7ba750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `152172f1aa9442e37ef5a5cd81247ed1276903c6a4b5eea3221f81e4e6cb6541`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b69292e5d1b0066d1a76e3c76cc980c793290513d447ad94e4d0da0f212400dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `364d5a79be3a49dc1e2fea2335f25216bb380a947602dd2d2fed58b633b5e2ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0668063fde7072f58b2145345aaf06246e69371dbdd623a0f615b4ace3c932f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1b91770d94b4606e4a4c79733587d480b8931248df87f5dae509679125349de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e3471c283ae05382ee9553cdffd63b6e23cbd95d716556773afca79167dd8d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b52ec8ac004caad686963c2608ffb43211f8bb958fd71f18e2bf8ca338edd3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5afe64740601a9dfa4c4d3981bd448331c5c0399e5ef2d25336eeb66f4f4976`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9ee27c186221e0cee2480d732fa25e88acdedef589fe9ff3664afb89e300e0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55ce7f2ef851d79ab339f4defcf93a06c7a457e98d67cdaad7421ad8462d712e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8addd5dd103d1ad1f30a6e535487ae94006696c9bae921674c4ff2b3dc8c692`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45afc22c569175c7912ecac4aef0623c54970904a72c83edd24c32a8adbd2a25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e62827126be80cffae26e34c3fdabdfb79730dbd13675e2b1ac698a199d3aba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b51e7f0088aa0f1900c7dcd6c041a0e7e29b97ef5ebadc66fcb675506f096cdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cffafaffdd673aa4bfad55d1bab11f1a7de7725c130d50e94d4deea43936856`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d398c18f742ab4e15b966938272326fb92e2937919f9aa7cd74bb9ef8f43490`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef96f4872099bcee75f7268e0c069b2d0e11e50d7628ddac794fcea30cbb90f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e03e3e7ee6edec3336430e1146d328e89d20537df371e5965b6ba9bfd0129ef2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d01718f1aac435314a75d82aaa821eea1ecc751223705b6d5b9ab6869e208fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86e92f1aa31706bc2cf3b09680bc1d25c3685aee0d09acef021667f3844fbd47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `668f2ccd243164313afe8165a16c6596945c06c735e9f1e2808ba1e76372c925`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50dd56107df22cfe0e18fed234427226c8244c9557cc28b0332f0f5cda49f0f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49617781c256102b1a48a62e6ae20ad68ed5b6d3a5dabaf57da41bc9ccc66c82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb1bb853d5664d894aa7c70fc6e70afa06461ad3f51126a6f348cf175f578c17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8100bf4bb483936fae96ee66d97e2cd7b4d06c316f7f366293de5f843d15a3bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d30f3593abe9b1c497235b566827aa14407e284085d3c947e3516ff004287082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c827fb5669cf77b9d6794727a6ead874e39c16588d3d5e39be230538cd65173`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed6f646b450e85294c771476462d9f33f809193f9ebe9eea0edb3ecbf330362d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32c6da059162d1376383a2095b9dade8b876166e92c2623027ffe007833e62ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e4e4d73573967b2480cb954eeacd9c4f3cd07258538a1d9eebebf1efe3eb8bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `995cadf5acb29d18f0d2348a24bf5a5bdb09522c5271a122fc22442cced5c83f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d565c30ae81ad90f34491d0be58d1ec00d79c9c99dfb5663f489b2f1056958b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d278acf5d209856630bdc72e85d7781714af9dc12848198b27f111039b58926`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15f16bba8648779b271b2221afa8d492c29d70e2a95abb7112902c4f50f73b09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44f3a60de48732ee187c01054ee6b6bf90d3c8a76a6bd615de4d06febd86dc81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62c67cf59131598b3b93a09a8ac4c5b37e614d45786fb360e468d534ca8142b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aaf5da8a6ed5acc4c0c2cd99acf78b19c057a7b654b781db2893ee1d7561195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8a68401dcfcf1a717e1005669488192fc542d6f791309ec23edb7a227187c46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ec439751f747aa6850b7e5236e83dffa0fd199154666896e07d37718c97c3f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5ea37e57fc4b6deb5e73ba5174c946e3909030f2abee9be6b3f2a3974d8cf0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18309b0c5e04ff7652cf6dc4bb96f3ea917b06d806eb3f5e4c84a5518674b9f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b4c04f3b2da366b97498e7dfa9104ff66b5a6b70f3483abe0f894b171c42444`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef3e7292a54679499dd0d2654ef5135d998118ddd3661140c985113cce316db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36e0e9b590409336d171586a89763deac0fbf4e372077cb2ca38338a4c72a38c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a154c40621fb8cf280921a925be27ea9d776c76dbab6e629b497d25076bae436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb674b2a01408e2a213291315f73729e8207ba7b1fdca0b88f20db09a047299f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `135c4e8629332e51859a029e6377517c9e5f059e9f02b76916a5b3e4634782bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c65da5bc97876b75c348d24f2972bcd4a99430b72a3ba67b59fabbdc23c98f77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60ae0e75190b92bdefeb74781860e1d00ab3d075e17b4ee2fe9259acf1d400ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85f0fa42be110f3735e7f7880ebb49ebaf43228b44a3cd2f0f63c439dcb3538c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `223f3885b05767442e88c888673ae40d80faee14d20c58b7b87a7f7be3831c43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b882d5444d3efc346a25d5100059b04805639764422c667569422a433aeb772`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `849de298aba7b536470646c1d9d38474139eb33a1e6313a7f27da097b9025359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00848faca521c88b811c8c0ef5b012274fd003ff5de8fba8603d8821f9c97dc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aab20be6bde62390684fed2d5f78ded0cc986df669ac11e1370a4499c5a208f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf762c48b9b71248a18b32cb505e7711a0112038215ae512d5a2099089736d3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24b6ef509a0a5eb786dc93facb9afc4ce9070ba3da098a33f3cec366113f592d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8557658dc978fc4d03981b5d586818e6fb8dc151733cf0a1a4eeb268888fbb61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `833f9aa17413651012b78d39691985c36a959babf353f2ad0b506fee62b794dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31c08700222978a6d8aafbb9ab1512f29439c0809aa1d896f022ee69c411c059`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a6643174c6e0162b280225e3011227012a879316a266c7b4079c43d397ba4ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dc835bb0899fefef8aafb0344e1641cc69ec20305b3a5ee8a440438583558b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `265ed8e05e47db00287374e7ca6f9710de3f79c84f93124e7e81837f6a2f6712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7943cf097bc030c7edc1460eb2a44555f2694b66c9df2bdf8e54fd9d7b84a9cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b8c8e6509e2b417c6b2308bfdf58af29028c63c296fc88a4f1d0f0582ab231`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `594adfa242939927a91be5ad31131f89e358767e2de96c0873efc840d7e24d1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb2fb8b3bd3bdfbf39947d905fc0cb41afb39100810c158e499814ee9c23c629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71c28579a2e10549b69238573057d2d09d6eeacec1121968c2ec34c0ec9a0c3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09ca6c91149b744b3cc43fbc9cd8421ca6ce5aaa281640bc6b0b390dbf1edea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74188e7fb5ca39b0900f1cfe7a8b2108f1a24b197ec9277596cc38f5e13a14d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bd85289996d8b71a7bb29059e9eff3c9b26c8d91f521f14eeadf13aefcb72d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `743d66fdadb27208dd4577080f72b6f66679429980f2da49fa523ceaf219c8be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3933b7b4c60e2442db31a146d93b7e064e477c503f86ae76d964637d0d4d011`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e928d9eafcf44adb5799f4b503fea8b3a39b8186a6c690292f3c888162d0be73`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa7c19cebba5a62b3a1f3599895f89b4a93bbd464ace0192823807a54c825f10`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb15111a37647dae113cff8b856101c7cc54d4fc8c18171c5bbeb26a34b2b583`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d774c1db8c32ee9801e2467a948834920cbdba257561aa21170ce45ae85b7be2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45b0d2d4a9851e0dde6dd9e29835b4c4c1fa2697c7e185fd260f9d2fb985c5e6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5954971d5d0ec2890c10cc71948d2344daf4fabe136c517863504bc1cb891529`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e85ae3dbe5fac79978a743dc91d90404a218495c0c04f6744fb7e0d5b10d5c1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38bfd76fee16c96230662b89adb221b3955d76e5a129041a63c1850581b662aa`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `861c9a443eef8fe2e2568446e102d088d05b482c64e71ac9bbe4b8c82fe4a781`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e2570465964cf9199a63764581461ccc66733b1d6fa34f8427c64f21464f462`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01db86e3681b4cee4065b2006120e93f23998f355327fc15db7380459a2f9751`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8cdf294464ee993ecc77648667f1db5e7bba9fe7f4d0123b10ed2851f9fe9ca9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f1be1ecd3982e4d06da46438bc34f4c8cf65dd04703470b77177cfbadae2055`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a5721728f0e837e390b71dfab0f5774146986a6a0bd4edf90a93bf250895fef`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3737d586c61e850608fb37fa48e9e41d6e7fcaa79c1275e49f9e5d4e8f208bae`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f8bb443d7c947deba60161b585636ab51f3d06cbd7245622eb89d2ba3da3e5f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61aa31dad994b1dc12b7d8e2984b1916a85029901e95dc59f3a2cd4e2f2b57c3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6977c3e2df9c5c1eba401c48c1111cc1805429377be9d4aa6bf25836f4c6848b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `986a8647428daf698945125f5522b65cf0f935bb2d5b1ede955854bed1b0c8d5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `082ab609db087c3e11b4cfc6f963b8295d863d94462d429902d3ec4392eaa1e3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `560f62165c3c14d58acf65eae72ea81ce88efea06ff9bd59f62e4c3b59c0232f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b86716a94aea3688dab88f9a8376677b8df5136a2d5490ea8abd4717847b972`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b55879dfc67baad4758733e09032d0638af749334493affada870ded2043c76c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11c12db9daa23025010d40a6e171532b792e739f022f76fd5bf4b56d98a8524e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e28ea87b7d939172a1b39a8d163b1b5be3c52729870a71d6a47a63288ed9f158`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ba32797f54fcbbee89399dab9f2e586ad62bde899d0e3a5eeaacde8945fa390`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `918e1f9171b9a3ee9b4d4a932a478fc64957d1acc81e4dabe0d8d5b3de7e4ddc`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2cdf4de89fbb06f58ec04b126cb9785294504917fd3dde6da50b11bf7017c66`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed8a9e6196fc582115467e5218b6e3ebbd080a857bb0bc192063dde3c219154f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6eb3a24bb70f2b43b2d58330e81e4378e8dde1bfd370a6ba67690cc3bc44bf1c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01d7a706a5053ef41405820971792471796eb33f67230ac89ba5b89670dd5d7e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c5f889394d174650ef23a4e09e2cc3411ada96454474cc9fe90bf8e0595ed98`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `247318c5d986978d62fc6f4776d23e199d98a02f1a49b6cb331f8970b9b9c11c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09f3be7f51c255dc43151937ba5c4648debae9bcb793102121c9c320d7bdbdbf`.

I checked Go 1.27.0's ordered thresholds and surrogate exclusion in `src/unicode/utf8/utf8.go`. Negative values, surrogate values and values above U+10FFFF return -1. The valid cases choose the first of the four encoding widths that accommodates the scalar. The Lean theorem states this by the signed plane quotient, the two surrogate-prefix blocks, and payload-width quotients.

I ran `go run difftest/unicode/utf8/runelen/check.go` on Go 1.27.0, darwin/arm64. Go and Lean matched the signed-shift oracle on every BMP value, seven additional boundaries and 20,000 cases per seed 17, 2718, and 65537. The generated inputs include supplementary-plane values and arbitrary signed rune words.

I ran the shared `go run coverage/packages/unicode/utf8/controls/RuneProperties/main.go` control. All 14 rune fixtures passed. A mutant measuring the length after converting the input to a string silently replaces each invalid rune and fails four fixtures.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
