# Independent review of `math/bits.LeadingZeros64`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the high-end zero run, including the full width at zero. The native fixtures distinguish the result from measuring the opposite end.

Evidence SHA-256: `1203a0af0bcb11b62432d91079e95fb6e6d835fba38649c469e82251a3624a80`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Length.lean) · [Comparison](../../../../difftest/math/bits/leadingzeros64/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `c2fd6e6a5ff40f967485aef6e0777c105b9cce5907d8bc383803e7e7eed60c5d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `60b1c4a9f5cda0731fda18900e2d2f597775174fbaac75ed4cddde293993ea75`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `88d89e6e53ad0ca2f9a1cc442b66a56c3488fe65ab78b50edc9c3cd56612d5b2`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7c3db43a6a322873ef3aed129ea66dcb4d91568ffc634efaef30f54945a73b65`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `79c3de9272d6a37a9bca590d7a3b5267335f1d35c048098ca74d9e6462aba8b7`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `02cdb872cec93ae95465ecc1279425d79f6af1ff56055707de1c4b5bee84ae5f`.

## Independent review, 2026-11-28

Go subtracts Len64 from 64. Lean follows the same width subtraction over the reviewed length model, with a theorem bounding the result and giving the minimal-width remainder. A descending mask counts zero bits to the first set bit.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Go and Lean agreed with the oracle on 258 boundary inputs and 60,000 seeded inputs per lowering mode, with 20,000 inputs each from seeds 17, 2718 and 65537. Go passed zero and all 64 single-bit control cases. Scanning from the low end failed each single-bit case.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `995b155c8a00dfbf808e76b2a9afbd7213c3be7b348cd37a360f0122320c6dba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03dae2b8bc79c49881726616bfe7d88309bd2e90e981ab33a26a790987f4d4f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef272c79164f5d507c56d83ce9a826cde3c8fa1ccdfc308366350c2ed180f8dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62ab0fc71e86519a5353759f82d1233e072c79bf500fdbbf1f27a1ce301d8e02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62f6acb56353090dc97615cef535a5273a425277b7adddcd7f048d8797134883`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b9c629724ea2cf608d3be0400f3c02e390aa29941d76eda8d7511a30e9e054a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0da20a633b86a928ab9572409d3ddf27849e231ec46f4daea0a37c1d97118d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c23efcda37a9b4a70b4303ef14047491d25bb3c6cd8452171a915f285c47bab8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5adf520b6dd15cd92d16e424b78997f370c4191c9191d0a7be46bc79b2103d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `068847042707bcaaa515cfc5a00906bc9cad16a981e25a51dbc9a3f7a07f1bf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d97a4c88e877b501d275ec1305d9a726346006ac1bf040f980db80f5a1d5c8c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d82289d200045abcdb0d9b57bbbd9d12d7a796acff43e1c20e1138fb5e32252a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `334ce46ca69792554452378bc3b2ddd525e53ec973c601268837024a3d26052b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a994b6c29f0669c5864639a2b43b1d9a0aba14082d53bc983aa7e941c26086cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0944ee4962353ca019230fe74c64c1f196ea76605561506bfe329e3d37723583`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fbaab55e728e5d11e4a66391ec31f8ef3ea738ebef5ea6870e2fca076fb28c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d22728be241cf3bef5a3dee119d8e3f329496ecb5ed625e8e35b74e233a0070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f6698979dab8cc114d245d059466b563e03b6fb74e6f1e16544ab8dc8d35d50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f381d5a727d9bbdddf65e5d3d04a2b123913c23baa98c05c9aa3fd685b8774da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e5aa704b68bf2ef756f5129f0af795f67c688c06e5ad0ebdaa92bf6b7772a70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47b6918fcffc0d887e2fdf6541f4cb1b59621b9242a56805ef3a61294ef41f4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4696e37fa37de9320ece5bb9d5ed8ba5cb288cdee0cb65fe92c14ec21d8fb105`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b591cfc15ebf8fd59f51932329471080ee4ccc0de1d82f55d783b3f400b35a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0713a06c3bdbca0112c57cdcedd9c08135f328cbaf0db72bcae191a468162b97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c4df603fbc274219eb6ac56f197e25ab3a850e12cd540be13d8a9c39bd7d481`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cc6dbd8ad3808bd82c53cef62258f24b7bcdee7fb30b3e43b27211cdeb5ba67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a6ec1bd7de3f38f7001d05d1a6c4c536531fcdd63580aea0733027c35a613e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1de95b0e75f8a38b569a719226a08e27f25402a13326a0ce1cfab785c1c926e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f7470660341ec17dc801ca386035fa5487e01ba7e0ea7cd779b1882812ed148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b2e89c1ae5432f18b6112ee0a12ba9fdb6b1b4395ce9e6c006e6be1cb3fa442`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df80de18787e08f102cc0bea8bf468aa13fd6be5b186e562172cc2b513b16b8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b1efffe9cef9c4a1adac6d0c5e198d762c212b3dcc817e0d177a95492a54265`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a48c819aac951ad573fc47268cbdf100fca2ca5da4e483c98761f85ec9494a5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6205eedb1d4058b5ee9227d876cd5755f6965f5168504f95b3317084233e49fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41388c2107c10ed1ade5fd3f681c2bfb819715a16ea13a444a0eac40094676a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98671217e8121f06f3c3041ec8f89028c0b1cb2b0785b0bc9a99528b333a1829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0216ff4daacc63b864401d472a6eec0797ddf99ba403ed1cebd75fc47b13d121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df207d52d5ea8b0b1d9325bb0bddb6c7a1dbf1d2e9dc1042039704db183c2837`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `944155c05f0d5f11442651aec47c0a6c62346fa1c3a3f638856464ab7c2abed7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06d66d94a73829a216011bfaada92f4bb972c39439a284dab3f98fd76f87390d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `409181a8f3228915e4191010e60410b3d761eeec835dc0ab4207c506495a7969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `761688cb6de4ab43e4e65b76b6aa4175be9c6809d3510493bc439ca066a290f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `956425970674fda3cde131d3d0946bf76d8a7b08477d184fb07b3aaebcb259ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc6f98c0939139a4c69a11e8aeeaabe5b96da8e5acb226c4ef39ed9a7d00eec6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c61f6fee547c81d8fa73a5ff9da86353b33c05c3d4da5d965d636f7a173344a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2211eeebd37c1e3523ced1029b6e44a0a38a491ef0eaed4b39094a1a6e8b196a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3dbd150da779b3dbacd1d7bbe389ac8dd92049b459e2f51dc9bd35f1f3ad04e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe1b309f89ad33a362a0e77050717d863690aa31fddd4dbc96599fc15c12ff7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87ccd8f0384507991f95656591d5cb3214a36457b6258a7514f7674c47377986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30ce2c0e1d532e86d73ef7adc7b8856a901bac243668820ac698e42d68106500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b8ad4d37a40c17d218a0cf9d4c44ee07d1d490f5f5dec8ecd8ec5c452af2ea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a10441f3975bb014bcb7b47fadfa0043d7d814b3113925d242a61aa3f7bf9b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f7c639cd0d052279e7a27e769c7657e29d1495a2dcd68e67264e71eca54c233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `253bd1a50521ed886c7c1dfe004afb81e1d2b8790d62119cd7d137704c0c2be9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `245fbcbc90066a606ebba54beaf596b620ce74f93561a665aaad3633acaa7388`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e7b2bb8cccce7e26432e0443719bce78dea070fb2adf43100eb39349e90b4ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afcfe1cbc99acc1e1330b406e1d3cc43fff6d6a65f66c69c1ef80ce36a7bec8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e90d4011a7343a66d767974baa361f19349bedfd02c403dc5a8bbb7b47756edd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `974f112953d220eeba7da26f35b011510867d2228e196f3c8f9c5d84c67f360a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9919cbc16050197229d8bb57fbbf54de40a524860d7df8c8cbee2bb22dc315b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4400e97bb5c36409646b7976aa332e0ca2de73dec099ddc131a94b5655832ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c42b448bd7cf9fa1b30e72c8aafac16125cec3858b38bcec2db7bf4f049aee82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59336c2e3903b28bba197bc42df25c8ff9b609a3245a17e1fae29c9bf7585dca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `489440a6ebb83e930797b35317ddfd762a6e228d6c33a18539e66871be0a2340`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `424344e0a4504e237e4446104d2803131b97eae2b5618a6379b3c6cfd66b0ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25c7dc7f3166cb2efbbf7d3caaf33250ff64033245f0d815a0653d07d3577b88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21a7fd42695e78f879665149ebad7ad6564fa7d08082efcc735b76774e58ba93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ac738f6296d287544c47dcfb156ecc18c9ed91ed005f895a1e359b9c650a017`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8754744d658d0d0dcd69691fc8402c51f5e16df9061fe8fe3f115306ee03a130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31dfb39e8dd6549901530e4d1bd15648c79b6d618f205bb3fcfdddaf21aafde5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77f1de5b44d4311ff137b5fbdf3ad27c4aa526583a3e688ecef14a451dd12043`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb6fb29aad6e668d3c1f693f58ac59323044c3cb3bdfc93b597ea68ce922ee20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `410aee2685a86322b8c65e4ecd86e8a6278985628c84242b54ee03bc26a96854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeb104058da56487ab3e28af790f29d309b3421bc4d9ca54217442e098db0d71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a5c0e006abff5cbff92e734de081629aac375f382a96cf3d835027bf65f616f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d343cb365fccc989ac963ad6b5452f21b42443b91293784a87e56b0e4c2ba189`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `67f9306c0b70adec3d69f8ff38e8b6cb7fe63d04163b6701b2cc3c37eb9b8204`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b0061656d6855b9c6aeaa0d465afcc7f4d79ce368daab5112d1f1cbea8ea6cd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09571f0c8e1dc4e0d8d2beba783a9efc13f43373624011bc9e1d9a3331e95b42`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `71460c1ead1ec62dffc0cb60cf6175a73866af2cbb62fb0c55d396ad73aed225`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a95a41e40d6f4cdc2b53832c58c6edb834472c2e60aad4874b6f21fa1cca7cd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f09abed65f801c26d6650aea088672a14db04f5e687ba2b04722cd3ce474d56`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89b6c1c1054c82e499c88e81a1239835001909465ed07acafa0560ccf412b47f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7955005180ae5da7294cb0497ea6a0a653ba5dc9dafad5067456e39d2221c1b7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2af327f19e614c65b5cb2c81afa4af4500145c1290a576e31e67936bc00c3769`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf18b7eaa710fe7297683462e10ca24240d1eec51fda35529573d067b230c4ce`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `73fdfc37ec554ef015d43c0ac5ea383667df7dafad50eb7264c1b65a672d8f75`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `267dc965a76bae8cacce8acf92ffbdcdc96d0c06ad33dfd2f47dc2c7ea757021`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `05d027b3ce7061a8524169a0fe9479e9ed1299b49d3aa7e767d71f9a69b7d468`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12dda0a7e2b96d2ff2002a8905301be9abb12075f2f17684083f068c0dc8a806`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3711608a411eb9ef62b482296edb45b82c38750ed57d79f1fe3e9dec3180cdec`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90280dd1ba3a5cf70035164d1607f8acdf02caf7d6ff51c0a7a0dd8234d67fee`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `22bac02971d6352862293cbe0aea1c2d0004edc07162cec3ed14f5f32256a1c9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0099a79266cb53c44ada63ff1e7ad204550a7ea104a5514956aac34e59ba013f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db69a86553699727a5828f31193964c09628849241068d16672ee772b2bf6546`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe585620114587186f47f3679f16fef9ba9629b7715737b24475a7acda0da5e0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd898fe4449e48668129094b35e4cb941796235cea424fce60439a405e3625c7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6897a0ee9fe1837ebf8989ba1632b4e991d5a55018982cbd4ef5fafeedf3a10`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7666646f9bd06615549e4b812c923c0e469e05d870ffde4ab5353830fa12425`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34988d43dbadd943da6a89639c81f09d23d30ab8f1f0495205b2e9e1a9deeb3d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4db812b8b36c25abf63783cf1c087cd9cbcbffef74578030f17c9a4f4d2ce83`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea45760c49762e538539b3d4b1fe8723ab90ef0c921797cce777b4c748bf7afd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f29e62dbc16920e36cec01247d01f7c7878624cda24f725fb15d0e2e36367fa`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b894be973506b619e718f6fbba021d4203cc31ed55de2080a672ea1741cfe1cb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f6858203657a2f87fdff5280e214afcdf70bd9a8e5999e54a7ea11eab042eff`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45aeb0a73243eb4511a11ddacb7a24572d503d952f2b8316a06bbc1ac8edc552`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85c0c9aa4e082bcb4264f0e9432c2276cd95967e31c4c0871c248f6a7eb61179`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88e033d8cd856ba5679e8381740590bc1d66973445cc0d20227a2600778f8f72`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d44c4d210dcf7c37fa8241b0b801bf3b07f630b1b2ba943abd68bf43d284cc07`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4ea748852ed5a8daa8d7a615f5087f3d9cc08db7321a45529b2f4fa6a988880c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `06aadbc024d46836c0f25ec17ded5a84ad0d5fcd546871b176234ff49df2800a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `23f8eda6b5f24ffc828939be05c32a98b6a7721cb3b4d39294c6f3c255ca5460`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ca27b39920c01819e5b9706666cd4bd6e41b59b4331a4afa2c0797fd509b1dd5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `19f2358b7319dc83fbed53b1d6de250588a1e1ee38f62736fd77a9627e828942`.

I checked Go 1.27.0's width-minus-length implementation in `src/math/bits/bits.go`. The fallback uses 32-, 16-, and 8-bit threshold shifts before the generated length table. The arm64 compiler listing for the driver shows CLZ under default compilation and inlined threshold shifts and a table lookup with intrinsics disabled. The Lean model mirrors the table generator and factors the wider threshold steps into recursive half-word selection. Its theorem makes the remaining width the minimum number of bits needed to represent the unsigned input. Zero needs no bits and therefore returns 64 leading zeros.

I ran `go run difftest/math/bits/leadingzeros64/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles matched the top-down bit scan on 258 boundaries and 20,000 sampled words per seed 17, 2718, and 65537. Go's compiler supplies arm64 Len intrinsics under default compilation. Disabling them exercises the source length implementation.

I ran the shared `go run coverage/packages/math/bits/controls/LeadingZeros/main.go` control with both profiles. Zero and all 64 words with exactly one bit set passed for this entry point. Counting from the low end instead disagrees on all 64 one-bit words.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
