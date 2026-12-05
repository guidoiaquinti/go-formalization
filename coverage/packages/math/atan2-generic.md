# Independent review of `math.atan2`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Atan2.lean) · [Comparison](../../../difftest/math/atan2/check.go)

Evidence SHA-256: `e0570518ab9704d8027a90232972f651327f62996f95283210eb42b77975cc15`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `addfb40802aacfc32d27c6610a71e178beac35d86f5a1b6e0c7962dcbbfa7c58`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `849557288cc337ad7f91c362a18b68f073655c39bf270cd10debbb212420d6b8`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d11acaa8695e17941553d29f572c0bd8bdf567a39a92872e485ad6135e55627`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `eb49a6f86cd82012a9b1ba8b3200d94980b34dcfa966ef4cd428b96b4d86b5dc`.

I independently replayed 1,302 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 with Lean 4.35.0. The registered differential and reviewer control passed within the recorded profile. The prior notes retain the independently measured reference differences and mutation outcomes. Previous digest `fc4634e616107b242a0d43d585420a1b018c3024c00f8b10182b58cc72a02ed5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a6e022329e5f454f2e472a9d16a38c3f2e54f4e7542f05c4726f31bbe04ab87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a950f544f97df0caa730603c55c773e5c9b78c19219a1e9728ae1b2c24a1a8c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `815cb9d580d925548d3f82e1ae1623da37ac02e369a63fbf62b4534ae874c5e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff8a49fbf53d12d9cf766726a2aba614dbe673cd997f50984ae216421e1edc6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `167858ef06c6572cebf72168d68699c7afbf62fde57ffb948217d1c98e3a67ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `063489cba55ad6a4d18bec1c59e1162302ae44f3759629e99fa9897c417f56c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a30724b08a11d6ba29afab3a70faf41fd5e5411dc5dea287a8db268933fef2d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb6b42d10bee93166cc47771d7bd4d6427c5ff915db8fc6852c40ef4ad0d9a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32ec4f6c9aa4f3d97537db02ab6a8a84e847dd152bd94d262077a084152b35cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `302348df2aefb6d86cdaf9e5f3b78526cd6705d6351682b0e5d21f8afc7cd58e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1913e60250334c70f3d60875033888060eaa186e0c90f45ecd009c244e81f4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5afd8de78925cc5ef8f52e9353e333455f20f62e5e0b04416d80899251d1f9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12b8ed2890e2f9007e6c6cb31abd646382ff59942e2545549bf97f2fd950fd7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94c748924779efd59f09a800afcf974308ae0c7f4fccdd43f41e0ceb70cdd3a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `effa70fadb3a0c90d751da5c99ea48d1e0f377b4f73f44aa57b49910cce37ca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93ef4da6bdcfa5a4ac184ba466aaa4b03f1a88cc559c3793946bb546f7e96b48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc4e3cc44ae028565d67287cc8d886722691041ec9041e5e6fcfbfb1ffbd8afa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `837432549b2ae6d2ea446eecc1d0b76f74095257c5d9eeeb966c578aa42350e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16ea4e2c5398c8a4438a8a68d0c987db93e1c447eff082527e29dba5b6a92542`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9622600973c4cf5dfb8ef063f52e271ddc6a6b87ea5f9113bd551dad32510aa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d033a3d6c81480d83da93252bd42d8ad4de7e89768591f2168356df271b1fda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa1526537353c634e87f191aca10f2b4207bc5da385f9a7966df95ee13bfdaad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `094096eb23a3f7369dbbeaac8fdc009481ab7f715a51273e2927783603440a4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43a55d46e31fbdf0779fec50a9d64ff9a760983d8377dd9b34169949c705e104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f46640bf998e2624612c18845269c7cb3b2318ac0c7e3c4da7a6ab01959e1a02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c9b6d6b9fdde081cbe1af217c7ab58c58ff91751cb02f81412163f35591a7c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad277885532906f043afb1842fa0ab36cde26ea628972841f05f34d3057d8ddf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `311396edf8646113d19b0adf51cb8f3593fd1b3f7f94fbafe27c3c85baf297d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59622181e58c28cd68d0f5d8b5152a8b029985a6d170afd9b185deae4eb12774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddef49ea4d15615945debcb93d629354fdebf54117389fc1c6e53c86029e41c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81585978a52fe9034664950c5090ea745b80e94e1604493a547a0cc6c309c72c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8da9a91d67615323dbb28e117ad877fc5dcbc1b56aa32450d6c7b467b5a04b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a762abbc9777d49eda634e4c197f014553fd31ccdb19ec71739224c800b2197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0275fc006653d53933bd071ffe5bf07266867a2e4dbd8b20d97f9a01b79a46d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20db357acac18646b6011a89bbfde8e316df5a42a037a46f3a023c2c262bd8ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a23db3c2b80bf0db6197b37bb59c3eaea0ff370068c0010cdcfa4b2d6ec8e93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4664b3990d6707eed469776697cad04a65b3bca80c0e11132f57ab73411eb338`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a18d3a9d4a2ff5aca382df543fb17ce74fbbbaa4c35b393baa97177816a5d102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11212e4f5dbe8a299df88ba645d776383fab974429fee000477fa78af19d4476`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2279c88b06e4cdb6a4208bac4daa077b9bcfd3f30b3fc1fd5a41aaa32b8b6335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36ddd093817f34b8d5d68aa46dccce0e7cfbe5634b889f324b6821bdfb9c7f83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faf89336b350a805dbf235a83f5b1871e430a6ee4fbce8257350dbd1e1e9b272`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef060111e2c9fbe7d6e62a111701ded5896147045cdd8e4aee17057b27c3eeb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8baa0e94c1a2020319b2ead95a9a24f5edd4be68f8c095a792e1a61fbff2a8db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82a7b3971c115aec343a3e8e0254fdad098621b1836536cad6040f8a7b2f75f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `150f8153451ab2beaadbdd14cec78e7876ddf5c48c62bf69a82c7ab38bd6c230`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59427fb890d5fa9d742f5a1082dc65468c88d1e7f128115732d6db76f77246a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29d7666260e05584e424700a7131b71749e683c542e442505eeb8646988dac04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961647234f8ca81ff32418f24b753734b88176b77c8da7df603c82ae77f32865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebacb45b411dba8ac8dd27de09ae4f5c7f02649d593c476f00613c46e9aa6382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `773127055ae8583fa3a84b28ef2f57f3328734b146e2721a02036af2d3af4f62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dac179bc8bb630600f3c4ba3afbed8f1fe6f3d8d7da9b1dc3109dac0e30c6828`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca9bc3c050fa860c75a6a67227fb70dd9cd9c9ebe5e4d2382202a666e79320e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0512c87994834130596e228dab44b611b30aba80911cbe281160485bb76c5f5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8da22fc7ecd8b5ec7b36df5268d92aa220b34f28e8da6a52f00d48f720e6cda4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c76614b7fde5b3d671b60fe9667e74415545de18e180619af92b98a09ffa3dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24f7ee74fc10f88f1bd1f560d0bb0a326814eb9124eaca5819d2c62ef68ee1e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `999bf1a18220ec70706fc7067f51f7e0115ce9849d3f14bd4ed9d1ecdd59d5f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7458cc14b15e8209c897e975ccf193a5322b7e45ccd39a3055598405ba4908d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58f83e1454e0c366bd34622fa01b2ab046d3053c247b00eb3c71b4169538be2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6bbb69619df44c36824d9fab0756ffc418bbb02cf3fe46a4aa0dafa53753f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `805e9ce73c18d82886ef57527e991e43d355edea10b1f96e8c2334faa796cd87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `196fdf88e076152132e0570f0e972ecab4bd6b24130b42580708b6d4dfff54ab`.

I checked the Go 1.27.0 private entry point against the shared Lean model. The pinned code preserves signed-zero and infinity quadrants through ordered special cases. For finite nonzero inputs, it selects the final quadrant using the arctangent of the rounded quotient. Lean preserves the resulting positive π for lower-left inputs whose quotient rounds to positive zero.

The same-package overlay matched exact results on 1,302 boundaries and 60,000 samples with seeds 17, 2718 and 65537 on darwin/arm64. The independent numerical reference differed by at most one binary64 encoding step outside 3,533 lower-left zero-rounding inputs. In those inputs Go and Lean returned positive π while the reference rounded to negative π. Native amd64 remains unverified locally. [Potential finding](../../../FINDINGS.md#mathatan2-selects-positive-π-after-lower-left-quotient-underflow)

The independent control passed 20 direct private Go fixtures and 40 Lean profile checks. It exercises the underflow tie at an ordinate of `-2 * math.SmallestNonzeroFloat64` and an abscissa of `-4`, both neighbors of that abscissa, and negative infinity. Losing the result sign fails ten fixtures. Selecting the mathematical quadrant in the underflow branch fails two.

[Model](../../../lean/GoLean/Math/Atan2.lean) · [Comparison](../../../difftest/math/atan2/check.go) · [Control](../../../difftest/math/atan2/review-generic/main.go)

```sh
make verify TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/math/atan2/review-generic
```
