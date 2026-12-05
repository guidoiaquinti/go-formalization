# Independent review of `math/bits.RotateLeft8`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem maps positions using the signed count modulo the bit width. The native control distinguishes direction, logical shifts and reduction errors.

Evidence SHA-256: `aa6606ad6f5631bd59bdfa76a3e7fc3a6248188d68bad564183ae186d66b8c0b`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Rotation.lean) · [Comparison](../../../../difftest/math/bits/rotateleft8/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `61853517d68ddba0f8ad563d0087bce44fa71e9532f33620bc61d8a431a5e35c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c90ec2e99afa2897191a0d6b3370c088052fa4c9ad65f337d8045e2797aff33f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d3a40e94352f0a68c912912f412a8653601a3320fd4e8d2d1823740cbaa0462a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `8df4bb97fafbd390d80e3bf575a7081559912d4fd04c6c79f5d0f7b1e0ff6748`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `1999f7ecc1e131e20c59d4160dae98804b4f444042c5538b41ae3de937bbd527`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `e73c556716803b9d10a642e352f10e8d5aa9cae6b6e686c2e828a5b10cc1fd08`.

## Independent review, 2026-11-28

The pinned Go source masks the unsigned representation of the signed count with 7, then ORs complementary shifts at width 8. Masking keeps the low bits, which equals Euclidean remainder modulo 8 even for negative counts and MinInt. Lean uses that remainder and the same complementary shifts. When the residue is zero the whole-width right shift contributes zero. The theorem fixes every output bit from its original position, and the independent Go oracle places each input bit at its rotated position.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 5,376 boundary pairs and 60,000 seeded pairs, with 20,000 each from seeds 17, 2718 and 65537. These include every byte with every rotation residue. The control exercised nine fixtures, including negative counts and integer extrema. Go passed all nine. The shift-without-wrap mutant failed three, the opposite rotation failed four and the magnitude-of-negative-count mutant failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `acb5600aa86e83fe4b60ffef983699ef6c96f7bfd91b14fd902165f550ea1471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15d76fb003273dad1213c694fee458586056ec819a320f25aebf085defedb92c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a446c58f84e7ab1482d4089507a4e1f6508a261088d61dfbb6f8bd35de4da903`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4d7bd26669d1542d7142cb6a0fa3c691cedf703f5f569e80c0685099b327aa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `563cb0cc041829b11e45d7082e82a6d0bb8832436f9401b5906db811807f0540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e02b9e01b0ab7b5b3934bf9c16c15b46f49343485d38126fcc86be76c2bb2f63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5832ce9aa023b96484f5c2430e62c36ed26f633c931496a29ed13bc685bcd78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bb6082a58fdfacc792b6c7511eada8e46b2b3cc58d54361ca11eba99be4d2d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89630039ce8491fea09a103167b0c48b4093edf4691468715e3f771dd3ec18d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2fcd9311bbfe93d565d4a3ec033673192dc64e6a52b8e4f21279c949778af0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea2bdaef3b2e5288ba748a19d163c8bda05b0b5797f8862fd306f37685d40e5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f1f0246eda9ab3482c59c49001523e76b522669df4e83efa0330c2af34fc44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efc4dcd51fb75cc9dda1a0da773e82e33064303bd5e983d361049172a41e39be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e04597a9b9ae9dc0336aa6949bae3312b98d00c6e61ae7f1354c0a705e6d3c4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c9b95f22429bdd08e602946c9f7ba2388a39caf8d7b77cbbda84d522165f998`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d7d0093927e8bf2c8006dfbed01cd431adacf4e77708b1077a98653d56b319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `835d3129157dc061c93482be9580b1a828340f3c0faee5a1064c50627d2456c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a002012c52297b1acc3c80f54e973f2aaccd12de119c8b68a6d996e5b318f88e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a312f8a42a8431a946df3e8d2d7082308be152473cb1b2734c24b92e613e46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e58b93aea2abfd5adcf0c7be514ac1c0b827a08386f584ce2be85d2bb747179`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39bddcc008839a8c5daf3b9d4be93199a9e29aae925d3341817a8660ef81699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4350a3253e1de971d9be1205c4bb266cf99e1b2bce11f4da1ea369febbdc0f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ead47a9aee5b1c2d88c3970a403a1bff6b4277c79c631383f53f49c98f5ee23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1366ce3ea8605315027901fea96a6903eb511bd9cdb9bcbd6c7ec280a253fb1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `202bb2864f444b1c3cd38ea078fbf4b9d48767af83eed4157a65479cb8854973`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b84bc880c9db94be39f8cb7b503b8d5f6db9b0d7e5bed280903afa053d6ce127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9be1be29ae638449bb8e264775e6de8973f4635db86c2b2efdd5de1ae50d99b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1acb2486e9a1357ba4399d3e00af1f922b9de71303156b756643ded2dbc86a2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7230bf5b1606844ac3bf89ab9bd6091ec8902c401eaea10b63b80a95341f644f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3837fc60b84488b3da8683f343a136ed7830bd04bb2f81f856b567549d8d095b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd86c49201997e3274f0e7b1b46698d0bd704c3bc4b358ecead05bf2d235d275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4876e08bb09d2ba3237db4828b94789a2ff5c6da59442ff6d1e9a9466bd0412d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `477b7f66e553d37b662ec3932574af6689f67722663ee327c4daad75def62727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ecf29ed61b908f574c0495826aa14ebdb08394dcdac37849fc29205f72273ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fed3a8e81291b5bb271aa6db32ebc49db4003e7ff58edbaae19316ae551c4039`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce950b145eef2a30ca21a9a553f2e69431a88308f2971477658ed2b0572b979e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c77c7586e4314b6286d2519ae7259a615101cadd777fc57cec024701cba228fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7427126730b51cd220d0a2c71caf7b24cf530702938d8c89859b104f8bfaba26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbbd47b0a907e694e83dcd0b29ce937cd7674992543a2720514d782f96e174f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61d6be2fa785ef5e91ba575e0a2337f02af42cfbd82c846612d411b0b4d7e09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `051277cdaad2dfb3fb356f9db3003698eabe1b95d556d8d03f07b753e7982144`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f255e6e6d032f2362d973f2f1975eac5c4667e92a1d6554bd87f3d0e87576d07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f0b205266f46cf1d303a75c5d010b71898a3cf19eff24f74da99f6e66d1412f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8c1282159a17c2163b41968f57c79115ee99a3cd5fa5efbaf718403ab8b74c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bbd99d8251ee5a889a5d1831f7f62286a7abf41650990108533e2b7619e98ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63989f0623029a5de2eafcedf9bbea29bacfa17d4ca65ca64afc2cd76adabeb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1818b17dc2733c82ba296c71bacfbdf0d54ae530a6520392433eab1e09c6018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d72742e0d0bdd531c8f68be48ef8e2f1cd366f32ef2d44d2ea56889605e868bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b94f8f52348bf2cfc9060a61a3148ccf2e7dad96ed9e04ab3f40b8e931cdbdf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `383aae8b5a2533de36f49d43f09f0dc3215e82f5389defea5612e4668f5c2eb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23b2c8e2b8f67ca9f2d04d9001865c6fa07833198753b9ba15d9545c9833498a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7789658df1ad62437556701870d8bce37b1ea026da872bdb42e5f10fcaf0e880`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b5c4eccb97762a2deb4a2ae8ae9556a490eca575be9866f7d0445b3168cfc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8066cf540967f72cc499456e7e6b9a5111550fe73452f40c6b191beb4e5e0249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6179b46c86a7bb446e9636b364999fb5075346f7e4253937f1c82cd39f64f8f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d89f1d24ecd0dfbc527119df5110a3a2bbd8f551f52cdb5a87db4d17fceef651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80e563d12652f13b24948fb87b76e76486f7cb91fc8c9de6612f003acf87e0df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22a5823c3199578bb4638d1a04c7de7b5d4a4f81fc6bc7d5d90db574dc9ee622`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3133a8baea1e8981d7cdb0d8f0553a7726c3fdf47fe6561b8abcfc9daf2a1319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af08a07b9144767a2c7f14eff4b7442102856719705163f04d62c7129278e612`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e348c3c143b9f7fd969066f0d42fd1b81ea26e145f36dbd7110082614c6d46b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4303403a68dc80dd04e12ba4790a3885d2d6a391d06482a5baa855dc4e0d9510`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19a5fa33baba21b42accdbde19405c2481f17a2cbc8c6b540af033d4463074d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `039aef56f2bf389450765b5e747a620a3c105835f0b36e55ee3d373f79049b55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4fcdb6e9368e36432504e44b4e7eaf86ac3bc03dddfdd9079c9c41f0bad5ef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c6ce2cd6137a6e3291cf43cc73c515d87c9714ac076d2beb49e8150b50bf818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `688c2791780abf06b7c8128285e6008bc30f1ff7d2c29c99dbfb3d160e237bd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f04a68bdc000b9ac3983bd7384f88c91208d3cb7c5fcb294491cf79a1ce1278f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a27c075f1a2669a34b2e1299e55d13fa84a63d0cd6313184353fd7fde3dea557`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a985d0e9a6ee82d0a743b191dc95f469eeb0f5cf4f5993a06a64f388302077d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e6937009d3b8d87c3da62f38b12e72492371f032ca5a032be69111cfd20243b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ea6c8eeb0ef02ebc26dfcad5acc9bdaef3f07d758f9d644992b1201b8bb5da2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74ab42cf182877892f7ccb4980da445b58cc78d31ff7535a0b6480682dfdb6d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f5e1b3a30ed6ec40bd9308f5c6360f1dc432368e6d825a4e185929ae91eb5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6abe9f3eed22c9ea60042bb1b28ed1f26f9ea744596890044a5cd0b0a2d7168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d41b6f0d47de36be60514ba14b0ff595af700878d0c9580fc1d20c51533e942a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c6f5f72d7fbaf882fab3d1ad9643fe64c99b37a910a8b169a660e9177be619c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b0c44d062b873ffebe0df0bd098b00dfef2e730e7a20e6b03e632e7295de0b8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1f76ad9ae998001e42b689350af422195fbbca80e6ad0774fb4c91881db0e2d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0319a22f0b139d9dc0f20cc99930a254a4fbcc18da58a845c0a3dfdd1eb0f0f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e51d4aced4e4ad32b818ba00d7a86575d57d1edacd8b4f449917e7873ad797e5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `008c84b653049ba1bc8def8d28d1602ff04dafbe0c3ceaba52a4599ee505fc61`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94521d8b871f170ee7a7277597f4edf6eb7c0dcd78d13fa1ba5ffbb282842d37`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50062304c4cbc6ea35f3504d143370a2109da448c26983c4bccd3d8fa4f8e231`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d030416e8ff61238d4546aa501d60f97ad88e1afa9a6a6ee9e0cb38af13b5d83`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d32f3c3875d0a98f6972e0c6d8aa30141e9a8bad3ce7f0cad3386c87fbb54eb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6715b83ad624019aacf70f874676c61d50ceb78d6b8ccd4673a43afd008b7d6f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b709a75df50e5914aa341cf49c7d4de74341dfc5723e0394729779b1661665b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce5fb0c9118c7cc2b40e107dc8024ea1912c468262e5d6aa8068e607f12394c2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e3af5f64cccc73fc76317c704c36ef5acfca7901629f10926789be5b7a2e18e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1f14cfe45739be636f3bdb5145da335761a09caf257a719ba70b9c55b88a9d5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `638f9377823719b557343ad3fc373745bf9811abdca58bb5962660a126a13db2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de308482339ed990c2d33e1365886dd79016c8a283e01857663f672892b6f8e6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2fdc16f876dc886b90081bb479b87e911497e8c09d542b49e73305d19bec3ea`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `13ce008998fce3dda9fd5f3628d2e5d423f1ad8ca515f30ae99b360099481d6a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc1303a38e104ed5d781cf7bf7b1aae77e1f9e41f6f6741d077b49cb104a2594`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b7d360b81c69173cbbf5b647790e9de2e445cc4b081bc6d3951b805ad66ef40`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98edaa05df757b00aa42da4e30ddb27c0c821b45709d01b44d9295c75f586808`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2911dd0e5f5df3f59ee7d064930a4ef22f8b12ae9a12645f589bda51c339e7bc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `815fb44272f22552385f436a25da991acf7cd1f9bf0cc1d709301bde8fac5045`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ad5b98073ee3135e345651b19342a59a9051cebfb5d3b977975f50d79a88589`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dcca31216c8fdffa129f251814e8f9bd4ded03c07c5b8a4f79612e287053ad3f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d925a3d1a90f4d73ae49d6d33ca98ff5ac9d68c58e9a01c1105840420364cf07`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b1ee67ac15f9d5913a3dc423a62fce4384ad1f0613c00b84d478f21d27e32f3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f7df66a8af7279a5a4065c6d305c6e36005fb0edd33478ff47369317db7e42b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92ad4b721d42c293abd4f3f0a16cb02440dcb66c1238109b4833f547039290b3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dace70f388ff532dc45d47a2617370f7266b64a1ec0ce7b9d9810a4c9e261f8c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96813647307b53e60d12bbd94b6535b304665ef932d650c91e3c542379c210e4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2c09607c3e2c34a5732c09bcae9c828cf3746d76c4c4e8be47b4299b4724617`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `589ffc2223a3341811ae215f25041d0a35b391b0294fb57207ae39a67d501232`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1a0de735b7069f6fd132f0b4025bee8689db455879bb60771e8cc0a3dd58e974`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `00b9c4835b79a716fb7e43b89edcd3214ede0f2e346170b30f21471bfd12d5ab`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f65e5b4cecd8df2b547ed30c3d23d0ef4eddd3745efe6de97a654da23edd9f61`.

Go masks the signed count after converting it to uint. For width 8, the low bits of that conversion give the Euclidean remainder, even for negative counts and MinInt. The source combines a truncated left shift and a right shift supplying the wrapped bits. Lean proves the exact source position of each output bit. A zero residue leaves the input unchanged. Timing is outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L184-L191) · [Lean model](../../../../lean/GoLean/Math/Bits/Rotation.lean)

Go 1.27.0 and Lean agreed on 5,376 boundaries and 60,000 samples per profile on darwin/arm64, with seeds 17, 2718 and 65537. The 8-bit boundaries include all 256 words at every rotation residue. The oracle places individual input bits at their rotated positions. The second profile disables compiler intrinsics in the driver and math/bits package. [Differential comparison](../../../../difftest/math/bits/rotateleft8/check.go)

Go passed nine independent fixtures for this width in both profiles. Replacing rotation with a shift failed three cases. Rotating in the opposite direction failed four, and taking the magnitude of a negative count failed two. The fixtures include both signed int extrema and multiples of the width. [Reviewer control](controls/RotateLeft/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/RotateLeft/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/RotateLeft/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
