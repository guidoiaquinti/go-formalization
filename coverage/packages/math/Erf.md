# Independent review of `math.Erf`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Erf.lean) · [Comparison](../../../difftest/math/erf/check.go)

Evidence SHA-256: `e12b71a911b41c45e365bacbff07a4a401c1081d2b5f2bdf85b0878ca3eaab26`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `76070f6edfd1b22b7d31cc8d307a4c1eee309869d4a11fec1a11ec9046715121`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `42bba797ef422e180c54021dc570f90c71ef8e7bca45dafaa09f5c42b2898d26`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f5f0c2c5289ac91717241361fc2ca68440924fcba4abf8e7c8f4a4a555b192c9`.

I independently replayed 90 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The limits and independently measured reference differences in the existing review still apply. Previous digest `15b6e21a6995e17694a7cb64ebaebd5ba7333ed793449306889aeaf5aec4053e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49a2661788dc529cca53a50d77a296381650d7639b8c4d095c67185169401bdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `170ee982093256c1d9b5de9f3e8710206319c0981f7743558329dd37a9eea0b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d4dc211db8935a73b3d9aa395a24ba9c89d5f7282583d0f4a4f93a4cfc86db3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cde7c72ba7f83619deebafb5f1d315e72858277ba68655d3a5d9ce6f4fd07b28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `003c1a5483fa0d87d0744032b44d5550747dc28ddf29822525b3c9f89496bd93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9066273d16de6fda5c65ff4a76897e333cfed2526f704f4cd063810ae1fa4062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf3742ec3eb9760bd741d6cad62eebb8f1962a2447166eb6b31036dc24b2696c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cc49292a2e5334b2cdeb122b7afb8f97d136e78108a0c5b38aa7b1948cc4066`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac69a42fc701cf8845b8848b2e321f721afbefe20f3b3058a456d66be509bc30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6338fb71778cf110e450e005d5c5157cadfb251dfc9ae7c8d1aa78aa1de3820`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `085366c8e6bb25af804a4a9a40dcd5ee446f8c13a2f648dbc6d956eeeff14306`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `790b5292f7113e3aead788590bfa985c0f19123f820a5b977adcd355f0da8516`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `498348c16397c48d296646fbd684f6df5e9e3ba528be563b9b56c14a501e8794`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1057a4d8012f15a35ede14185ee9931b7c7ab14c3993b72cc4ae877f97f578ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b20674e85810ee09344f1395120872803fbec84ca59121ef774a1c2e3694bd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e7759f561ea1792b8ac57c13966bd9331063e02f59982746043a30c81249dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a179ca33740cba785584b60c350b3ebc6e1be4ecd277882a6467fef134ab645a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3678582cad4c67c54a44a2110f9108838cdd03547a9182d188f30b1adebdb38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1feabb830281d5a6da3a2c1892a3f03d41792aa5b535d457348f9f85491bf844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4107332feee91a05beb52aedf6fdf1cf6cfe13637f7582b7a8a5ca9f5774742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `097517327c12331d692725d54e68349bbd8805ef4dd6217baf1588f2b3d198b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `777fa49a7459761ccd499c465f3a86d2448e026a7501a2e198d0df6decafad02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23509ae06b5e5427c77d57f167df64c1bb552b2f70a0b129e3f7f13f195a7a5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `218d5faa33c0d345b919f6c7d696571c0232c65134886107a6c063d6ee837a7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e963dee099ab65c31b18899011e01e61628f31fc2be78ab18e51aa6ed066cb4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc5a49d0b1670327e9b0e6762d31a42e9428ed6dd0af91d5748aa4c12bf6c6ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `683e549524c6c8f6e5acf03bac856e21189b407268b4172a78c5d415a528de56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b11e483188fa01f69e753d5559e5e119ed4365cfc21127fe1fb93ee35538c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `027608b0b6287a8365125d0c5424bb765a8e058e100cea8d08678e2169f7512d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54a089225b93118afff032c1a56c40d1c795f4c58cd1e614bf6984c83229a4ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f24205e5f191cfcf71467661e7ce74079127ed2cb6488b1e25b0d1aa42f06df3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bff62ecea151576eff2af05f78772f890205b0bf6e85fb8f706570617694bc3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a3915407eb973764b3d3256660251baa4ca21eb62e6046d01b6690113755131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fb6b69f60f1dc1b62c008d4c6a9604c35f277860f5468a33134572787c7778b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de156eef9bd3b842d82f1133b5a49b4ce47a56e51666c4dd71ba22afc5074f65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36a1395f0e242dd77ecf499493a1b854352794a66a0a5193f18b7c62b7318ff8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bdf537ff2c7d77de86e13b739c4fdf0599574c2c7b9aa344f2de1d9a2d42ffc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb916c74a59f3a598acc34269f127db526df180137721d0b4944a5d45ca6d316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55ae0f74fc04d34a32672fd30dadbf12589b9a412b062be9c3bece0ecad39dba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e89d39b519c63f6b9bde5ba6c6d256021405972329d4a421c799bdc892d0512`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca4396004da1175a3f23e99d44fb3b8be67929ed8ffbc453c04999fd02d635a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c8f90870b50288a67d37fb8356fb650167c46227bc1331fd829b002372b3554`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dafa981b407e12a287a29880b21aa4827a2c34b8d7f8ff8c399c91a67b5f473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0a7e5295042130f5b231feb6bf8254d7db2168ae9e202c274d644a0f4068ebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccd2fbc44542e75a4a5f6694d5e8ff50835a2ab9f3dd86f56fc02d71e0da20e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa2bdb016bae22f29c24372a68574cece04257d247dba75851ace07b181afde1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `730cfcec0a766b8b98fe43a5f2f704f21faccb969f5bc890ee9606be1c475052`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74105cab545817aa361aaa68996b818a53bae0f3a81351aeef08bfceda8aa7f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `decc38acbdfa7c769a213a2226277ec0e17c063f1a5abf553ec80e110fb950e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1625486288bde7d2c7a76cdfd369a5baddfbfd2d3267b2eedd76af6a889f44e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3b6cf3ce4eb7df5b027b4a151f2865bf8d5712c48eb911364eed31181536c34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d0080d3b1dfba8637fca91f826cde07a027c3e76ab2d6da30da844ecca63b55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b5451c25f2c1a5aa7d4c3135aa671e8dd3753ea739cddd9c9044bad414a5770`.

The shared comparison gained a private erf overlay while retaining its public comparisons. The public comparison matched 90 boundary rows and 60,000 seeded rows, and the independent control passed 306 native and 1530 Lean observations. Previous digest `b8c27cf36cf4666039813249b28ebd2d6de49303f7d2880721901792680a0a43`.

I checked the pinned public wrapper and the generic implementation against the Lean model. The model preserves both signed zeros, classifies NaNs, and saturates with the input sign for magnitude six and above. It reproduces the very-tiny scaling, both central rational ranges, the polynomial switch at 20/7, the truncated-word split of the exponential tail, and the final signed result.

The darwin/arm64 public comparison replayed 90 boundaries and 60,000 sampled words from seeds 17, 2718 and 65537 with exact Go and Lean agreement. The separate 256-bit integrated Gaussian reference found a maximum distance of one binary64 encoding step below saturation.

I independently checked 306 native fixtures and 1,530 Lean profile rows against a 384-bit positive-term series. Three rounded-word probes on each sign checked 30 exact split and contracted results using independently specified rounded addition and FMA. Losing the sign failed 152 native fixtures, dropping tiny scaling failed 18, and saturating at the first tail branch failed ten. The control exercises modeled amd64 compiler and Exp profiles. Native amd64 and s390x remain unverified locally.

```sh
make verify TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/math/erf/review
```

[Model](../../../lean/GoLean/Math/Erf.lean) · [Comparison](../../../difftest/math/erf/check.go) · [Independent control](../../../difftest/math/erf/review/main.go)
