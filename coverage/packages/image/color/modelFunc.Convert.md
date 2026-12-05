# Independent review of `image/color.modelFunc.Convert`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The control detects double calls, substituting a nil argument, replacing the callback result, and swallowing a panic. The theorem preserves the callback state transition.

Evidence SHA-256: `3b29c3dadc64b9ac4e32072043e41a92ba389329d5f71e40b8ef77d9970966e0`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `3d3f93339697cbfee8d843da2dc9bc8bf48b91cfeba6e6df885b79e1a66867b9`.


## Current independent review

The pinned method calls the stored callback with the original color. The general equation keeps the callback state change on success and panic, and records the original argument and exact result or panic payload. Separate nil cases leave the state and trace unchanged. Go and Lean agreed on 108 boundaries and 60,000 samples. All seven native controls passed. Calling twice failed four, and swallowing the panic failed three.

The comparison and control passed on Go 1.27.0 darwin/arm64. Sampled checks used seeds 17, 2718, and 65537. The replay ran `go run ./difftest/image/color/model-func-convert/check.go` and `go run ./coverage/packages/image/color/controls/ModelFuncConvert/main.go`. [Model](../../../../lean/GoLean/Image/Color/ModelFuncConvert.lean) · [Comparison](../../../../difftest/image/color/model-func-convert/check.go) · [Reviewer control](controls/ModelFuncConvert/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked callback argument identity, invocation count, and panic propagation.

[Model](../../../../lean/GoLean/Image/Color/ModelFuncConvert.lean) · [Comparison](../../../../difftest/image/color/model-func-convert/check.go)

Previous evidence digest `1c9035400d60ef6b7cd8ce4a465b30b687eccac2d66b8e2d87f670e7d7abcb51`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `865640f6504059b64881711eec721fa837dd1fd936eeb6db7ec0cc39f4a6aff8`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b664bad96f5432a81de0f0beb553d5ef747b0c3c68967dd1a00f4e6fad903caf`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `df6be060f241a88e38329f6dfcfd78d2bafb312bc9e5f9955742b51ec10e4d53`.

## Independent review, 2026-11-28

Go invokes the stored function with the original Color. Lean's single transition records the exact input, new callback state and return or panic. Separate nil cases fail before invocation. The comparison uses 108 boundaries and 60,000 samples. On seven fixtures, double calls, nil replacement arguments, substituting the input as return and swallowing panics fail four, five, two and three respectively.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `5b39f1a80418e7c787c519605988be86a597f288b4e8aa29cf1671f191223db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `540d3499e512771334db620416b4b639d5ba95b2f6b7538668425e9922e0608d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbd3eb94d85ca724e8848cceac8e35ba5612709c7c26259a278d55a9a1c38d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cbe1d8e4afd17de47282dfd8311c60e1b6505c10a19cef5d6134ff112cfbdff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dac70fb0fa618b3f26fd796b6a4ebf74e21c52767121f1a9df7d6c0718213a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8af182f70a060ba7bc2b92192f9115110acbf944287536cbe4a279eac536e7bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `697e391553071884e8e3e4af258a5112d4e54dff5a94a9b6e222f14f80a8fcca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d98b97d52a71f666118c734dfdc1ed404ac152ca6bd4875307ef2263cde97956`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dbc7b2be2a18ce927670e130c838dafe4b8f9de11c6b148e1ac90f43c47b3c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6cd3897fb8fbde604bb45051f0704f2e3daa87d716180b0a202c6aa7cdbcf69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1051e6f2cc613993ee36ab17c05a36ef9cfe105e90471dade13d61cf5deff1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acbae1c6461c8dae775909f2c83f339b66fc6aaa70e533a810eb8b49a2b6d6e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `801818065adf76dfc9e0c884862bb9d04eb069b82abdc05d6c2e819c08791f40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1391ed7da9f6895c7712d623bd8e779514e7022aad46ae0c9cefc37c72e12c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a30a634c6f4a6d225ccbf823443e0656deae789792c58f6d8214e48e8c0010e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dec59b8ee9bbaae0ef5d69bbf16b197d3b5582bccb057e3af035d4575ae7951`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `032e4e9cff47964341233a2aa6a94e98fcbd16a7d0c557b3d5ce196533983137`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c4801f57eee1808b0e16ca4d86309c380e067ad3ad52f8615925200932ad0a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2903e06e668398dbe0f8c304c9b8e983c979ac9a84341098805f6aa93c570413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cff81945e757c816ec5aca7f17bf92e1356f076a3705673f96a5b094415dfa85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a57bcffba3fbd1a076ab3545968e5525e0d7e2047fd2ac030f9da672ef33a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75416887cab6d54a0491d934aae76c722dba8fdfeae2cb48c0be8dfe8cd5f6f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba5f63847aa8500dad57bdf4e8f99cbae41508348b3ecc82c4a084e0e3b0f505`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89715fef3ff5c4fefe017ae96f45b809b8def6ea6ea45d0571075e19fe228d89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18eacff5e310a343f03a5e6a3605358735023a450d069e06368508e9cf927b47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `719b59146f4065a069107a178f7e484f9f0d3d5639ab5691c248d4c5ac4b9012`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `538bc511a3d035998b6b297386829b0eb00c011a03953b0cf82b2ad05a88ae67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46e904c4f43ba4337565e5fa6a4d92369e9074ef0228d2898a108e335c54a85f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b89d306d50b7a5b6850f083c883a665f1bf0a9602e4feed21db252cc43e39f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67f920e79e52020d675eb4e89261766a8135a9adfba6debede523771e16d199d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57989bc336d15b0f1a9dc2689a357387621c101ec49549457c66bc7958b4fecf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc7afc3acf4c487790f4883cb2e2011a704941652faa083ae21c0e5cb6982542`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51feefc6a5d71d122477cc055f4438d680598abca950a3dcec2000343e7f7c8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6728c0e62c21d2e32787fb1fed881e44ad859df76ab5c900cada7c3b2b2f4a3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfa31bdeb096e7696dda06c7728c4b431603673659bea817919e1e2f3e27dbb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d0eeb6abf6ac523bde8f73999c39747e38fb630dc8946e5a2d3a56b2282e738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4079dd552957674b047784e4d9fbb7836ece660e3bb599b2fcb633633d1d8ae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f022e0ec666fbe5adec393615d03feb11b0d5d15112ee2e3273b36dd05e86b77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37695e49e3e9b4ad7dd0419e4d7c30cd04dd6201be7836013f42a859b7f58d5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51b9ff12fd740e4b2333ec00b97c44c89a2a3d89918316a238fed6a09d5cf3e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67f27a49e4296e1e7ebb7c59d80275ffe3f903bfe3f91d2c666906525b3c7300`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac740f2181224374b8f084b42340206cc4900f45a06303d604c1dce8110ce1e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e161320c3fc6b2b1f0458682a3c62d14f9e7b06d79872eee7d29ae750167caed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1af678e94e2145a677f9ea7d3b2a7a9d77b5f3022e0e79ab3eea23fc3943be0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3038bbe36a07afaf8ccf53e56d37c984ba3026f7d65eb77bc4c1d191091394bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b38d192adebebca68814b8f13bd4f66dbc9e1394b8df1a9a03612f70948c571`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a34cafd9475a2fce2e380f1ac5b0863f435f0886e4b1f3d743a585ce1eb4095`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21a4734272658c615a777d1086acd22e86f54ea8cec0b2a0a7bec30c6b07c594`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57e138d0df25188d950e67f3b4485f9bc324ae4e63c2ef71b66e62542d981e86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9430df45a1bcee6ca99153c70a1bdd8da53cb439c2e70b48a7c4f5da6dc5976`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b94626ab3581989ac86b55e594c14d1794ca7a0d9e9eed720bee4edb08dac3e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34db9d1cb856321f82e98525bcda9512fe266d844d86e16a1d837cd3b3e697b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a073ad82f32f7880a33ec196b53ba8c2790b3375d333820435711064720137c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aca727e4d5bd60255f00b5da2a17915b6d1686ee58f804ef448dbafaffe431bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f16f8663441399f46e524cef19823f4309372812a3c7a9ba7201ef0c200c7c07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed8b290e275908f30b8ddb2ef489f88e9e7846d34e157bf1b7bbaba0cd83fb2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1a4707243ae7192635bc145eb0b8965b187bcca9395048d411b12c2c992e499`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94b423f68ef05b686f626d9946866db4c8315800396ba8c5e1fd22e951575dd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9be9778f396965f9f67778614b06995472970dd91bf6a97d348fd0966739bead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `797330f1e190e90e205853194a26c34f2dbdf7b572ee351051207625d7f20cff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55a8d215ac2982dc48b82d20bc0c82aff33de01918e188d3474ee78bbbf3024c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7300f19bef51dac6aa22ed67e8e93f3c2a1416e1e075fdea89d4697ca676f4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4691d78cd4b8647e8237ba18df514512046f0b76d49fd2bc5d09a464a946ad1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `051173c2a0a525e0f95f47897312b0da98f15c7aa1aed64d2a5dd4c8508fe845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44896052456895d7c21f3e6509f10d49fe58651f69e2b42c75ccf64439edbffc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c100c12df72f15ef1998be02e6f4499c4e34eb6ffda8ed4f125ee137128b6b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `428f3a11676a2ba1bbcc5b3bae0809e871b9f8a6dfcb2431ff0b74f5383927af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56ccd3d0288b23cb21ca8918919b92eb5a990139d71c900aeab93bd11acaf40c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea40fcae1524aa49b7bee5798e38a3b55c80942d456246f96462c6df8bc08fee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed51e3849640361f3e35339b8e01ac743c449f12b3baba0b8759ee965035c192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36d3b3b084808993b2c56675f6388076284bff45916f8a4ae26bd6d5d05fe21a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28ad2d32e4dc9defa352146663f8d9af1e933da9c6d8f32a8c9f3878ead338a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b90b682f4fa497a678d82cdbe282d716052b6d19191099e201ddac557817d36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7ed8238fceae42cc87eb27e08ec57d26c9688f8be2b040ccf8834f5f2eb2e00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82062c25b5c9afa62a29bda954f83e70e4a1ba609a95117f3fd396437646e654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45a491ff41da910cefa285bd06d213b17e95116cc4c1225bc3b07b20a3da522a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3a371ed2ef31fb095d1614a03f601f08edc23cd453344b12029ba6076c3c9f2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91fcf77dcf74a37a41182b1a70bb8525785c76b5f54d0471a54c9b7a7a0685af`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec812f733592556805dea7c3ccdde7a12aae73c3b695c1741e2f08d0523f03a1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a64052f1984ada12f81c59b1a479df097e24b3c5291a535b3ce7769cfc24f333`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98ba84c2a967bc55f7ff55d3aafb102a441ee68c5d0fdff4282ad8984b409fa7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4bbc3a8c271f2b02ad77226182cb18e3bb5c93d1e737ab76d291178ea6e466b3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44f1398aad5c138049ff9097edc863132900e380596c2eb36f95858908fd2be3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5163adedc0e3217a053ac45eab6b58d300f1969c6d6efcab2438ef4956e5f1c5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60370a24f9478bcc6a5dfd35e2a233798cc75f5e389708b3f453d4ee3abbc8b9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62f487d86266a145e48e82060c93a3ded569a7d327ec4628ad8a1bfc1458422f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c9e91818c47d499e76a886bfc8c569b4d5ce1a7763148d8e83ccd14a5d04707`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c44f744b49cb9f4d05f22326eae568bdf19813bf7e02574864e67143eae0101a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fdb6afcecb17f59a31caba05d8a0fff89afafbf19350841312090d4e302ed577`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de20aff95eed55ee64eed0251e1e552b5b187a64812836d00e5bd2384984ffe1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c02886ae1d970117c515d9f9ed702f393186ecdea535172e9e281a29ab6e305`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adec0ec58c7e0482f01fc1128a409797cfdca6342d48e7c5cbeebc6f67dfd5e5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96ff0f935241966522f1b5e1a73b22ebc6c47019e4f7aa3123657091938c13fe`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d40d2ff5bc8d05089bb29d6f0b95ee464edbefe2f9d00a3c832a4e91a7d3f0e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b4d3f894f1d70f953ecef1a5ac12ce719bf407bddca9e4ab107682fd0bd9eb2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a1a459b8165d98397c0ad281bb77a871eee7c4d5d13e98cf57f49aa0da279795`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44d2db97bce4940e7d2b65fb443f7ce72ce149c46d38aaca2aba7d9cdc4db3c3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd05d1c9e0e20f8340a14c37367e59aba3620155d6d0a1a0fff5c41068ee91c2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cdddf0abddbbca09155078c2657475417bc8eea0d2cb0c587ed4a24ef83b0498`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ec2c9c65b154a092ce123b1f6141b8be8296b4658e8239fc8c489d882d8c5f3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e91fe8c8ea504259fbe88c3b0e742459f48eef71063ae047b60bc5efce44e01f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4a97d99991c9aa8aa13713e43a404c87de658cc031530a734980d879137355b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf48c98bb441d74bec6684f22b60c467bcd532850ea862538516beb6a9e9212e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3ca37fa52b86d9dbdf6e1873a00925ca44ffe73e4e941117a5cd025bb031f5a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f9d03d090ec5414c3826db41a853fdbaff9c8f3bfb64f961fad7fc9078603b0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `baba4b321d0a5c355806dd31540f64f3526c85800dd70172cb011882995a1c16`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e75c7bcfaf60ddeac1b097d35b16c2756b15f04ba4db67a610ff9cac09d06bbe`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9235a420f68502415324c07963efe12b905cac5da794a1c61cac3b2d1ca4334`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57275836d093bcc402f72e31f41ba0162adc1d75fa2bd397335352299d81f78a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d208c99ae7dbf7d8c8113293d32fdd712258863ced637425077de90788268ae`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf1666b63c8d069c08085d165ef2aa03ecec459897131fc645bbf2a9bb2a91c3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6e6ac82cc5a462ce345fd76643a9031f4cf9920ae980c29f070fce4ec8c585f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4644e699924bc311ae51ae8837c9ec264735523b4135a8caf92a2f8d2557185`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e7561b9505ac994b9ad82957255575c963d03a81866d63c77cdb9e34ea3b50f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e9c6a2ace95dd3581a8a26536b76a89798b61631dc3a127016dc938f62d542c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f0e2adff9dd1cd12047cc18e60d46b071c89aa10914d460b53eaeb055f7f211`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c9b0370ee6a99a79f30e96bc5659c4c2e62bf8f0c586b75b1b0224fa7adddd31`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ffa0ae8f0ea36645d0becf1e9a4c9e28cf165247fd541d967771f5d4a68c2288`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32ffc9a1c4c7e70988934093eb2ae5538b6eb0e44958d7e83b699cf789741ff1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `292dd9c6a46f198c165adb59144807778452bee5cb54c26b93891534cb12a16a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ae9aed5e10e8597c5f8fa27520082181add00c4dc54979b29568e9158121d94`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e038c1253f6f41ee4780df9a21f171a2accadb08d2ab26a1da11353ea91d947`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aea2c3f999fcd939383c7d4bb7547cccefd321aa82f79396942b91687020b0f0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0cdae9472e8b241ecad9113a55ed0f4ef822800a63e1efb51ca9b24138ea297`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8304dce7d58f6bc6a3679a878e47ace0cbedac1586a752da2222e4b26c7471aa`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b646d78aa9d002b2aa5514933ba91a39d7752dc0ae07acfe21d354adc7b590ce`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0c2ee0639473ad3fb555f6dbdc0e16522f33a8aabe3595d391f0ce7b71d5760`.

The pinned implementation evaluates the stored callback once with the original color and returns its result. The Lean model records that one argument in the invocation trace, preserves the callback’s updated state, and distinguishes callback panics from failures to call a nil callback or load one from a nil receiver. The Go fixture compares callback call count, argument and return identity, state mutation, typed panic payload, and the runtime panic category for nil failures. It checks nil receiver and nil callback as separate inputs. Runtime panic diagnostic text is outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L146-L162) · [Lean model](../../../../lean/GoLean/Image/Color/ModelFuncConvert.lean) · [Differential comparison](../../../../difftest/image/color/model-func-convert/check.go)

Go 1.27.0 and Lean agreed on 108 boundary cases and 60,000 samples on darwin/arm64. Seeds 17, 2718, and 65537 each contributed 20,000 cases. The fixture drives the private method directly in its declaring package through a temporary overlay.

The independent control invokes the same method through the interface returned by `color.ModelFunc`. It uses reflection to obtain a typed nil of that concrete pointer type for the nil-receiver case. Go passed all seven fixtures, including a typed nil color argument and a callback that mutates state before panicking with a pointer payload. Invoking the callback twice failed four fixtures. Replacing its argument with nil failed five. Ignoring its return value failed two. Swallowing panics failed three. [Reviewer control](controls/ModelFuncConvert/main.go)

```sh
make verify TARGET=image/color
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/image/color/controls/ModelFuncConvert/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `82343851b93d7f5c2d3a542fedba62068ac92673fdf1a913a877855897a8b380`.
