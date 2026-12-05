# Independent review of `strconv.AppendBool`

**Verdict: FAITHFUL**

## Current revalidation

The registered comparison and control passed on Go 1.27.0 darwin/arm64. The replay passed 60,018 profiles and checked exact prefix preservation and appended lowercase bytes. It retains the registered return-value scope.

Evidence SHA-256: `d30288b32b1c7107bf4524b08f359bc5821350501b1b6ae0de0afdebaceb6fe6`

Independent revalidation on Go 1.27.0 darwin/arm64. The comparison passed 60,018 profiles using seeds 17, 2718 and 65537. All eight append controls passed and distinguished four incorrect outcomes.


## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/AppendBool.lean) · [Comparison](../../../difftest/strconv/appendbool/check.go)

Previous evidence digest `89d5b635dbfc0775a5c9201d2280e2999e790860710f81db7d14b42bbb53c276`.

## Independent review, 2026-11-28

The control checks original prefix and exact spelling after append. The internal check also sees spare writes and reuse, including allocation only when the capacity falls short. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `3a8b217e4d06a9b5cda57d236f85316e88f3bf28d17ce6633f2c74d15e0b7400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b84e7b7efacdb81b1e694730169e866281010a6737d8db79094f6e9b7a5026b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02c15f8e468de3d4cb68094eda086f2b9165c7c3759d2108fcf309540e15f3d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2668832bf18de92d10e81ca54093b0ca8c0cdf0a1c50be1c8701948cf013c6c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a95fb46c0f64be718b24ddf37b55da1c5dccb2dbd4eaa0772a2746e62692c3c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcb8171b5ace84a2b7389dea4dea60f4402a4672925094ace657bca886c6670b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ec10673cd05be94c26825783a782083c56da6464030803c5938f56534fb98a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `314e8d5de572323f800c14ba70fc4e615adc9289edad3b7e02be19798895b6ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f9d57b3bd7442015ec44e8a0b25fd494b3d5ca2155b6e773ad7ca84a4a525a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1674adbd4185d060dc7128df3acbdf87833f6b0befe870414835ed6280770d7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff20f5adf7fcabf45518f5a108aa8fb8f00f7f0371cb601eac0113f838d91753`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `849fed28ced3e11ecf275023948bf819df1210835920d7c42b91c66ebb426d87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4df997b6cd6e226d3156fd0c7a69616d375a5651d789bb1c972c3b147cbf7f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `340b5ab54f47423b944b4006ddfcdf592ddd9cbe285045614056b60c5331c962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f99c7c555c0b608960212d0f54876fa886e6472d04677683fb3380dcb288199a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec0cc12c4d7737a1974b1e1e094a6f70ab06fa04c73afa44f230d4e564915f7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `146e9fbf1d73a2ff65d63c2a5b9e627e154097b87d593515488694af67a6f080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `722a60b5a6319f84c90ec95dea37169372ea50762a02a5e6dbd2b0e77ff12518`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `634311561d1a4b16cb883bc70b24638455ec48b09aabe89547c8c5cf2d9ea8ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d91bc97b4ceac66536f4845fd0e909bed550db0c3df73bade9e602e0368b2c94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf7821be104d7d61bf296ab264b57822e321a3024aedbe877eb24832f87f6ca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9176b0e29faf2edb74f7dcdae6bd909fb0efb6987f2d26bd26d8462618a12547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb931ead79e10a7516873843c8b46ff9f647818e9b894f65dbf706365697f656`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9155477eafe33db23d2d7c4ce6924f558354d2d91c9923435fe34675ffaf8bb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a1b1f02d8b4aaa898103a1d2b2cd74c09ffea09988dae9afb930050c0759e48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5551c3e4d73a30619742ae8468287bd6c1bc6d9d9b1f545ec18533cffb3e9e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `608e395a1b5efdd7adb5421cde711ed5c80b6f2c8e9f4702c0037b8dfad465ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8756e57ef63ce3480858f47e2f8b6ea2f6ee90b462622728b5e97662bc8f45c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feb09cae53b6bf3233b00d8e230c0ed63333747531d9dabf7b9c8704fd045f53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d0131d4cb48c251ab3aae41bc8e3cbf9eb41f1a642e9ad2d2e41dd3542efb88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d9e3c239f910cd5e1a81a6b5ad71289c8f6552101d044745d36a30e81ed2d05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80c866dd72f4371ec2af60b1dcb722cfc69693f8632adb840d3df5bdc97d034c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `707371f77fda4b8cb338ea33d255ad9490d7e77576f7ba6bdf8a4d8accb40edb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca08ba783ae88e895c0ff83bff32481b1b7b9321f2cf31be3b9a41dcc3ea58e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `797269e8b41db196bf11741a7e39c11e870f044a2a983a05a0d17c35588e3024`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fd8f8af4e2627086491684025c392fcd21f1a9b2db80408c74f656f3352eadd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9614ec39f0f471f696c129ca3eb445b3e04fe1ca04c9c198ebd0f42140722021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c983e9ca6ca991dd7021b2b71257a24072a2401cf604489bbd4412403fc1ceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fff03e1377ebe5a81a1ac57610f96291d7de9264cf6eb9203ca1d34a3e722ff1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `712b86ff40a83d6dcd852995758a6c970e3494e424ae475d25e1436d7651b210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da8485352841a52413546a7e732769e1e638674fe94230cc914971e71f3589cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57f8bed77c52649bb5669c906cbf2cb6b19f7705809fd87e8eef0684aa6a0908`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc2940889a2f7c607e360f5a0bbf27301ebc61fa92998d2278292e64991184ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `828b0796c7ca31c7279c821195e17e32d65eaf613c695e69a592e27ead3e7ce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55c067cf7c728d459ea4ff364f4b338a2e1aa0e0f35b79de3a3de5e19c469e4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca3a9181169fe777583fb836cde4bc0cbe7086aa8b7cef5ee8efc9243d8e90f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a028efa0a19b84f4f8b8673c2b74c432794155e8194cc06bdee5f8108f53e473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `583c9ae03097bf8d33d624246ee5b1e82d6a7fa32e976b6373ce2010d6a20ea3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8160bb7f20750c313403a0f9fc9859630604c2c36d2d4291cbda61cc8e56308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebeb8865afe2b14aded093f172c1d79e4a8909133027fb81939f1866d305f032`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7749ec4880d40aed68574a34cfd868b14ca7fec864098940d616c4841e8e45aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2aafad31e3b7094240f84aed1430f23dc34cb2577278b82e111c671fe282fe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7999608e5cdabbaf2c4692e3944656de51302ca56b45196c0bee63741da46d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8857849437dda087c701bca7378e35966af2a79754580b04c077a3405cfba09c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54ad1449f4f3c0906ec215c590f5c583f8b303dbbffd4e6304d196d3a47a6428`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4407ff89830554d88458dfcf1ac7515715e5602156322aa55c569c07271533d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d722dc66635bc950c649a6c4c5bc6eab198ab87b2f6128ccbac3cb0bac09e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ed1e97f83294e578e292abba596ad6161e2afd258d5f7340ec2328f76efa88f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d6841878485a9407732f972c7d0b5b61d3bffe761090b21b18b6a37583450f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc39f9d19e748c58d58d96f0e85128f8a8000ccebdbae55f1062edeffcfb2e5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f02f11a9dfc947008112069ff8d2a02a99dd9468673311a3bb95cc12f8a44c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d28083d80021de04198dac2fa9836418ea041804d10ffbf5fbc25ceba13ed886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1976f51c7ad33d078a7354c772b0c106738c674aedf8f85bc86f45a26536620c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fe42e6d1c76acc6d1e21982a9db880981c3c2632703fb81f2ee85ad272c00ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1411520c5834da3fe215cf3c4b047687d02319e8bf543c4e2fe07943365bb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49516c788c34fd96f6c57203cb9db27485b3008c8b9e5eb3d5cebb08b8b0839b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19bab970469bafaa8eb140f60e7669aa974d73b2a70dd6586246e619daf55c15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2842be2cba8af50ae28b8b2474ccb8841b6e393ab992e6a0f7fd70cc3a7f7a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e06564b10badfa18c55c05a55e71a0787674e55be6cc945d261d7c30c401cf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c204266295c738dfcf79fb1f7b574e43a3a6e258bf716829f1c5d35ff1d0a873`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0baf283701dc2a1097241d13220c0b0e3447177be50ea82d4efe9a8934957846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7725fccf5352c8aef5787872d33423e0a65f55dbbaa13a91ee024b1c1d266cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b568e6043ad53fd9857f3ea06c91449a3ae85a5660a3a7e6140ab2621072dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c8428c068f2c004481941f5c16999e72568adfb02b16049b56a8ec56a8bd8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5deddb95d7e74c811bc83a50e34c02df561424f2cf2496f1c77c2116ed312c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9b37d0f9202170bded72fb586e91e53a5518abe3519ee3758f1535ff744edca`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3203935f3b3943ced7edab173d76a95ce8c2e7da560349b9be236bcb9646dc9`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8071da2c431a75edb81df27e43cac5fc82f5b9739c8f0f1c4012bc5d855d5975`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc2da765c7ebf051148c53875f1451d683ad91cbe4deb97ec54ce1983aba86ca`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f55d823bb434ffd8b13636ef9fc6e2d5a0bf1358681e4fa59d888cf08287fad`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `256f3d68637172085585071c2bb11c72369f96f78e1fa97570a70951d706bbe3`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `caa80497d3c7c8bd5fd8df0f84cf94a6d35121c86553c525e67b54c1967199d2`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4235b3acd8238346bfe257dcc2d20cc2de35456b2717bf0d0d212dbf982d9876`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03e74dd277b232a1cce9863195444f12e1eed965afb359b277be16c83bd50b45`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7465fa029f3378077091f2571fdea58d51581d0f93fbdcdf7df45b213497b842`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebb729bc90436159c86483af335d43fff9139c6d192e246a88e4fda8c9008884`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd5be69005cd06f51bf79cfbf69379344ae83922005eb105bae609b061544216`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `535bbe68af3677a138ac68c54a40a8d2650ace93f24fadfd69fdc7b24a34da98`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a583920c32959b088d6cb77780fdee5cbf74006faafd026cc7bd0942cbbf4ee0`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57789b2b297997e8c9f250df391b19cba52f56ace3fc312419ee3cca6f0d84ba`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a827dc2d274aa7d9bf3ad126cc8ee4eeeb1aa9d9a8d2ba100ee6bb7ddd652fd1`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32cec1199e9a4c568b631bcb196c653419960ec0f533a6c6ede8fc16af230173`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92d9121080ba6daeb369c373d4227faf31156627c4d9872b4468c441cb2d904c`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9dc89714535b368f6ee8d4e89598a0408e0a34f2a182d6831201f4469f66b5a`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19c1eb28114c5e2c1b2dfedff46e07a897f8c41c827847c69816949c63b86a14`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d891ee9614729eb6432cf86459fef5c07d6a1e0a033372272bca7a46d659361`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75fd1ea42628e34aeac80ea228609029dc70c675488156cf79ec1565c08c175b`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b76c24ee89f174b661dd776d3b4db1bf37b1239fbe5ea65c7fb3b2dc13ce8390`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a00e2e7c4688a3e0bf6d64a65bdaf72048817d583b24cc9e44b48a8a8a47e9fd`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7eb7c21994505622b919b366da3196284c66f58fc580b1a2bfb12b5fbc13291`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `189c21b25299138937bfe83abc018617cc4d9f3555474d182f875a259e2067cb`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3bc6fdb406cde58ab501ffb1a2df14a9ee787a219087ee029cfae9d2b4e678a4`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62b1a23177d13d243cfeeadc44b89249c0bcf4f082535459639e91576d52079a`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee9842b9c5b081ac90b484d0e03fb23df49415e525797b85e53e6022761f580e`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `914bcabb6bbb3ac377be6834fd9fee7aaf42267406dacfb0d72742118c2bedf6`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16101f96da8724b8b88a3eb7e4982c4eaecd09093e4f6e76ac93773af7634308`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e55da6702c52d888ee5990a7badaab1fe11435d396394d66a59ffd73576b133`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `04464948678e2c5089b742330b382c1d53edb5fb913b8260302873275f6cb6e0`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f89382c829c21ba3677c24ed74b5f652d42a80ce4727c14fdf19851cf895349`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `129283b47c0da4038bf16b709f8592824a5d6f930ba402375b59d79b0edeecf5`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b3fbdfc2b855d96f7c7f7fcca645b4884927f41443a5a5d15dbf3856c42319b`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64d6a043f2fda08eb740fdb3ab42b96fec5d3b9e4e60bc9e4435f1c324c8ab82`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf549eafbc2563c0c47efaf8b28ddaab9a6a145fee2ae9a32a2dd548d5a0b39e`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce38e6cd3cef3f7584d6e1234feee51a8f127bf707daadf4fb0c861a67ca687d`.

Go appends the literal lowercase spelling to the destination slice and returns the resulting view. The Lean theorem proves concatenation with the exact FormatBool output on arbitrary existing bytes. This also gives the exact length increase, four for true and five for false. Capacity, allocation, and backing-array identity are outside the claim. [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L32-L36) · [Internal implementation](https://github.com/golang/go/blob/go1.27.0/src/internal/strconv/atob.go#L28-L35)

Go and Lean agreed on 18 boundary cases including nil, non-nil empty, and populated destinations with both insufficient and sufficient spare capacity. They also agreed on 60,000 samples using seeds 17, 2718, and 65537. Verified on Go 1.27.0, darwin/arm64. Run `go run difftest/strconv/appendbool/check.go` from the repository root after building the registered Lean driver.

The review control passed eight fixtures spanning both Boolean inputs and four destination shapes. Discarding the original destination failed the four cases with nonempty input. Run `go run coverage/packages/strconv/controls/BoolConversions/main.go`. [Reviewer control](controls/BoolConversions/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
