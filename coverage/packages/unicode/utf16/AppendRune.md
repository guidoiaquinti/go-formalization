# Independent review of `unicode/utf16.AppendRune`

**Verdict: FAITHFUL**

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 228 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. The registered independent control passed and rejected the altered outcome described below. Checked the pinned branch behavior against the registered Lean theorem.

[Model](../../../../lean/GoLean/Unicode/Utf16/AppendRune.lean) · [Comparison](../../../../difftest/unicode/utf16/appendrune/check.go)

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `1e6f87bdcb7adf2eafe421cb104e75133f409f32126ba982fde79e4daa77dc63`

## Current revalidation

The output equation preserves the destination prefix and distinguishes legal BMP, supplementary, and invalid input. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 228 boundary cases and 60,000 scenarios using seeds 17, 2718, and 65537. The reviewer control passed.

Previous fingerprint `d540c76082b286ebb041a4c6cf96260c77c06b5f5208a2f3dc6cdd00fa0953d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `468d5a0074540f01cfc17943b45581cf02f3a7f2afde35acb8f280b0f0bc57d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eef793b8bc4f633821bc6284a11ae3b15b088310eed8b3879681bca06029ecf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `791259cf4675825180386bc5efe135f1e4f17402ccd5b7a0c942e525a9ae6991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e4164516e8bf309b0b5f6a6139517847f565b16ae7721b0763411f1aafb9d53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b975372d166139db6ac417642624397692e69b3dfb1b45e8ffca5b2bbb002af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `432c1a1911a8ddd1c0f75fbe9a0074eb2b37b4ed325c33757d73b1513f65494b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a01837ff08ffc5c823c07f90a4e66913900ce68fbbe9a3c8f982d1c626f79e4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `657fa1522791ffb08da221fad5e956d4868daf030a951b55a600602803ac7355`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82aecbc586fde1a5e9b229b5dcc940a85ac37818c95a1f0150327177cc4ea3dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c96cae4b355fd7573a6883f5cd5c62f60cfde6093e158b72697d12f6348a988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c46b11ab96c88f5e751a0af08614ca9a03eda0e31c2af115ad6d887d6ee0c96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eea32554f4198664b659d34e1888fbb7a25d2a777bcffd4ab32d6078c6aad635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b2f03a6efa054e98ade24e70e696ea6abd66195fa2390005e57d97120053eb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `637077e4c45b2d9cdeaa9da17dbebc3b988548a60f449679a26c83f6a7997431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de58ffe3fc8c74cbf9cbb7c7086bc0e9b58c5aa2a320a81b9306f4bc5cf0d4c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd04b097a3a6fb45c4703065de1018e9df5fd9f4110f7575da9119f8f2e23ab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `943ca05b2d56a69e416fb4688a10aa1af35f348ed3133d527f016f7efd4076b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2188af08f2a3760e6b03685bc704d099eb1965eea6d72c427049c2569ee7ca56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c993b805f26e7a0dee9c78e0d368da92e3cabead2e2e2ba452351f561413fb26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8297ce11e40c51722d3d56eb2b1f411d75a351cacb964a3c5ba94d39c6196bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fa2353a1520bdc5bb8bd3cb947e18b241acc0f7b949cee2945279913a2533e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d46f91915ffaabe524121aecfccffdabdcb341a2253796df0cc0ca461267fc3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `061bdd1dcb2247703e2a1c1e359348d600e32c11e72d3dab9ae78486570d6abe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e9fd1c0f3302597187f3ea2d310125fb72233644a234c1af0b90b7592720f7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c06a14807a4071151b9c6b14efb581c3140154e2b2baa1c2400c2d0576dde16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `030387295092cf3691bfb5235ba65284ff45e7901227d1069a200c695a6e2e52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2751a0a9ad3c889c405af2feea94c677b3237f508e8c5882a7149a51dd25bf48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f6c9dc8378b57a182da0aa9469e1ff9bd3d1bac46a00ef77990d9389a4db0c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bf934d07b3c09fe9d3db1adc22b46d9a2a6b7febb67dfeeb33cf11f1b835cf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eecbc87eafb9ee3f5ed264fac633564e59ef1e234ba60d2e77994d6d4a104126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fb9c6f060f412e81b3df2fc24bf98e6e853035cf574a1b2eb8f4871c6294bbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f15cc4dc2e62aed3fd808de788a54d1a0ea6c08f4ad035ef64b185f87074b13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8116840a846c86ad4b24409955f8344cbad02b24b100549a996389771fe82693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c46ed9250868a4da6e80ceaa68fe53c682ca3879154c8d3756e655eb375d2a41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `909cf5fa4d2c6577082549da5d7068433bdc64cf849cd58ccdb6f35e107837d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd37adf85915abd4989684424fae1311354e636f69a44147d4c91438df4f4753`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b0e9687e27914d2bd72c7f545a9575a0eb4a1784940f668b36c1721fd42d6b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9bdc464a79be9028b9f4957e7e287e0560fdeb3f71b2b2f4bf557ed51681549`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c97f0142911f968c54856a69bf1b1ade9e99c751fce7552809c5d19186bf088f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e909d1902e4996543977c0bc3038020d44ab178cd015fe2c3326c32fb97b33e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78305ee95a0bc6e389838b6185a759e43515b942dcfd4687165dde6db0b3e270`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a75b98ad90fba9daa97e90ab9b7a6524f3216833c854df71c6152f7f180445`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a59444ad1e1f29450389f1c9344550595c8a47942c154768d5d80d26f23513bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8a34d611adae715d68285831959c56a99b1341fb7c1a6a87ba4fa080bc9c8aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bfeee3b831f7f42d129a49d5a2c24e7822b248448b3382000fc77ef282baecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b16879a53d3c4f73fe7969e530c291f045b7fbb2af3a1063b6436e04894f170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc34dcf96933aa5051683dd3311f63d90a178cd59c65747be4ac6144b5df189b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85d13d93db3aac7d3dbaf3a2caf42a9f03c81d9c6122000e091eaedbc8d51649`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb44bdb6e70cf8a037cc2d84d9da350240da711a0a0b1cc0b80b4a2f06e899a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32306406cf2f00aa30dd42ef83ceb32c1fbab05ca0f8264f694167e0e99f4927`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `136c9680ab7affd3e06a7cb7dd13f1db2eeb496abb6185e83944199c4ecb171f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4404a7fdb29e3cacda2e67fcdc46cc3cae069d3781c35aafc3602c2cb6588f15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5420afcfcfa78dbe6354acd316606d5fb50101d4b481d518588dd4263c8d823`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f4aee1e02f3747c977e537eb258ac9f2ee5348a865845cb6404dc5fc67fb6d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ae3c3522d3c05e64f4fe5aaf1f8a175e61958056de998d6f47dcf8142c1f2b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `023535b21cbd9976fdfa949c30d9864bb5b57c6335c592136a4834bde698521f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76960a7770067dfe179cf86b50bdea6faf9ceb5cec75a88d72eecfeefc148712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b74e38a48b2308cac66bed2ae0aa43a0a0411e231b3031b558b847e0d6e7d2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc3bd89a031c79017f320ab605a8fb7d41d52943d67e6af81c995d4d3d853542`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db7162fc065cb7ce81f97c9bf39c95ff278ae0923c7a3da8f00c990477ab91eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9059d228b54341bbc7a4f7f75b62e8c9cea2e9afee5bca1fa995ab014806c2fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a44519151e070ca0286e7d8f5325a55bda868cf43b3fa8b1bdd98a3ca1d632cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1138c6c4d806eaa9117c30d2b943639ed55cc1d042cf799ba4cbaff21b5f48c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c130be262acfb3360db9983f48c5dc881b377743a39694723314a2aa38dc73be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c61c6282981f45e63e5182b877881ebb0e9dc6882c4f959df9c74cc2a8cb6ce0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58bb43617b8dac79924427c83ae09ff32a33800fca093822a6aad64cab0224a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `111282f500100fb98ad9ac82a89daf311ef44071d4414209c3497521e87437fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8261cf937949f119ea9e186dec79c31e712f6ddf40306005165867b15076544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2864041ca7b25355018e09945b55e3267d28d43f47157d491326a2f4e5ae3644`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89ea663159138e5a382c3c1443889e75cd6de9623120101ad2fd05199d7bd60b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd33d2a631d6385fb74f407352b3d0db22da6c4f013063b1a0908dec1526da33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a5d5b10010c8904a522d76e0112ab37cb908ec3f43a1319cef8b6c3135c606c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4219b1de5f134b8848d40fa21018255e0b3fa0b2672950e20bd2477efb4fd9ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75e292b9631ee4578e05e74817907d067b3366a4c9858b5cd354bf39fcda1500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75c39230eb5df0e7619ad232b6545f2042da11c4d8af4ee25906e2251a50ad30`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f384462a9419fdf2cdb149d4177ad71c1ddb38e43fdfac3be91096a68023be6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff07b8c878f59bbc4234f2666fca68f79081dcb70cecb804f0068ec9e23fdb6c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7738b60362c700531b48ed724e3ee3168dba7fd0f1b68efe5897a9fa64969a52`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d02f15ac3a15419eff60620bca9baabad6a5e04607762dedf64c84a24db162d7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62edf004c4e4e7c302df146a19428efd72f6d40bfecc9ee7dcb2e2cd4faecf96`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e572fc6896fb3572e33d3efb2cf9f573247d52631f9e323cbd402309e22baee3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f0b5bd5e7779a3b9450afbc05d2b630b021840cff20571e03381bc962c184e9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92fbe29f479bea1ae9b5ce1295f5eaa671f23fcbe86bdf9a055166a06f3bd77d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `76cf2bdd69ba5a9f1343655f6c45f91d9ca6d2347be6a69d250ae6d4f5bc67da`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55b1ed90b07e02668602c2726600a64314339d270bdb6d27c3bb1f4a7938c2eb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20829601eb87f3df523adcbe047570065f5582e22114ae24958f5c49734d75fb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e595a58490e49dc51128f77a14c166e4098c7eec219a48fb4ffb0d05c002933`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91317f89c2e9076a14435dd550b1e6661f7ce585d01628586608e89076507871`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19ab17113b5207cfbc03061c40567dcb166ec10bd373a4a3bde58f208d75fb10`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a150275c9ad8e17cbdb7a1bad2bbc6788854af5963c1356ce0c4be2d37b8076e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86d77eddad3ac6b3a36df5d07dab53778ed37d146efb48402a8ce00d7b05c11c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a53192e50db73dfae28f515366254985350b6feab74b182aecce2adc6ca76269`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e683f4de7e60b26647ed344da6be87d83f86a44d0a5e410e8fe43da5e531ed96`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d5bda8a5917cd68730517222616ba27a14cfbd1b5cf47649777bccf66093ed3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f929740e0fc3664efced1fe3a53bcb04b43e9b2531818cfda8f7a2a08503b365`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50023e1eab4b58eed3903f7cdf0ea37ee43072d258852dc1ca193b747c116195`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92de49bfac7875febcb0d54c9f9ed9879e69e0d5d9c1c9dcec2bd389b8b337ff`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96e3e559f9438220c06358a5b9c8acd23c767198e5776d342a09b061c3bba0a4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b4b3bd0ce1079ced1c81e5fa09f54dc298be077b7cd0c2c0fd1e48a32cd21b5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f87b2a6c7b2c5dd6f19f473924c994caa26b5bf4a48c955e63817c14da3c91c5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `965def9b39e2baa0ddede22998317ad01b5d7f50dca0bbcb5ea338b9fea87609`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87cfd48a882db45fa4e01ef45303a9ee61feee5000015d305e85d343794fbdea`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `493ce18035d6a6ef524f07b8fb16d9b1effeca6aee781199eee0dc0384b5523b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3d0730276e160f8afa472023956534c38dcd5b07c53860eab4a82ff40120620`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `313ceb69e229030fcaca1b7427517f638a69ec42c8d0f7b65462ea06fb5e762d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15bee1fefef47d7490a6515b3fbae229539aaaac33b9897c8275ed13a6686b54`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2bf0082fb61ce1f03b23083fbaa35753b28448d4dea644986cbea77e1fc5a89b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9e7aa37d3620558d793cd184222cb4f95559c1830a0a206a604a2941fdf1632`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f4efb7d63ff87b0011b653dbb7f5e431319af4d53628a7999dd3047e4785084`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cf3362bf9782065c3e52359918c3caed27b00e342a40465b63db0df500841e0a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0359ce634f88ce12d2f9f26f57b4f609751c6f8fbf7a35078abbcdba1cdba9df`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7ed9a66deeba47ce1bd84758a856e2c3eed4e1f911915901294a95d88f2b20f3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `11d7f40389c0fe07c07f103d13904002e8aceea9e854d2802b56ffd15e13cdbd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ff675c8603b2d624f622e056e2e93122ef609561ccc36e05ed26b82b33c72b6e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bbdff1f5619065a81346bffd37bb29cc5bd6faf3dd748081802703d349fd73cd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `57f7b0f5a54390edda048752d79a35bec2250c81894463e799fcf77d43274afd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c13a9fbf9b82890f8fe0c07c6555abdd57e2122a8ee09e5cd2aea6db03667ea6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9b09b88f3f012a346bd2dd160c1970c8724ca8ca4251c0af7c22e0b8ef28c911`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f536e7c84e26b6eca9e3b04472f240d053104c4fca916be2fb87ac5b34ff6cd7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d5a88f83d8d07c69176ffbcee08feb80560a60165ef35ac8ec243f0d694b6d86`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cc42ef15b86f0acd97e3345ebceeb371d054b52ac8f4f1e1134fee948f2a1aa3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0aff5a508a4d16161006ac5b78dfa61ea3d85ab58477814061916c13addc9dd7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2cea4119da0c2b912219453cd166c1778fd063d4de0de8885f535fb6f56aa1ea`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2dd4aa111d4d4236490a30108ff9f6642f03f4ffba94da44509f369ab6d98c95`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f6af5f2d54224a2c34da4cde53407e6074f2fc47166b7158fbec2a1c2a6cff57`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `823225bf36b14444790dd0dc190b6c41e1b581bf9394f2cee79eec1436ee2870`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1cb8a285b9e6f8f3d3bd1041f75ebdca703e98afcac77a81c140c805244a512f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b5c455aed603f989098ccb24c77850937cf76b122e2604ff01937dec7032f3f0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2901b1ac3d04c5ff77ebaf5ad1c9a993a4be4e2fa9b7f53889e3d28e0ff7629d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b9137892659b40a25be6e0c93580985c58c60f7d36b208b1e0e80a11de0dc211`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `1ca6da51de7259031bd5bf946199de762c9ccd744e500617942e29bcdc1c1883`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `d25f3ddb275547843ea4846f1d9ceacdb0eb4709dba350ab1936244cfab44ecd`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `8c3da3edd2dcecc3e56518a28823fe1fe04ce2a37f61693496ada9dcc30d0a1f`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `82aa178ddde490c58ec6e1e2fe3840cd710ab74a9434b8e7b1dae40bbd265e18`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `04acd50e50448999d2243b823cd70f73bd6e2c91eb5762f9759de2011af3e7b7`.

The original reviewer confirmed identical evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `b0c2042a7c4021bd4b74bd4101c8af4525a1ba545826e1c6da08069d1fc3077e`.

The original reviewer confirmed identical evidence and the integrated replay of all eight comparisons and both controls, then computed the current fingerprint. The preceding digest was `1218e82d55a62130f0bb2798fef9e04f5bad90e8450f916ce85f5eff5df3740e`.

The original reviewer confirmed identical evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `e5a61c0b5c79b2766873d0d495d2195f2d465a783723b1051f8567428d97ac9b`.

The original reviewer confirmed identical UTF-16 evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `894609472045b035645eb122c2b1e1410db5eef862e217f534c00113f815a2a9`.

The original reviewer confirmed byte-for-byte identity of the reviewed evidence and reproduced the eight comparison and two control results after integration. The preceding digest was `5f6ea8ba03780550400f92bd34456d087791004db4d082a176c8fe76ce803331`.

The original reviewer confirmed identical UTF-16 evidence, checked the integrated replay of eight comparisons and two controls, and computed the current digest. The preceding digest was `a9b4830a5d9ed43ab0820f1c69ea979cc6bc0f094cc8de18bd631f4f66eb8240`.

The independent reviewer computed this digest on the integrated checkout. The isolated review digest was `27b2acfa68ed00a2d3ae17091ff45665672b30cd0120538295bd7678585239f4`.

On 2026-11-26, a reviewer who did not author the model checked the Go 1.27.0 source, Lean theorem and differential harness. The model follows the source dispatch for ordinary BMP, supplementary and invalid input. The theorem states the exact destination prefix and suffix using plane and surrogate-block tests and the arithmetic pair formula. The comparison exercises those results with varied destination length and spare capacity. Storage identity and aliased writes are outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf16/utf16.go#L97-L112)

Pinned Go and Lean agreed on 228 boundary cases and 60,000 sampled cases on darwin/arm64. The sampled cases use seeds 17, 2718 and 65537. Appending U+10401 to [0, 0xFFFF] must return [0, 0xFFFF, 0xD801, 0xDC01]. A mutant discarding the destination prefix fails. [Reviewer program](controls/main.go)

```sh
make proof
make diff TARGET=unicode/utf16
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/unicode/utf16/controls/main.go
```

## Independent re-review on 2026-11-28

Reviewed the pinned Go source, Lean model and theorem, differential oracle, and reviewer control. The Go and Lean branches append a BMP word, a pair from EncodeRune, or the replacement word. The theorem gives the full prefix and arithmetic encoding, and the driver compares that full sequence. The control rejects discarding the prefix [0, FFFF] when appending U+10401.

`make diff TARGET=unicode/utf16` passed on Go 1.27.0 darwin/arm64 with Lean 4.35.0. This declaration agreed on 228 boundary cases and 60,000 sampled cases across seeds 17, 2718 and 65537. Its reviewer control matched Go and rejected the stated mutant.

Previous evidence fingerprint `badd1c1b8e86263eb63529cb95639fe20fcf7e8aef813412c01ad7c4b311d5b7`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent review refresh

I checked the current Go 1.27.0 source, Lean theorem, differential
driver and existing control. The theorem determines every returned word, including the original prefix. The pinned control rejects dropping that prefix when adding a supplementary rune. The comparison varies both the prefix and spare capacity. Backing storage and alias writes remain outside scope.
The shared reviewer control passed on Go 1.27.0 darwin/arm64. The
integrated target verification passed before this review refresh.

## Exact independent replay

The pinned Go and compiled Lean comparison passed 228 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed. A temporary Lean mutation that modeled discarding the destination prefix for a supplementary rune failed the proof. [Comparison](../../../../difftest/unicode/utf16/appendrune/check.go) · [Reviewer control](../../../../coverage/packages/unicode/utf16/controls/main.go)
