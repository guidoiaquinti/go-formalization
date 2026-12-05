# Independent review of `slices.Backward`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Backward.lean) · [Comparison](../../../difftest/slices/backward/check.go)

Evidence SHA-256: `4014ed921bd3e6c1d0f965641d87d64ed6fff06d05a483fa498f31b21f5c939a`

## Independent review, 2026-11-28

The source reads cells at successively smaller indices. Callback edits can change later reads in this traversal. Controls check live backing, stop and panic propagation. Eleven boundaries and 60,000 samples passed. Forward, snapshot, ignore-stop and swallow-panic variants failed three, two, one and two fixtures. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `21cc7973d94e8002e98628390d41ce68cde70b932a427c20e411a66f56242e67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0840dd20f63ca6e6644d22c8319e3ff49bb022d686dfcb7ac73ff983e7a0c9b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6021e93be499400a193403d767913f57945278c59c52e1db78a445da5a31b94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8ed712f35d28e4fc268d3e972f3ee7ed8e92f1e734830cbc1815b407cd6bdf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e31249b94b2f0d6b82809054d0cc2f6bb1d5ae6413b8d2c565e881a660f01619`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdbe0c8881fb75e91dd396bb0acaa221f5eb5d6ee14b0c2712d5525ef5cebc81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcc0c014f1f7a4be0801d899c9e7225387c6a0b599bbf8a930b7f56b29a05104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f8fbb4520df6c4a2b069dca170199d3dc5c7a2f61b625189d05032154cbd96c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c56efcf7803783abde669ec19334749315f74a02f10a94c844ef6a5f4e2a2eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d85a6a9b39d97865ae3dacb3a4719d11933ceb99489d973065b0f88cd9d83c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `528d15f2e2b97b4164f4707e4180783051163f69567408f3cea96576b30462c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3224e38e790cd5c768c4adea33055567e86658667500940ebef6d6a1446da8a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5165399ce1f8f2eacc667cae4942658fb761aa37223429ad6d425cc3e787cc54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92c17333889f7ebe1686799495fb6a0836cbd31d3c3364e6e9f24e2df4d2837b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f6673138e42ab1cf18e7b1d62a4855bc01f7afe0f475de828d2b6908e0ca0ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f7321e3993f0f95f703dacbbc6b4fb13a29ebaa8e0d9de4cc15c150947e22e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52caee6cf8c4a6e818a3abc0932e430ba312b2ef45c9a72f13cd0b9fd2fc787c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dde2cecdd9b1ad8e9851c2c69f3186e58e94e9303d11b6802754c308d9057756`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696619c81bfc3737a7cfa33900a15acf4c81e7a6f15e28bfa9193672b96e6cb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca06743d11939c99cad8bd90038abc9d8c68b9796ab4b3bcd73c05a2bd2c30ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87a13d7c2bf9a6428ec2b6d38e61c10d76e5617348173febc217bcc8fc0db82b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9decde4ccfc08aff29073ec87c20393c037fc6694797f6c1dfae6143d9cfbead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59056569038c4a01f58885e41c01be63de889ca004bf12b725cac1a3fd8ee33e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a296992d85f0dc751763947023f3b92bf614b91397dc704a1d853e5aea5892ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbf124830e9391919e907bc0ccb64e12eb4adcbbb62fd2697ba7c25bf15c4525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2103cefd09b6636feb81771da575a09cbe0faeb879cebdbafb70fd3f11d130b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17b126d2b7370417f480bb24bf9bda513107cffcc6fed7ccc77e9c6b75249bd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11aa11cf08412f28aa5bb29699711d80e0b5d1510e01376d8fe3a48c35ec35c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0de341303efe6efa6115885662dafd5adabd8eec460cd59e9aa97d9d2410b629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1b0786836ed62a344e4274edabf13708259f9e338c73a2ef87a3964a85d6d54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2db0f35191ac8f1e806e5b770a35d5d8489a293efb08cca9928924adbdd2340f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82601b5b51e60657856c37493cc4ec315f1e69740e73b78bffed847a0000d18d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae2b6634376519d0ccaf74482930313f60daf5607e4ccf04f76a377077ea9bb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `235d3f5d57dd8a28052501a1117dfc84e3a5e7a1cd49fc9eb89db70385e87f2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3227b6a5be3b7e93d27e42f6495f214816bf0bfcd6949aab9a186154b75aec9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed79ea91902c76ade907be9d314374ead0510cfbc980ac49133fb2d8a8337f8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f8aae4d85ff47348296236b38e0826f463099f2a2c0ea05da21dfe10f983e6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a893fca43684750d78daf75fbd6d155e60280fff2a921c5ec1c29f691619382a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `386211f38a4616ac629ccdbe9ca953b342d2d38ac27f90f6dd60ee96b35d765e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `576b995eb7971e42dba3652146c685877023d1c8dab9b18c328685900cdb0f98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48ac129460de0d66c2edf47f7af0187f074977124e75cd05f57f7f527c1d5349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e80056a0a59738911ce6d41f467d341ebcea5cf12f822dfcda7db91171ee382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47c383371157c8ac8813556bcc3ef44f8989a56c73bdd5c69f253807c924ca96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a894bf009bae94a793995a6a614581e2c15b934abdd7287e02735df550f0e13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65e876aaec074f03845cb73c60121552f471c5cb2dff0e45898fbfbb7c76720a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32e9e1e0690008a382a97f58bdae2ba59d41bc2596292e0d5faf6a678e06cedd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee1870d2ccaed6eafcac34359ed24212f664d9c5ae7821b0b06222555a7626b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0fae224757dace6a028ac8984a932981e62e56c912c94f53a91f250ddd90ad1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc8835e1e7b8cb6ca7b68384f0b4cd10d14461844c3da8f748fac450c7b4a7d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e3fa5a24c33dd785e7c73c0c3fb609fa8defefd7c534a3636be53133cc485f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9977f0fb5f6c387855a593d8755240e1298de65e7cf4778233e0e487a1c09b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e432c7617b8eebb3c26c25fb323a2b34d9884919e5d461f72e90cc5803cb63a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `059eaa92b53f8352003287fb1f0b8a8ff91b690ea15a87c60e4b156c914f5d1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7011189a7239d7565d2f8c7668e69e139c6c0da05df1354578bf19cb570fcd1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `843c84d3875d5456fb538ef4109070cadadf52fa9ac510451ea676352e36f998`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e34bcde70c6154904484c30ff123c792d70a08729148cd3067c1685d7f10d3d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfad0ebc19968ef1212ff565321d4675ae6230bea969c6876307e13552b8738e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0b0444198d510f3dff019e134e479d27d73de52261d3f4ba795de766cc369bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `837abe9251895a9718ddc4e212c3045af9b105aa63cf2925b23a7493d82384b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9231701d27c00017c908db13a97e126b33cf39e21cf0fca19ed8a1a8ce90c160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `761bba12c4a1f531f2610d68207cdf7f3f5e2ddc3b33f9b14d0e4c939a2118bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dc3a8906b6ac8abb2d31934ee3ff64d76cb622f3c662af666a28706ec3ffcf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b73859cfdf1805894aadca50234b13c76fc70555599f47c1451c09ef5ca14155`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cd676c56b7e8129ade80a8b2a8f418da95a10ed7ed6c3c34a9c30cad912272b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28757b4392a6bcd7bca8a6d0505d05a1d1423de8ecffbfe903e0d6bc08515c38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe966b38c1bc1bacb7d869cbdb77a4015b4274770bd303ae8b8b8c1e852c5916`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f96df04ea04352a79845c694094380cdcac331a3f6414da3bc4352955563f250`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fda3ec56b79666936c582582109c20a97a0159087ac2c6f1552c421010a90497`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14a836820c6c18f94b8cc0cfee90788e560c71e129d89b7e9cb82d34f94c6d99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `141563617ff624f99f46c8ebd7dbfa0e390739fb6dafceec79bf960f6e6ea6af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0b7254941175c7fecbb9c1dbb5599484a43df19e7b73b96b00be4f4ffb5196a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `460ab4c750068701b8ec45364c166b4277fffda99340550be509861fe8c94aa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0624576cb1af5d5b0282a7464af5fd42cfb67862105f62a7ade5bcf202002fff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88725a0537f3e42278c60eba7cf66beee3c9bd70e57e255da1c405707aa44b36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec9a5b8b177c2dc8ce75d2d78a251381f1dabe4da5e609646ea9a97e7b6b5be7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2815dd2de81e6daca6d362a3a041d8817f0ae534d3ac0c1b626d45f6ba308c97`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a20e82bfdfe455915a0e14c17d64f431fb41cf0d987bee2771d61e594196371`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35905264a55ddfa75ce8edca2926a0b5a77e0600ae24c1a9728701109622dc98`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f746f6d9421759404500df02550bf126c0aea7a478c39b9cb54569b8d30ca69`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96a3b8cbf7b590df17f4750a33418479f3a6b7d8f427964b5865de7ec8b0a40d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa5ac1313dfd77d3dca1985ba36c7a0e1ba5261ad61cb0c91166a2f312690efb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1330d8349ea64aebbe61b8df90e9650e79100eb653543323bb75a87d5be1f944`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd9380a4fc8ce0fe845af916a878e276b25e4d29dcb9e1dbd0b7527ff9454272`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `afa154f2b2bb3c0f9c2cf4fa5d774a52f12127998e8f929880dba270e41f4ea7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c67252f565adb8e292f2ffb85dae3913c4c928ac9729160e2b84c384e146ea07`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9450f20d40d37e46b236bf7f52ae4f22375243db58d5b37d93fd955601a9ad56`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d488733e41bf7f7c29c6b4f7dee69ec32283c3784f5857618163b637a071c0f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c790e503226a0402c96ad4ead0c6d2e40eeeb565346810782c5ba4fe832fd05a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e347a8187e05031a2257f6be51290680b9ea787274348333d25e28670e57a4e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9896e9e0d2a2581ff546b08b7a430afc8106eb5a103f03891e49046202cd337`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6238183d7c5be10e42711d54323a4bd593dfd9bf7b74ebe0adba2963b0972df`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9ed8ccf95133a1b8c35a3f4e71190469722122da39640c846e9ff5f8c3be667`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39b540c1c33aa822712cf59a12ff735c05084bed473a8ad20379133b57985d02`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ccb9181ef1be3a285fa7029b11d7086d68bd0f0d0f74439d7a0d446454528f5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39bc01c9d32f54cb01b6e0bcfbced6ae2215a8bcbd4b122fa069aa4e3d30acbb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c796bb3d9ee1f166e41f44afaba9d46c8270e0d9a083c1b8786593dc9bd3f8c5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2941d34f154b96bb5169d6589bb12932ac7cb081ff8780fe12be65e846560889`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ae3b0f97986cf2da87e3e0186ba637e4edcdd442256e65852a7b27b21c757f0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23be52e7a8e6c440e567dde98155d5f2f086edba456995e22a7c513f9c5609cc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8170974fcbcc608a25919bfc69ea67c42fa43fd52553ef9fa54d17e10605c128`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0717888a673adf4e824d5b0c1d1d2befe7d387a0ce57eb96860fb0c00eac4e7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08176873184c7a5504918fd0b0e8ad6e83b82a633ec4bc10c92ecfe3d80bb3f3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b1eebbbf676fe59ff0e4b41ff991f0aa1ea7278d6f021c6476d7c629f1062ed`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f26e5226dd32003551dfbe72a4e5e5af3a60bea6d153539b43d185ff2b5848dd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef4b4ea2e6832077a28d5fe056a835f477a490c416bb6e33f9cda557cd84b2ea`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3850783e7dcd4fffad5dd45e725e8b4ab334d7384e3be6af12613bf233625b8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5537078dd33c2ce59be4333c8005c3a8873b9aa308b8acbd2723603affc2ef23`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c78593f2e2809e106f911723a61011295296a19ad1178e193c28cd524da98e4f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb30e0c86cb6fa01aa72a4fe7a9a90498b403e8bdbe432c1a828a3be6cc10120`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00babca436183c6aaf2f67847b3ce608fe76b21018b2fd2a58045e447e61c1e9`.

Go captures the slice header, starts at length minus one, and reads each element before yielding it in descending index order. It stops on false and propagates a callback panic with prior state changes observable. The model runs the shared stateful iterator on reversed indices. Its theorems cover full traversal with a continuing callback that leaves state unchanged, nil callback behavior, and the first callback returning false or panicking. Later stops and writes to unread elements are exercised by comparison. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/slices/iter.go#L24-L34) · [Lean model](../../../../lean/GoLean/Slices/Backward.lean)

On Go 1.27.0 darwin/arm64, the named int slice comparison passed 11 boundaries and 60,000 samples with seeds 17, 2718, and 65537. It checks the yield trace, final backing cells, and callback outcomes. Concurrent mutation and runtime panic text are outside scope. [Differential comparison](../../../../difftest/slices/backward/check.go)

Go passed five independent fixtures. Traversing forward failed three, snapshotting contents failed two, ignoring false failed one, and swallowing panics failed two. [Reviewer control](controls/Backward/main.go)

```sh
make verify TARGET=slices
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/slices/controls/Backward/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
