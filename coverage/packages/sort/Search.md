# Independent review of `sort.Search`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The kernel covers the first true result for a partitioned predicate. The additional Go-only probe passed 24 native-extrema profiles with callback bounds enforced.

Evidence SHA-256: `15b38679dbdec915fd55d4eb58e8b0ae0c632c66fe1e575068be302e3edda3a0`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Search.lean) · [Comparison](../../../difftest/sort/search/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `759083ad1f766d7b6492d05ebca56a7057bfff4863bdf21ff54583ef54f4c70b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2401bf874dc0a92aabaf39ffe38a4c89ae83c91414710db0cfeeb77447816d99`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e5659675fd5f13d58588a982b3ccbb6d0aa3fb75e5df18e5537a5dc6333baa20`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2d9b61fb43ef53490221d12bc5addbe8cf08a106937876d560c0bb44cfc24d83`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d17f6d883e3736b0146f20a439789d8ed5fb61c023353e1ff75edaf5fa0e5f14`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a669c6e109c104b5ad9e85b3dd010e581a54fbed90e7b7d5812ca29172de9543`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `73ef1cea40ed9d6f81adadcfd7821bb33debb949a9d6e21fa59c15cb111fd524`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d95797f945d89aa154aada4c27e9ae7be691e448945c9e247b97a001e22c789a`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `6b049485b2c1634410fc7474c5ec39a9f4b18c4956d7d05d441d68573a7814a0`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c1c4ec13fc0948c5ef1c4c39f1ce7cd29ed79b21111484648dc2babb72c81912`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `1af75473e549293f1cddc399098d7bdc3373ca36544a79c52a4f3820e418a127`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `ae6fbbe51f84649d2d79e96a051ec5ecec1b6c20bad690c83746d853ade569d2`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `6466e4f908a5c58c5802a1283db620955800bb774cf2d01c4f13cb000384f188`.

The source updates a half-open interval using the unsigned midpoint, preserving the false-prefix and true-suffix cut. The model proves that cut under the partition hypothesis. The controls reject signed midpoint overflow and returning the final false index.

Pinned Go 1.27.0 and Lean matched the independent oracle on 8 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed six cases for this declaration.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfbd4f3893062558fdeeab8d38425fce3b076c9645a635b721288edded83b765`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbc2200b966c38ded528cff4c11a246d70a1d49414df0a36bc4c0cce7c605bbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa92ab2b08c1a559f26bc325babc4bc3c6b4d4d8f14994203df4ab6383488ad1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcbd0f9706f02793bb2e764898cd1c1fa20cda38fc8142ea64261d1c8aba8c90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74644089db1ea54ae271372cd9f58081aff813c89812dfe2936e677dfc506a23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af838d854f1431317eda9d8ed5717c68dc402be565449bbf3ce2aa4db2c86cc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `641069f80c3949f68398f30647538f2ca42cbcc7a72da767bcf89f2eb5ab7122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6423690ff308b41ac6ed97768d209c2e6ba861dccb369d5c7ccd34f668abe84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a84463c389253fcc43668428e069b16200bc56ff2e117fa937940bb95c0aa05f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b9a4fdd712c920ddf5530171e28e2c9e45ae5b203482b4f5b984db824650fe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0e46e4b551bb0f1a5a3637315c2b16a148fb5825313799fe30fb56767fe1343`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `310434a6f8b2be888b63e3373bf082cbb28aae83ec2ff8ac2c44acfee6b1f54a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fca3f204b897fce0370bea6a4db010f9f06b59ab99781b720a7eee9744cc2c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68786c62d7922f6bd7e0c3d6d68624c22677f3a6d1728bc87da2e551bfb98ea3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcb34fca735997ddf947d4956f369ce44da55d689e105ada0eba5c7446e6d196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96ec3a73dd1d286123fe60e226f57f4ef354cf913b0917ab05d822c133395626`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `238400896d0f04ccb46a833718a3727e58e4aa085d31382a9f3e36551427150d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b51084af94d41bd7cc81e0af242be621f5d9c7f6c07b0aa1c388b6c2a3282e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f91957256b323750199757fa0bb8d3b276b756127209151401e0545ea8f98227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bbb39e562c22c11aa3859bc970b67ab0ce123e7330d72f9fc03faf38b35531a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96ab4e92486d00bf5246e388e3c861f105cd3876ba42f5ef546053fa4c0ecf59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bab1953b56a9bb7deaebd48462c2d45a6a5448445746cdb11fae5977cefa95f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7267004e732fb73308080dafe3f000dd6fd7fce67642ec2ac1e7c790d0295b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c978c8f984327be337ebdbd784a1cdb6c101f22a8c918deb3fc36a08f1caef1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d642643cafb5d35644627f11d5c68dadff5edfe9cc606e9f4a791cb97e8cec28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf20e0e04e57a9df383f18fb496a0d65ad5965687a32f66bd0a22ce558ec4f09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab11382f4bf86f15eaf62c052911476d8e6591b5053425e6d664e3bd8b5100c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12fa922b4f1354f6268c6d28dfd7df23c2610aa846f91aa9eab73e274c4b5ece`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0420cae5845f1ca58beeb7198607a3f6690a9a34242765656dff0b708ed48162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0db247fe704c5fb1fa0c15ba7fe903282468a71fe045c5168b3706a5f9d9bbe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d71617edf75d9c2ac326edd48815fc4128254a876d586d4fe3521d401e99938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77803654b36214d7f6281cf05c42fbaedee8190cf1cfc7a57d4fa47dfb8ac46c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aaf5f3508cfdf59c6da7cef32c084127a4f45191b7edabca35bf943d17e5511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e2765c1c73a381887cb10cf3c8c156da4b8dac4fa087ff245aaf0e646ae433c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96be2b079af48180178435354136ecc03b239b82b40bced0ac596c91c6b37134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11ae904fa522672d1294e56d020fb1492ccceb9dea991f571e5a797cad07ead2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dda4a72afa3de391b6f1ddeab7821a09a99603209b73666b2342e4b27851a51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e18f0be4f6b979b7296f36966354c5794adaf02ee00754ded87e20aa50fd27a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `914119ada3f22961fd8480d2cd0da106d5500c3aac9679ef390865e5c097fb00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f44ef35689f08bff3e2c275cca380f22f35d04cacd89e80276cf923233585bdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a389be25a27f532ac4bb1a562aebb74284dc99d2c7f6aae6b88d7b0ceadb8c4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a415863e6b42833562af255dc483c372e6ee37c1f67ed36a18cb8e10ff168dc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8f0da1842ab1a6d40d90db757a99fa524f8f58fba81b0ce747c10c6a5f334f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `583f8852d062d813a41e1c88aa0a887aebc391f899868bb5fcaa85948bf95eae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21e6105bf1c4a927eba9d7f24bc3246caf06c4d6057fea3d6b013c27e8e05e7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c77450cd418baa7d9566638d29ac05f459c55b98899a2b249ee6ddc63bb63fc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `914395d1d0cacadcc013cc5e6defaf7670a8c5c589496afabf2ceb534117b7f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `546f5bbddaafbaece3e843c69538fe73c330e7b46b878a1fc9c567fac4aab785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ad7528816e91010fe67d99c8ff2b91ef717383f113f43b0fc83a8f36fa4adb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40c8bffc53db4201dff2e6a151a5b6995784f29078259e93a96d09a38ac6d33b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6feceae34083d85dcfd851bdab77515928070aa17ad6c06f067ce994994ceb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6765d4e65322d7900b32a99ef3798fc2d5fbbd28aea2c8195622f4fc409c47a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a8bfb46e875a82ba68a31e9adacef9529bfc06222079874d7f43944f3a7cb44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a93e35e851ef88785f68bd7ee42cd4a4704d032b0e30ae67bbdf2f8650f15cd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `723ccf09a03888736d2a85495779f798b537bd99082cd5122085419aa23f15f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b7dadace0a4ef4345fe7f353efcbaa6236d972b4fe7cd494ff31d707cf00a88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20ba51923f684c24e66f0128126801c4e77029cd500eeaa0c46187c6cd3fbe5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16e921d129c89e2ce9b402af721c238675426e382d99e4b7be4ed699c4c18e1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6cf22821bbe703e285eaf36b73c5dba82cd527d1465d52a8d11ad5d47683cf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d46229fe43175bae0ef4ef2ec091bb756019ddbf678600afa9bef874dbafd238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c43014e7f24b43600cecb92bd91b2ab63fea1cfbcec946a9d7049d1e6342ac56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f06466eba5d0593d324ec3fbdc8d4f68cc90b9aa1da0264e2a7978545f2c376`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `410370e9f1749911c31b1f5e44545794b4fb7a3c2346ffa6aa1952fca51c6d2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9da2372b42e05b8ebd458eac5c9340edb035138279774e82c9f699c692ec44b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ff7e43663bae22fceba344b343f9171eb13429d15127b376e983591ad70ba29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfb1572e2bd69a8808daf6af27de636e120b60f5430de5f3ca7996f58efdb524`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `737ad4d5d80c916a3ff23aabf41c850de75fef210ab908758b82a6fe2c60f087`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba36a06c4251296f22b39299e99061d4a3762bb734c8153db952e1d1bb634e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01aaf22356ad96c84e00bf6496f626da6b70b1d21a1e7d67f798486312347d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0482e2f68bc1eef58bb64d46c46aa81d0e80dd55e6befb906874ab86b629f4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a39d1122ccd482472d070b9c04c54ae54e32d42d5ac072f15bf152658a663dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d492b89097c377f60a909800e89aa8c125985cddcf420ea27a0f665a7c133dba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93325db8916039afd4b106a03cc6a177ce377ae04146057b24775ea18e94dc81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0075f09e94ee73962146a92b65cbcbc9499ae32dd574a6c40660cdf7a93700bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3d92bb6997b1ba9b4c9e7997867fcf4e001f0c52146ac45f1b2513183a73b64`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52e39f4e0397ea23e84cbab35e34272fcc45441b29c20a04e1fa77d0a568005f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0e2481dd144be8842ab38bbd1f591a9acd03b0cad5fe941ea1ebbe69e83e921`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99cfa98e09e37b025ce5148a8f7b421ff4b880bc94a5f2c941c869a94852e3d8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ac05cb86ac322ef844d1e441c0a0f9971910e7cbd856859e1abac91dd0ce5c7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `acb9942610c37d977d02ed6214ed6637b87a2fae16d1bdd382787b3a99a87b69`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea3d9ca6df8e76ab77c27ba49eb0d2d48bac2805cd8dd7d97072b375b5083f4e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32dda0fc36087824fc2a59b9837cee1c83ae33cce6e3edf544998e8ad6ce7b1d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f31b9c4644cb27d2d246d390c5709f2d108d2e8b71bc7d3e157eef79ac59d2ba`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5650d4925fd0062d4460d0ba115680a7c87c13f57b9eba27c34c8c78e00d91af`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `884e630d3621794a99da81ede54b317d40342e00c4dfb04160c8ee2b59bda6aa`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c34b83ea14f6a2b328870778f937117bc710a2a351690b65f3a8887fedf80595`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81a2da6ddcc8cfaede3e219004f53c737348d78aaf71956e3951267073e0119d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8deaeeb8cafe4f6ac88eb5e7d5e46bf5f104e83d5459e24614f0e139c021bdf8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7953b305a356eeaf1f81e50e529755a8e3558ac834803133f3de35a2c0b89c14`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7de2e21c276df986ee215b193bad09f50e90de693e5868e1545be2782702761`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8f672b1db3e7f278c72506e17294dc2c4beb46b426ac2d4a8ecbc2247d2b885`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a2151b4b8b3f85cd7ef8bb05fd2a713feff0d6e4945ebb7b050b8301c6ba441`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bfacd4dc874fb9363ed275c082b8f5fc9b9fceb0ee54f8de6dba0c8b75c9ba94`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4611633720971b1f12b9d58a018598f024f0d3bb7d080ae9b2095485f32a69e4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56d0e4264c0545e3ae92216dbd2ca9cb0ae5527f44265156a5989490d6956152`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23712d08aad07587410e7f5c82328755a95888cac05314841c8c945304be16fe`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6e1f1dc63315da57ed80ca7c26e719d1871969e54660f0bd84afb1bb82237f4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `76e4d6c83e259ccaace8defdb41c28ce1edad8fa2d3c3ddbc4c9de2ddd766234`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc30257b9d66c4265540d3b534878405c2c3a25e9a8a1ae835fbd7f9274ea36b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb0427394a14561c26cf3bf9820a21a60de3cc97f84939126d10b3defc201d9b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9a7c8c9ad81d5ed73b5236d739fc980ea8cfe052c3b173b75ac69ac2475ccdd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a84d3894a51f796d43ebe3a8454b73323c2db15a3fa58731fed201ce8187a164`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0078d612e9aa3862fd724b72cad84e94b39e53c84670405fe4aa3307174f380`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `483d60566d0c7a2b2a292a7d8051516fc7c7a9f0299fda6da1affb6ca8ea4646`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39710895c39994010979c7ec62b6dc045ba011aeb92f9050c3b0f6fda2f16505`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16055cf96c1552649b5524a248264de5dfb4581fbde42432e84bf6f01be3a0ec`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfadcd36b714d96bfc9b42f7511c67d8f57dd00de7e5a7cb7b2718b0fa61f404`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07a246ad650decb81ba4dd73266151f167a815c2b7c70e527917a7ec635449ba`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a940c07f5c63777900d313d60ee5f33d2766325a53787a60ce26bcf49de762c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87d51b454e45c55b288db549e495731b8098e91d8cc09bd6e7b5b921f70b20f9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `43931f3f48c3ed73ccc3fdc7c26e3c1cd2cc65d32722931c2cec9b7984ec20a1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a98e158a482bc49445cc88f95cb893b0a7945bd400ee6289e68145cdc6cbb8f5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87c7c9df558a1ae1c00f9600909477488fd99ec61dc13125281a0f5e4f569d19`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `65100666fc2819343e85c8272785633565bd035f34d81ecf35e37e2be141b5d0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `924f655e52cff7bac0d3f7d6a19dbc57666e7cc05a37abbeb9316d042dab46d0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f162b5781002df77dde3fd204f4b341f3ab43df93b91b398ccdc5fbe7ef27744`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `67a398dc2a705d84a8e53af3671efed23b47e1e3010ec41c6b930e14e78f74f7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6faeb884489e9dfefecd5c47bcc39f6d126a13b0e36e763cb207af4bed3517a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0958f6deeb2d11306fbded9b80b62b81b19d9fb81d960c9c5ef9b53f26ffc16f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23e39dd697b8bc7dc464154fca6599efb5576b28b800fcdc7cdcd478ff93d685`.

The source maintains a half-open search interval. When the midpoint passes the predicate, the upper bound becomes that midpoint. Otherwise the lower bound moves one past it. The sum of valid nonnegative Go int bounds fits in uint, so converting the sum to uint and shifting it reproduces the exact midpoint arithmetic used in Lean even when the signed intermediate wraps. A nonpositive search length leaves the interval empty and returns zero. The theorem proves the returned index for a partitioned, normally returning predicate. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L58-L73) · [Lean model](../../../lean/GoLean/Sort/Search.lean)

Go 1.27.0 and Lean agreed on eight boundaries and 60,000 sampled threshold predicates on darwin/arm64, using seeds 17, 2718 and 65537. The Go driver asserts callback bounds on every input, including native int extrema. It checks the returned index. Callback panics, state changes and exact invocation traces are outside the registered theorem. [Differential comparison](../../../difftest/sort/search/check.go)

All six independent fixtures passed. The control also checks the exact callback sequence on its small inputs and checks bounds on the native MaxInt case. Computing the midpoint in signed arithmetic failed the MaxInt case. Returning the last false index failed three fixtures. [Reviewer control](controls/SearchFind/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/SearchFind/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 8 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/Search.lean) · [Comparison](../../../difftest/sort/search/check.go) · [Control](../../../coverage/packages/sort/controls/SearchFind/main.go)

The control caught an overflowing signed midpoint on the native int boundary. The theorem concerns the returned index for a partitioned predicate.

Previous evidence SHA-256 `8a7258bd261e160e23e79d51c2a625307e855e178dd4150b9bd5045bf23b817e`.

Previous evidence digest `0fbfd07ec003f88a0f95ac6e52d2b43a04d7f1ef4cbde6a2b5d9fb65c5707a21`.
