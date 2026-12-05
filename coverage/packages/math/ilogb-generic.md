# Independent review of `math.ilogb`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Normalize.lean) · [Comparison](../../../difftest/math/normalize/check.go)

Evidence SHA-256: `c52308648514b005e7256b138d4b7df481036f2ff7fe09e537effd06427cee24`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `57163c13b551fbc29f37349a67a102d5ecfae01c0a9c18fe97f0ffcf966f70c3`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `73ac20ad66e64c01ffda36452b025aa0e6acea09baabbedbe523057e8fad4f5b`.

I independently replayed 216 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 with Lean 4.35.0. The registered control passed, and the scoped evidence matches the isolated files. The previously recorded execution profile and reference limits still apply. Previous digest `cbd6ebf39ef897aab1da23159e937833657045efa0ece3175999e7885d179013`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `109489d909831316899effc3669657b5020b637771c6b47116b39b89c9a1c9dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0af476a172c1a0a4beb6d91a819ea88541830d9612c5c5c0a3897200d28ed539`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a51d5ccf1387e2329ca916ad1370b1fb357a14f440caf24f1c3b643c8491b3a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e69a88c1de4134854796e67280386054f8b54db957555f0ccca024204c9dd95f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab28e0c7fcaa42ed7d93932fb8aba9f0afbb07fe73453afd60e60093244d2f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a56bbc77cb23399ec7d4ac8a65f91499d8fb4194536580638360f57117f8b71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bac88886e0d4a92f680ddbc4b80fa6058796e2e9b1a96378db34ad19ac7d8c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a50ef8874d2bdbeae84d6bf9afd57659170cc6ff54ecbb02f7fef4e3c43d1f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `954311b728e5660b72c59b70172b23a1d75c1772b9fae5d166144b82ac9e5b34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6942767ed11d625cea1b0357a02d35b2ecf58f71d7bab87aa63d8921a1ea1cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5008510ce2f74acd13823af401d5f21de7347bfdc726dddb5305ef8015fb0e80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7eb7529229988dbc836df5429ab982e70673b43b7c1f093bd74efbf3231a8d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b3053ced3f4e1053ce20a4f25c9163eed7cb0bfaef2ba5445192e57dfcb24be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b5b9669417cc1396c9bc81eccc02c5b6a5f9be0f950ad1f9a1d86c7b2c07804`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `052569a7a5555a93cfacf3c6fff2adce108c463ea5c4956e52aa2707160fc797`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64b52de6c37929a3f8e8dada9f9192c1fe9861af4c43bbe6de93c85f2c7e74f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e16085919fedfef57364c4a29ba5f0234b39e63ac0cfced0c1830997a6fdc1e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12ece66ae548ebe895818884029fd05e093b09c7bab244736ac3b7879d24e0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46299119e2d9962b35edaeb89db72afec685164cd54aec691f1adb2b418cd021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eed7f5ca02067b5a1a71688dfd05eee856245eaa1f7a7ee4c2ac2741aa389d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93d98e0c722a66e73dfba4f70b5174531259562be97c5d289b851074c6829046`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0290e95f28109e41643e42e9026061e2220a9a6dfe562a61a4380c4cb99cd530`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdba076c1c61ffb852fda2ac79f8335ab24f2d8ddd7da3c81673a42704039f0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3622cf1267e21e9fc874db72331768fc841ef7474962de46b7d54e38efae4024`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `238a58495a6d5dc4eadca54b2970d5142e03c7f4808acea3b61910bcc2fce946`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c43192c5caabc01cae99f04e9e9770e2e7c086eaae18a383f60176ebe678aeb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58f598b1dbee6dc88cf9b87c74d546e3ad09c81447cd5996b09c925b1f442f0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1aa5ae421f9bc11a68a338987850dff1fdf54482a83af3929f1d990ed35a0a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34a5e0e957d8cafd731d3d1f88abe1494ca203261f34ec3628f09eafa584fb8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44a04784c6bdd6c76e4c5f01c926dffb8c5a611deccc922e4f8e8499e669741c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a48a810e504bc23693f6e309bc08a4467501c27b1ca6cf8399897d66c95b16c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b87f6a44661c8811a1adaac81a5f9ee93d0e7694af133beee70fb1311d62690d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68712f798ce5fd8dbcfa12c38c76623d9c569e33af0a140aa629c5a7900f017d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e62c3be8d2b76f76f98b8a3bf9b37bd9e15519e5ceab3aaa08747bb139210e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b01bc854dd05512927ae4c0ef74b89c12ca5b6ecde58db61b66482d53a05bfe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb418e44b3f67ede9bbc3f298bf43fd8c21b4f19e9c7beb49ced83d06dcd5d15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7ba3f8e672d2f2d46d68a922f757271f6210e45cd147dfbe792e99b68f67ae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c75ce99a0f31f7269f1a20c0257a0f2e4b4b6399fe17ae16cd725dcde3377d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ed617370cdb1b859ba5cffccd816fe9d109b28a81c10f6410e525b2266f2f54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb4d02af698986af504265fc144356af62990319ff8c30e3d19c4e1222fd5a1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1686399a1c2a6580f1c240a8760f6fd4579d27bf79f1abd37dceb29e74bb0d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `047fbd0d65d7e2756d57ce6bef734f533d8e13095996fbd862b60272f0fb369a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d9104ee84abe2acb015d6bd9ece6627f605fb9cb8f592aaee6dd0e2f1bb5cc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08fc7375d41d2c547e2098dd7293dc02ba1145e9705f3e4f5f807f5a4d9db326`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1779e50ea9fe5ea68eab214553050e11fff434e3550df77b81de928474a90c92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83f685f922035b016e91318af204aac7036924e4969438646b4ea3fdb235fa9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6935969647a93888277b13c3916b12a3a310da3bb14c8f60c61598fe24a21932`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa5dee78dd474b40053ce3fde07e125225b89cf50de68d748225417617547b24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3afc96eb1367dd2cc9b5795693f98305e665c7eac81b9ccd2cf87a68579ba08c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6cc53362cdf199f930ba3001f95371249eebc4fefc163c905aaef96ed4b5ad5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1d43340d3086537c62f0e58e9c36ff1b471c867c54e7191095254d3838a2201`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcef29d6225cd76ebee2d8a6a63a233b192841ddfb14010172bf5e7897ca8d51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aab869a69237f9e7811b247a7640c39d549e2bdc1753cb788d808174f1744a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df953cff084ecaee8f08d8de8abe1d11a2c984f8d9592cbe49616920d7b805ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90402d46bcefaa123d9e7a639434a02bd842f74e4738939d3e06b7d69854cbc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1ccde1785801f19c24c064dbc11197a7ca757a37b1949e6ab8eba7d0584a5dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9564efa1c4c41ea6a4473cea5eb4d7dee277e321212aa2c559c281e0f5af7005`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3affce075ac8de86e095eb9375a2c1b97efad1cfd7fa9d9db7b9b550341a971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a56cfd717d842662e3bf93b63e94647a35af694bd0c1dfd07d599e518ad2dfce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a259b8d47e010a4f2561dc8ec05d8246f40c752a184cb4af2403edb7917d7af8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f483e07c5473ff76e8487d2ad0c3db5551ded62897886cc4a59ddb37068a08e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb67b56005e804af2fd3e5feb685f4c67df1c414ce7065a8b6ad83d5abc4dba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61c91e97623e631c678a8fe9c3bb5b64f2f030154b780322ac4c11e4a2b90d16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b31e467d3bcd87b464d53fde0c8ecea49908d2e23b47ef5e655ebf6eb4fad12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa3c259f561312cdbd77a50f3d18b2a73df8cde411673f6e3da5190b440bc738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a3efaf84b6282573a9ffd3652ac4ac9799819300af725cfc4e118cd7e1050cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb5c6c93491882f23d470318c635d889fbe9d38459c7bb7a6a7540eda30d4a22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1618bf5ed1c6a66188350e0964e7bdd3e84082f4d459c3e770a30c00e391fc41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `004b2bb719db00cb20d4b7400cdb0ad8abdb7b433d3fdecdddada1c721ebf945`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41847fe6260066a7ded67bc4a202ccfd6ca953852df859bdc9f895e6be283457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1861096473d3e9c0ef5aabfeb3ed2a3fc106c5a194896066d5fe85661b42bf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f70b60dbafa9815efc35cafeea562eccc440871f92eb72a1cbe1a3e698b102d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7da1a8068b76757d2bd89fb5e5792b17a3b74fd1e555ae167a2effa4e38fdde9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53b4e957da7b92a89b9210dd95e45e74ade44a1a9dfc0820f6979d18c2f246be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a2e78cacbba5f3b7aeb19953f65e61890468676fcbc60b83f65f6f30c82eea5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78bd0ccece4d2d65ee8298c0511d438723a3a4bc77e96a8d1d9792587c0742b8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df5ea4a7bad843c5bd4d722e0c4a0fdc34f597583f0e94c7ceff1aac5543e770`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d29ec2b255805b3b479e74c1c8a27a81136b723158ef7066617be248b8426412`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb931820be6ab9d6906953fa2e889f55c4d544522d5925bc2387288241b7ded9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82f1cc6476facadfee0f7e1dcbe93340bd03fd13b9a0a8e0fae4f39b1669aa83`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a97925dc7d5c060c8e2fc0db8618bf9dd464e970ba092893baa204372d61a9c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `daa6120ca6b3d722e516cd1c8a0b80e7794877cd93f027c4ace88e9018494f97`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d567724e9705cf819a2809430c5a0ba1a143010cf9ac6469166885bc38a14e4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c93103bb6cad18b2d09bdc74196d13afd1280686d40b2f131cf1e4fc77677c2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8da8734742522700936c041f25f97c04efa705b8ef3d8f4f30152a20104330e9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bffe3598a790e7194916217bc17543303a408182a93aba05c369bca61c695e98`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ed1679197373ce8239cb044f85f4ab1b5d9e242ae5588a7b6b5c30dc0ec499e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dac7875282ec6b74653658713c1d8616dd85bccd49a82074dddd71f3efebb878`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `804d6fed450261c9744916ed0062bc6a2d0cac68127ab8661bc0dd673594b860`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `057b7d086ca8ab67e1b28bcf1084f8c0fc083bcb2be2de25c0d4492dd2c23c6a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4912b0fcc1a2937ba9724f6ddacea6111194d4087085942ea61831cb2fd72ed`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9a72e27b3879c7f68edda8ed14ca3b21d6e782c4fb8a33ad8dc91899b1f1806`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6d25374d93eed3b84ce16d7c0c489ece7d1752ab053a05584c231e8c6e6a6cf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d80dd391dceadeb0415572e5b7a09e13f6080256205f5fd3bd42a42138a131e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecfaebb1c41e3eefa60bb33f2e0821e1b29975966f05e82297ed041855e4b261`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe6202ca412c5ababddd3c10d93e3bd9452ad446dcb033ae4a39a8d45bfa77e1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7932426c93f5ea68ad748a34b6fb1e7a97e190c921d7844e94aad730f2c30465`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `242bc4f29850f72c433eed49ac920782e2f9572f0950237d7b1e13e4440dcc2e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72c24e91691e20b52f31b3ba5ed7c781dcd55d3c1ace07ecb5b67477c03a027e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d75c2f7156b5c33f4bdb1f7b3bb10fa09a22eef23308dc5eff02df2dce43fbd3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86f7f9debd54cb0619db3f024c7fd1d9ee578001614c7f7e1633f0458e89a935`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `183933959d0355560e5662c26c54f68cc28985acb4f29843302808a4246adf4c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92c61d126bcb374ad01c8b0473b3f341ae95e872eac7cedcffba3eee781d3228`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8601a22bb6ee77b4a7b7d6c90926b2ac4485ea666b60a59a8de2fb5c4a3b1171`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0237a855cbd8903edf9a821c8cc2359cfe20d4cbdd8be977e3a6232170c1d744`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63e77f9721d1edbb1e678ccc0d5986fae396dc2e17ea0bfa2e2b50db0737f716`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24e2bd97096d08c53d95ebdc81692c320efdd8028a2eaf26c58bf784a3dac836`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `428ffff19bf451779b43a0136520408e238154e92343d2b1a79945c9715673c3`.

The private helper normalizes its input, extracts the biased exponent, subtracts 1023, and adds the normalization adjustment. For normal finite inputs this is the stored exponent minus 1023. For a subnormal with highest fraction bit k, the normalized exponent field is k+1, giving k-1074 after correction. Lean proves this relationship from its binary64 word model. The helper's finite nonzero precondition excludes public Ilogb's zero, infinity and NaN branches. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/logb.go#L34-L52)

Go 1.27.0 and Lean agreed on 216 boundary rows, including every subnormal leading-bit position for both signs, and 60,000 samples with seeds 17, 2718, and 65537 on darwin/arm64. The comparison invokes the private helper through a same-package bridge and uses an independent leading-bit oracle. Run `go run difftest/math/normalize/check.go` after building the registered Lean executable.

The shared control passed seven finite nonzero inputs. Omitting the normalization adjustment failed all four subnormals, and extracting the original exponent field alone failed two. The smallest positive subnormal returns -1074 and the largest subnormal returns -1023. Run `go run difftest/math/normalize/review-control/main.go`. [Reviewer control](../../../difftest/math/normalize/review-control/main.go)
