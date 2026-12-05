# Independent review of `strconv.ParseBool`

**Verdict: FAITHFUL**

## Current revalidation

The registered comparison and control passed on Go 1.27.0 darwin/arm64. The replay passed 60,313 cases, covering all allowed spellings, exact error fields, and malformed bytes. The control distinguishes arbitrary mixed-case acceptance.

Evidence SHA-256: `914c6502d58e88fa16be62a13a901020b24db9017360437dbe63f4abdd6645e8`

Independent revalidation passed 60,313 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537.


## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/ParseBool.lean) · [Comparison](../../../difftest/strconv/parsebool/check.go)

Previous evidence digest `6066d99b1c6296a3e3a07dec88f51ba2594d01491d0c2be4261cd1602ce2679d`.

## Independent review, 2026-11-28

The parse control distinguishes admissible spellings from arbitrary mixed case and preserves the original bytes in error outcomes. The known tokens and rejected inputs use the exact public or internal sentinel appropriate to the entry point. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `47a8fc112c3ddebaf17cfd6a18d20b8124a4e157c83dd15e2767dd5a7e332a4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d3ac4c2dbc4ef328a5386141441c1e79d06023f69cdff4c4cb6c4c0b21ab511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5c36392739471a3e63b01926638b15c56996414772f0b55fb88e33ed0ceb2be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f067b5c8787434c543eba62b9256d3ee026911d9188a0e42293259414e645d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `187fe049c2951b5d690ac7ffb9c7257c643c1f915bb8ba4056205e24dc86260f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28efb42a5501c0e16959a97135c6b076086cbcd7402e474bf13cb38d590352a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8412f1f0d7edf56ec263c8bf42422cbf3c146746685b91013084df0efcae8baa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f16600d02779c94c47fcb99e59346db69cd48fb253a25989d9790a2890cca50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eb1b2ff92f733d9669702bde163fa03e756237e6e4806318343780a18420107`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86f51431518a33da9a3f468ac323a48832516e02c8d9be3523536c3ea00daac5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8a8e5500be7be1c2718a5de74025846f86103cc728109b5d5268896bc104eae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f323f599874176a22e026daa9bdba8cb0dacfdf213e50628fc71dbb65e4d81e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de4f041639cc81bc2c25dbb20589ff28aca11f064011fd846bba7f1fbc1851f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c047ea91af79611256ae18901cec6d4e859becc0e41a7f6e0aafb400206fc99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `236d1cdc64c2c6fddd4d5d147631d8848db28c344f84016f42cdb581f20b43c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bba873d181960f55360c75c5d8b63b0b70e1bb9b7dcbad00d1204a51b5a2d4ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a80e91692829b1824233528165dc50af12c63c6bc8e88645fa624f3229fa8c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21fa478cd12d025d7f0338a19cc84006d975b52270e9e988cbfb3f1d897a44f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66998846156aeb03e502288005906ecae64dece28ed976d539c47973a18e7fee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b6c3a37e50580ca2085348ba9c86c9ec47ef0fa141e019a520dd356f62a2e69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f18b2e9829165943ebf0f539283aee853cffb74821fa2b0aeeb37f641057846f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd8323aee8e4ed9f4790f7ee7fc0a451cd878dfd893b31ec834a9843ccfe8124`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `317f2a97e5111c4587a01c1206b126a9236db5d5bbb3ef7e91e4fa074d292147`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c9cb3b9d19ed6e42a44ebb36cb09bcafde440168f352091f59ddea335c99b5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5ea6906b60a9b1d863ed76a44a58bb7e7333122d1a7f34612568060b8bf819e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b04f782e08239db76cab0194952878e307d421545bbe106aa22531c804de963b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46c58bf98ae85ef4e6593d24b5176d79e6423e9ca138ff56dd656e35f3239dc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5ed5a080bf99d2a33105d8a288029571df5106b979980767a3d0f3ac15107f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b2da4a2e007cda99fc36807065c5a19d859b4784b7fd9855a86785e7ca86b5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dda1be1da45a5a40587947fd527374164cd4711f69fc5cdeb1fb58e7e48a722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0039c450a255b9a669a106212e4ceae4260a7a87fbc13c7e340a4b29c9c9d35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bda3e00c1feba4ba557901407e130ad0e36fd44dbc07753d123d154481d4aedc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c90a2f07e86dcfbb2e0d5ed1d560822e6fe412e54be25a5aae390b009e3256b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dfb2acf7996ecb5802f203039b9de3670b4a85a485b4b432d727bcd303fc2de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc4381d28e5876cdaa7ff7b5bedb490caff140b12ae14a577b3b0af5f3112974`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d6ca62a7c3c129e829a0c14dc8672fca1be76528b8de51bc11ee100615f0332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c5b452566da1fa4fbd96d0892d9b7e12a505dcfacff4de2c3982d38e2dc9ed7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9182dcf4a16aaa560150d36ea3a82adc8f4106aea2a245f47a91c650bc570c5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30d47ce32594a07c356c5cea8f59eb4cc66f07736f5616a75248c272877b10c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff29cc4359b1a8e1e61d5569b8bdb97fd1e708aa906099ea87566941584d817e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a79ce29bf0ee7d4e9f90d4f3b8fbc61fbca94e85d0957ea1f1f9573f642ce44d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52e32bb94f7b9d4282b185a24828b99e10bf3001cdb577e99a596621a6fc9029`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c1d1218e6a087c1b8f2bd2c38a1bd9a9a5cbcf6dc681a484b868fb8dd3b4f71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75b2e3206245204e411b3a3f6dfdd269d61754f09deae36dea1347a120f6be6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1768ecd0c429b252a3cf365e68810c832c25fade050b15909de15317e50dd91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e9dffcbbf3d5aad7fb8cac5809e3949e4336022cb844d89b51a9a33262bd103`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d78aa19afd6700bbdaaa84fd70c535e3dc20acc97082ec1af5af0675536fcdf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7e9dfd24064676968580d90ccd6c9c78e86ffdd9e648ebcac7ef33e3065c5b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3201bf0c9b92a64b0cea0a070e86e78c6e419485b0d425fc01aa65006eec96d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e388260adcc0ee792394961b37793ab79b9ed0f0562284b3314d7135b8eb1148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf896aa84bcbae3a380825f579e03c608c0eb07555916c2d0b12936f9e4245a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e0902ef6a25fbca1af243aa67e54b2c4ff02d35566f79c358ff8105e3400dcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c16a656b8be0ad3513020f4d6f7e58158f55fc8f7efbac200dda22410d98a27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e8efb52d051b6b1e5839dc2dcae1e80ea24a370c6cc7533b6f8aeef9b377410`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a75ae1ce3e3d1a3ef0580075919bd5512992d81f013837792678ecc5e4184ac5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6082baa9b70920910cf0caf33d8cee228fac19706dad6414fa3cfad369859dd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a64c4480eb1aa8a4bf2a56c47763fb2be8b508c914ee8bfc299f819b917c53b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `402c6da87fb4d2b5b063407a061d12c61a451b51e35a16bc9649b2b400757d7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a5d64a2350a4240785168265bfcde8370427c23f9239520dd9cb1e628d15a80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a27833181881b73f1af866b9f2cabf6a6eea4591932887b5f5ded5cbe5bf1dac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbee5847078afc69d650ddeb01a7a3f0f100970a72a594501e3c29b149fb5ff6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a62ef8d899c672bb00d5bd4232522ced9590c850f767c1e11d14e2ef49de89ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1ee7713390b1d551ec1913163b3a748a6dd8c442469612fda059dc380129efa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83d3d3e6785e06736d1741e9d21a2cec872bdfbcf0e94127f9febe551a08d5b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8320015a41619c8de7365a11263dfc1b201870e38521b1ec9c4f3f23c1957a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7508298398fb7cf02924466a4bccaa71411e0856985e17dd17ba03faa79fa902`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f360da7a7170fbb3b6987fa4a9e55041708e6a45122980b335eb1083b6667b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91d58cd15c2b9d1959a0213f821c27008c9eb1f8c180c7b38fd99060185dda90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e30da8a1ea0630fe50b5017bc904b954e91054b2425860654755fc8818671c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7857b146b19662a035990b9dafbdaa6c4efc9730c6e1040ed05ea393e461b05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33e94cfb34b038a7bba156a1af0c616f3c82eb320db3bbe04bbb18176c5fde7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c19bd50fba6e04f32b85dbc47e76646531bdd4524a12c3470b957fa883d8810f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d394bbbc92db90b0ba53b7187c8a25fa45c8058cc9bca2771e797eccd84403cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feed0fcaa6a53ba62dd817d4533f4404dcaefdac00e1f7ca7ced8aa13f1ea49f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc2834b8215ef11b87996ce1aedb36cb8c6e5b8efd94ec2126c2fa6fdcb86f1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b743671103656f9d2bb88c50b2cb0f9dd03f0f4e90886a5b238ef2a632cffaf3`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c9725bb379c19e43b36537be4159633e0b54b0b3ed5da9d6f658494d4f02e92`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52c94d1e3ef6441a2bc0e3032c002ac68e05565a4865b33e10e384d40439678f`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e116932cf6e1773c2c3971ac5ef355dedc1715c372f6794142d071658fdcef8`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `030795875e1cef2fd29eb6762dfc6484a465c9986ad154b530265bd6e999af67`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2df7956890b3384d224ec13ef16f48be83f2c2ed26368deca920377644360b0`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1626037d5817f3ea237d9ec6958cc1f7d0224e388702c5ed56f61b746ef7238`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30afcad5958ff5067830a1231921d2947c372f45ba8b4a5654e6e93ecba7be9e`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7296a210d3a7b6676f1082555e08242aa00da6b41b9bbbc24b6f04eb230ccf7`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5273bfc639535d8e871eba3fd511453489f01cf2669c2e1a65efd05a3b077108`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27ae75167c04289ce29af08c95831bfe0f8b07751a36e1a3ea6ed631fecd583d`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `676d9d14c0ef3c19e3c6b1e7eca3061d424cbf5e3af6459fe824e1e0a5a7776d`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d48352eecce3de1916d2a7a73f33fda874d882ab3ea1c9b22cb2776952924bc`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66c6c3f1828568c8d8a9bdf84dd703bca5cdb9db111e264d7743048639704b9b`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70b8c97a9c1c8bf3ec5de2c7e521c0871900bd7aa737ce1d48a8e5021befd539`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1a64365b847e5d2f1a6373d61bb60996eb852dfcc79f6f8adace1a07cd5d95b`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `618f88b724f9e0d0c1a1760da8f38d7cbf5c188037b6c071ec8adf1bdc9f5695`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5abd35d18d6b229a14686232650537b506c64833432041465c00df8eadc1dacd`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bac01529fdaae8a0c01e8a1d96dba33ea446d0c1197292feb9aae4ba2511c46a`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18ffb71d2c7be7ab5d88c2e8dd60b820c67e067bcc0ec28e4de331fdf912fa9e`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e8b93df37c2e405a0e7b679ddb17b8aada21f78bec4ff76f3e1185a95a682d3`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70605f09744489ba558f9bcdcaecd4a51e0f5d557c130a945137ff513e5addaf`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24d21524ec1f3f3822f32436c1b6e571890637ca769fde5e5975f73e6381aad1`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8eb8d885fb11b81773ec2e904a05eeeb5455b8b2305e6961d1f8425869ee6b97`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7db8367b1c6a003f2e30785dd59b7bbe9ac449cfb00a8c54086875465fccff70`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17b84bd971ef0bb40ccaa8a1f5bd42904976df911b37aee6fa91178211034607`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d7b22fb33142de2b85f89daf4bfe9eeb7e95c310e40f59521a1cf29bce7d8dd`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c6e27477a7032f6a092e72f7bae040939d7207e0401a7bfc0063b0901793d19`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4d225cad69179a1fef507b61f21638534f60de2a241f87613bb77449aa13f88`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a663c54870e2ba883065bb3780d26367d1981663ad36806a048af5eae6ae19f6`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `661b6f67011f403c72223df9b545ce0ef18c8977d550b8e2cf7cf5c4fc01fcbb`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `796fe1cd253bef07d611a2edd8fc8e9383b5708d5105d319df2a464df77c3c8d`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d14d855de36dfbc1842eb290fba6fa9f9d9d3a942dbc3d0e12d4e3bbeb4e18c1`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42c150a326adb8b505105a253152e790359367b3234429c530c9769824b4766f`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9568bbc1be46ab4465f7fdf6095dd0212b235857634625b2fff87ace54013f4`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f62d86c7dd6a5739d606909d7a1cd2dab77eeefa4e378603e2cf1c41df2de8a4`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bab47e53ae899b468eb2b1f49bcd370d207c4b1546d79f7e4e052cfcb8e918a6`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25cf696d7bbdfbcc3b4ef962fd04a82aad4b1012d6cdedb77576003a874583cb`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4830119d47f7cfe56eefe7f3b472e5867111a9c874534745ffda76e63d3081a`.

The pinned public wrapper passes the bytes to the internal parser. The internal switch accepts exactly six true spellings and six false spellings. The public syntax error constructor returns a *NumError with Func ParseBool, the original byte sequence, and the ErrSyntax sentinel. Lean models that error kind and both fields, including invalid UTF-8 without replacement. Error rendering, allocation, and string storage identity are outside the claim. [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L19-L25) · [Internal implementation](https://github.com/golang/go/blob/go1.27.0/src/internal/strconv/atob.go#L10-L18) · [Syntax error constructor](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L272-L274)

Go and Lean agreed on 313 boundary cases, including all one-byte inputs, all ASCII case permutations of true and false, whitespace, and invalid bytes. They also agreed on 60,000 samples using seeds 17, 2718, and 65537. Verified on Go 1.27.0, darwin/arm64. Run `go run difftest/strconv/parsebool/check.go` from the repository root after building the registered Lean driver.

The review control passed 18 fixtures and checked all error fields and sentinel identity on rejection. Accepting every case-folded spelling failed two fixtures. Run `go run coverage/packages/strconv/controls/BoolConversions/main.go`. [Reviewer control](controls/BoolConversions/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
