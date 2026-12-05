# Independent review of `math/bits.ReverseBytes64`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps each byte to the opposite byte position and retains bit order within it. The native controls distinguish byte order from bit reversal or a partial swap.

Evidence SHA-256: `618a9b2eeaccfd45bfd9fba196c3ccc4f78055a9f75b456e0c64fdb5925ede3a`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Reversal.lean) · [Comparison](../../../../difftest/math/bits/reversebytes64/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `584283edcd7d18455de9d161c3a0311ce058b4462a666db653a41fd6dfe5bba7`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `cd71b9579379f3e90c99fde574d4975436dcf139976ad8d090a9e7b296cfec79`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b7fa2a32f8e0306771f3201b023d90ce9f69b6e70968b97bf7878a4b544299b3`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `08bccfc3bd1574ce75978f0950a2a6d96eacbf2621db0b43dce113bf58d1c38f`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `4bf7e41ea23f40f4f0bd7092f5504eb2020f0a03c200e90cd9cd9a7ae7ec827d`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `8a352bc533625af6f7d9dc62cb355926029ffc6f2ae4d81ee71f074683983577`.

## Independent review, 2026-11-28

Go and Lean exchange adjacent bytes and then adjacent two-byte groups using the same masks and shifts before swapping the halves with 32-bit shifts. The theorem specifies that every bit moves to the opposite byte while retaining its byte offset. The oracle extracts each byte and places it at the opposite byte position.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Default lowering and source fallback agreed with the oracle on 258 boundary inputs and 60,000 seeded inputs, with 20,000 each from seeds 17, 2718 and 65537 per mode. Go passed the control's 64 single-bit words. Both the bit reversal and identity mutants failed all those cases.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `8747394460dc3f67b014ba6b387e55b6a76f22044e944388d07b36915ddbd777`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `073d8e86501a67546c8b3119b1ceb66568375c04c9e71cc6b17dc9639456151e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7cdcaf45679ba6e2aa9c3505e32d5ccabe9767aa66a024e974fd74aa4089ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6285063c348dc62cc2c9563592cc58d79a1c44d311bc679bf3dd3213b632cd79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46329ca318235e38f0c187ba7d1cc2e41749c1bcbbd0248b92d966fa14659d07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774c0d4334d2ff6710299c32e948708e12e83dc043879713613b41a017b31b39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d78d3d25a4f656d4c7d0f17aac2df16c70702ad46affe26793f736dcd4b19bdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8435b6a49c8490b4f15c537862037f99c2e3630b18a307c40fc237e93a4e36d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe06cd0b8cc848284c051afb2cdeb2f57f91a2e291bb15577fc514cc48580740`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1953d6c94ae01e81f46bce209a4e1d108476d0dc6448194c4c066a4f29cee12c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `947764197e0f0d68ef16a7ea2544be6d566e4dc1be28ad24e94388c4109a9faf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be87c33056ad65932bfa1ba81fdcce7e87462cda8c3e72f82fd2b41bb4bf3774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa27c614b502b7a5fa2afc312abdf18faeab97940379ed85a6eca69304390d35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3257ef0f62b4734d1f5c65c379caedd19f2440c7aa178f3f9cf0bfd627bb475b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e5431da7e249a2ad76690032c63484122b621cc1994bb7aa56bc47f91b7fe04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2aef2c4debfe75ef7d9a183a01879f4d2797423b36ae1582dd3a5a64699af9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09f2bdb2d04c29295f07665bdc7d6611a8e6977177b775f900e234c9b28d39ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c07f2d72b31c99c9626dbe6447c17b7a9fd71644ef469f02faebdace220e365c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05cf3950ea66351d2e064c7e5a558d34c18fa5ec75ad3d9d97598053f70d708c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89e7d7bf78a57c77ff606c9d81a9f447e64889da0417de818529313b8e78963d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0319fcc6c1210a0e51d868948ef6138981c48dda33541accaa12a8c047fe6ed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30a41879000f0fc5eb9f91c2fb1d26e7f9fe34d79ace397de5eba2f5dccb8f5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b5bc146ea8032ee591c34460402d33b8e86eb1958e1d390a5fdbc7bef5e157c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f21252c717184a925ace270f7eed299da4867f387759ce5daa6327bdf8b8cc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `657085b2912cbbaab3964b7d31479d06db9276a0ea092ae2e5b19b04b2b7f4d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2113edba88a0b09aad37f57ed7f1f4cd20e223915a855a95da03bd0238e08e21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff92bab7a4123f707c9b3d715158785f64206e2406f60be8f2cee4fb492e94fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80d97c9c43f7777dacb3a26c5e5efe4a7082a9c602b5d086da13dc8f8e7115d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6aab9e24785401072b729c18411da2d9c912834f8f41ae1066a6d7a8be9ec29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6234195f536f59e392d48b41de63f98d1e8eae3c9710d9277265f13615a4dba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe92e56e75bf0860c7f4d789f62fc61b4c9252cf63d46df43c78b349cc38fe69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab7a8501eaaae614ae3c4ba7751bee68ddee2651dbfa8dfcfcd3f03a9372767f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cf600ff799cd63ad25a492630d56a7c32c8ab0f0e6e45b2ab0fcfafaab248c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5895271c9f38017cb590ed0c58759491968850760be7c78e3eade2bb0e1c57a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d929242a962ded132f050e707d31745273b74466cac33eaeec8745845784291a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a3195f2e6476335e4da2032133a679f9273f2f727d78db705ff96fcd763e0ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f6be14dff48b42aa7123e5bae165b5cd453112670b1243177417cda74f3fccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27045366a66d0d6b1b24861fd07ae5df75f1124179e585c263fff244baaf5656`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb84719c6cabba86788d275e9b4f83e690b949af5813527b1810e52bba3ac31e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1da61bbe29d9a096b3028406252d0e648f240b61be7cf030beab712cc1d9f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acd7b911dac7293f3e327ad30b1e18186a24313c03966b41e5e0f8b6ca4e4070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56862c6005e14d3adb8eba898ceb871f3f675eecb5ded2ee8d528a12945ebe82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1b336751da91373d53d54ca430a02078778639527a2afafc1cd902c70feb9a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83db7618e1931a29477bba6ddea3c08c5de65c61a288e70f45ca8ebb6dcdb9ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8555bda441f96deba284b9f42575eefbc703dbc9d0d6557573e7436946c08d1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c82efb962e497f19aec7439e848cd08edb2284e74b05e550522ed260d5a69fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdd53eac3b752d85b0a00dec1f5804365c1e89fea9f04a9305337629c07a7659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7d39974cbe504a398554c50117df7d5f0988d6c70a6ab0d39f0202b375d30a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7dff67dca30c190b52de1a683c34dd5ecf560c0bb83dae0b63b8a5f16ef01e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83d1478f8c4862bb4c5e9ea78968c3f9e2ce5fa6410574c91b7f5103bbaedbf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3bf34b7d63c3463d1329320b6e8268b7ed0176c9f72719e9dcb847267af00be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3016773d3690fa6adc236ec4d5043e765acc18b88a7d77480c9b24f90e0029b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e35e2638cd664002faff829d17c97a59f976cc85e64240a8068c3d2e42364f3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34899036b8cd5dbce9c59780a920ffc66fb1b342231781cbb876688da15f0520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ef3e3892df399bf27f5251e1ad2248e9d39a34535dfa264cf32020e7863ffb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0c6d24947ead318903a3e993108d3654fdde7dddc650957b3881483984e7f99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b1c28d6156e5857e3a993a883bdac3623124cd373dad69d78c61381c2faf947`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `575dbaf288fe9c10f8ed66a7bc9953630b43ca91ac1c565e5761ee11d7e8ff32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d85062992970ccc37edafb08aa2f7dd68c540eb2f1fae413b7279fad70dc2391`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63031320d3a461f69356cbc716014897c5acef24d26669227fe714ec01191594`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60069c3d5942141c7ca6cf04265987fda2e2f7cdead3e75b0afeed990f8b5ce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc8598d5e4acd7ee036d03c6eb573295e3db69f11d650ca7a6170f21817f4d18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aa37569d783c15330c0d45ae45e6b65aea0d5451f2bd6b5150c6def7e3ddffe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b486d93f9fc5729501dfb784151a35e42dd73a251429bee829f9dbebb5ab5df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3a8dfc736d0e59fc28130bf7221f2b937cc25f81aab1aebba352488386220cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c374c2db3ae75187dc3c2330447eecfbe9021d6df77d8d52cc0f67fdaca6e8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7293bf123c3cbd08781a5e91bfb25e5bd433f0adb5b1d47e025c8bb5adbddf9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e15fd5fb1919e6c6e5d6ead7398a7e299e51e8a5e3daf3844fd460770c7cf926`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a26c9a48a5127e9bab245c04cea1724dfdcff52ed075ea59754fde5db7e7189b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f34e6e80e510217f66d23db4b195d696187e7d0e387975696371cc8d534ab641`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de98f48cb33c217482e6fed15ba857c9d77de5fe70f966fc97e19793a5990e71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc149cf4f397741594e928017b268613fce4460bb58e2573b5d7ad6b65b2de54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f83e138090fe19fa50232a989ed45f5f57e660ec1902b75ce01acb9731ef853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1866dd357d24f13f7f61b1c0acbe0bc009682597d3af594c0b8b3d694add5bc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `408ef201731b481a76aa10ae66031b130a46c94f33610cdb1d4b128787db8fc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4a754339aac89e8bf6556029d418a886647cfd8ac095154f5dc81b64fd8d35e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e68960766948d2402b835de617db67592d2521b6365bfdaab927ff375460a579`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c87bf4d0046718a525539849f6e487bf739b00fdc4194a5620b7407e9a1b6028`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47c9b0feccd5e2be729ddfb6746411e8137e548121616fde197ba9108bac1760`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89804d6373c626dbc2405ad513bcc0eed8f95077abd999caa96147cff1c67d4e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8998fb108c79fed15b13cf263d41adcfec652173ed151c41dcd645e3231c2f94`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a98e61e75ea8b369a5a073f650ac2831c42fe66d85876c467773cffe024c544`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3349e4c4d8c3a20bc1e070d37e78352f1e4477c06406beed0d043b5eb434e480`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2bcf03e48c0074d0ba7c1377b740ae039a2e00b2309875caa35dc1fc0042416d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `719fb73ca4797d5360c26e9cbc29f0a61a986f58f65cc7d60218950f0a0ed642`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adcaf996ac834805852551875743a959f60de71687cdaa1d234514a8de4a9dd2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0b3a7da97f9c975ab4ddc1253c17961cfbe4ea5ce3567b9796ceeb24191b37d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d68cfc48a3f8448cc9f836ba863de50e3461e2f3bf96b8c623642e277212caf4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb5077b07f816b060890600cada816b46b448ec618c1c780a175849c68aae50f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c88edd560e504e907b331f9e5d65e6c765efbe19262b4b59629067ec94ee6f04`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b3a63de5c9914866ece39d45509d59433cb72b1eb0a1c2796f2a7994666ea72`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e238101ebc9ec3ec15890647c14d9f0b44fd24db3d1a99650524e36f3ca02be6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03736e728bfcd5e0f077b5c6a121a0cd49b8fc80dbc7ae3b18ddc803de720091`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b23b7e16d4b9b0ec48a488fe5d333845b1e815e92e9b38f3844cb1f48e0b953`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e8f1a348a938bfb9df07ade926b9526635d20c1289d747c7db873f31fc2d1df`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `668bb15bc7890ee9368674c6ae4be6e26d5d24826d5fb4e717a174e9635a6fdd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e804a9b961138d6a3797da93f6b5e39429467aae7c47952a3be7eb07b61f0312`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8297bcbeebb48350f3b88ac7c1f35589a15fc837576536bbf152baadfb70b2d3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7af12b3f815e71f278c062449bdd675f04e3972688aa011f4fd7486cd3b48bdf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfb45b44f331bed5b75d009b29ec7f640af82b2e321c21930cbe62923cac4e44`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `928af4b61e14a43cd967a9fa59c95ccc296e311362e0893e597c661e01dc833a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42ccf71c7d7f35a0c23911157479c6fee26633236932aa6818d4d8dd5ad8a3a8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c270d65b16e1efd4b1d732005e5402433ed1ee11684c4471364a26d1a3e8517`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d02e7c87a030c18ae644239c59b99fb95c7e9f723dd7dbf37cc078760031977`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcaa08432e95ebee4ed2beff2c06fdb7c09645a6cdb90e7540f00cca7721071c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9166403fa1a0acee08149acd19cb17b7c68833c2a89e8a61a5656341ca3491e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c69dd0dcc2c5af9fb251d871d66d8716a8e34660a2be83c687dc53be7f581092`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e9e09fa41134f319c9584148e1dfbec99e75d0cb53b7b289c87fbfb77b2fea6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4167407bf7cfdf747a9c5bbe43aa86c3ae87a7dcb7599134c6998127cb8630a5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `82f30594f672a44741b300a8ebff8d81c6a20dc47336f9db2355da5297efe97a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b853ff900f908a76e807e90e7b854e8737ab04701ed70f3ee049fff8fc5c4969`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b9feb79ce7d7570dc63e513c038c07b01da1caceff6cac7a8968a51ddedab7f9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `91f7e210daa42c5c7038e179e8ec54ac014d12e94f3f33f86654161251413444`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `50b36a30f342608c0c6494ed3d8e33a50451f708544791fb4c25f64059586a32`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `939762666208bb4b9379e80eab3bf0458cdda3705563cbc1dd6ed830ca9b7f7e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e92e3bb00cc003c7c9f0b6f036c8f0350a1f27fff45067e25bfe126ef1502c20`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9ceb2dbdb0fb2769cae161a0733b3227228d509e2baa7e677885d9abf1110dfd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7f84f36461e16bf11aa292ca4621acdc8a6c41c62e6b469e7074b078c360f910`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `76685ea4491434423d9452d34a1a2b65909e041888c92dda2a165ead6b6eb1ff`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4ca0c6e5b63f289fcf9e8ef615fc717db724633ea8b8baa1f5ad4a2f3e3c16e2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `63511f86b5b8901bd93dae1ac390912d01b330562fae6005c50486925d964d26`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `04fec4a9484d5c816ac7d051a50cce51f58d1c91fc143451683b35889531a20c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `78b6f3d1490ce1085644c1c045f9afbbcb89288cf360a5a3187e2c24c116a0d1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `09461b40427f7ccba1244b72bec68c253293e34b9637914003bc3117cf0431fa`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9db5667a2e07bfe17f73f74c91654bb64e38ff464aa046ae2e11b7e8304d1e6f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4b8b5ceba3bdc317801feee64982e56a8bd3ab5ad8dcf5345052d113b5699d34`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `30705da4e01fd2ef872d6736ec0ccbcd7a38d17c7bd4d8fcac3c722aa82c3e70`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5e3e06b59f4c007384f3205105d4ab706abda7842b7736b9eabb6aa411268be1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ccefe9c0a3067b2dbe2f01eac86eca77ac91c4dc17228113d832235b718db0a`.

The pinned source swaps adjacent bytes with the alternating mask, then swaps progressively larger groups. The Lean stages use the same width, masks and shifts. The theorem checks every output bit symbolically against the opposite byte at the same offset within that byte. The claim covers the return value. [Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L280-L298) · [Lean model](../../../../lean/GoLean/Math/Bits/Reversal.lean)

On Go 1.27.0 darwin/arm64, the differential comparison checked 258 boundary cases and 60,000 inputs from seeds 17, 2718 and 65537 in each profile. It uses an independent byte extraction and reassembly loop. The second profile disables intrinsics in the driver and `math/bits`. [Go comparison](../../../../difftest/math/bits/reversebytes64/check.go)

The reviewer control checks each one-bit input against the output position in the theorem. Go passed all 64 fixtures in both profiles. The identity and full-bit-reversal mutants each failed all 64 fixtures. The control runs with `go run coverage/packages/math/bits/controls/ReverseByteWords/main.go`. [Reviewer control](controls/ReverseByteWords/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
