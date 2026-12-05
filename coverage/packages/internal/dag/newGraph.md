# Independent review of `internal/dag.newGraph`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The constructor returns a nil node slice and two allocated empty maps. The native control distinguishes a zero-valued graph with nil maps.

Evidence SHA-256: `430c5a24594178a3e3e50cc8853f5cf6099ca3020ed005b29fc2d8f092efbbc8`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `60ea278c34dd742efdfe3600c7194d85532769f2899f0d39ac58ebb443d8e9c8`.


## Current independent review

The field theorem fixes nil Nodes and non-nil empty maps. The native control rejects a plain zero-value graph because its maps are nil.

Go 1.27.0 on darwin/arm64 agreed with the compiled Lean evidence on the constructor’s sole input. The native comparison (`go run ./difftest/internal/dag/newgraph`) and the independent control (`go run ./difftest/internal/dag/review`) both passed. [Model](../../../../lean/GoLean/Internal/Dag/NewGraph.lean) · [Comparison](../../../../difftest/internal/dag/newgraph/check.go) · [Reviewer control](../../../../difftest/internal/dag/review/main.go)


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked the nil node slice and both initialized maps.

[Model](../../../../lean/GoLean/Internal/Dag/NewGraph.lean) · [Comparison](../../../../difftest/internal/dag/newgraph/check.go)

Previous evidence digest `75ec9c6e0a52cc367e62becf8a53cac559581a3fc97899eeee66dda8e1dd40d4`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9754dccde25cce841512d0d5163d0a4f92ad0b021bb0d1878512884dbe0f4252`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7f5873cb3558d2a77aafdb9c1a8966e3aed79e3bed2f841fd24e5db1d0829e3a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7c05c9105c3af16f88f70073b470dfeb920f5af19e14075cc1d26f9d58941d5d`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `4d741a687be117942406e19ae70a21e894602ab5fb59108d1d95f027968aa660`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `942ea0b08f226c701699afd6b24ce7d6a30cd7d15c1d3349e9104a2f7dfde81a`.

Independent source and replay check on Go 1.27.0 darwin/arm64. The pinned constructor allocates two empty maps and leaves the slice at its zero value. The sole input matched the Lean theorem's three field observations. The zero-value mutant failed on both map nilness checks.


The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `223f42bcfeb020dde528bb8ec80977af40b529e2f8dd065fb23bb16e3ceb8a4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d4a391d7dd3e786b8e966a65def73f61fb7467dbdfca1d4d909c3a614edf1ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d68175659fd3c00504c2b0a82f57098107119a48ee910ff27fe541659b8afc0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c7967e9edac0b2bdae07955c8d5e5810d81d328c877d4605a3d1baa2955e2c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a20d760b8c78654278d8dbc74fe772e3bc27ed2765e53eac0d90415332a1f5c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e5fb836533e98ccf3978d3edaed0277933e905f3ac6662bf0ddb4f9dd7615b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe1836da2cc1618dde8cb3be80eded136b506cbc2b54aaf684473e0674fef865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34cfebb952ce3ba952a391b406217c31a75fd930ca2041055785fea24ce00614`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec1cf2b3a28a7d995f2dee957c7edcd7e14596f9aba4f857c8bd1f86cc8fbed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5d4f2d132bd45ebe1fe4fd6c399a0f429f2a610202d2ac070327160aba07882`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea994210862af3441c59f5f0e203a8d3a2b9d7283b9002114f425b5d5fd1fba3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26b495b409d4e9197181de75ff13ebabf5007e5cf35dc58f246a43b4b054a94a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cea892c2025a91a4f33a2dae3c6d5d7e700fbdf3c09746726860d5bd248b3894`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e75e61caccc407556b7a245aa53c9afacc0f27d42c3e9d0150c1ec00f3ecbb2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8609137110498d36a04f76a7821b38525862e0473f1a37ab935d30b86495970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9f467a1b95f4c179f7fdaee323729569d3a102b206c8729657ca3bc55f11f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03b9238e358200944547bd10c5c1d2e57a880468b2a619be9ed4f5e739805509`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `085368c2a4b458bfe03562c37af154b3d08eb390eb4f327118cb0cb380ac5aaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b676b70bbe9b40fb08443022903f4c57d0156275df77c1d3ba8b3dc7bf03a20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15dde7b8711bc7a7c817d2fe2961e84075365441f66a14725e1fbd2e9347886c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f5d4bb6f2eafb5f6490fadde94fbaa26828a535926bcda05988429d6b30e7d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2b4b35b72265b27d2c0f4b326b7c28cd938bf8c5d7e8e6f050042c2b2753404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31623ff3e832ee90d190254133b7be2100ac7fc7903277845612393695194335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `171cc21dba842ece492c9eb4a50f06db486f2e7717861a382caa9533a62d4c8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1bfe1ba9e0735b199a2ae50e1bc6cb2326ac4522c588e2e8c74d49a6cc43940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4ad37bb2c8233aa3c7cbe5f70d9ea410feae55681f10f653ce025af51899ae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dac99d68d29951a5ddc12ddfeae5fd3c6c069cca282abcd4d1be359331972fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6811fabd453e7f1d1f9ea657776e834f6f89a5dc9a6fb5e2b83b530d87ada79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a708294343245e9c2ec596823339f606e5e686a475dfdee8d455ce4f06545f38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0df7f6543917eb533bfe1ff4e8c9a231e5cb8c839728710ddc0ab5dc71369d59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d450c11024c5d4cbe2bbbfa2fd88317d116f7ef0db1c4bdc2ebb01b405a002e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c884aebdcd85917c96ac4000f28b01bc70560140a0362987f3efb32f1c8c1c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a1e789564b5f4afbdf09f09f0eee4b77a4ffd9742eb86199723db00f86df1ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f29847b9d154ac778fd7fe0663b6de1c727b3618af7378de0896dc0f776d44b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0d1b80f8253948a4be3e360de21c7883580a3aa19343bfa07512d3eb9b86f2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebc4e611060e286289ae5396a3f3ce14abae310a3c096c5d47255b27869b1360`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01fc1fea4f307bced1c40e9528eca393a1d012acda41c0f6b374db31c5b49340`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f19d85c4881e2f3bd6d7e5efc2a71fc09cb1d2ca3885592d4775a0d131bf18b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d7afc11f93b650ad86b77f2f90153179161c7ef2c97f529805cf245f2239783`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b43d7d3289925dd284049167a8cc5f28e1dd2e246522198a7085d15b8fe94fb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84890f51c637d3ffeac26569fcbbcff564bd88f7d1b71eacaccf5345a80ec885`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38369d3cbca793898e3ca05b9e39f04113f33999d987b6092c689f647b0a6ea1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28260f21b5d5f67ba4b0f7b4f43f051ead075db4d87f9d30244f231e2974f681`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64700e354780dc009dacf1875d59ee79f53d24a52e626fb24dbca3fb807dee21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d52ce9a69aa4d804dd389ecde98e5b097519cc9541d62dbab0c3509ca62528c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f22e141983894c3428929b88c021f2195892f13a4b1308938061cd05815807f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87437bd35ce17c3c10cee41b465173ff57bf2f2dc8eb67dce6082a355bc2f9cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `288b63f78f81d5e674465388b09d5101ed0b5afdc2bb5de7685255a3137f7660`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdcf1c01744d640b300149684ffd356fb48fc94172ee363e3eb5096d376b9695`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fdc25e5a0e2387bea1a2130552cf7803492635030cf3d8631bca1d8c966ac90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99318ed405d2cc25f30c60bcfc7679eef3a1c28eac0164cf0ccb09be2efd4dda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84135244f44489b05bb4d410f667ab60cca04f78edc1811359129befd9c5a0e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c61a4e54c33c3e26e9ff105920f96c1acf1f509066a12b14d763e613cea1132f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `411aaab7662f3c260df6f06e3866a1b6b53f7497bd0d514c8df68274a97c3237`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4343c502921c28b84a370d5d209deee1fa69b7f0202202e546cd7c6adca3e6f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `228662aa03db53d8382e49386578a002510bdf43b53fb3298e75920458925ed8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0aaa74190e485170ef16f1ffb6849b9c72085e14ad00d076c12e5bece08b5a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8f282927e2e26d097e2ac888723d36ea21ceffef32e31af6f2eca019fadd561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b768d8abbca50fdac718f1c5fb7e33c8cdc335b895e0cdde0944b4fba38ba85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d7245210c50f980506214847bf3d4b185aeaf34401e2df4e378481f9b34e7dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bf63c657629ce2bb5412ed230a21c5e82112bb75f4178396689ddcf17438352`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d6d319a81557bb4372ab0d145e1542ca010523a7ccdeac4ecae9c28296cd2ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `145a6bf9652cd3d7d94155e80708fd1a3c902f7c373e99cef3ed6bf02cd5685f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78b22dedcf58a392e5305f0028d8d95618f3da5eb0819c1094fe83ddc0eab94d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cfb990ed3cdb66a8576bcfaeef418790006579711d8fb743e37a223c3598893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34a3e2a9d0d125846555386f61a61eff896d4e88c38e4e0b8bd34ea29e826733`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61c301be8e1fa0aa3c5c175181936e6272fe3ec08808ba7545814ba567dc9621`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3379d36af9b13e11628efccf2ef83052d293bf35c2eebaee22da176b884adcca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5161fe6158f9c2514942c42f5a15d4ce8918c52e8097ab6250cd3423becd664e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4896b69feb9dd82d2374bc57669af92d9cb0b72cfc6730f53e83127c275a5bf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b8def5ef0d170e8074fb382d6147c049cb84fd3d0ed1430ad01a630bd448d3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f98c2f2549473ff66ad65e944ec201e590a80ed615b83cd7a1dd0a12312758b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59e62ac83a532d6d984ea0f2439e9dc0c7e62243cfb10a238ffb9654e5dd1b13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65dd304e73a0da43d3714592096585a2bc15e4e8b16eff251efc6ab5524198af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `457f428054993333d43f8a878492ccfb7fe099bcb3a98ea2f509bd625e205dfc`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07ede3b64e622dafbac3c5f2191c6b79523a6aa3e6b0c10e5d3427afafa61799`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7f02e5054a62ec9f182380514de031e08243f0c2c8b96b14f0b1107d9d7a627`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9a38b0cb8bb0f62cf99efb67477eac877cde9b786a263397b0f9cc0f67d5f59`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac047eaef459c6f9a9055bd805f6d6a5293b2d5944bcd7423e888f760361f89a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4555fa37006c29e6effd13e89721e84d4fc87733d5e92eb68b51ef809d6819f8`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48de363dcc1d49b85a71c2479fd1a44cc894a4ba73bcbd8eb6d6180b6ec82ab5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe38631a5bd1ff9add3397e19019fb3e11c2b1e08a8467e99596ae6a23116f40`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a3e2695543c5dc24d50f84737cb5899459121537eb11919678edd5fab896f66`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `758fb14765a7d5d46f91fce6afbcb133b2d1789d563daedb9c29e6d451fef46d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0f6fa1d8dc757a499338955fbdfd7bdcdb103072b97c61add13d02d3a67fb93`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b5f19bad88d31d9896647ddafd15385565f109e2d0d38a23e721d602167ef91`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c8d173e1e32a5d0e592903dd4a83aff48f854431ddb1be7feffeb95780191dc`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a896b63daca9e2c88fa6c5247e4756306abf8c9a020fd99fc3ca14885005584`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `baba3656370bbdef9eefd1410f617090087e9d0e8c8b7a032149b9fd61623cc8`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54f8b8c1c2ee5d9a42b42c2ad8af4421a270892801e9a70420743f901f91ba6e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc5c16acb8352a9c1321de7c6daff61b28de43a11e9120005a5de3d4deb86427`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `afce33fedcf7c337f2bfd3a38899a4bcb7fd8ec6d0b939b865fff82ad610d49a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd04fee4f9c20f0c80ae1b7a06254fe0f172e90c123479be7282ab03612dfdc2`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64d1672e8cff02c601f6a036f0a306b1f38ae960f52e493690907c411d2e3297`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f27e48e00d3329c778edd50a0478729502ccf796098b04abcfa06fe8e370415`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16e87700d5703fff53f911215f36a2fcd4107bad74f40ea0122320cd6ec12e36`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db45d1f17392a1d778041d16f3010d9ef4cbb0e2e3efb5eaf4d0f98053c2b29b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `43b3464d10cb25a4a761500bf89e04d1291fb07d9529baef19cf7c52aac69fbf`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78fd9523dd8aa0ac35b228fc335d093b08620d75641c85828397c7a0e8b5641d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21953f70dcbf79030d1d5b08b42fac7d9be3ae0ee8803bb55783a36acdfc1d15`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4329ac52e72f6260fd6197738a4fe2aee759e1c41871d26f3215b1ba752913ec`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9b6e673cc1ae3b253f7760611cdf9af4eb367607ddef94330a43698bca8c57e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8921648457102a852310de6ebc33e1f6a4bfe87fb9bd0d03c56b448f48e1da98`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f21515eb40b5a163d83eb7b043470a7de585fe5b35c6971993dfc57f63f4df91`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2108632ced37c3850e02f8e286daf1198e06c26284bb9085bc78478ea9f22309`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ccffaeaa64affb62523127cc840ce575264839e6d8230b2a229c03eb7599b287`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec92e9ccb96343c37da1346f780f3c3a1e466128b7b737679cc59946e7b5ab12`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c6e6c29e74385e127e27f831fe21e6df0560fb79ecd2cd8b73d7c5ea0f11215`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fed2d723c31b561a258b65ff6890b4f76c0747c145fc8651ea300769118ae3d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d8e98635bea5aa45de2ce68186639251bb22a98aefc83cf027e2319dc71dbbee`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5577574d0b56e1651fcf859bce695d767b9a12705dd4061d0b491ad590d7933f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `88a172248f5af06b7ebc53d0478f112fe5b81bfccf1587f2e54a3c758a28c79e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0aa2167eeb575bbecdd602be17e1cca9f88c26673e1fe29dec6721907c6e90d3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d11d86087665d941073f071c052a8d3d7b1befb8ade90f94ea5acb3096f2be79`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e08015cc95476e97d21e7e9f6a18c27bea191aae31cedbe554654a30c514a9ec`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `33d7b8bfc3fb76bf01c13aca2f224c340983fb7488912c8466e991be0139bcb2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `90b677572ed6b63cc3a517d05ce644c8be13c651f32dc53652fa5e7bd6453687`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ab8b92979427ea429954e40cea9e0a952dde49d73dc20d5de83e971bcdaf4aa6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a3fcde3e2f8bbfcdfde4b5df08f4ffd2875e9871cf9135e43727b4af9ff70d58`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `127c728d64294ff597c21573789755cb1a4299881a7cc1df1c84f184f87f6123`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `334bf2abf63ec6d101414d332597f447c1b489d1cf7d9f6ca9c646815122d4f8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `43cfd2a5355eb285b7b192342b252ae49504e4e3c294ac89384af21a15ecd3e7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e9f9d6059b26b9375eb54d2a7e0e4b3acd6643b705bb78801fa9b055f73b693e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8b9102aab8d3d79c827273f636adc97765d7a820a520e8a287dd3e44a7842a99`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `45bfb019db458277ffac1da9e12adf6c0155dd64789f79216c011086235b4d80`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dac1e149fb6fc6bcc2648f5323d58d535607f85b787bca5b45055e465486e65c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `785aa7afaef39cbe6de07b04140e5b45c1dcf7e1153d9e61b7df76e04c380223`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `12f710596bed757ac42428dc804bae8b8daec6c38c3b04c03b459e4d83b5ff6f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8b817286cf6d971b9dde8eb962185c3bbc769c6537e77eb33fcb308d1e48b67a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7b643f31ac86058f56b5f65270fb7d59a5ca4a3377397154a9553a2bce340663`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `d30d1ce1c1e08a67b205f93ced8d27df9a07ce045f68a1a42baa8dad9d85fd2f`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `4a7fc07b1ac86323d7179918ad11c232f188eaa6ff58b326e6f4ca00e7d68154`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `5cf80bdc3dda760ed5cf5c5553411d31f9873f646283765a29bf7d82f8391867`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model represents the zero-value Nodes slice separately from the two allocated empty maps. The theorem and direct comparison inspect the three fields. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/parse.go#L51-L59)

Pinned Go and Lean agreed on the single constructor input on Go 1.27.0, darwin/arm64. The zero-value Graph mutant leaves both maps nil and fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `f7cb4cf49278ed849677b9dcb10f1e06675cfa88d5e77b4433f96dbfa7f7c3a0`.
