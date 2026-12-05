# Independent review of `slices.Grow`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Grow.lean) · [Comparison](../../../difftest/slices/grow/check.go)

Evidence SHA-256: `da2e43f1e18148726ff9dd057d6321457fd788e9a567db3a63458a3f776f92fd`

## Independent review, 2026-11-28

The shortage is computed from spare capacity. The growth path copies the old capacity cells before restoring the original length, with zeroed extension and capacity at least the requested bound. The driver checks 16 boundaries and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `bc838f52d149cce7335044f3db50cb74694ec4b58c3a124a4a4d6596fbe572ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07c1c6048d228460a2039b2c0f621cdd0d4b3e06be613ab53b7535a7ab77b16a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80d75997dc9167dd529aa98d5fde2c5bd4187384fc3e9501c907b518af7c031c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1df2873b9fe85a09427f20940b80eb06100d04012b3c0581e4171f9ccf339a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24d28801be0176450b0ede733aeed18cd87e14165457e907cfc0b75d0729bdce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `945f7c9ba88e5017a0e3bbb6d62cf4d373320fd947da85a907c923706bc70810`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0eb09621bb80215e23f7c25026012673de2bfdde56e647dc1276adbca607570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81728e5b3f5f051f304d2a7c1704e29c7b684919f75dd013592b6fb9e583b2f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84fa63a420c4580d5094d705839a4a09731da3c38524438b9e19eed6bdd26416`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca15c85f8bb162d8e46a2ce95cf2d186695b3aa925cafa6e89826598e0b319be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4014f4b23faf4b1bdb08a91dbe3f09001c25beb34feb717df2b903bb4ec53a44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6f4fb93cc7e22669d05c9d5d00cf6b958c7a656eb6ad9feb5ae576439902dab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba613560d7977a46e36a3a4406526a50e3a0c02f5ef266c714b78b2ecc6aa299`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75106e23dc8d73bb859e55b8ce97155f95d41ab98670c12de91790941d0df5c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a30d4223d8311891a45957e4bb732979926575fdf67aa4a15ce2badef21d0f68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `821c9dc96c95ae2c77be23696ee1a34f43cda0bf1e453f8939b4432afb18a5ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b539b1f7ab62380820258d3780769284ee05e39ea4453df2a39890de8a22e2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c5fb106ebc901695829305832556778d85c42deb6a5c88a1fe2677b64003c30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eac556248a7e0dac02b1af4470fb77ffabb36b4b023c651b971df1b3bca6971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e5660d006557ba6b5417c746a2cb51e7313fb28acf2a1eb3527b168f26456c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `488192619e7e3b6d15ee1a470fdc7ea66acba1ffa22358393f54f5e548459296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c77af0ca56d55a44a5849407bab0cc4bf1957e97990b6f83f2691fb987b2d780`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14ef8598363abacf7e2e821b41b6f09151bd6ab9dd39eb96ef7326fe20a19542`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `858e4427bf4e7b8a921666d85cdb17d4c91b50d34a108405627fb78041a35345`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `877b08a1ff99897becbfaf32da8a67eecac1afd295f8223bc48771e983371a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `417af5516088a0faf194b7a8e6bdebcb690ea9752ebc226c287f6a121b2b346f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a5a4180568ce048bde1a1a9e074466e4283c40451e584ecd5fc6b47a94244ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db8293030c6db1f86083c8f8e4da26d3137b8e96462d0c696649a0bcadd9973c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b426a4073771a56ddb2948867739c1fd8440f2ded6ba11f917bb860926277d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dd042dbe3974075f105a9ecd05dedc543f298b46f96a07dceae5ace5577419c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d64bbede0d05f8360f8d5021ed5b16297e18a59baadbc733e663578474793e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `496682ba8fa04707c4f219958b33533f7f5c84c1fb0a64b3220a3548a6f1dcea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86ea043ff136efb9d698684b3caa89cf4744236eb90f4226805e5df916ade493`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f39793e48ff6398f59e1dfb11136845357901307bfead711cbdec862218ee842`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac6ba1525b005dc08fc6c95134dcee888db7f56bedbacb5a09a219ca242ec3ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00ec64f619b508c52f5debead9867e9a9f3fe263a2070da0947ee6dbd4113090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d76d7057b689426b6cad5e5a9398cfde6f038938b6437b0b7e40f823540f0df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c7d9c3f4434ec284801151751d83950fc97d37b6c8c304d0acaa8dbd8056f35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1ad48f5fb3d4d8e22d71e3ea374ee03a7d53dfacfb925f7bab522885363a9b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a2f73d6211f3a74521d87633617c9b49384233e2e4ba981965bceff430a6771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f330eda70034531d9e5039c9d610017d4f4e385e0c00195754552baebeb7583f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94c337abae63c0bb8af5b681db379313415097e31a72c528c3b4d793aec028f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af2946bf8a2fb692dba2dcfc311a1c1266a4dcdd194dfb6c97a1093f0a3d4f16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `359f8c3b751708195d2bd3cd37095b581f1153b18c8677dd3bb564c3a7439829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47e0df0ed94de47f885123997e12e34c997c3202b307630906ad9252e336be93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8d9a767f79efcb3c6c2a9065dd85984ad314a62c2d3c802f0dae93c96eea0fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6848588c1656fa42a96c92a588b3f95e0dd32f332e47d8e71e3fc3205c944cd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `000ffd435d3ebb54804e0f5ed3e01742a187733e7bc9f346912d23ba7fdf985d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7c6ddf04296b4daeb48140066dfd0ad6c493d96726b08c41763b1c7c6f58e12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `202c760b1db2a61449a5fb087c3ce1963addf66c17883e18d031834b4d680436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11161c27604ddbeda307f1de563bde607353f7de028bf64a7e73625c35aa87e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00c832250eb10a4e104629cab15209fea85151f26cd8303befb7759f0c32616f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9cc9b46c47f4a0642464270002f79e56c8eef9e1cccb2e45ad5a1341c84455b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cee0f2b0e567062e7c6beb5e4dc16e5f154f3d11cc41d7f069b99b278c6b58f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fb25369f132e6fa608416976cf7dff9430c6f2c79ec9afa77f25426fd0e9aba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b464c421da74eafb1c33e9776d4b7fec06e2b737dfea01820f1a6b2ed422389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9442282a51fd3af1411d12bfe3bf0161423dcc6aed4b81f6267bcb25684e123f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `078954a1f7b6a39d5f46e1a79bc99b9f8469deb9db134f4846cb9f2cffe49cf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `503a657772bbd137ce39c064efb7e53829c78d9de452bc141f018b9d59c67f6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d01c893c96d2bcd780e3285f318da820112e59875b13d275af4698bafa69c99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `656dbb57a5af37d12baed1b06562e719b436ae0c59f176c9f2b5d9187f2ceb61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `066f6231dc861666fc84fb6714ed2767a00fdfc4163add6c741f98c2f84f8077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cd6200428cc64aee0f8477d65e858159157adb42dbf5b4d0afc2c1f445d10b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6154fa0d5901c134139b8e84d24ef2f88aa3316df5797cdc4ad061175347e446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `832801cc66c04566e40f810c3732515cc56cb3c949c6f6e71b6c8dc103f5f223`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1b5e074a79f158a9b89e9ad47e65a29625e2e13dc60968ffc311a9a7d33e027`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `605b24ef346ae9df6f9109b0644e3064605784fd65a6941886210fee1de01e9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55046ab196187a6ba58c8e812a7f8a82ee86a5f8d50c13721427ab140c1009d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b84a728eded1ba6a958ab7ae41abf8c1b9e7ab1b9ebfc9303a101b04fcc8a19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0e0b77bd98a1a701ae686f5ac98c4d51105b2b8df81c7b48cb4494eba283b4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7917b890e919b3fe5f04d021150affc4496d6d6eb6c3748183cf6c4cdaecc949`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92209b70725b49afe601e9f81871c49c00c7fb0bd3aa2f857ab1cfe6ea86cad9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `560de256469732f570cd50dcb5bc28a263e2593050e9bed9bb58e47fe6fd0449`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68a9d382425c83a1bd2ea3b58e687f2fc8f64c63ebd9d3807cf9c298d83575c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27658d8bc864110429f0160fec39be8e8b49e434caa8677f4aa2309355cad93d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03c5edcc7ff1496b82e0cb99a741aa0bbdf8ab28cf09731ee5e60d2e1ac2c615`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f918416997aad8714e7b443b6acde550a14fe93e34e4e3194bca471b3a3fad9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a3350d16c3aac2cd61af326589c26bc121e7cff13dcfcbdaff00070ee5cab8c4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a9687aa998de607669a02f39d68b00e7e6977059314bec96fd94e0f50516d98`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b28d69e8c9899f23fb2e5ac4a241a6818248684f7d07f22aa1e6787933c0d19`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee5bbb11529281229f9ccd9cdca31a8a355d20e16def2b0e3dbf15f7cf4e1779`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1d9ab1f059bd75d781ef8d2445fe3d2ca3fdc2cd73e2c62edc470e780e24ed1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa21338b16ae22082558975674ebfe6173a1b4502d8cb73698ed66d489af5f86`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c895eb85223d3b96e1cfd4491beaa04084765102a04330e9a03a1a2db101ec3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d496400faeed0220cc48cd7d0efa211d05366959b52304efbe9f6885c5a1cde`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7452030945fe0b3db542885458fefcab1432de4140cd1a4c9a64839ca90e58f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `654483de6c7293b6e3c3bafa1a82917a02444316b819cd19f8f3a1886a3d9eaf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee8bd107b27ee7783b22a42afcda51aadbf964b951291c307a53e28e81eb5dba`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `761767a74d5d880517d87020e9d67d5962b690a6503b0a51594cfe8a3bba223f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3105c7bca5729a2ddd4d371bfa63b6962a8afceffbf0c7b8e34c862dd8d79ad2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d53ba40b28cc2674f558a1f3ec1f6aa18ca3066edf29f9386af13008c76eb8a9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d216a5a5522f1e3f8cdf84a64ac14edb4c2569745d32bd4605b9b13c1e5cbafd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f7a3a95e98210c9047ad86fb812d8bdbbda2fa09fc79050943989de59ebd02c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `401cecc5ef153a2f54d5ff44bc8d5c18c68cfb9d0d3af91feaaf129fcecf4c62`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b04b78caa8572c3959076f27bbf9f5df5190f0377a7e06ffe2938ebf47d6d479`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecf5ac642e35098f89c1f724a69df81fd4dfbc5ca00989cff5d668eb0057e8ec`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27cada0fcb3522d38be1012454190316ee5c83a8a55ec6d9dbc8fe1e6d539a94`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cf9eae99df62c11f7bbc02097cf8a0db361d14ea7dc605fbe59e6f393b5384b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79aa2298ffa3fcd0b28e10270d2f354f4671d2be0627b335cfe53b0d547e806a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0059237ca089baedb0c177fa5e65181a116d6a87134e7bc7de51a752f51823d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `028179dba2d33c251106cb4f551361efb47bd29a41719893732b5735d570579e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59a01461742f7806dfdb632f96d4d591aa414771491f50280e22523d1ebe6f2f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `883eb91296deeb3c0f46c892ed4c561eba478acd2589c6d58e5fa96edcc30bee`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a457f70c678dc2d4b9115c3d44e9b7943bc416e1333c2ca582efb05a095feef8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `716e9dfb34d05e820e7647e11b232b23c9e205f992099bb2adc3751de6bacf1d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `435921f750cf98dae9c0fa152c93439945768123cd8cd09a19ac2091ff7a2777`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb8827198d6d01514addc28b6d5e38aa0c8851560fdcaf08b5a99d5929507c90`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5b698ccb920e795e59bd22a493e9963942ee54de8a7b041169d4cfb97489864`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60245fbd36b8d5ba763e493fbf103d1bf5ae8e7a30f1ac56a82eb4a5587449ca`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f38f6b37d24d67c1e68d0db18a256e4146a4966ebb4615aacae6174320128a7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23938090f58ad9c959a873f1c289643a4b73604fb94f3967673a4b4b964b05fc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a1d48c7e92080d3f1032a25371eaac18116735fc346b51419b80f0fde99a303`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d71ce82db778a3b5393edaf83f28fa60daa70c9687c97a7ef5fdc6dcf94fc955`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `463e62f964b198aa0187fb8682575235245e308e98915ff8144350163c18307c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8bc1453327672c1f2de51436b7e7a0debe4cf463bca06ba3ad4890eab78f6a8f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82b91115ab0121e1b76c38ef00f30d6bd3895d2aa3492e6cedc1146e9cbbf76f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fdc2cf35d77186ad5db60a619a6a0b0b4858e65d1bdf48244eda2e3556d12546`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45798ba01345b5279258c2f0d14f2014acf4f87847176395132296fb93c643e7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec0a0f40b1876e6631363453c364b280e236fd8c607ab85ff4965b0e24c50988`.

The pinned source rejects negative counts with the string "cannot be negative". It subtracts spare capacity from the requested count and reuses the original view when the result is nonpositive. Otherwise it appends zero cells to the old full-capacity view, which copies visible and hidden cells into new storage, and restores the original length. The Lean theorems characterize the panic, reuse and extension. The model covers successful allocations with nonzero-size elements and representable lengths. Exact allocator rounding and oversize panics are outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L417-L430) · [Lean model](../../../lean/GoLean/Slices/Grow.lean)

Go and Lean agreed on 16 boundaries and 60,000 named integer slice cases with Go 1.27.0 on darwin/arm64. Seeds 17, 2718 and 65537 supplied 20,000 cases each. The Go comparison checks copied hidden cells, zeros through the requested capacity, original and guard storage, and base pointer identity. It also checks the panic payload and the observed nilness. [Differential comparison](../../../difftest/slices/grow/check.go)

Go passed all six independent fixtures. Copying only visible cells lost the two hidden sentinels in the allocation fixture. Allocating despite sufficient spare capacity failed the reuse fixture. Accepting a negative count failed the panic fixture. The public documentation says the result preserves nilness. The pinned implementation returns a nonnil, zero-length slice for a nil input and positive growth, and the control reproduces that discrepancy. [Reviewer control](controls/Grow/main.go)

```sh
make verify TARGET=slices
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/slices/controls/Grow/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
