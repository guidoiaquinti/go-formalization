# Independent review of `sort.StringsAreSorted`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The adjacent-order theorem was checked against an all-pairs native reference, including empty inputs and the type-specific ordering cases.

Evidence SHA-256: `3fbb1d3680554a5b7b12600919d6aba0f0014fc9e63f327b9e8c04f00ffeb147`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/StringsAreSorted.lean) · [Comparison](../../../difftest/sort/strings-are-sorted/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `70fdb5ea36496dcd1bb7ef1a1f37c04f2c58d476c11ab5a0087cb63d4b0f4f92`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a0fa48bf3c3ec6ad79f5ddcf321a432030670fb990ca54320e50a920cf5d20e2`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bafea990bebd7a7c4d0faa36f87a9556ffd51c8708da06f268fd54a33eca16bf`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b7c5ced28f813ee9c181f835402db48a3904c917f62c9bfddbed2d1a3f084365`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9c0b19a0208195f0f0b606083453ad6251263c75763edf5fea3ca6ea015380a9`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7b63eadaa31319382014045373945576cf10e93119d7e77c8ea0141e7333bb25`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ee6a1fe7464a095a1157c55859635a6de39c7f520e46f3d6c9316cc60e7f1949`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f0c1023ad58e4050f2330090b24ac78a63c0b337724fbdb3a354fec889a501f3`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `6df5eaf2a5cad344b9b87ddc67cc120b371afc6ebe2a0702611e60e085ee0cdb`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `74071dccb81a13646150530dea9d76ff9e3ca1d3d65862edb4c37db9ace2a46d`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `6a0c6173a190e2123a06ca94330479817f87ab6079072e0eb10f08d8821b77ae`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `2e9a8454a704f0a21abe268807055e11c679d3bf0795ac9cd0d029b186708c80`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `ea41a093f34659efaad28ae1e2814cf2df53810193c9713288c82945ac684e10`.

The pinned wrapper delegates to slices.IsSorted, which scans for an adjacent inversion. The independent all-pairs oracle checks the same result for the modeled order. Equal elements are allowed, and a strict-order mutant was rejected.

Pinned Go 1.27.0 and Lean agreed for 9 boundary cases and 60,000 samples across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82ac59861b4a75a396abe41f3b9765d8b9d7b01b8d184885b7a871e8c988fa1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48295aaf4107d5b9ce4fe73c85bc6c784822f13be6cae99bc7010c22a17c239`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a0c50a2fae4cd0f75ea3ec13936adc8fc1424877731f4e682e56d156404f23d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db48ccf4dd65f66e9e1f6e85ddd19baa13a223830705209fd5cb85734045d078`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7babeec535657de2a72537abf05e5ca4271bc4296b2c1e60575908caddf6dcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13acebf8e3766b08bddd2157c132b6f799aa342a8a5170d01ae68cf994d92484`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dfb3f77a562a50029851cb791877c2a295b80c8bed2caff3c499f46d45316db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `148cdf50b6067d14fb81fff3fd333e0ee9ebf7c48e098fe7addb8c213b4e8bb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `388eb5291d51d2169968b0bef650f30b0e096ce9fe714a95e5993a7cde6d374d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02d7f7c10f0b7558b904eab704351061e8aaee088290b7f92d05471daad6db33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8dd509630b22f3e4daff23a90464fe806ae1f2e856d2d79bbdb0b5c077f0daa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cbdd5b97766cb0e594a8d2572b58c59dd10fff226231c62b3c2b49b5511c71a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5999049ae5c9adc5258c9db58154c322100d873edfd2b68f65caec5b052dd137`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ea872b866e7f39939a3354a21df1552e090a1034a1dcdaf7a3bbc5ad830ec3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfe618b49a60e2dc6a668d649dfe24762faf7f13aab3316aeaca932b0696f561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0572bac549e63a47a03041fb9ac4fdbde393da1ca51c779f014f3bdfb2b27d64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4101e0629aabddd7bd6a8472fe6d87edf868b6afbaa7088ede30ddc9490ce06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc489ae6e747bc82d7009033180eb8e9919e5a126741e85445b109336ab3fe15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3cb7a83607829f074629dd363fa740f129987da2be6785ea3077e58facf4c47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae6b0db30fe7021285ea74d0d2ab2aeaf42d6e3440c78c8cfdf4ab8c69d6ece3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `064f8eb8fc8b3e193b7797a9c41d050c4e68d1a300831d4e544cbd33c6135279`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ddd2af01d7b412de144e80852140e74efdfa79cafa181e468f6a9c9cf4be4ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e85b238c32fe98048de412eb834e95ec2cf30a351a1218e4c96415cc96b79aec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b6e993f4075b59f0bf5dd500247ea4c4881cb72344b78e607bd59afb5bb0a32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b579b6ec8e92bac9570ed4f789cd9291cfa2255320197cf43734f30ac8b3059`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7f512664697698c951cf1bfa7bb01c27ea5df9d95131135e883542a40941e92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef1f3870a66d33bd642bab3106a93abf821e7b8ae4f14d3afc1a92cb4927fd90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5240dd72e015f916d7d6c49af35571308dccf9ee6e762a6587b3ea8bad54700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ecb4d31b6265556881b8763bc8c68804c0f96f5911795281dcec3f82656cce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8098687da6f71b0a393e34a3e776c1b505622e37093f43a351c9583a2e3e293`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `625dd9aec70267d440e899f0d732ceaf8f337d0bb604efa692c344943f2bddb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3318e991ff4aa378a17448662a152a729694ef6fc5d23d8714bf69083fd832ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11ea26d06c1aab9292017607c0aa2d8bdaaa3dcfa9b5bd7a804fe9f6957c4820`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69d04081cb0c31eae3bdf4ae6418b7e2df88706b0edd2218eaa37ccaf2277a33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `864c131cfcdbfc685821f1f29b4147e6a3db560b83a36ccefecbf1236534d759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dcf95adfbd4f0dfffc11a4013deb185d7d7cde5c352afbe08d049799588864c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edf6afcf1a0c31a4e2aafa65b2d435ef479c4dfbaad9f170cf0c58ea6b755f52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d729c72ac53b1457e0c5b340a1dd89734b9a88a25b656a50bd5f19f8fa97e31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b56790e0ea8d13f8308f0a5e5a85cb930090e1c0132960cd90eff1e21bf1ced1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `513be6613f2ee84aca66e09b588d321fb7552df3a05d37b289b34788fc110a78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43c2c9ceed0f1304c178413fca7618052db7c4fdd8e1f5a5472d5616b72e7a5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15f634bf26515f306a583bdc66640f2740e391335db902a6cc68d4c4383df369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77d2fa4428532eee67c4ed1b9b4d74814a92cc36d538d3ba37c044d368329bd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08ffdf755e57a7805beb808993e25c00aa653977cb6e8f6338293c69aed0fe4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `470e2254ce17f12ed8d6c6e0356e3d6bfb697012e8c3c09ae7fcb256662f0bc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed0e211f89f5a879f2671ceaff3fcf24884482a0d02357fb3ab2af070133f282`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f79e86f6d3a30dd0764b277a370b42acd79e424d83c2c89d60e0f44cd8aa0bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7292acb3862e8c97509c83083d9826f463d327cbbbf73196dcdfcc51f2252176`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50d704d08e4a1182254c6a03a08191be9695d08b7d7a1fd4af483c5005aa7a67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2075288552e67db5a3d47f8d66eb86519009a6ad2af21a63dc6aa3c86704f049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06e7baf389d810e6a5dc5fd761809c78d906b3d54abffe773d5af7000c09f44a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `896e3533abfd34f0920d5d8366f951eeb7beec5c8b4f5feb1df0c7ede4a7490e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b80e718c5d49857455ebebf15fa9a84b327df4d99309e72b1fcfa143f77a23f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8f6be1a1a8f30530f5df5f5aa76ebc6e646724ed777c36fe56ac78b9cd6491e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `871df8c327d3a7127c734c5c4e9ceda370f490b466d0965daa4cabcf7175dd6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `025b2b559aa7585fe1c816ccdcb9bf840004b21221af21ba82819f4949beebb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49471cbbf3b3085469df33f6c42e455015cfdaed47483bb07d796ab3e6dd5b16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e327018a9451dfc9a3d31022657f2a8de79ac34fde11ae6aec8e69f39e7c5312`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4261338df01dd088af321a528c7a4a97582e87c79cbbfa8ee76b236fd370cf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `437bc1b37ea5ba13d6bd9211fcc8b1edbaadfa6e329a3b1bd3c23c657a65a3ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18d3e88dff713c3077368d12ea855c977a72186676e69eb044ad9cc9d29d6586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e87f95119ed19a45a96fa82a6cbcd190af46b5b33fb57c239816479484ce3922`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df7c1699c6946523920002bc22fdd25b7bde8ea1faa9fb4b3e44726e8ea8cd09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fc0a7dc126cc4779a2afa3c817758bf282b4b07ae2e00a77cf67cb0cef7a5e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb5eccbebdfffdc833a743beb7c1cb7e940f557e64f3f6fb04b0c33ccc7b9d7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d80ea563ccb0f523ef86cddf3ec05975446dee71d6d538f38255d3a204b3ffce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fe14acbc3dc08a477898b686cfbaa1ff795a4df42eb59cf21b838e376d564c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8f2b019419b6220ae9400ca919fecb3196db2efe4813a2ce341129b86ceb1b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b68bdba2c32c8ce375aa0d06b1a999e6e942a93c4e238933bb27ada32d669351`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bafe6c12dacdd390179445eda5d83c6337a6839c2ca1d70706cd60cf153d9b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc3e7dc3d0e1578bff2cb71f8b64043cf24d1d0155d92adac441f1dcc5c4e0da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a89477570c9a345ebd07e14f6613762805317423700b8fd901a011184960b3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `131d02642a98eb67c0c9af24f7ac51ece499831be735b9f29ae7d72145ea8c3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edc14ba843722072431e63ffa6f6e42a780dca0f2d9350d03207449e0114ff78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6a91770791fa95aea7a915908ff5405668e5a24b6e8951fc2b8f5ac9fc1775b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12cb28c9851c93bab4facfd97b5c7b250938dc588f110cdff7f254b5b2a9fc31`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2c8f4931429819e8ce1eecc8a42388592926d813e8eb440a9a19b23863c5c58`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d901384dd5519398b3afa90405fe1d4b7dbd1a77cbea337842492a4254dfffc9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecd8555148e419ace1c38f5a2bbea733e968e63f36105b818a7b76794b7e5a87`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5165a505c0587e7f7aa656a54b8cb751f7fc51b9e9066e38ae801529632bbbf`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `170c57a87906c1b8b7063a141fb6f806b2c97178def34485fd0de3a97a581a0d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `796025fbc6e48325796200677816095110ad05564d42eb157dac99fef6f26d1e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cc001ad02dc8d8267eb46a33705564a89fef0269b652c7df4debacd2a3bcbda`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f4c55f1c8d415acfdc9dcd7cf5c6cc6f249899c0e20bc8b7b73d34cc95b8197`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c533de349e08dba210b033e1c4f715e49f1246d84d666fa0123f4babd6853aa2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0298d429c69c83a548437920ccf4ce3a32ff92e63b1ccf6ea2b6c782103b5be3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fae3a1ecbd2e6cb3fc6ec920400fa0b5a2000abc6dcee576016a6d7c6bec74ac`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `65d7e3ee98c5c5d8b8538550cca57ee7d994ccf24cfec58d3778861d3328d5cb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a73d6a161e22276ce8b5e930d5391a5db7d636632795259c006226869625e4e0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `73ed37e36c821de590f877601cc60bc298ed92b841d9884d52cd72fa302c2c80`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4acfb4c5900b442b1885f01d2db7796b887c03439eec7ff9bbf9ae2a652d277`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `785e949c5476e3bfcf7e39a71caf939a6f581c5eb8eb8080b8556fb414453de7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c91f5c207ee45ae2877cc2ad041275d75bdc634c83c9924e320af002914f2ff5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b3825193ba8464f5167843aa5e8003d6f121a3b278d4c0ecc35867663c1e288`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `051e603d187bf567828718049b4fa7c0682a76bb695bd927c8bdacd93b2b78ed`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7d53a0b06156f590a10f1ece763996a1d386c9977f81da3542e6092df055551`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac7b3a93382715cf2f1b307712312377ad597c0447862f3b6c43db1db616199a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98eaed42762a43fbf47947f9f0c883bd09bcb0559ede8004c7f7ae6ad8f4f379`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b73255def039bab11baba77ac2b3fa6bbf377128aae22ad1f599a2cab9adf42`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf6d74e036160ee108747282fec08182a36a4cd7aedb1c59aacf929476c12b99`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3c939b74c998d087d1a94a4941ff82d7c4cb7b75c0c3e8c9ad48fc531863b6d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb146e20cd48ea8dca6ad0682957c193418082e9f4d61f285595cd554a923321`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aeac0a2221789fc9857fbf622c17d6bcfc509150b38e013e51b6f69a1fe05913`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f03cf6c0bb959b3a515455197c443bfa15cd0ff2a9043dcaee0b2583fcb8910c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59aa9d49c9a1c06ef67449ecbf0e6545bb0d5f2d93bc9bd94e430a0dc6c30d29`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7335c977eec987ab7a4717735e4c6d88998f2cecb5e7e114d2ea5a9d366def86`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eff5e751afdad3b678fef0c4b6955254b0c1675129f5ad89d1c0d304e792a6f2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `630414cf535a38c72342559012c66d23c13881fc6f1665a882e746c36ffc61a7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a04e14b9b89dfafcaa266a2848e2fad4bfd50be72f68c937587601e92f36a28c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e029938090362168a8afb32ba0708b7e0e1daab183507f66b56fe9729da5a5e6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c2ec277028278920cf0cb610fae8be2167133f7b63b99e6115ef82a90896aaf`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fc2d47fce39d9ad56a9090798c166d9dddc209b6cc94f15d8ddd377923856b8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d636320a652dc13a20f089628884d04d1204e9a95ddd6a3fcc6eb9299e15cb9e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88e49095cd3cfe6cf4fd93f52a042c1a93e06ebe1c4086cda3556559e2d4c7b8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5ce05ad6d70522ac967e222d827ee9c5f6a1afe0ca74e2a28a1deeac442da9b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b7c061c50725e86363910a33bf5bf39ec1b566fa1a98a81e3deafd445aa9b9d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cd9e050ded32c806a791eb5c5435d20aed5f1e3b11ef8454d8b4347d4c9b64e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00605440dab5b85198e338b10650073da75a9c6dfdf71c47d4f02571961e0b8e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0a721d8661f14b5c921529096a937cbb171ab0b991777f44351e0aef6171c87`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed58eed5870623ac0bb02a2a5ab52b654406edc537851d1db03ab65b9099e54a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `afe866be00014d0ba71cfd52afe5b09bedaa1ed232ae8a90e150999176af459f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4732b63c0e9d36a3a10ee6be38fc82e244aa2a4e8b82f4afebde9884a2c0ea4c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `04ac820cb9121ebfab829cf52497d137d7a210f1fb691319f0001eac0560be38`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00da911bc7822d526f43a64d86d961c27d25101983a2f3f0307c0e4f990b0239`.

Go delegates to the reverse adjacent scan in `slices.IsSorted`, with strict string ordering through `cmp.Less`. Lean uses unsigned lexicographic order and proves that the result is true exactly when no adjacent pair is inverted. By transitivity, the differential oracle’s all-pairs comparison checks the same ordering. The byte sequences may contain NUL and invalid UTF-8. [Pinned Go wrapper](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L194-L197) · [Pinned scan](https://github.com/golang/go/blob/go1.27.0/src/slices/sort.go#L41-L49) · [Lean model](../../../lean/GoLean/Sort/StringsAreSorted.lean) · [Differential comparison](../../../difftest/sort/strings-are-sorted/check.go)

Go 1.27.0 and Lean agreed on nine boundary cases and 60,000 samples on darwin/arm64, with 20,000 each from seeds 17, 2718 and 65537. Go passed seven independent fixtures. Requiring strict increase failed two fixtures with duplicates. Comparing only the endpoints missed the internal inversion between "ab" and "a". [Reviewer control](controls/StringSlice/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/StringSlice/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 9 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/StringsAreSorted.lean) · [Comparison](../../../difftest/sort/strings-are-sorted/check.go) · [Control](../../../coverage/packages/sort/controls/StringSlice/main.go)

Previous evidence SHA-256 `42ce9b753607f4e6bcf1741ca33dfa2cbfcaecb10e9b4c49141e3680f279bb0b`.

Previous evidence digest `a702832c5bdf7fba86985aae6e8fe744649864b065ce3e32ac88cbac1ea540b5`.
