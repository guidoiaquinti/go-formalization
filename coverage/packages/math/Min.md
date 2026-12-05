# Independent review of `math.Min`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Min.lean) · [Comparison](../../../difftest/math/min/check.go)

Evidence SHA-256: `0d6ae4c371c5dd49e83796cfc280c4f2df145e494a60fbe3d01c610ddb41aaf1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4dbc93821598d9e8e37edd6dd983251ea3c8e6043d19dc85f875163d5c19e048`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `88569ed1c0622c0aff97a17c63f5980a9107a2f6a8294fe7272b6cbbc3ce34d8`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `33003bff466a0e6887d399ee779ecccec41d85a25cbda31002d93069682972f1`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fb94c9530f6b011f9d46c8a2bf60644edae589032247b15f65f7767610a2edcf`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3564fae7385b6558ca44e723bee9d8b241d641f6233c4561f2b6be4ddbeaf628`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `22e79074ab9b4692033bcee66780a584049ac89d032b100594dd55f08a62eab1`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `1651bdf8b7200684007309435dcd844084b2382e5876e254f2d9718e42bfef92`.

I independently replayed 576 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree. Pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed within the recorded scope. The compiler-intrinsics-disabled comparison also passed. The registered control passed its distinguishing fixtures. Previous digest `1d8211f4492d0c631f64415a70322d3bf2adba65646a94c4e22133e0ebeee2e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe5d1824e84455576eba67272e36ce6877c8af93c17f1b2773de816678741805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c594a8793aa283cc3a8784469757b1b1ee641313fb619e4734115590fae4733`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `884100599a4b5a8d67223d20d766a635fbc9f6bdde4731e93ca8049990e64087`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696ca68b3a5b3d3307ad259f25a42bfdaea2cd5741908c322960e2a2ddce4f8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b468f7cce1c06771116b4fc3f10573caae695cae2cb460e7e04f1080725b3c67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b424dc7b4b1aa605ae5d33147400b4b46b37068cbacbdb05abfe9192d0401e2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9ed5b37600efbbb6d0eb2635a42b7c26a432547e0af8363e30fdd4e761a3739`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `593dba1cf7080ace68b90327ebf5e16cdfa345f969b356ef57b2bc1816278476`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e632d76fa0d3e99d462478369074b8cacbc946cdceecd77fcc78242baa231957`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `819d9f30cba2e763d67e5b24b3ac2808a29a85168b4257510608f8100db02012`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5ff27b9b57ffb0a9c0d734a56bd955dbded3380a5ef0b3f40b5a4301bacc406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b71c27de5985f6e610154bf3b46e007d180fb759ee287db3f9adf858ac88fa37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6bb1dac32cc4c4dd8d4df28f93c18e63d7f29bd1cc6a02a2a97542a3545557b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `986179702a6e027ee10bf3f9a5610fd37a31cf2c274f81bb0898a67b3402f616`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `309b58a97a3815403767bea62ea2c773fad4201e45f74148bcdb7cec0b29e847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4793f7ec78031781619a2a20133c5e88f65bfbea5e2d094f4bf52eae39110d08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e29f989519848036ff5f33ba990e346d87fff5636b04794ebf9ed259a10e346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64877b3d6bf2694b85800c0b9806948f7fc36ea1233ad47321e921e7604d7575`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b420bca303930e612a7dfeb04acfee7c1f91d24942feb5957742eceaddb8d5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b905abcf76a1da7e69b9d22ba8066690a6ea24ff60f51e10cb54f7d2fbda8836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74b4352ca4f39dd84290b934472df4f82caa7f7696f3276d66751e4bd75b83b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d95689953056a7cd2ee56896cf47f3955de45d69de4a3273adbc580305c22bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abe84abd2613deb10f07984f541c693998c95ff5b8c520c73cccfea9293ac128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b9ba3f34b9de66aa5c8626f885b34058d7915694c329e30db75a39648f2f541`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ab5f3117081858c6a1a8e23d3b8a16633eaaa5837f705b33a1252989a1d1fbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ceabd14acb20eb72b8314704f7568ec35e7e513e31c8c932f75413e5db57345`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54fe1d08666b18e1feeac4f15878f7da8f0093549157414d033b7b03d851c1d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1886fa53ea9cc88931f613f5a9f9f44e1fdf68dee5bef04875595778b098d68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cc7e5f1ebb79d9f4f37cde2900e75f8d2f4793cf249e1c2a2c876c657860ba6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `817735ffc113ba01a73dcab495373baa9d198be502056adb9cc8305fb2a71d4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f02c2879a04d23222685367c65026c4c211972d1855849d1ffdcd8663f55434`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30ea63245125174a2e2e621260d5c8f08406a9b69c71de3bac5f2e791dd12acf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19f80be647d684ef538766749e8fe4561b6e96ae80636b1f8b711928729e01fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `220f0f5ba61db5747f053e0c97116a8eafb520ebad60c87b3cf7c76562606830`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37a6ca420e2e84989c3132644c6e67991d110db056a8c363219f110afdc583d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44a64f76e6c3d73f100c413adcee5d8f9c95dc09fab90def413a1eb8c1e5c4f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c6a8fbbdbab1a573ccd92eb0885cd13e0186a5bcb6e5782167ff21d54020d64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dde757de29d49eb597f00eb0fdfdef7e241ba8564a0fc7542021ea730bf590c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45ca018d096c9cd5371c5eb4f074e9e8a088200daa8ed266db67e1226cb19499`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fbc7f06272b24f336dbaf631fbb57dd249150c87f744d7db0988e2165c830d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f64cc76ec7ba2f5c368f7c4a61874a9e2eb1f8c654838320fe81b7fd2aaa4416`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bdd36f6c977cc62a6b1185039eda02c57d1398dbbd832d712d219e58e8a9447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b5e1d0c896ac2ec4b0d3dcbeb4ba2b1b85da21b76d4bfd82a76fba32a0e599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbb3e16f5f3e9bc81d1ef6cbc8e9ddde98e6a960d7a7f427088e62982cc8b786`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `845d5ae8cab0d81f12b7e2785b47b0a3ef88994b6ab11d1457324b2673d26678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7248c3b03fcb09a1955f3c15dc549c2ff3e73e17de91188e19eaa56eb3f87deb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62f7fe51ee1e83c297ca9fb3f0f63a68b65b6d570c84f755133ba6982c87659f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80a6e4a9592d6f3d918189200b152f83ae9e92e679003d2785fb889b863848e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b88ba4f9e0cba1770d86c29d5c62d8a31f354bd5aff53903460f16675056fdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3986fa1709ac5a79f2ab5cdc73d5cd561d3ec83007b0fea66d05803a255df838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50dcdcd43fc7fa661df1135b19b122af705ccaca135a293ee6db7c02817fbd84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d555dad633155366daee975a71caa00297c3e0c3f38eb827aac90ae7ef29481`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3030a5dfa9efcb4cb6cde0d1207eebe4a0ba96548c7186aac6e41e14aa9e0c85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e21b25f10a6b40d57f77b6ab1f4b86d9baf8a57fdaccb10758ff7d21201ac4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97e91a7ddd36bd0ae19dbc6faa3d4f02cdafd0cd5c8601c63a6b586af4856900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04d1d3c645b089f03abf3fbfac99f28831de158460634e44e20fa623bdb2dec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fc5169f312812d46f883bf8fb61a5271aee7ced625bb9bcf0adb1cd819bfd96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a5d152a7db606b0a7f096d27d81a71d329aa7dce56e50c527bf85b153d1ad67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8c0e2fbf915ec5b5e4c8a7ac4610bb38cfdabbf072d9aa0fbb52f1c3cf846f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56cdf2532ec2b8ed6c4a724c1b29234d5c8cc90758c3c8e054a57cdd6cc931c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e95ca8cd0e4a7963baa532b1bb5ae501bdfe8114d95a22a641d2187bcf343c5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d9e5cc6cd66185095422b7541eb0cbb35191cdac5724761d7f0e24017b32806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9ff600f31e0899ec60bba8124d73e9c3827ca9b07595045a3da1cf62d879e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0287f23509bd6e978a9b25b5d434df846d2b2b9a1be9792af6b72bfad1600daa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c74f4d18b144d333846f50fa445ee7224a4cd5a8ccac5baa08f9cd60b65f310`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93797140d366881d4c9c46a0933967b7cdb6899f9a27efe47e851d926e7ba992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b4c63ba6505f07b47861a748132db4148502244a4cc19f54147443a660539f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `459a91413c801dfcd6100fda2218c8c3086e3385ffd5e8c3a9bd8a96d7e2751d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf14ab4def7e7047def300b94ac5f36475dc16cd503f5c9f0f14eceae9bd5fde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa10a328ea95c10b459b1af770e2d099890dd202ec8b29c3ddb2fbbf2f47f3d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20185c5b328490833c5725968185d3dcaf577faca5d27352bd4639a9cc1f9941`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bb20ba3840a3b427f1876cd6eb8e67c86470d29852b1dd68e3f077958bef7e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8022dde8b75c42bd592ec8342c313fdfa7b1ae0c57d3228274cb5689ae6f9ed5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c3e7af51ca51878d7951174adb43f48eb545dfddd2698fbe2bdbe40ebfcc5df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c803aca138b675ed4e57726102ec8af08c244f17624193e1c7b18ac0c4a64e2e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b25dfb4c85b8089cc257c47a5ad1f053098bb2908af45cd3bc25731f483de5cb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83d631a290d832da4f7a59b0d0a203423d1865ea0a08ee2e7a088f9eba5cbc87`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0752624fb94901f1be506fa98e041f17c0736539d093dd273c3775e87f543d2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d517547b18986b278f1c8a4a3f5a2a05d05dcb7e02d11e0603d775f34f2e52a6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1d778034fa5abc46d736e49dfdae4b40e0224617e4b3ad9460ec531c2363b2f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72a1062edcc7f35d9b1aff5bc69a90028f86636067b4ca06c49c1026fe301df5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `acd286e67c9392f640bc98a5437ecebf957197f1d111330245022a776e96e4a3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b1793d0b895a402f5f0834ec965127868cbd2ece265c7d77641c203cebf5cdc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03e868caf57d05a131b9fe98013bc66f5d8ae70e695e495620afc003e5cc319a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0396a2a4aef4df9bfc08eacbef41feb119fab71698d8b7c6b7ba50c4a6cd9eaf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49c0341cb774db97834288573bc4b9c2d554bb974a0d2d4df03df53c6c9c0d60`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94565c8d1032f0bf8ebd4796b5914906952f688ba4dd883207be2cc516777ce6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9fc06f1d76c449a7a4069c6e8ebcd88e67f0da0d7b7aa48e62648d100c3e194`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97532e4f0f4561fd01f73dc6fb4b99c004a18eb791185f1d3fce7479e819ebe4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f2225b6f9aaaff005a12fc2b18736db9f5f92eac5eb2abc18bc585209570b85`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fb93fc7f08e26fdb1ebf2d51274d70c3748e19968a4ee16f92e822c8e071498`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7171fbcf6ff93b43dda5dd307f517615e16c2fd18c7145f70c8a5008bab5ba6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6ace06b89b2e4e38968199c996d11ee7cd15e7273edb770aadb40dcecb4e009`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b594e704ad3f8b9b976ecd58fae39475795e421dab0e18c32fccfcd51a4bcf5d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e36cdb8ecd73e842fe9498d610d2bf133f9c47faef251b0311df266323ed73a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4492ef665cd8ddf8815ce3cff2d8f14396f7d25f67e91fb536fc30bebf387340`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6901a70ebdfce2bdf4eb6c7835cff6c12dedcb6628d741650682a40adb63f692`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1750c623024f3abafa21d443afdd991923ce6ec0da47eddee61f684fbc27156`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc2fa486906ae56db7a601b7cb58e9743d11bc705c028acc09f628c9c6026172`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f83889622afb170917d18ab903c171f2bc93196bb545c26f69813fb928ce1e64`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9975df523ca4964e4cf68b1f284d07d5939e2e05ed4dc344bc306d9625412953`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae6cbe2c136a3c1014849c91031c64b51c136728427b71e30ec72beb5ed0ff4a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38155d3bfa2ff7afd1cf134577ad7249115e9776db0b7c8187e271b8a50ce484`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `748a069fd30210c0d9a3243ed91b62da77dc23863de7dc73c09308b74a3f517f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e5874f681afa2091a24cb2f5343a24ed645e2efe808d090d1470af5d55251dbc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e25c2821174dd2238be4e6d72e84054845614d1ea7af0fed16971dc985eb2ec`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6813f044836e6b92a354915458cf7152055ff6606d3c55c71de49b988a7f35be`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e99fec3ec48cccd67ba3a072eb5d5ec5a281e5bbce27c6950645bc8dc870094`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3d76f186ace582a01dda307b288e2605dc57a087aafa87f508b20809f0489657`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `208fff7cd8d1645e577479604603ab59eddd8c712cc6eba11a63e09a15d61490`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b1fbb0358abe990d2f49cc1f5a12bb3dcfb0eabf250adbcb38e06f08111f02e7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c23eb5728222e026e43a91603fb0cc160d0385c57082af51144fa4de8ada34e7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `57e707574564f36dfc7ac736ebb2f94091f7e57a272bfac884468122d6b13b1a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `936c404bc23259f4a17d073097634d36663af3544c7d31acbad420b9656f6ec1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `71c4b6b2a92eb8e6e2bd37d1b1655a804ee672d4945442508c783fd74976468f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e337cfcde8b6553add3cc012d582e40ba93b55ce86fd2cc385254744d0cdc9df`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `add21a7b2c3de6a70cc8392ecdf641fafe9ac307bfd25acf6afebb5da82181cb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `47dd794b0ea6c580deb1a2cd42ae605107a5ac33638d04ec8f4d8ec0dc795a85`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0b984bf983a18d0f1c3e751175db0fbf1df276545a5e4b0fa41d00c945645097`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4ae7afb369006e0751a0278b77b3374844d8741cf712c8bf4f23e95d172ccfac`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f640fc3a002a19e7238771cf468e9335dafce97899932713525daa4351c8b467`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `43326f358331981da522734eeac6addad30fbbcfb071e1f9b20bedb69e260ec6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a488e7fe2cea847220a5f560c9b4e633112348db233d57a8d07b6226cfa818a2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `617fe19c90902614a5df8d95c3c0fc449c83e8815e8019c8f2e37974d5263469`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6a031eb513261f787a4601e27e035b7bb6ac1a7bae7257ca4db0be2f8a972d6a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9cb3dc9d39a309f34fca53dd5560968db378a985d131dc7f9903afe5c4fdd2c9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bdbd8a3ebb1b09735641522337e8f5545c415573642b6805c09e156e6e427387`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6618d16d8610231db288dd081e3e4c896cf44830e03f92e109216770c6cb3347`.

On 2026-11-26, I compared the model and theorem with the pinned generic implementation. The model gives negative infinity precedence over either NaN, treats both zero encodings as numerically equal with negative zero preferred, and selects the lower ordered input otherwise. The theorem justifies the independent unsigned order key across all binary64 encodings. On darwin/arm64, the public entry point can dispatch to assembly, which explicitly returns negative infinity before applying the hardware minimum. The scope covers exact non-NaN bits and NaN classification. [Generic source](https://github.com/golang/go/blob/go1.27.0/src/math/dim.go#L66-L100) · [ARM64 source](https://github.com/golang/go/blob/go1.27.0/src/math/dim_arm64.s#L32-L49)

The public driver and compiled Lean agreed on 60,576 pairs in each compilation mode on Go 1.27.0, darwin/arm64. These pairs include 576 boundary pairs and 60,000 samples with seeds 17, 2718 and 65537. The independent control passed all 11 fixtures. The NaN-first mutant failed twice, including negative infinity with a quiet NaN. The positive-zero-only mutant failed three times, including positive zero with negative zero in either order. [Reviewer program](controls/Min/main.go)

```sh
make proof
make diff TARGET=math
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/math/controls/Min/main.go
```
