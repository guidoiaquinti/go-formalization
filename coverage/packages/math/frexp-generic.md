# Independent review of `math.frexp`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Frexp.lean) · [Comparison](../../../difftest/math/frexp-generic/check.go)

Evidence SHA-256: `0696e888683f43c7ee519066376dea93e39b317eb0a328d5d028ebc01ab889b1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7dfd6a6f8322e7ac747cbe438e1c93e86e68ef7ed60749f9029adb5ace21de98`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `95f11a03247fef851b488967fdb6e85cbcd438148a3be2ecb5446929b2e6294d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ab0d1410cb62334bce3e15a67066055f1fd43c1aa87be1395971095e517b244a`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d023d4fa1f0b4df1b783975f86850fd40b4943fce6d2ef8083cfdb99e96b8b0c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a6a3bea067d84cc5cb869252dbd82052eaecc3a84620b3405c4f43362c1b4164`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `521983a3d5204a74561a4f36e0136cce24ec463ec88527d6536d82d10d24f8e1`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ba003848a3ca9da9e067be00cf80cc02cc716cb37ddb3f9225d6d5fec8f910ae`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `bd4a210565e1b008293cb809b794647f8e08ec2b7c80efeee4bf0a7e85a74719`.

I independently replayed 336 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The reviewed source files match the integrated files. Previous digest `933f8770b59759354c37924e1338da2b0e020b2304428388d5dcfc08ca362aa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eba3c4be02cec73ddb8af318fe7b817dda1d4e8e408de63168b0b93d593fd19a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `916dc3f1608b7ae4dfc360e32370a6ea119d0d95b82106367c006dee510531b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64b18008b0efdd36c5451da0dd1de11a15c1570c6c23dd49f0c1c0b9b3c9d5a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a09d28102a1a8b6e4fc61ba1eb4face30da33e781f5140c95991a6ff2e08738b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c469aa19a6837b4a18bf9e1801fe1ef9ca7adb0df7a598b2f084ef1ce9e2662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28c998226fec9f7fdc430506fa5502bae830c27b300f21669c437c8b9aca235c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f069eb97e944e1aa95618ae3c30bdb4451cfa19c0c8293f204945ffe742578ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3039f0a9c8a7c3fd9310e7cf245676df16c1b7f45a36bdfc77689d21e69cd94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f0f66c9930aa67bd92687b61cfc1591e718c1702140ed55857c2eb1ef18bd4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89529ba4d4547873ec669250dc6b79ca66ebbc700bac6a3ac72753a5782e9403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `273165e01c33b291586a1ae9f9032699d4df750f1afcc3ff884489d8c152ab10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0d36af6c65096e5b2fcb6f9749009ef9c2238cebff4ee6c71132dac26eb6919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `268630fac3f34fc10eaa6356fc02a811c2417d1e4279284cead78abb8a2af90e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f5550f44cd1745c7ab8dd0f416270a8100c47f63dbe8744a5eed07716e9eb6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3b47847ecb888facb3252f2892776ba8e2706d45d2c1288dc69cee49cc0ce3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e267cba617cbc908df2c62c9c89a63e070dda9c39400e1d045e3cf3baa5b31d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `656bf445e70aecfb25ab62052b11acb956c88d49579751dd1958abfc68621908`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a548bd0e92587abf645fc7a1d55999987a730897202b9ec7709a715af6ea7626`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c1df2ceacf8c48090569c9cc9a8f678ef169bbf027b1f5f38bee7f5d3b40dfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `004517b98b4eba4e897820ae3b98b2aa98f9c6829902391f316e8071e1ece468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `921afb67e14b8b3268084d311a4bbdb5fd2ca83ed6d624f2a1142c513a21c0cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63f6f442cdfc50415ebb962e4e29d014fb31681906acd5083b43403e13be0cd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3a038ccd0782403ba1bbb4ddd6cfd0de57072105a4f03b7bbebe90a4721bc2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1be28c113459f238798cfc299174d5be766c1f8a3bb3cea5c47ddd7bc02e1675`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3caa83caf1894a76522b8ad1f7ffe3bcc5f94c6e15132f9bfdeb2103b4c2517`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e64a0eb1c57eb6bd9dcca196fd10089eba8fb8ff2fa9a43fa18928a6a1cfb089`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc475c4093b398a6d2cc7d950ef88e2b8a699e35f9d35334fcedacf767ae3886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10dd2c88894c6a2303fd6a96116c72e2e094a2cfbb184f1cf58445d3380a36eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfd129b2a5ffe3ae4c8c69c9eadb217b9d71ee95ac8de9c57a88bcbe93d389b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e42992c1384a3518d4de3cd996e7137160c471aac0ce83fb040a9c1846b93b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecff1fe9613b8fa71743b1a470dde07489d1ac542887d478adb1ca8f441c3a77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d570f60c1fdb3f4618cf8c05e673de8723aff484bb1ce51c6e3aa9899598d29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `358462669c0dc040ddb9525569dfeb5224031db05d89f20d658975a110d3bfca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71b374cd507ab7f2f1f36b83e5f974f6279d8247410a23c34fa0651fdd1f753c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53c2d85656b4b805020205a5c093e6f461fc75c6bcbf880132d4f888216fc693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `358ba82237b73675dd86bf0d1e1c68370e3e9bad49a17048c2743e65487ee470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51376e4be04660b956307783b2c2ee8e6e81de8d93c555d16d484b15dd02bcc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfffc6ec55b5857f2b2cb8dea793dd33fd8d91cff53997132857829f5821a7af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7fbed00b34aaae0c54efc598712c27aba46bf10a78b15900caa4858564c3828`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d83eb5a093ef7d9a391fed1471e1c7ce76a7abe4645856f086754211a7aeaa10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ee624b35e231213aa2d821ca093d5df77389bd7d018443bd671ca74c74c450c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a236cca3d4375451699d3a49e0f6f827ace48087655f9ce1dcca2e4f9c6df7d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6385894df2eb708ea34de87033d8f4cf02ad421f809669dd3881be4cd909e942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8abf1eb8af5b13ea0512618b00477e37487a4563c392f3ee6fa2fdf487e471a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c683f937a0d23498a5bdf5130fc2f3b3b92552816bae7042316a11624b76c028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69ddba339aa64c0a01602fb88bbc4427359ac9c322aea4156fec3dfc495d4dd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16206085ae4eb2ba25e1e097de5b5f4ba81dd02c7881e177fd08c4c1d32404c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19130bad6a9850d38378ef0420f201aaaff41d95f1b79ade14e2b655b71093ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42abc0e7b0f63e42d1006c3f6dfe1e94d6e3aab10158b1325408e18ae578a91c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `840dbb7dbf350c374bd59dd3e01b1632c26bcce502e1192ce2aea47fc75c77da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `572a767f64afe9575d0674c507e91ff9238694fa9639575b6e3163afeddf7af1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2602300f076dd2f642125331e06d5a70c50e6bd8294375ca23581556f7e9fc13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1c8251370d5e1872ffbbf399b361f2955bde327eda56e8f5d6bf55a245dc6a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ee87e9d6dfaeddfdda8bacf1094492dbe1a31471770a3b88c9b831f3e1a044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `123c6bbab75f04a88e3c224245678eaf58b562d3cb579f100f64f34ea53bb26a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ae2ed5f6d6cf553b5bb6fd01d5b1d331d0b88315a3987a7306304c0dce88311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ca032edae1ea9621086c0be8f6396172d293113af61d0ae8feb804646610ba6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ec06186d1e7c38810f0a101808dd88f164ff09ae95e35bada4946b0ac4ee357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e3c2b8a5c9cf8133592dfc3fe036f4afe893314e63dd21690e8dd76ff7efac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3030c734cded857c3606b804d227ba7b5f33fd9662acac42db1102875c2f6df8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c1b423bbbc466aa3d8fa6d8cd254dc6d9e43c6390ba04100a72e87adf3b094d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26e489efd45d1c5a123b3fbbf33db872d4274a4c91818cc22aa241679609e3f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08bef49369883e71e8c9d77f15b7827fe3f074b24445105c4d8b338a9b228f54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4375d921a97af67d52a1cf6e3c232101212911428abbaf37506823d5225e3d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a321811e55e42ac561186f40612a7b44f16075c843b7368b0a7c2c484843ce82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be23c346b087194f81b8edcb0e7a586ad06282a6a53aa9eda4f98069badf3a9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1fcdca3076d5f95f46ae9ef30fb1a008ab97d6757ebba268a53a290d605921b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b97dd32574929f02ae6123814f1b50aa7a41aa7b0f14024c4687b1237ac03d4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `525c73d56f3d7ab6847a58389a6d3864ddbbcfb3aa72588d00ee65b2da86c228`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ef168aae009780b50c5da364ccd99600a55975a1c7aa86d8f16b191ff19d0c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1de3857cc4d690a5e022260e93e25e16372513535c00e2c678208b0460694131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3952b4a601ea8e4686619b44f48eabc776ab14236fbb7a08671f5b5f61801166`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `037351ff2912c106fdd420e8a2cb79120a763621dfd88799783593718dd4128f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80cea52582d3193606482b8359c3610225ae6467fa756d454b96c9dc15f50ce2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38d7d31c29ad61628fe285c4efb0d160e5a01a8eb832ff9b59e12cd65fa5d596`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd0cf110c6a4bb1b1f0ca9fc890436399bb8784780bb97e888436669b747c85e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a091cb143e6de1d039411757d979e80d56463f0d0c67db5dcc82d35ee9c2ad42`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7fbbd1e0f88943507b169367caf60847b16a041f392d323bbe493281cf8dbc19`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79854870b1b57169ab6a289d90f5f8f9dae0df728663e71f579d5209bfc6a91c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3efd9d0bf8fad42bcf6069750feb21c657f98288be4832079c651f384e29b66b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47bafee53ebc6de031cdd125e5415fa234f896ccc97681bc55d7651ce4941f2a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a00502177dd983fcbb9566c944b191c7336bfe2dd64878ae6cb91261c6260c6d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33b0f61c23afc2e20558400a7242956054f9047ebe1b9862aaa1222d4739264f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c20400b8416ae205e6615350474789850e678cb10eb1233c3cb2276e0d13d26`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d148797434f25cfbc1968d4d8330dfdc795e20533366573d76d279042f47ffe`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88a5d9bcf5ddd42f95d99b855996f76b7ef64295a076012a7106b4a2c6f6104b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2c45c30305c8059b8eac5e4047ee9713404e7d6f027b3bab57ae7cab7654509`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1cdfaf71e1dda583a357f5ace75833101ec6d1ba9de0ccc176ed9defc1ea9133`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ac818f84efb6a1595d57af9d0b1fc53eabf1ce2504593dcd8f9131883ab4a20`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92b18f870506b1026259e07756c11e017a8204ea4d06aa1f35089966852074d7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2df9df0324e4a750bda8d2abc92903bf10a7a5ed4829a968b625932aa56f6dff`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0db02a6c932f058163926ac6912dd0398cef906d119c56a539cf55b991c72452`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb08f7809d0d2cd229a51ecaf494ea15e9c045baaf6c34ccce1c6063b4b1ef8a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61fe148402f532dcec853b2c9450bf59dc80a82f70ae4a35355622b7e85c9619`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f25cfeb8152758dd471f175b5f9717cb29d4f17f1dd0e5260b73db6997ee1d2d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ac47e1d35aa4aeffb501392c45290f9558c22cd06d07042e37e626e4b07f4f5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ac2d57fd3992f6597448d822b1618c1f4a0968cb3b72afaa0c3f7fb0b9bbe68`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a90ef1b9ad10025595b68397a9b5c620473a97ddda426d123455ce6e198c8327`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b922f3695926c56adfe6295b2d19e9f253363712dfc1dc3ace34346f4955c840`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0382bea91ca5a26f1be793fdd4a1bf70e90f6b5cc03bc17e99238e0390fbf21`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fc9a58053726c725e90569ce11642c0a3d0b606242f1577788f8271be8177d2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aee085f871d273e0b24558f4ad31c75668350e3235142384929b7bbe5050a3cb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b761d1e2cdd72399cea2dc796a7b75d5180a5150f7eecfee0ad20f56d267f967`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0d54e48ed7e6975a19beaa5eacc637370145b73cf7a04d2f3dfed91efe21655`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb15e8fde57a7262fbec853978b94f7dd0bf679493b639308201b0116e9d8b2b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e33cd7739934839af98437a2da343616399a9ff6aaeb17748ca897928242f7b3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72daf6b4d2f5c04df1c673dcebda04cef093a950370cd183005ee08833697963`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be812f7f6422e5642fdd5d65e503a2d1f38c5bf8876a23db1dc03b48181a523f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `10d4d1a0714b4f4fb8979ea2af50b60cb064e6c7bf9f403685e0fe16a1a93784`.

I checked Go 1.27.0's private helper in `src/math/frexp.go` and `normalize` in `src/math/bits.go`. The helper returns the original word and exponent zero for signed zeros, infinities, and NaNs. Normal inputs keep the sign and fraction bits with exponent field 1022. A nonzero subnormal with highest fraction bit at position k becomes normal after exact scaling by (2^{52}). Its normalized biased exponent is k+1, so the returned exponent is k-1073 after undoing the scale. The theorem also gives the exact payload, obtained by removing the old highest bit and shifting the rest into place.

I ran the normalized replay containing `go run difftest/math/frexp-generic/check.go` on Go 1.27.0, darwin/arm64. The in-package overlay calls the private helper and observes all fraction bits and the signed exponent. Go and Lean agreed with the field oracle on 336 boundary words and 20,000 samples per seed 17, 2718, and 65537. The sampled domain includes an exponent-zero word on every other case.

I ran `go run difftest/math/frexp-generic/review/main.go`. All ten fixtures passed, including signed zeros and exact signaling and quiet NaN encodings. Skipping normalization fails three subnormal fixtures. The smallest positive subnormal must return fraction 0.5 and exponent -1073.
