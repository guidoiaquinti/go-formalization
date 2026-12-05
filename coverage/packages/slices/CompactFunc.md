# Independent review of `slices.CompactFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/CompactFunc.lean) · [Comparison](../../../difftest/slices/compact-func/check.go)

Evidence SHA-256: `04b3151fed5280bff93bae286f313c2f82609174bacfe7721df22533fb70e530`

## Independent review, 2026-11-28

The source calls the comparator current-element first and keeps completed writes on panic before clearing can run. The control rejects buffering writes until all calls complete. Twelve boundaries and 60,000 samples passed. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `220d7fe396d658ea2980907a57673957775fce133d7b9fb2b1b71a98a373348f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a640ebe08584b22a76bd64bcf4fa34689dbcc16d4a2d3046ff71ae5ca98e4d48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f98b52755e4152509036a3c2ed9bfbf358dd417a10127ff04a26257999c09611`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6dc9f0330cc49a35d84db3bf6298f85501548456cd1765c9d66d55a9e59c312`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6839a4762e4b17e8604573d8701327dc3604a08f4fe8636017e712232a5045a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d778f55012946b187d5dfd4bc85240ab3c5c354de4e935724c8405255423e14b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05c3e418668da9912d088e433a8f01c5493dd773ad7dba40105eda0a037c8013`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d657fc0836dee62bffe869843ec172d25ef3b675f23a3ec3254ad777546121d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ac269af06c37c0c621180e8d0328222eb49b131e9aa58f56a470e1e12019644`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d62c3df65ff1ac3769ff88f94efe4ed8eca340039c41b1791e8c2828280756bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b934c43738e50451670197912878a48c24173f1b65061122e2750c608f6d83b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5718e057e9497e6a7d59788e26a6adcfd89f1eafacb328c527ab7fc6a38613d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f075f89cfe032b279a0d7aad6717669046fae49c1e190c94d70655a1e0143fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12cfe0820ffc5f472d8643c3a488a7062ff85e0150d55cd53fe910d6ed91ba5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acbc087ae3f11865c4edf1c853228951d7f2f01c54103aad6d2df847f1b272e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c581a9db1f6930ff0cece978da6666ce845805886f2b9814f5f5e1a82db110f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9262b02e9053c204f0aaae47358799c8ae7a0412c58e1624efeec4e7041b262`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c2dc83a96b63b250224fa7be9e6a2b0ee21f62fc0300b78081ac4de93a45321`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0185ab1d4aae3ad06ce41b2ccdcf90e00f2b0d1601da2ee709e443fd214eea05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b530d481d8b078d9d06aa3c4bcbcc1d4f24468518f014bb6c9de6479f064a62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c25d7bd75d3c1523123cfc4c9ba47eb0b3d98fde9936275dae3825f283c79131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfd4c3182a2b684e8c1c6d1745e4703da40af90076949d7a1a2fcf42892a9c77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f8903b71b4e14a76080bed9720fa8caae42ff392db9a893341c885bfebf3d45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15dfbf26ac38f41bbf236d5e5c0cdda5e5ebca6c521a5fa4a99322c31df8c687`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b251de7c895cb6e9bb903dd97a3a1f9f2a54c7b4f954a3556f2c9bb2d3f6000d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c9e01d5c496e10c4cfcb0c4a2bc8f28a3a6f760b4644daefc61acce9332a5f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62cbe4d103c8220291fa06a7efeb03018759194ee765a938926de05b30b13472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1071affb75057025544bf5dcd5bb68627a08e76ba028510e531c3bc6e1fe067d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fb63767e43dc687944834f1c38fff1069e10328d0c4cf65119aefddd059d14e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82033d75e24d9ce29d83ac9949a0698b78bd0b2d4a8c289ebbdc73f29503cb84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `178d6e786165bbc0219367531c120918af8057e65bc25187cb091d4d92591616`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f00ff1637e5b2b075c882ecc7863973234042fee07199c091feeae99a4d7ab4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `391775ac7830a5471bf321d9365398eb9763070870ee3bbf7d2e75ab18ac66b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39e6bda4cd5759fa5ab32efe8c16b01a5fad410e186d02f314256ccfbcbf0c44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `674e319a22b30fbf9eb511d7de722d855b62003535bcdf4258ca4f887561dfd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b2f35fcea604cac28ebef1f8719b086a2b7979b8e440f4f7de3feec9af7c6bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96f78622687870e631253e40608ca72c2966b64d5a635c6ba5b52f03ce3d65c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f204f87e97032bb43b1ad24b112353ccf6b5924f3da51671b1558c448a1558de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c19ae348029cab478a282fb6830744bd33baeacbd1e0343500a2d289eb315f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e66b44a2cb2bbdca8b4b7df77f2ea897405e77a701a6c88c3218934f736de2b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16e4b2df6b0c58e308a4558af2563858e4bcfa88519681e3cc298b010f84ae40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a40680084eacef2c4734e6190733fb0222915cb16f5b0fc14cec41c12d56358b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93be5479413a6f098a2f82afff468b4ca529a13b1221db59da62beb80b507982`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57b352cfdaad5025044c736eb123034f7e9b8b94fb1c233a0a8044b2e30fe083`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5a84ffe1cc2b88438638a36e99842b77cc2c5c4dd294edf4eaf8b2f06fa0cd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a85ed1e849dc5a39e8724ba75b3f965f2c76af3158bc707250146a95bc92cbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8169c88bbef72be1d1bd52845245ea8813bed259e271c3bd317f09d28f496494`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11c3bbab46c8116f153b56cf7bd5650c80c1badc15d9755cc34fcc7b73dc0886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17a8ebeeb1f35a0cdb4f02e2a3a1b0099a205d177f1919625f1678283e97e0b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3ac457998da874b5a23b73a9d2e53126ec920ba64a2da51f1579017c2d9d5c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57f671b958ccacda8d11ed0e3024c5719e10c94ae9bd69f9872e30452367aaed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `739db47a40a894a760cb6bbc6b4c45a56201db546cc7fd8e6ff79b183068c5a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `649a8ba4bc35f4f45d6ba4667da7c310d3e4c1f555d6baa55849953de742c7b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3613c2d03ee8280b4bcaa7bef854a125e521f1d6ef6146337c56fa761b5ed4ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c60eca5894bc8654b26134a6a8225b08297b901fd89b4e0d5c2ddde2471dfdb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1057b753fa222f774706a78d15e1726ca421871fc5951586f417929eb50a7ef7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d954442d6dd124e330b1cc6f34535f1296bf16bfd85016be796d3e7dc96c9d1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91eea7baff03e7cf51a4c1b0e5e100818fce21e7c606c5b0e8b7bc108dd86e26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bc60182005e942e168122487c6b0d83e829f6c82a247f9570cb272878f30ae7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bb766d6816b18c8ad33a6e1c7f15f6b05feb990f7daa32d8956755bf22186e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cff459e7ac40cef6f226c8d6183ed537d7f8c5765c7ef6482afeaa23ddcd207e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34a0fb5fb1121c07a5af71bd586a213256f33a15b1d1bad15a0f43a501029611`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4b23c211cb3e5246f93937543a918d8d6602b9315299e5d85bc26e6e29e8eb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `992a5d88724f6a05d66369aca125ef939949e8a8813a3cfa9d79d69309d0dc49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b708df422a72d087d3a1bd02f95bb3125ac39e687f90c19af62de18c2bb8e99d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73eb602bdccdabec28fecbc32ee95ff6ce59109252d171e368ddb1d85b15a20b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f2824e127028ef726f827cde48fe7360874ef474f1da4c3d1878f627006796a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `900a6051a34adfdced4486846a6004743123c886738d7158c5385531db8f1f9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `041a549edac6144ed98ca79a7cfccfc7137ad8a8356f0cb6815a54a0706c2dc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46f96480d62fa231b2a5bc604e5dc7bc504d1e869a159aea31854b9cb68609a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a9c07533b1969c6aeadad3687e4aeb25220622a043b19d8fc6d951962733e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a667012095cb8fe48ae9960330d87290bacb594bbd1e19966dd304041492a29e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f328ed8d48ca35817f40fff0d1545fc3fb8a72bda53ec54a58adf1456230253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `744003ed47ede9648280b355fc80486c9dc2b0f0b68c2ae9ccbf84e7a5271285`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66bf3ea26c691fd4bcb5a0ac060be270ed5771720b0fd615be5dbca9020a7adb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfaaec64fabf7432ad9ffb2f60282167f7aec71ca14121dbaa5881c907487f59`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d536854a62aca363424bc475def0263ed582135961d47dddd54695d1ef13ba44`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `798df400427c10a882516fe6f6fec90f15c9c72f5b9108de52e21701991c79b7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bba2c19ad2494c3decd15cc00a751c97f9f0a939049e3d065ab708599051e769`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `084c7175d393f00e8797d4d928537834c67dac4774603c73d00c18e80fa7dfe0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bca0908a6a3c38bfd3ce8c015759c12e3f7032548ba339ebb7a46d7d113f5606`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `678a5e16ceb80f2f9939d30e383b1bbeeacf5b387f275bb6f689ca152ab82c95`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `974f54d7f6f5061d035d1c0b42154960fcb0cc402ebc96869037e7f323c99964`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bfce5134ba4a6c117793f523dc6b2c066fa329ac3a5e8927540e9e4809352837`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `870d40dd9b90cf75f5642074dab616b70e7af985ab0305c9b6b1e3a29553f723`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0fb1b7bb8386c9b4c09731cee04dca1697b9e86c2dc5aa9ef9c1778f5fd44ef3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e647552761419c7c8a6c07341acf955f9bdb2b7cc41dc96d72d923fa28798b2c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b658eff22585281c9ece1bf23c23bbb7d375a73121232b5c3c5cdaf7f7f75567`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd8a4aedbe6830074a3d485316673ed8b88397298c50a3f4798e48db5ce6ad94`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `012cea51c29437d30acd2ab5ace8fe08da0f124131d2a51150e3324c3dd04270`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9879a525f17c29527e6120ec34de8746d51e33589bbb8f0a0608205cc7a60f1f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ba1b33c364d006d910319263dec32bd351ca2dd5bf789d1e8fb7fcf20e40537`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `160f1d65275deb3afb7c4c92e458ec4925485739bdc321dddec48ab58400dbae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5425c7f9fd28f5068f32db59c229d88863a85ef7296a45438e2e7ea2b0ebffa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef578f79b9fa633fe0d8d32a7b552e66bed702288630c4c1e080f20a02e9ff45`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f84e48758fd2335df5890ecf0e315fac886aa9eb6bcfce54705cb2945d0a77f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0afc6aec6f74a0d8a6bbfb9e87304ef777f1605aedeca6504ebd2ca76ca8ffde`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83e44ff4431a507f3bf20ee7d6996cbdf52718d6da3400b117cc1a8efa1d0bc7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16db2b84f768e489d7a8768f0098ee5044a850f1d3ab5263e2d8d6922a2e2afc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bbe361f65b00d64aa52eef7a55a29d8d236b7f3769a42e9bf4cbb28bed7a7245`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bfdcf95718b11dba1e2d2d19178f797724c3b53514416c3e56e1d239c020e4b8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90dbf7e919ec4c323ddb8df7ca27e009a49a6258acb10a040be26ed6e6ff576e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `73aec48cb04437a96491bb0a7517922bff8485b8225a2663caacd1d418c4f72e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83d9be9598f302e44d14aae51e50a9ed37a78f9ea1fc88c76d78a9426c0128f2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38d30f13b70411b15511020704f0909f7631730777f80e97348fe3b1263f70bf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6bf6c4580cc127278f5faaace6d3a81c4bda1294e907cade35b98d57a8951af`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3eef0ceaf2d3d33748a3583ab6fe9a85088cdeeacacb33f787f9a926590868d1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39b5c2e5d220d5d78a23784e6f5a064aea2c979594c96a5c28c54daffe40b155`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `165261f760f13175792c1eab52fa446a3b22cd607e75f5c2fd2cc7b0ab5acd96`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89965af0d370218b095ea3820f8dd4fc0da5c6b9b9135131964b8b17c9d59eb7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17dcf9baa69c8949ecd4466fc244a3658efb651423c929cdee39feb5bb3b6dcf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee59cce902e09d8c407795eb41d53651276297c2009cff257cf41fdc4a43d479`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `478a38fd9f7da0d366a6194f74a647529b4677b8b0c57a4484e1b37801dae251`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db5b1289cdb360287ccaaa0de30fae199c07de08dd7bf921a5a275f79614c5f6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84e2d01e4f7f025aeb1d283514311dd2abb03524c08f993c692cfd7f2ff65b3b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `221fc02e8151f89d321146ef2cdac45ab9e76cf327018b64623ef9e3ec0fee94`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4755e12a67a4bb492668216650b59f8fccb22c40039b63acff30dad274e0aa12`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7da585f02764111799d4c22da96212c7a3bf84cff0d87c26b09eb4ca78667dd6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `647393bfa503ad7764c03146aeb30014fb23395b4f0f5da4424dd74d3672a7d4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c2c4c3b98b70f09b1b810888982cd863d34b9285c3b98a219365106cf6554b3`.

The pinned method scans to the first duplicate before copying. Subsequent writes land strictly before the element being compared, so a comparator that does not modify the slice sees original adjacent pairs with the current element first. The final clear runs only on success. The Lean model returns the retained elements, backing contents and argument trace. Its theorems cover all pure comparisons, the nil callback cases, and a partial-write panic pattern. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L393-L416) · [Lean model](../../../lean/GoLean/Slices/CompactFunc.lean)

Go 1.27.0 and Lean agreed on 12 boundary cases and 60,000 samples using seeds 17, 2718, and 65537 on darwin/arm64. The comparison includes asymmetric and call-index-dependent callbacks, panic payload identity, and writes completed before the panic. The registered scope covers comparators that leave the backing slice alone. [Go comparison](../../../difftest/slices/compact-func/check.go)

Go passed the independent success and panic fixtures. Reversing comparator arguments changed the output of an asymmetric comparator. Copying through a temporary buffer lost the write that must remain visible when the third callback panics. Run `go run coverage/packages/slices/controls/CompactFunc/main.go`. [Reviewer control](controls/CompactFunc/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
