# Independent review of `math/bits.Len32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the least unsigned width using powers of two, with width zero for input zero. The native evidence distinguishes width from the population and checks high-word boundaries where applicable.

Evidence SHA-256: `339ce1755c62cda51f064308a5170718bce567730bb4b91057938725192b39f5`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Length.lean) · [Comparison](../../../../difftest/math/bits/len32/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `4911fa7ac21cb4cc2c9d0e30316026ed881dede0a0361344cdcf039e0f69100c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `5c4347e07a37f557b6f57cbd2ccbc0da151b39f68b05bf827cee890f9fed9594`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7b9833dd258c3ec0364129981bd3a103d01835baf3b9b37279ca231671259085`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d1e5b61dd7adbe6b7ebb8a5a9f04588f2a4d2b186affbc7f682e0453801a673c`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `a8877254c7cf8f69a5be56ea3680e46c048a940cf6dd678eafdc548ae82e78ec`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `4542ef28a0d777d8676899fea7e5ef061c4958c78af9bdd5d938886e6445bbba`.

## Independent review, 2026-11-28

Go conditionally shifts by 16 and then by 8, tracking each shift in the result before adding the byte-table value. The nested Lean half-word selection implements the same thresholds and offsets, with exact unsigned division for right shift. The theorem characterizes the minimum by the fit equivalence. The oracle repeatedly divides the unsigned input by two until zero to find the minimum width.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Go and Lean agreed with the oracle on 130 boundary inputs and 60,000 seeded inputs per lowering mode, with 20,000 inputs each from seeds 17, 2718 and 65537. The fit-equivalence control found zero Go failures. Dropping the high half failed 80 of 130 cases and population count failed 93.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `ed7c44c4fec9cbd029046f3d3efcb4c80f998c7630ad1b899d55cedb99c77122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f6d7a7f6ddb56587f78bbfab3df41e783cfca73ff0dff135f85d992dd805a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21a73e18b40c5d9855258153d5894e708b3676afb1c83f62fc1e2a989a1c02da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5b06dd8426dd8e6ac08eebf6c948f64c18570c22f54fb0f412e3d122b8b580b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d9c128955b15f870ff77c466d68f370b417eed203291963ccd7cff3c06e1f78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad1d1fc904220a9bc3adaed72afc79470c2fd5cfbfec7f6c66f0710fd1e9e28d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c68df2f37171616783a76befdeaebdf9881d924c865119a8c62ef0517bce6d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5f385b93ebcdf907d7b9099a03089212da0c414b97025229cb592c0d54f29b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15f0327858f2ec66f82c1085f0398ee48044db8cfd599d8d584b1553709b6d53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a74b46807069576ea638e371cbad1fbbda4c095477ad6da94069c357e402ec75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b57167ea1b542cb0db062f348ce47d51f3cf47a6bf141f5dadf81557ab39c2ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad54d13a4ff05572bc226fe8bd9e440268daeefd7f75ae4ca6ac4bcd5a346ed8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fde9728927d8c16be48e9b0d6e7c8c1044432687813843533e26fd8ff0478b6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `509fdd31a5083bb8dd1e4fdce019ee7873a484d5c5ac8e5afbb8c7402b3d24cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfb3521932a64fa40ed285d60a5b5853bec2f527dcb2e1149ac76832d718ef14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11de6a4c56e4e6a25175b96886ace5faaa3945eea3c18147808c72ad308a23dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c7434af226bad2dd2fbf9cdcf04429a2729832c81cb7a51ce34a3fae3e1edc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d85ac96599645c6d37b892d638c66fb270fe05744c9a6c8d6dee75db3040fd48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8b2653d8ebd30c731b500c37798b1a827cba0053f6fc8a23a7dfaf944ffac64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d5f9239131ad1df0b28cca17389256eddbd17928cb68b9af5b26d373d06f2d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dd997ec785368f6e3e2bfd8b99443faf41c0d847a27e0d49b4fa126e3ad7f12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c1196d0aebc5e9f5422569b9afc84069504e14f7f499ee9a2d3710567c3081d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9596b6bc4cdee8e29fa14fb3403cd62aa8123f10b150dab57f9cf2610dac37f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac7c2944fb3400b8aadff20e296aa641b97d00b5c2e44f58a6921b639fcd485c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f98b18da6dded5f20c5681520302684b3fe93f8e8a0cbeb184db8b446a03961c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b503482565ef61305c55ac531904e7ace4093da6f90c3dec08e99005ed67d234`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6598a1a48bcf2ccd0e950dc144d732bca183947cdb9f2da309d87c7cabf53a6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05e2dbfe61a9d8ca9c76a54dc0628f932bf2cc617598a3a4894726dff14271f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b0dce376b68d0d9688c3b4bad8aa746ee245c5da59034806a80e86f5e44aa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b200584d270187bc3225fff284cc88dae8d1edbf01b37eea9db1e4b4ce9d9df1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49d5988cf944d3511938a3f2c00b60f998e8ddf64a2fd84c4809f901599094ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76e1d6d9bc5f3e396f6dc789a5c831f3d7a81729e3c89147795a7e7b44ababde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a45031353c902533f8191694c168f8d3a4856b56101528d1865600ee04e37fd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `168a46af43c177f344e4efa24233a5a905f86f396436aa4fe772c60420a7a4e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d5d93e325d8ca472f9ac8ac237f2b82129e63893f7a13bb9828422c9b3dcf58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e324edb885122f509dd8d90fda357d0748b4cdc73d7d854fccb1f59a563ec8b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d749d4d530f24a5870301ba6a76fda43721225a56f83fb0277541447270136a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a1b08d89115f9b8653eb6dbf79853b331e6bbea9daa4b1ef6e2b3a470c6818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a7dd2847f6d0d7ad259fc4ec477947aa316d9358987ce9b1ab335162d1239e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c047e9efa88a12443ff20e305ec92708ef5a46f4f074f9522855279a0baa49ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29dde14837885120a0a21f6988ef03540c2ca50eadb1d56e5291bb931c0584a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb300bfa4a007ee427cf64afad827276c13e9ff38dd82591593cd90c51418b30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02a013ba11147210d666f1d6257659ee5e8f21c1636bf06fcaa574caa5bedcf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1129dce2f932d740fe940b217218173a3b963aa4b63d74189b60f6a18c0f507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `201fbacc2c9e8e3a50450722fef7d5a57c48e2dfa6555401e3338021052dcb80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b32ef88aa91fa9bde20a86016c982d2a957519ce20de09d1b75e85eaeddc46a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e248a41edb7bdce57b2c96b3c1ec78b03428f954ab6b8996bc623406610e4a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d87941625b31e824417c7c9b63dd8f3537993a61f68ac02c172a85c8c6c43b93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `134ea62af8574e9971bd726fd5039350f4bdf9aabe54ce0b01b0613418d108f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e3874527afc8658646e1b77dcb78547c8e3a6bed3bd83bebbb8fc3aa9032d9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68306c32ebe8bf30f8eb5e206106370ade750cca12c26a5fd86fa8a907d10814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `499962339b984d9d0076ce060562d1af562532471558d90d85028598a6771b67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cf09d98e88637afffde07e2d1ce015106f05833d123243cbaf1db624f5a135d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e8a71587ebd8aa35cd2afaa370eb8094a88b28a1114fb4f43b56d49115ba1c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aec1b6071a593bb07584bfd7ae56ec89f4c390c9d8b5c1052091ca8fef9da03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `362d8057307f6c2d67adde4b27049902ddac02cec26ab48dc284d2fc94f859d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c9d21fe031bd5952c4c098bb9eab146bd730e4abbc275639ce44e3011070dc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01e460c94dd9276578ed6d75e0c37d089a18f4e8abb229ba7b761a33fa14faa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59fea1aa930fd9cdbe80ed63a6369ccefb7f280b9b3b3bd1cab34344b7b0b382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b271a9d48946f1416fe8146b8b416a9a2f76371da52b97e091d34ab450ea218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deff50d76f6f7c742f67c867650f297a49ec2899f99f48083bc5ec93b74da8a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1e07a2c88644e718a66434415d0ec9ac0ba70290ebbddb0a0f8003e14bf0579`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `878f97e6180f33e27f6bf885b01b6f768e415a7f93c4085cc459c1c4dd889f65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2de0bbf5ce4805c933846947cd8d1736f65f971cae9641c5e52880e12c9df353`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2fb876b6c27083982b5051d9878746a5889517f377bd8496ce7a9c741a720b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b73321b7cedb6802f1791e30bd0c1f1c4290312d5a4f4c5cf934c23334b53bc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f340382238440abe7b83185135918cbdf653903bd9ed650321562eb95bd5bd33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f251f639c4fda9566712e55d53f7971ca8c511e8c8008a6dccaf5aca676a4fd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af90b9841161722eb8a3c88d327bd847b968af57ea2ca0e2edf852bab6d80ee1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45e270124e6602d022b79b6f74bf764b2da30dde1a1409b2cda0496907798150`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94b3664f6b2ff124908421901c94174a3f7eefc33aa3d154c994501f015c7982`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a218fc7acfe68a17f92f14c33dd0c6b420edc5597b6f31eff806d74783142d2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e586c741f28441dd71fcb0f4a25a931270773af3f68188f04d3b9ccf751b1af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76dbe3965d3c97c0ecce6be8e8428b46a03f538849267527e64e5cc4044fbbc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a70c064174dc08bf5dd681c739e64817cb60f7fa2ad623319da15a7ac5e9d8a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf777859bc8feac40c8c1fbf30640723faa2d20c2801491f310984cee090d7ef`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `852cec6e73a9d62491041efa150ab1625ea6eb852fcae19123243ecc5d293b17`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d0c841bc1880d7cbe18d07bb3c543986250e6111ba78f7157a9613e263a765a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1639edb6cc0f0c881c2e404cdf63b14d4b86934dc40dc9c21aeafea0fbaf08d5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a7cff566db7b8ab3ecaf03c676b6c08eccf68de17bac00fbb387bb5923c8907`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ef5c7ee795d6ce095d7961b9d0d62b9ca76bb44bafddd40e1123b430220f327`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7986b6b55964b698cde91d025a4c1b05df27204e389de801649dd030137f151`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c569e417debc8ba6601cda8ebf8043f2ddc60626e593e6f1fcf51a281178f95`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ba08307c5d00e6241c6b4f0b29be194586846820f63f335d854037cb57861ff`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f056224e06218f3a1b07d8ce54c2f5255c5214353ba0d5249c98b5b3ee99e71`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `023d1b0fc2f5e3483b15e65fd2d541bf8bb1e682295828e0dfc91556c18bf8da`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9877bcfd572c22b157658b39430513561f6eb897f43dd62a70c2521276b34e2c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b92e33d6c6f6254443f8aab3092206e14797030c82e9e3fac2d4d569a8a58de`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fea9879317fab5f53841dc28106c4ab0869069276781cdfa09c66b63d41e70f4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c8d800cf15b475c56295fa310eea2101071a59637d16af52f8812a7d1bf70fd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b65b9b67be78b7abe67ebcc877367acebd6316b78fe9a137c18401d9705ab984`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52f301ebc1c9b6e68162e53e8ffcce7273dafec0720bdf711255d0b1f5b4d1d6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3d9993799be5f7281b9258acb2ea021f8df694dcb7dd74cc06a9f8e1e54efc3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b5e32e5e9a647a61586e71bbb6dc33aa91eefcbbd9dbad38bd7451a3d1d9bc5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d979e97c1d077173bae74f626794c6e5be35136905124a5ec945feb8cdf3a6f4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f97dadb7bac8970b9cb30308ac36e8c0463584a8810906b7d00aa6683156c3d1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9cb5bac54fa8000c5c420d79bfc230ac730e1180e1e2824391304f9ae2b9535`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3ae0e400b509ff1fee866088bff8f3a6434498ef6dc675a5d1313e4cf31668c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29996987d53db0b6988051498231445cb610fcbf0a32b66b994a88a2f41655cb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9770c770439b6ba4a76b2939b04362faf8da4822d7db24ef1cc27aeede8dd668`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9879617be047c8848eae935d0e9899e61ffa9422a78c3a04db03a6939cc5f66c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3195cb9f2866b5812c05130fb3b0cc9620f148ddd12e03000c4092b36c851531`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ebcca0496dfdffaee40d627ed22a29bbdbf9acb4fbfb8cb159652d714070327`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97b2320a09de56a83a33dddbdfa4ab01f9ae1347a4e80d546f4a1ff99cb0fdf2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c798093f62ee9d2da9d3d0e54ee0ed28a6863f2df7cc516802ee447c5471ab03`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54c3605edb214ae4f6f16bf63341c91b14f8802999e13e141650b1e9690e845f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `763dc12cc06e20859d9283a76576faa9a56a394555fd70851cc790562e8c85c4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `866b04d06ea138c39371e7ba8e5ecf9cb123302069fa17dc6970cfb2f76504e0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c8acd4ed87bc5e01db0eca3d8a9febc3e77ccdea5dc8fd6f1d6b5a01de892be`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5d58e3021ca755742405244e8af8d24e45fdd72f6f8c403463f59cb22bf887d5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `87aa006676fe72326478c3ac95e9a1a93226f17d061f9e0ec3a580c65f7ac127`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2d1aa3305128a30bf029cba4829fc6de604b2168e2e6fafada9e60deefa97c3e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1909057d62efc85b93e7012a49c0be9790eea8df2e1eab4748988289d4f6f39e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6fc18eb3c2999d43b37d5d60ac788f8d2d485c0d5b20c11fd4c59139d510d684`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `808d6e3f82d8102b594dd5c7c313a34d0051567267978365d018fa0a77fb4be1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `471943aab016153222f450288f88014f509d11f5557f5b5917aefb115a09a649`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e29e7f59ab7a6c592f090006edc42ff4b09d1f48b15646396376630e70fc39ad`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8cdd9e539443028549d0c2e81f2e4a99fc8937f51d2afd86c3103d44fb03e493`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `341f6beb8af4ee9bda9656a76550e3c4f351c8825f85999353cb920d094da2f2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `03609c34b5b31d4fe03ab8276edd64866119b2a09dd2df41e1d867005240f1ad`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ee2993526c3f62d2cbd95ecfa0b7e351bc5c5f99c40ce6567f9437cc5b9a0f18`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8a977ac01645c09f888ecc3596f3069149c5f4af6089161e3dbc3f710de9774b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e7c18ec8a5385562bce6ffdfe45ec533ff62323a14fabeffaedc69765b399dff`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3da0bbbbdd55b42bee1ccbc597eeee46569a88c80a0ad75f3b5322cdadd132b0`.

Go selects the high 16 bits when the word is at least 2^16, adds 16 for that shift, then applies the eight-bit threshold and generated byte-table lookup to the retained half. Otherwise the entire value fits in the low 16 bits. Lean factors those steps into `len16` with the same shift offset and byte model. The fixed Go entry point receives a uint32 on the 64-bit host. The kernel-checked theorem characterizes the result by the fit criterion for every candidate width and includes width zero for input zero. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L324-L334) · [Table generator](https://github.com/golang/go/blob/go1.27.0/src/math/bits/make_tables.go#L85-L91)

On Go 1.27.0 darwin/arm64, the registered Go and Lean comparison passed 130 boundary cases and 60,000 samples with seeds 17, 2718, and 65537 in each build mode. The comparison checks an independent repeated-division oracle under default compilation and with intrinsics disabled in both the driver and `math/bits`. The pinned compiler registers `Len32` and `Len64` as arm64 intrinsics and aliases `Len` to `Len64` on 64-bit targets. [Compiler registration](https://github.com/golang/go/blob/go1.27.0/src/cmd/compile/internal/ssagen/intrinsics.go#L1010-L1055)

The shared control checked the exact fit criterion at each width from zero through the word width, including shifts at 64. Both sides are true at larger widths because the input fits in the machine word and the result is bounded. The real Go entry point passed every case in both build modes. Truncating to the low half failed 80 of 130 cases, and substituting population count failed 93 of 130. For example, input `0x00010000` requires 17 bits. Dropping the upper half returns zero and population count returns one. [Reviewer control](controls/WideLength/main.go)

```sh
make diff TARGET=math/bits
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/math/bits/controls/WideLength/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
