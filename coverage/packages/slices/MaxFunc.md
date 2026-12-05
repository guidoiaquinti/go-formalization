# Independent review of `slices.MaxFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/MaxFunc.lean) · [Comparison](../../../difftest/slices/max-func/check.go)

Evidence SHA-256: `f59dd8eb5be8cd2bd6e7f659db5efa30c347e0b670fe44a52cf1d69c0df061a9`

## Independent review, 2026-11-28

The positive-result branch makes the first maximum survive ties, matching the pure integer-key specification. The labeled fixture rejects updating on equal keys. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `e4bb431bb0d1a737f9051d114b753883637c1177e72fd5ff651474a7a6085ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9745df611ec1870212357a479e118d516c8c41e522778b37ccc0dc24f917fd1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62828b5346535c74f9794e35c4c8b98c1e327e9d8d22f5d16385b300dd0f825d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `550279160b264ea0d710d972c4f29caa4268f1627f93209c974b2f07aad24a84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f156cd1512e4291c44ac47a8e04acf2696f042396b43def445e20d9917458a18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21c81007cbb3830cd03d26c070148ef4d00057812f907596d8d8f1d541707597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3644373dafb34a48d5d572e9740d0b9eb5fdde474e104fc217032014223d0f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `546f330531b84157ef07c9bd6f40491aae9015e0648dd26fa4bd7e1a5e5b1ed4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36cf24a34d30f63c0e9e935f0b072c3b82ac38773b9a6de4ec0a23741f74fc3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7557ec640ab50e0dfd683732342a8ddd3c23434841f1e5c75076fd947a125b34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc5b99da6f2a04ea656879c21c6109f71b68472c4932c59f13a87f373c45eb16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5344002ab271f88a145a1566df25367e0f7466bb0a13b93fed7a445f768a0ef4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `514e04198ed7e91dd745f5efa0e96e8d4c356bacd63cee2bbc0cadb42af8afea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac3ebf7bef9437982936b0ba63aa144ad9f45fd95709404ed1fce2bf235895e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6185d77834338dc0e84586e13478150a946d4705581e7b89f26a548bbe59da4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `484dcc5197b7ab38de06f04f40bc9278e85df2cf76c5918278472cb42d98f507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b86912fa11583b0a3942d4ff1a24dd2caa882e570ec0f34610be6c59e2a47177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03763f96fedcdf937e652b5cbddaa15314b7c1e5fad4edc585baeb200e98dd2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03853e9aba5aa123396ea2ddfa5fe83a2fc552902cabce88048cbb1e7e3dfd79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52178f2370677af9b696961205a5962b06f0cf39c16fa21a3e9770ff784166bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61f7bb6030e48ce7bb82e9e57bfb372571d8478c8a171adce514b11ce1bcc6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adc013649d293dbf056bd8756a4026d068cb82564db592902768d57d6fd71681`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52c648e1af5ae5f915acb915a94d6f8e5ebe45419a0d31004aa1ddb2071e6b74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27973a3ca83cde96c9835831e9065298434a1d69a6d7a8d4b94e011c125a7533`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b9c3f7cadc648e61bb4173b311250e9c9e77301489a4b15ba1897cc66fb918b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `581ee5a005c2f1ce3e7d82b64fee9aeb3d9c5ad1c98ee52ff1f79c1a7d1e3873`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b19f1a1ef1d253a66e3de3d2b60e0767ab1242901d17cf78b04cd79e156e7fcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fccb9c7ef1683706a7e837834f9e2ac7b15eee71a7e0fafcd7a1ba9957d9f8cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b696a27f9fc9b9f63add3605196c126d3b20c9b33f31fa5ae8c77663016f9bdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `febe0875b3eac52d9570756c92b73bce511661beaaf1e34033cc638a3d3885e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d0b7f70f31caa73116d1890d13e72e7a11dd5e64227f51766dd66e9160dce46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5416d75ac6a5ade6f94887102c5b2aa639d8175f4782ad8fec07f9e200a995c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1fdf01b903150c2d0f66e5631f19c508a84b95780634034bd6b2e3a95c6dd92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f2d993b4c2656bcf8e5b9547406a8ce14534cdb324222317b3ffe7b6d711df4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `482c73bf48532b5b1fa260461346f80621dcd99a24cb51072f85140d37ade449`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b3ec00bc10e6a8b3f6cbef3a62155e64779db5e2a2187f1ea789edd1c48b88d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9e00adb60a1456371d82ad75113ffb06f0e1b14a290f32cf6376c03fe96c641`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63cb282dd23b667aed6c5a586f2d888731d091d3d34481f15fcda7ea3b41a063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `780d226d41b91567ac438c1e31522c71b0c25c3c27655d3de76ed8de38cbeafa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2bc44517fc683df19cd475574624db5a699155938912392ddaabc7f4acd29be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e198a149e784b6d665e70cf3f09778d368264ca020a508b9fc29be53c2bac84a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e197f9d5b0ecb61de62095e95b1e40a5333bd244c081ed7ed33a9726e27c842`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dfc82a6291635c6a6f0b666f318fd65b7cef5b839a82d8584fd10c8c44fe08d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `236fcdc0307da20a03b32654f105f9baee266851f65e9d6fc29b5ff1f82ac70c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e552c15ebc94d8859bf6db012cd0584e67f6838be342f479f6a2159830a1a47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `242125e28903bc8d7af42a3c54224de841648088ce7e681a8cefa989bfd5da84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `366754a21ebbd4e0b273c21ab5da62ec876124cc34934ffcb92afcb2aa853be3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6ab06105a19188883b73db9cb9f73a6dba17b94426d02c5ed7d18d45616590d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2461515b59b8dd4d3b040c2514375625259f584ac9c4899654e7b96c1068bb11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7142462005ad9f766ab41a1b6af92b81eced2d1098a8f5c907c20a39e3296d79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41dfada3d663af853113c0c57b0b6350e3c447742cdc6e9ed418cb914a46169f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e19e735c2e845d6b6db40acf6f514df78fe2d3831d31af19442c8b90ce09ada4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0944d3f9ce21ad37a740aee27ff059054af8414aeaae921af18d67076039828f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `969bc5b2e95732091192165a26626539950e02dab9c99296e4218b02a8a658e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `618684a25c7ac609b57280471600b2eca7a009ec433ead2854ed5cc2898390e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b1c7600e6483d5386a457a039b79de4786a130d1e0c4ce7cc830fec52eb808`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c49f7c2811cee2ec15633f28e6cd6f4ef2cfccc8c59e99a026808b8f51d466c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41d8bcb941065a4c1bfa7b37cd3f3aeea4e38ab236731bf44013f6c29da063ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721670f81e759c255657c9c6ce16d725449c501c1897d9a086f4798eaa7f2417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5c0bcbdbe7b3b69abbebb7d9c7a27b62f7cf5ad9edff99ea32dfd06e301bae4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcfc37cd3ca365cd2673536f58a83f3260f671ac2c5776c89f9654ed9b63bc46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b858cd80d74ab8ebf013b10e2b5af11175b0cd8fa46b1506e54df7f167c026b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b375a17c41ff05a244d1852f819aadf72c77da95b6b0689c110a1b33f61fa5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cb8b91bb270e6c9d194e92c1755d6d08f4b1b8ce96c51133a6078de85f14cfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2292412592687aedaeaf173a23a63638750a98c4a52e74374b55236f83992d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2738321f4927c74700e96461f0bf41478704d5936d1943ac675fc9cbe519a63b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e6e1ef53d5e9f06a8f8f6dfde8a3d0c835ffced35b7e4da3b75c1058f411877`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b5c99fb73474de1ddbad50ff8ba32f8b43d0e29c377c19f2da3c5f990552972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69376a9979c9ff740c133d087d881b9bbf7bf502d99adb75f9a83d1aacb070b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b41a26b6abee2005577487dda06a42ead83ffbe2f8ddb3855a4fdcddd67bf622`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a263ab7db6293f259a09757a3c1ce4b38fd2faf3cc0a07e50ed4971101b16a52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5fd75ef237a92a6de517f65c797a1df9a066ce74ca5fd9136674eedb6088906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc22f258a7d20bb50f50425d4c834603f62836deb3dadd81a33f44fe3be5bce4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5852f73a927432dd9e9d84d64e2063f3521fed4eea02678f2ae8209a04d6b45e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e63033e50245de967bea662a13813066ff866004b5381396216f3c723f72c8db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74a1d4d091f6932ffd1179fd4e45dd34635e3bdf5b28827f3bb3dff6ed3c9a4f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d74016e81e02eb158eedec1bf28aabfae681b45babdfe220b406cc6a3f482ff`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a82bd54bc35da53edd23235933ae084b4351cb61900db1073ab6d762bd0959a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cdc57f02936e6abce3c42c960df4bea9eb921aa80a37f9a2409d4b0ba600bb3f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12933f85fd237c0273cb50da67b7922c49754b0edacf82b67fd9f9484e6b2893`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a028eb762f74aa74de3b771eaac7621cefe9c359da0844ea9378317481bd485`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c7fd0aa92e4b6f4e166c137f78fba3f94a7d2bdb38d1ffd175ac2e80e235135`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9127f93fb8a5b77d51c9087daf2f33fca41a4e075f11627099ceec35d8abf4d6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c353d4044f9e51082178aa80e1c606e769e7a37fed32fde50cfe06dcda01656d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25ed445c06e5cfc246bf5b498a34acee3b707d2e5bf77e167dcaf17616e8f1b2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f25fb4cfdeaa39fa82fba2f4dfc5c75c365cca36c38fd3438e16a0269f13505b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ae6f34ca14dd5bff170a9bb3ecf833c54b849336ed9dcd07cf340a80df144a0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c2bdf84f79f10a992300639d2637cea5f5b50afdde3915bf3b130209a42cff3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02144c110fc1cf800caab18c6580a3dabf86bef0c3233c5f73999ab49b8ebcad`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c857e7baf45525305527f3532276c1f0e5f6811bbaca10042cb92cbc90f640c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0de22de7b5bae06828e6fe816fd044c2c0a29cae44f2d2dbd23a21b5e00c47f8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b4c5cfec99c4571bcd252e930d1638be53a84052e0d8ee5350039748329ce6a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a880ccd027f772f3f15e9e2a260413a296fbcb46d9185d85bcaa4cc9f9e952a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b2beb1dbd1fe162a6b6864ecd12e5ab85a2181c7b2c80b291e928f1c053676e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2e113d3a728026d8bf2d2e4584bbd79aa69ee588f02a785bd3d7fd3080605b2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0210a0e305426416e0065cc8559f3e80b78eba7efbcac19cc27683d10f7b7954`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c69df7c23d72c04155415e9041f4ed4a08783869335e0953e9b253fda48114f1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `807d478dc89848cf625607187f2a371d9d5a210bad5ea19a419df03c02c6d63f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b612bd4c451ed8b7b99bd9f8e02d205157b10b6202bda69de20cb9d3f0422378`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2beffd59fb5e72897f45f9f5d0f8f2a3ccc8e3d29f45b69b360c4b4111249d86`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8bf8bb0fe2ad90074bc343539a1f74066c14c2868d26993818febc81fb60a73d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a3a03fdd6e7a5b80fcbbb656814099822ba242d8c7dcbde5bbb5212edd1564f5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d923dca4de1d149d61227a4edff4a5a72b95dde54764fe233a5883e5ec7342be`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ad2cd2b10aca04cf572d178d250f6b5871ec2c8af83f20f6a14dee9ec521148`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37a578915a0aa29bcf47b59d16961045028669fc2fa023633801a3f3ddea6cf3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89d26b23d3442714dea914c85ce92fd3cca35bdded5f74a91eeffc0fc33ec03e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53675c4ff85bfa6eb6bd77b249b38bbcd43b067256a2987fb32e03c56779c313`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77dc9e14ef2600db075d9f5de16596f62b1119868a9ff5034befa5436701b10f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cace2f04c5e202d6056f3dc6b2f551681c09a3990a8b9e6ada90a6fcb926e872`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8fd1f7c1919828e39cee118e3827fb67ffd1c67d0c799ee70e2cdc310d87544d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0809a50e085c2b3966bb4275f3817942701207aa3a055cbb8f68dddc331090f9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f76a85c50f7fa8ef1ce9e22d056d8377a53909bb0700c5dd6064cbf483aacc3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c074c457f0e09a24b46314797397650914ce845843b8fe7cdadeca47d4698c0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87ced485a629405119657578490fb32d02ad686357bc6a54e1e5cc4681f46fb0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d5bd61538b5cc63fe1257f12902e1d2220041b872e480f150c3591336451c114`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5aa63c04e153de2a6d7042167775151d5a46ac8d781dc3875ea5cf5f13853eee`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d70d52e1939783aff457e4ca2e1d724df1799e0d118c5e6a4bde80de279121b4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `608995201790aa160bf8a9823afb5b1c6b7b3b52dbcde52d386cc94578592f5c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23f6b655240d239a9551e26a8de0d274963a2ed0909c31eee5b6e4042b43e9f5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `496eac915d6c0f0b1b8d82c42bbafa68a56c2fb9a648006988a80b7284b8eaff`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5143a1f3fcb95cca02ce1def12b82a1c3b91ab42b6e3caa5a71af107fecfe593`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cfeb3a84055161c57b47fc7c06bf64befd77eaf703edf711a0dc50d2c172ead2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f052c3020ef0c3076059cbf4ee9e8c047b846e31c76861124fb24b4e0d8fd750`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a148cb29c0d075fac6264ba58b50edd4a39136c1f3db013a95d21416c915a134`.

I checked Go 1.27.0's implementation in `src/slices/sort.go`. It compares each next element with the current best and replaces the best only for a strictly positive result. The Lean theorem assumes that the relevant sign agrees with strict integer-key ordering. It proves the maximum key bound and that the result is the first element attaining that bound. For MaxFunc, the model tests the negated comparator result in Lean Int, where negation is exact even when the original Go result is MinInt. Callback side effects, nil callbacks, and comparator panics are outside this scope.

I ran `go run difftest/slices/max-func/check.go` on Go 1.27.0, darwin/arm64. Native Go and Lean matched the maximum-key and first-index oracle on nine boundaries and 20,000 samples per seed 17, 2718, and 65537. The driver uses distinguishable records with duplicate keys and compares the concrete return's key and original index. I ran the shared reviewer control, `go run coverage/packages/slices/controls/Extrema/main.go`. The mutant replaces the current best on a tie and returns label 2, while Go returns label 0. The control also checks the exact empty-input panic string.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
