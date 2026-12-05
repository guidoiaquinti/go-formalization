# Independent review of `sort.SearchStrings`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The wrapper’s predicate is checked at the lower bound on the scoped ordered inputs, including the no-match sentinel. The proof uses the partition precondition.

Evidence SHA-256: `5e415db14c0b4df3793c6ac320219cd0d85277c54e63f0c74654ae7359122aae`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/SearchStrings.lean) · [Comparison](../../../difftest/sort/search-strings/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f297b879eeb54e67cc62e7f4992faeecdc4bc406be3b3e434b772ac8b557c69b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `99107bcce6f818a155a5bddfbdf0467f515cff4cc4176db5f1bec80bdf58018c`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `275664bf2cf09e34cb89ae22f77ced6e4d5a16fb17a2cc738f305a76f19d882f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `822ea2e215019a1316cf9c39bd0047485cdb77feb811f2bcc9232c4b4fe54676`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `592c4d2739fac0cd81cc0b86927f34cc832efad1c217f5cffaa04a6dc731db07`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `433ee8f3099919d3a58e808eecbd04e19ba220f1a3213a403f305688898bc2a4`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `069e1e18557e61f6ced18ab4aadcc7fed94deb66ac373b02017d21759f596fdb`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `882fd1b19f1ae1205d92c8e069151b740f888c7735689b6f4c97cf93abcf72d0`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `bb56bec8a3b507b34f87cc578c032af750515fced671d0dcbee6403d4dbdf9c8`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `845ed4372da8bdb3f89f9eba87ed6f33f72d467fca8f8b1c675748777f3085e2`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `f956209da6151f6eaee5d97324006edf6327caf3844197515b7c8ffcfaeff796`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `d5a688d610ee711b302bfad169a2ced3c2c471f412ca8f86432cb7e93e3bea94`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `c3aab634320cf8c54b69e11b9ef0911ec05975ef2a9e7c6ad3ebdc3bf1e42216`.

The source uses the inclusive bytewise string comparison and finds the first eligible index. The control rejects strict comparison and ordering by length.

Pinned Go 1.27.0 and Lean matched the independent oracle on 8 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed six cases for this declaration.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28b7aeed15ac0336a90f2aebf6015dfbcb2764853fef6da29df4235dc7b9dfcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47e0fc604969cd9ee98c8e86bbc6fab9c671f4a38e4b5c5db677322f721ae168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1d3a656c63868ec8a0e0ed61c3a077d5fecc99ca8a8c98991627209c27492f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22542f4d28ae92430893ed49b302593336e1f6c39df7c8ab94d4127a53524f3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9714b310f690d913972c3a20f79234b7494b9c95283fef8375158dc8cf9e56a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7086a03fdf42160ca0e88f4930b22f06a758635aa5d66a2253718fb3faa4a5f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9f721eed9990b026de35db88c3abe6f1b5612a78d3b527c20eb68aaed9e19f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82efb3eccf881ff382cdd7047b18266a2605b5e378b346914201678f732b9229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ba149a82ae8a5d682c60f3544570808d6679810080d0b83e176ed86fca3735c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3741c6e35b390cddd7ab262815487cc5b148f3731be78645f2e0050f96a4552e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b5587cfde2278565c5281e2cb172314abaf5d9fccd4699a290a702c9187228d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e6d67fed0d2fe8f2a8f682d31164c37c671a41a5ea761827092fcbdf0487d60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba9d83f3b61b0e0937f035d645a390d56e04912cdf952d84003ba2d0482b7102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d287ddd41281c451fdb56d3e7343241a236d03ba6b969ccd5f1c42a84c9af735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e701a3f91a02cd33df9b1827ed2753d93e96560042b36288dbd08871fd05c34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a5a0dbe5fed026b94f7bb58a60d5a138059b260a9ec9f28fa5cc9fa888dad68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f4f9528e996ed89ce66f36c01560fcf8326a392174889186f84f4dc96735c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f2cb3575930677e40f11878cd6213df50f7caf4dd7a3e97e074205ff92c25d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af95e510000e6dd9394979c6ec4f4c71af47e2c5f1ad5d551f33207705b14209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0c6eba18bee158a08d339c9297cc9939fe16819ebb3cd79b3751b37da3d283`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38ba57dd7b66700bb9c0656ae8280765a58dcd7d51cdef381a6ddcf049168313`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6691a8f5d2e931f3b40af696df8ed513795567eab24f87963372a129ba0f28d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6122ae9836bd58cd8028a3729346754f252c3578e1e6358eaaa509d7522dbe9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2532250e8097963aa6f2afc0dbf60c796ba49b1f1944bef3d535e4eaa449c70a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7516aea436ffcaada1b5686ce0d73d08a03360e9cd19d02df8bd9aaf4a482f1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dc2f2ce5f8dd293f38caa7b01600b85e6b790cff4c52000f3b1788cb0879764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e27ec9611501160f36a83e83930d2c8a26578bfc0052d3874a5e212aa0b65a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7256826991e0f4ccb5de4a56359b04b1dab553cd2fdfc11751c8c33ed95c85f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16d521ac8875a1008b71bb01b218bd143ff634f7de19c6d60b836200950f6220`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `376f017cc24dcb045a89f63131456655057e8cafb99244ff3e6433016e6031f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59463f2d33d7184aba4f956b8393c48a539f353bf6bc695273de0c254a9b1532`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07edde16e082d432e7b857bb9543cad475dd7581c41d8544574247aa3205acba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef64987d31359c53154677dbd038d14469c3a1e68d25f432e22ed44dfe75c27e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `293abbbf6294b860e5829bdd02460e56d1f2a50e17020df9b22d545d073f2ae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f3fcc46b9c8faad0b1d7783896e5e0855e8d92ecdd5b8b64219a4a17bba49c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bef153e7e111626a69ffd48de3e62f9a1d7d00fdad4d40f62a6fa5a438a1ec3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea1897d68feea1291c7c3f301b26fccda2de0fd8d750290ec3f900afc96a0035`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0bda79b3f62dd2530a3c5108c5ad754c3d4fec72f9ef3a2e6bd00c36d2c3628`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f4a66078838430dfd3636eb3f62a8325122054cd6cb954aa1c9c310427b9b5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83e002e496d3f1ee89ff255b251a66559eb5589d816c463695003de671d9fc1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76b5dfebea4f34d91c626180624eb807dc5484e0fe9f2df96779d5fb1ae176db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f606ebb54ae68fab35a33875260239f275c40ef5a9ec65573dde2e7af388171e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a7f987bc24183384235112dceded8b9434ddbba1fc8f163614ffc17c4ea9457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `758dceaeda98f2cc3a882030856d75d611218f4df46cfdbc46aee55dfc3f5951`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64298053c1f7d9d6da48e800680132aae8bb1e4e5d524bd406a81f9a3a700301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f01bebd5048acb357993a3baa9ea4a542cfcd5ae3039d585850a37d0f199168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `643b9d5998186a5f66bae76fceaacbfe459cd77a9633f90f3bd02935086b6a70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cbce8d3dde9f569d49934e6d34527536df86355b909b84f5fd979a406697db3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4a459db1c382d0250db9a407840ee4ce96bc986ecf86f6ca5e6a793512fe13d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab7eaa1fda5d188031700b1a56e013e384bb5b11216c15086d1807076776980f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e71b6802703d3327c9f0eb1df0dfaac5e5c1af951a64fa9e5d54a63c7fdbd06a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50931e93d9bf79a3dec30a643463c0667a836fec52d41513f6e07ebd58134249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73dcdd6f142f017634c6138a11476d83b15991125a0484db91558b3ed8a6ae26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e14a99775a067233c731bad0230995265074b70d08077f2fd23c54964bda17fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad86d4edcf06a22ea0077cf75331bd9a33d21e530f530d2f466d34942f315e7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b3def91ba518daba2f8194de9d2dab2634d4021ef71bea9450ac8ede144873c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b10093b107eb45b4b2e160ac7a9ee5390f781e5f48bacd2ecce6c3c74868251`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2906e94f69f23280ff9f98e1e881d41e948da5b74bb091acf7c86c9988c36fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4659b43d3a028dd0ec6bc575777a4d92b2d988136699667938f23c8e66c17e64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ee8df6aa1dbca03d9d0b833fa71e875bafc5207859ef569703160b1695550c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8903102b783361b965ea81fa85ae02aa0d1687809331860740f77d93a1f649c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88e73914abc79ea5264322da8ff27487d9403f1bf932486ca2b0b3f817112890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad9726ac45171bdf0039a45376f4c3d5bf3c3ec2f3810111bd7361bf985b5d05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db13ab564f7c1f6700b39675adec5e9a14404df3659f80285cdf91cc5eab7447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53787389cd0ffca48afd382e5fc7d4b63e05ae72f96538fb385d4c64872f9ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63e330cac37318d04f5aa0b2505113287c4ae61a2321e778bbb1e969b59c0dc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `275fc923fb2be4539362ad46e99e6dab10a3358e8a1fd55dbc3211631e030adb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1af1e1e868cf328eb1f3175d5d8db0e1e573c7b7d6ee014f8a202d796b03410b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a3e7f882d87d1738ebb24d7e327ecffe4ba05e7c4a1aaefcbf93e2182e914c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `346cbb87f56e17421acc230512708ff624f2537dc9fa48c8e91c858e65667e58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a170fc7e9708b75e6cc6d9f5f314ada38a2094e44788bda2920632b4741a5186`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b332f4c0309197d86640c56b8e7fbff887a49ac9c6eedbef7deec1c1db6f8015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50e04f1c7a2e218a26804a41cda537856fb1024b61c5d2eb269088fbe92654de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea828aafe46b3fe36d80f4b482455a673f86385f84da9ba309b73e8cc9db897d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `838eaf1b828e5fd31fe21c4c66de389cff5e1c58bce43e7d5605178c4be63eb2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1554ec8ddeaba9d4b1c5497c4d0228bea512b9b790fb3a5983d3f9a1cd94760e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e4d91b200628344b1529e1ce0d61d39d39dddc934e939fd5c8ea7ed3a17434de`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4fd64328e746c2345424fca8a482ab176b7beaf7ba7c1c98309acc7a7f36477`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `438d8aaf9d49373a54ec20066137b8d946b7cb75bc8975e6501b7d5b44a38582`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d50771eddc05b0f2624481f3df7167981f626a636e61daeeeab536f0ffa62f0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0956be1d0f5bc45f0f98fc4e65cb10867d985bf5e24cb82711f4ac5963958cf8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e0b40a061441bb5ee67d474258b77e0834832586a1a488e9b251fb2f36365cd2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `baeca7d99e4ffff5b374450f3cb25e72991ece4f369ebe9aac3522ab9895236b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21786dc5cb7691c6cb276cb6dac908c715307bd729f091c34a26bf71dfede7e2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a42b23a891086874da22bf5be26e42e226c04e4bace44e33cc1d084ae308b627`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3168cef3798d64ec0627a711f2fa3b409469b50d1f16c1a7ee6d75a5c74daf01`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8274b4f244b02192e62b19dd9125bc7f4eac09aaa6cf4164b202960840c7def9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `123f4c915f06919df31bd75354a96a007265b0f00249165ea7525cf9b3cecc4c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `794d78afdf883258d8365ff88d0fb5dc67479b348ed86df2b9c0df57910bfcdf`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7ab44e632a5661c98d1654dc0b27fee82197e0fcf0789a8268d84bae4f5c532`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `398e02fa4ded745a566897e846ade0842f84bd1a4a5fcb17c85490e6503bdf3e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c7d84276313244ceb2cb942ed7597fd6ab44327d49838e5c23bde8ec5b3eafc0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6572715ec815820a8eb1799aedc8e6ab96bef27dc6a5bd06c773261bf0cd74a6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c72f5bc15f4f7a591fdb36e45dcc23faa1eb0e572d4d67e2f23f8905a6cb924`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad11cbe7265530e0ffb150c3cfa385b1b55761f78b4ca90def397f43e173c806`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9d726c23933a4725f075d3a1ec83583960f28544bcc41f98d1dcdf3d9f37b86`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1dbbf1e74092a8a1fb81d477035991d0b728f40e7853e26db1d9cbef6a95c87`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `730c09f2aa073f27d21c7049e8a78132237090c31ccef5b54eb50aece445a9f8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8c8506fc72c6f7f9967a37a6958dc9ce4f51c02a800b4840833d90f2abd9d1d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a687eb738b70f0050d4be058ece60b96b5f94ef57abb8b93ffe9cfe5d1a009f7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef7ba4d2e4ac672b33920b15d1b79d5c4a5db882502bf71b9cafac9dfc23ae77`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93a6a10a685a143151780e515dcfef0cb53c8cb710b377e4444bbff98186f85e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `257375f9fddbfcf95fab78b6bfb2f78fe3d5c5f97ec2e18af01667fdc19131a5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0deafa922ee6ca77ff5c1239e7226f47e1d6adcdfb39b5244fbfd8d1205bdae`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a1c4aa7c75d9dba2fbd6d844f1e1743842bc88d57f50cfde90b35628d36c5cbd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `569de737b4f8aa9b48e5a686ebe39e8e6ae414f7b8c0165189bf3b91c0b3ce07`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `05acb99ddb2212baa2b000a21ce00796aaf25c0bf552ef931e2f3c19b465897e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb926376f4fdd6ff1901576b7023c8d62f4f92c51f5a85007dd105967e4cb4d8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aee6959ce016ee87166c242156f66122ef1d65665f23d289862f440a3c53dc92`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28e090ad665e5b4a03d37159815c2f45ffec31712401c63c29817e1b0f0982e7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53fbe52fcd60d104929aa13732b748627a19cf5b2c50f9e69cf654e413cf6814`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `669fa273d56f8de74ab5e9065423bbb25391de73969cdc652071c155c4c2b408`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5ff7d9d9438b7ee78fa63a503916459c488a3c3f7b01ca642a17d607d05c620`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f5532c8cc333e32fecdb8b9be5249fad2e0b2e304db161cfa624e86af960f16`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90a4ebfec37d1ce0b2cec4395423417b588348148d248ee1eea792c752443bb6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c18c07bf329e7cdcf2ae95619d2cbb2adb3e0c4fcb052893835d3b09a2f01acf`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59288d7adfd94489ae518cfbf31ab4172bda63480ccf1737bc4ce9cf1808d348`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33eddab9f0c497af32da8199f3cfb438d89aa98266b0141bbea259bd18c74148`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `518ff82649c8a52d894da855fc8a1a64254e0a21db274333a3289645bc5d1b2f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f8e8276d8d6e20abeac4e9a8d1a7668f2559f2886a9340d74d06023fe1fc052`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c14d22ad076cf96f19474eef11b37ebeef88c74d5f4f3c2c4cf2b76a281d2ecf`.

The wrapper searches for the first string at least as large as the key in unsigned bytewise lexicographic order. Lean compares lists of bytes and proves the binary search returns the boundary where the predicate becomes true. Ascending byte order supplies the required partition. The model abstracts the unsigned midpoint as arithmetic on valid nonnegative indices, whose sum fits in uint. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L58-L73) · [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L135-L141) · [Lean model](../../../lean/GoLean/Sort/SearchStrings.lean)

The driver scans using `bytes.Compare` on arbitrary byte strings. Go 1.27.0 and Lean agreed on eight boundaries and 60,000 samples on darwin/arm64, using seeds 17, 2718 and 65537. Go passed all six independent fixtures. Strict greater-than failed three tests, including the duplicated key. Comparing only lengths missed the first qualifying byte string for the key `"aa"`. [Differential comparison](../../../difftest/sort/search-strings/check.go) · [Reviewer control](controls/Search/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/Search/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 8 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/SearchStrings.lean) · [Comparison](../../../difftest/sort/search-strings/check.go) · [Control](../../../coverage/packages/sort/controls/Search/main.go)

Previous evidence SHA-256 `ffe6fcd8cd9183b7ba89386cb145b57a5adf77871dea5626dacd975834ae3e0c`.

Previous evidence digest `05fea9d72c6f7d9b4ca2756c21ff0f9e97619914af4c469fd907ab89ad6eac2b`.
