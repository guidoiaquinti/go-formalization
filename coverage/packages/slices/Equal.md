# Independent review of `slices.Equal`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Equal.lean) · [Comparison](../../../difftest/slices/equal/check.go)

Evidence SHA-256: `a48eb3d4306ecf576dd1f68e50a819e07ac77ce52d73924f2f53a3cddbcfa0fb`

## Independent review, 2026-11-28

The length check and first unequal pair implement equality of integer element sequences. The control rejects a length-only comparison. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `62ffc58e7ab09a4678d7761ad4a18396d157c5c0c241cc0a3ee396a83bbeae35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8885b45c9c74d13591569dcbb1d9a11a9a6e02c12b3db23550c9b9a927078c26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f15e54e2e3d0f904e8071449f7441bc76cb00428778820aec533a82c1557323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a00b6939320fad9200d461f7a7efdde5664fc261650bc3099f585743b46ed70c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `177676b0c625a7b9cd2127a63d4a65ea9fc01f9535cb013e1e3739772fd68c72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `318b56ac8a4abe736befe6bc446158588ff81b8aa4ae2b5d3a5ad4d5d06c15da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e71606682c0a6e0331aa3301c3f1a1e06ce41f1dcb5ec0afe692fa646df16bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4706154b4b8cdd1f0845d1dd0705f00caa7d35b0b72d05129421780524c04647`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70bbd786dcf2cb607367bd69491c51e27bd347cbc1cbdb1dfabd1b445e0a64ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `361b06c9d0e1df9db258b37611bc9df18c40da2cf8ef827bfe50ab66a9fd18b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `426086896e83bfee062a2906d16358e438ff8ab859db287a03bbab39dd179765`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3325d9bbac27918cb61497b4d517a8b463d337fa84d763a0a639b9d98be1c1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `177d779708673968b7e57670feea4956c85bdc1b460f3a5a6c5b201ea2ad65d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `785d3309e4da8b2ef3079e02e3e35dfb5c93a4f38f630e73ebca4b37f1386d20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59d9214e24bff64f97e34c6f21889162f5e09a9b0d723419f671cb73fb7744da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7d6dde8e57aa2e5308f4ef24094087a01fef755cf26c198d578472fd3374956`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c319e1c140fb7bcbb6d33e7f4b23c53bbb89f4ac2fea0899d7f4bb8acc008a74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b40915a573634c482def7a77cabf42eebd7cf96331372a476cea50da587a839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1450c29809e32725cd729e12f8bef9c7ea20b1ef1d89a1c044177550eaa1cfd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aa53a46b188753c2b56a7c00318140a64020a09ce723d5e82465f6f721e68fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d131d8cd43c9c1a1562e9e829b3dd65f5455b3b4d90e2e519b3a4cc04194f7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `331f7b75b44b464e463793c7856f2e96d30514fd61b44da7b0f3c049fc92151a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe2eae7634784890fdd2422c05a5b3bb0edf84944317408c19cb69b862c0f0e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `974eb5065266398110116f1a78e16e72935b64072ab6d65b308a03907d4b5372`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53c3be5a92a2833a641bff1c71b98e80550c3ecd5f893c38b93f73855956d995`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e71a93a5b57c82a786daf1055dc01e67dfd33d4d6ae8ca92f7c32adc0d4bb331`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53e86219028d3022852c421304390a1132629a4873f2761153f9fa5b6ef85131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbb8970b2e9a2873df565ba50bf1ce7bc1e97db18a7687f0880e05454a452c51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25766544d877414ca565cd8df75b5cf3e308d658efe93bc0ea10d517b71652a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0856693a043785830c4ad731d8fcdaa2ad7192198a8a57a4f345abac6e9b65ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5095b9c2ed35aad10082d7dac969e5bff4eeaa2728f219602fc358a9b8496d33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ccdd21bf05fb3da580508eaf3ce2cf6a0b6a551be002f8309bfdc7797c724b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `755e23a1b2af96d01043f41a6af595f3b0b4ee29842305f2f6e09d2675e3e925`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b54f97589b04266fe8806fbd3af7ce0fd6ce7a991eaff034b194e1ee9d4a4016`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f1acf63e9f44c6344b1214c19b2febdf4acefe8cfe92a36fc83569ed245832`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ccb81a95ce06ab2cd4c01d77926caf952671895a544e0cbf5904a5a5e20ac4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd6beaec4fd59ddcbabc2b83f94f761d0e4d5a7e1cb7733ced17fea8fee7779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `027b92f39159f99295285d5026e7b08c16786bb1ae0ab4282056af2679ff2608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e19a1a038215dc70a59dae673b7ff7acd181c8e116c25bf1d6e6a95cf15a467`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8acfd488efb2d35cd01576b48542cfbc4fbd0659b8522436fee85d10a80c72b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e72afe1dff48413a4d27b959a3b7d21b5cb01ada88c2b003ceae7513254ed280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bdadd0486a326dc8002f82015dee68aae27bbe1a32e9b86a87c505c5757b423`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4317b081e64a5b4e986037871ad954b26999e32f4d00f574ccb9e9684152123e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a11a4edaa3025928e9c1f9e2cfd629a0715c75e03f3b26a85e90c7d2f0d7051`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `778a5360ad2284d19b2a2dfb229cb11a719e52496da05f3c062757b064eec502`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49cb73ecb39dfb812ef62dc9658f9788155844dd7a15484b8654dd38bad40173`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d051f563655a6f882f43a2f5e1b1e53cc476e14d6ae2d4033535d028c6bca736`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `530492d24da699697525ffc70f16107fa65bf5f84eeeaf6c840b07a2ef1ad72d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f36de7f9e2ae1eb2ceaa678dc8d632776fdea8ce8c6a0326ea2b01e7defa3a83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64159fa31d2befa80595b7c7f9a8bbaf46be7d33db9e1841f393442fd99c9039`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fd2f28463069bb9ca537c0080a40d104bd3d7f12dc3f988572601346d3ddc1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d880487a3aea7837eabb4a7b80692cece4a7d7bb6abc9850747732e4b90606b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0631096fc45a032907537913ec42f50ab15730cb304b0f89b481773c0f82000f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc8ac2c274a5707fdee0ffe229ac63dd3bacb3822e8a6274ea3b9c380cbe5332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb775219a3c22f80fe7913596f522241d5468220bc00a6a186df7cd52fe80df1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aaba757233a1e7eb974a8e1637e168a02f25c01189b1ff93d678b7c2ed0c533`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fabc7dce3f1189821f331fedf44286b9a330b82690f81a4fc18e4e0d2d22109e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a894a448026d3353f8b3f3a5bc7321089eeac4f85772262785f2d7e15a7019c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a377121b691f3e8b6786dd565cc9bab4a44e3eaff5b1701690f1801074b4e21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b611dd5dc7f7353677dade1abd60cbf4f3a83efea622cdcc72a0e556d356344e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a275542d8785de8cb244970ff4b21d399ce5786755ea1c38baa226b40ed8d8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79359272117390807067439092d038a8bf83143e9ec3c4720cb316e0708938a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f335725b5395bc2caa783ddc32c5c8f8d8d7f390d14680a25c663e2ad62e1106`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70a1f5eb8cded32071f592a45ca42534f00fceb0b6a456f9774638f12fd898cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aed6068074452fda9fff16d44d4edcc7cd972b3df0413c85b6574aa6be96787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc35c0f4c3e026578f69d00f951a139fa5f89e5e547b43d77b26dfc558a3bbd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56b8cec4a27d0996f1d946287dec5df914cc7506ed04e4dafb744a9425bd5fb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5f0c15ef0035144a91173efa30920ad1f8969e00b6ee60af0d6bbabb58b9763`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5068c2345dc05c13e150290c065cf51f78e8793ac9b8cc6be68c98045cb5411a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa1faa4a7d8ffc6c2dbd4812ff53c0614bae3545f41bc1ac546023c8d18c2807`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddbf2f631404ea73bef490e757594c71e06bb9fdc1c8c2a583bfc49c2e81672e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1134fb608ba6fd02c173a6d42052cd059468b1090e5c7a363c9a5a0638134b9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2386645228bee560cf8a4df1f00ebf1ee14f90f97cd8f3efafe089d3f4746dfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `313617dc10d1b427fadad3e0e154d3738410b23d5bb6e01fdd105834ae11e3b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d4f9e777b626b7cc0971ad0b3c4f67735658a36924f42ea09c89c6d6ac233a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92139aa8cca1df3b6b7237dc7f765b7e61ec4b0d53aa7ab20c706aedcd635968`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df302d241755f5411c9afb83266863be55d3b0dbdc6b7011cef9df5f554693c4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6b64cd24e595178acc220adc189d7b38ce1948ccbaa601431026af6d00e469d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9844d6e3b6bf66718dc3b31a22c57ac0f1ab6ad8372a260cf4addd0487e9bcb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bfed16a12c4468597b038752a2acc14494b2391f50e55951afe82880158f376`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c4173175047d5f24b1b41f942bda6b4bc44f60ff1217a6233d68a833c3f694d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3427b374bb4ddca168191f7154a8eee6ac9546d017cdc22b57c65f0b2a0812d9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42110bdf448d4890928787ad31dd4d24ec87dd15a21253062a1d28a561e4d663`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5698a5a75896bb8b128c40af28b17b6559012f0ec668810cee3a29721f1778a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75a85d7e630079072c7ab4ca25ada8456ecdf779da82a7738cfcb573073bac49`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `092cc2dd2865b09c47d9765b08683b98fec47f53f6ab424c58f3c4a1460d4426`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bfe63ea4d01135e3ebd9e015e1c480b9a3e7df557e320c84e103aec12b6d2fa2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d794d381f7851e72d580cd151aa1ec7b5e9395ecc0be90ca973003bbb3bf3f04`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09a815b3c7cfc4ba2b8acd290191a9706b027a64c2893a4ebe64e5ced3a45698`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e3fb95f580d5512e14866b3beb2d0203b76070062d78bb74661203368afaf51`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `128c39a29d2e1965e193360f573fc8997028b85ef57673632a7a6cc55b94395f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c738da32b6e4311ba89ede1b082cc303fbfc7ef6c3c059b10d8ef153a577809e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de45271ab215f67c3372cbc0ad609eb9bcf2917de3c88622229bc672578556d9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec2811e8414ac814f38f296c2869a49db3ae1faa1bdf73cd17327d1896fce67b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dcf5f172eb35f41db3578fbe5f8a631b14e884d8c0d891d53a2ee95e59744258`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `294b2480ece1c46f8433d9332edf74aa1ef43d6dc6ed556b7042c48425049a1a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fffc0dd3911de7102a3c16e77a2db3fb36b200dbf0c8805cc45ac90eadc93656`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81c27e5ba9f5a2cf3fbf3914cbf8704f5270aed4da7a923a53681b2c6afe2204`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5bec6fd374a14ba9facd6c0adfa4bf4e4c93a3127bd109b551fc534398e89a69`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2a9b8cf0193e5ad615af16da97912a0157bcf062c4d27c7d59055a198b1e594`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6235e30ff0a2ba454980c0a3e74c0725c69bfb3e8cd44340682a81cf1ce1448e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30a2db5ebd36c0308deceec6ec3173ce63cbd8b6fffaf7aa89d3ec71fd6a2462`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34e7acaf3471a1ef3ca4f71a383d8f12867ff81f7f7e932f025c6ea7c836675c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d57a2976cabf8e199e4ebf413270379c3dffee4d18240e7be22e738bff8f3cf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16ba312d10c5b7cf41bb71509f70a53de2c010bd72badc0b822359bfddb34090`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c59fd9b23a53cea40a253af59dfa214625fb9621f715abb65738237a5c8feb2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d5cf24b005265e38b3a79289c7120944dd757478225ec9beb11c9feb2b39c10`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84ec03d703462dbc02758476cb867fd6949946032e16c00dceb56f3ceeb56b75`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `212eb42cee1e2ec988702689b7b60feb5d1eb69fd30f6d71a4ea35c4751d1774`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b469648d1497f14658a9301d277dbc6d71093edd445bb5269433837025e1571`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `002083afcadcf62bcc02fb6958c70d12be4ac44fc1aabebbad452e0a0084533c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ee36c2c7f602b75f228f58133c58f618d30317a78200eda7d77ae81ffe68605`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9f629e22169bc86afa73dd8a77c0882b07cdb22370c290a1181719ebe6a681e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `849e4195766232d934861e2e26d3de55b16f4a7d443fa90287cad74254faaecc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b61983da46e5cbac44b7441c14c98170b60a345b6ae006f696a61f76d331cac`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87686e144465bb9b7fee54fc0e7a03c51c32830dcb6563d9cbd61339639c0f05`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8dfd192e799c236043e28557ebd97deec0e5564dae4c6ba691f2a2c483c84132`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e31cfac83ef6371882181b1ff929c143d7c14ca4696389ed54afb634acc505e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9870df5f1e8e09a9035741657d8337b77f99eb23cb4119d6de4e8e70b5efc120`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96e8123a0a3c1e7315acbc096be960b1146e11c41f76666239c4a3474bd52233`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7222850f38402f91f7a57e70860c82d4b568c34e443fb6fbddc4e36675d2b157`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `afd8394f77d0082a1bc92d84657a7df88e2231ef2b53370cdb16e72a6bb27b1b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85f92f77e39a5dba4472cc673c28fbb826cf41ecc4e3b48d819829aa49f7e9db`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8705572126efc4fc15ddbb7324bbde7d387f74bc6f2f995a147768d3ffc1726`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2cc261cf86f485b9a718d02e639b8881abc475aa6bbfd7f641c865314ad289dc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19f6e20950aaa2be5e293b6f0536dbdbf8edf258800d4cee80229edbbf5c1660`.

I checked the pinned Go 1.27.0 length guard and element comparison loop against `sliceEqual` and its theorem. After equal lengths, each pair must compare equal. On lawful Boolean equality that holds exactly when the input sequences are identical. Go's nil and empty slices both have length zero and compare equal. The differential scope is int slices.

I ran `go run difftest/slices/equal/check.go` on Go 1.27.0, darwin/arm64. Native Go and Lean agreed with the reflection-based sequence oracle on eight boundaries and 20,000 pairs per seed 17, 2718, and 65537. The shared reviewer control runs `go run coverage/packages/slices/controls/CompareEqual/main.go`. Equal matched all five value fixtures. The prefix-only mutant fails for [1] and [1, 2] by reporting equality.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
