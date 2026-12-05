# Independent review of `bytes.Buffer.Write`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferWrite.lean) · [Comparison](../../../difftest/bytes/buffer-write/check.go)

Evidence SHA-256: `bfb42978782d904fb4c146fa7cf8720773d009c21f251f32b851bc6d8584120a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ac17aff43fc58008ecf881aa42901a99ebbf95a900774978ba71646027808595`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `eb46b9f04e740477e888cc950bc41f8035838433147870c48d0624efd3f0f93b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `166cc15cd5d1017703882f73908d0080088afa8e56cd8625d1d52accbbb719fd`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `809b55830b2a89464fdd70b5f4d7c7a35118ff83090646250bbc4fd6b70efea2`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `59f3923aa3759e407834c703441fb5e914989b59dc5640bebeceef9f06ddbaec`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e14e9c6c1b1f1e1afc8f310edcd3cc537dacd31f98b4a9bc15b01bcd9fad7c39`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6c7cc20916b24dab3e5aac5338fdc7fc3f7c10ea61ba6536309ff34e7b3ec508`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9ec64dfddd1ef3020613930bd0464fe05d09f4b17d88ab93ae483f443ea4843b`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `1004733594ed1e38808d6d14374991de82b921e2ca6cc0f5c1c17033d71257b4`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `185ab29d7332c92837705fb66d1f3ffaae4c0b270d80bf4a6c156a0d918e7939`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `75d064aaf19460025779688cc1fe49938d3bc2b8f0da204e18ceba542c15b5e9`.

I compared the evaluated model and check to the current scoped files and independently replayed 21,714 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed with the observations recorded below. Previous digest `9649acea527f52c1c1e154ec9cc3d656b999e53387c6420d0bd73ca91c282687`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a30b20bb4d8d5722adfea6a250c86a5bd5fd734c2c4d2930cd9b95c5554f3cdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f79f1e0e6ce55172319433af0a0cdccca43884ce9b9db1225168af7451f70e80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b9393a7733f407056d644398490db54b90ac8d855aad01121026006dc769bdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc1b607e7570f0b381d3b7ab38d87c011a7e43ca2eb2b95b533b716e74f340a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8478fb838f9feddd149de60bce25f146c468e1b2d557d4d7ac7edc6f1b8ee734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09e7e2863b9d38f56bb959c330225cd31cf763de3d616a64f7d5043840f19c01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `371d6457322fdc65da600fd9913c1f52e428e6cead0342be03ae038601bceb19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbf6b2730c71fc962cda5c3abf9c902216bdf4f00d7d69fcc96695be37ffd0b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5e2f5517b45b6f713aa23f79712be96fe95cdea08f3433c3b935d1ab2e5433e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39179ae669e79a5717c713d1bdf7c5c3ee3852a04971afd9a77ffe5cc6697fbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c121cf3b486a07f2160749c3d94d48624d9314e3a660c78ed9667932bda54608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d979000c9a77b8074699e14844aed838b13167f9ad79e9e9d2b7f1c83bc2c95c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `658b14ec1f85e1ece16988ce442d635bc6a3662eb79061e9699c60a5b09d88aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9383a26a2fbb5eab1c9f33b10515eed3f88e84a18b4078280e31c93f6b35a9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dd4d44c62d6734841568d234fc86d68403e0e4319eff22ed7cec263efedca42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `186d7b847b5831f32e8487f601ce258d71a3c15646496eb7db82c49a159dc6db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac9ebf9e68652e7e78ab41efff4d09c2255ae94529d1729320b0f0a4fc951dbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `057323e19b163583883bd006139fdf8fc3ca06511cc80e42727213868dcf9357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d27262c87e0f0e58da55a05b0c6a80a1055f122f7c60938743ce033a916d1f53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b53ab9a873150aaec04fb7d74245bfa6be0e81d45cc333bd3b6463afa89a511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdb9e837d53f494ccdee4adaa619bca4cf6b90afad8152b519eb3af29f557848`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3e31b1662a9965b8c4aa7d49ab4d31bfe70cf7e913f1fc80f9f13d70e16a4bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e844253cb63ce99302a527981658e9693a13763d115f9d1b22c1f0350baa1a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79d4bbf832b177c83d6baa53c37e1bedc03af123091729d62ad74389cdcfb6ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48ab50f8befc864469e7751cbf6e8354d70828e47d25c0ea5ef3908c7e689cca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd34df260f0d75c25a9c95446ac24d3290a34f96933fabbe18a8f4115c2b0617`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `654214c250bea662562637e850004b6434296f178d35e1ea3183affd73acd682`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `407e7d46f4dbcd49404c39ecb9a0beeab061e457109b6cf63d9e0714ec3132e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cadc108e32dfab38448f20e2a108e2d8229f22425b4cf61aad5a1174e293156c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db6c3d6b65f12171d934ffbb36149fd7eb18fe90d24ff33cedfca0fe538b7a7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43040c5df4c2fa73ceb6f4239b136806a4e56286404ee5bd5e0e949f57425148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `666acd9ace4b65ae070272d24eac9596d42277e569c2adc1e8fb10d9afa9a667`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d7a74c4cf66666e3bbd2d4f65775f602cdfba5214b1170a2689c83333311be8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4de683f7a6f8be3e9a846950b1c1a82c601181b5c399c24da25033f70b94c44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3a241368ff7e6c63e35117ea47f7ec4c437e5f736942cc3f78d9cbf23b23c8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce319fc9c685c43e04df300314b7782a46176fb38d3e5ca456be905c936fbdff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b02fd92d49b1374222fa6d2e48df78fbab49ae2c79f7ef45f15e68af4db12e19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12d7e2a7b1ce1c3aaecba9cd9aad2fd2256d7bcc8bfb98bdf6ff2b98c71908b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58fa9bbc8704960392e1158b190ac497dce3f4a6e504276f38cb1fa51ca6d149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `475ed02e5dfbd4a9cc057c7a9257417b29c3b2c88d434a28bb1389afc4864cc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25e7da5df3b8e280dfa002abeac809f630f80912eb57868c3970ab3995bd73c8`.

I traced Go 1.27.0 `src/bytes/buffer.go` through `Write`, `tryGrowByReslice`, `grow`, and `growSlice`. The model clears the read flag before reserving space and preserves the consumed prefix on a successful fast reslice, including a zero-length write. When growth is necessary, a fully consumed buffer resets before trying the reslice again. A partially consumed buffer slides only when unread length plus write width is at most half capacity. This move changes any overlapping source on the old backing before the final copy. An allocation saves the unread bytes on new backing and reads the source from the old backing. Within the recorded successful requests, `max(length + count, 2 * (capacity - offset))` and the pinned small-object capacity classes give the observed capacity. The runner checks exact stored and spare bytes, offset, read flag, nilness, reuse and byte count. The same-package native bridge also checks that a successful call returns nil error.

The author comparison passed 21,714 boundary rows and 60,000 seeded rows using 17, 2718 and 65537, including detached and aliased inputs. The independent control passed nine fixed fixtures on native darwin/arm64 and Lean. It constructs live aliases using public `bytes.Buffer` operations, checks `UnreadByte` invalidation and backing contents, and supplies literal model outcomes. The compaction fixture rejects reading a pre-move snapshot, making the half-capacity threshold strict, and retaining the prior read flag. I ran each of those mutations separately against the fixture.

Aliasing behavior and spare bytes are observations of the pinned implementation. The claim covers legal buffer states and successful allocations through a raw request of 512 bytes. Allocation errors, `ErrTooLarge`, and native execution on other platforms remain outside this review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
