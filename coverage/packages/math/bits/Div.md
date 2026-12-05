# Independent review of `math/bits.Div`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem requires Euclidean reconstruction and a remainder smaller than the divisor. The native control distinguishes divide-by-zero precedence, high-word arithmetic and rejection of an overflowing quotient.

Evidence SHA-256: `dc016615307e89e885256ad934c6d219a1e4eeb2d03e8386138936cce713e114`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Division.lean) · [Comparison](../../../../difftest/math/bits/div/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `eed70299fae22b7dd523a4e3cacb2f7e4509eafd9d086d366c4aa5f70ab6da87`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4381ed6d757104dd7fa76a835cc1f4eccd08fa909557962fac4d238183147ac6`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `632c9679779c596f66b5f4ef5c81e83dddbe699d1bd6cfcb3b386299c6de78e2`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `fba10a18d400a940f887f41e37a593bac2eb16adc24ee9382047c91905467672`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `fd819d7075ba2dbac65a8d4f7d02b0338fa5743f52db31ce9b7bf7b4fb9de408`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `f045042032161a53fd68f1b267db2e139296204c2ff584ff5089a5e826f60894`.

## Independent review, 2026-11-28

Go dispatches by UintSize. The driver requires 64-bit uint and calls the wrapper, which delegates to Div64 in this profile. Lean aliases its 64-bit observable-outcome model. The theorem specifies panic classes and the unique quotient and remainder, including the reconstruction equality, fit and remainder bound. The independent big-integer oracle calculates the full quotient and remainder and uses quotient bit length to identify overflow.

The differential and controls passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 1,728 boundary triples and 60,000 seeded triples, with 20,000 each from seeds 17, 2718 and 65537. Go passed all seven fixtures. Checking overflow before zero failed two, ignoring the high word failed four and permitting high-word equality failed one.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `44f949164760c959fce98d25660b3c8f47b634087a076f15531256b08a30bca7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88d13824452da85ea3080fad64a199459745af37b19de04700f47bb8b74401b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c980b4536c3a56e9a4ae41ab3ffa321924fa5705a21f71a8b257356b321a105`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d960b37bc5d46f322668ec4c0f069be2c8a6b9c0b4442fdf77067a5a10a05461`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c465c49220cdf950b197467f80e65600e39c4f04868ca80e2b80b3e55d25b635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6150845166024c4f44dc3195d043fa8df3199987dda6dfc684911368fdd8838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9265aec4e9949c4ea392f391ee01bd45f3ebd4caf37f22d0fcc60762c7031fb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4de1202ade3fd53dc14f832e46fddec5dfb7c96dd12dd2ed87115ef303fbcc47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f70147260425fb8fb0209e0c2604632a7e5d022ed15731bef4c699a4dd6cb78a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d15d145dd04d9ead88219d8b6eb499f4cc1e7e9f98ef8a8fb33f6ef9f3886cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc73fde0ede0e0ea5b79aa40e68d56eb55fce4406eb7bcb6fe213acc4de1d5ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `460df916e74150762e7c54f4bb72ad5f4eb1546edbf10fd692e2f4170bbf44a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30a38c4e1e6d6c3064f8a5bca2d4f3493d2b6ee3df8804f1ee2615060d830f5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `552d43513976aa333281213c0dc6c943e4220d68d6890b56015c9e98399f2af1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85f78c2b443aa54586c99c828cd270d5b5677fbbcc7e1e048408450f37a6c416`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04f71c3ebc57282d338540541d4476e107f87ee9475dc8d36a5f582c61433a2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37915eb7e9ff736f536c19b15f864e069f71772a83731315cf534820705a3056`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bf2ca8ceb247037ce2540aa4b304167ed239352a4c9c18786b6cbc2140d7ae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `483e5f9904fd662b9e6f1dee2a0287d1bdda1847531b87a73069e3d8571be507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `038ae2ffc275d16f76d60326fa20e781a46f9345f7cccf14904d10769969621d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1c5e25d4f1196c88e6d350dbcd75b7db358403b545501fd6dad37bba0f13fa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59afe7881548ef055430c639a8cfe51360cc62f9bbaa4ea39f3e4b2c31091f79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ba3d70fe752bca861a695828d2ae840df367312c7fa8b472d5c0913b213cfc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f63a9c11e566cb0578b530f508b2cf25a7df6740af7af67c8c76c0db696ce1a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcf6cc2cb6932a73d194f131119b58d7bea7039f83f4fcc6023834c0d43284f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9005fc619a94b44cda04e0796d4e114fdc9d1c2d88eb1590041fb3035acbac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c121e6a9fa29e8fee02523d19dd8eb767da2ac775281ee994caa82c8cb85a31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eebc19dab2df4cf8a558e1e912a9b074e3dd488fe02e03cd299d9ba2fc6e7ee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a54d1e9c0e809ceb47229f0e30511df8bc1130078d36c390175f79f2fca04f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6bcdf76cc6840f2185ea3c5cc2c2e932389803412441b9f215dd6cb24928992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5dc067441c123b15b3a4de43cb441a668c8fb403a08c71bc86dd00f6461eb21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `541b42bb77239d2a9b67e012d83655b08cbcaabf9b91d1b5114572d0c99000cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `455540f02822ef856f345b011d5bdc5206dfa3cdc6b576429159f460d9777df9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8743d3a26361271483418413007908870ca71d2fe29c68109894ffbbc5a380c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `505df6aa70a295e0913b055188d1dd7215d72d7df807e7c04531fe0b96e50a2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `353fd607785c956e78f9ae947bdce854bd3248c8edb71f90bc84f2b63e34dfd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `929f9c810bb497805e8747efd685f0b0800c22eb648f44e540fcc29f5356c4a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d93f0941f8f19aed784fa9af6abe6089c5a8974d7e2546e91638abe41153411`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ab869a57f87ed226d2ae9367dbab24513c8437f468a3d69100d042c5c9b126a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4385123952cebcb1084ce6461c3b68dd21b0c882b1d38080fefdb0aeaaa6b7c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5019018af3268e83a129ff648257b21f1de0ca547f13cd06611b8d2baa6352fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `411a625e993fc1e489d6df52bcb8a2d243d232cbe185b1fe8eeb20a964199b83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87c498609893fe80985df3e002d20b71b800a31b792689617eabc7e214a0b3d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ffa3521d56b50b12aebeb3c0c1aaecf0a3c1329a246d95d5fe697437df6a88b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4a738cd71d72b1cc55d4b36e543aa07f34d2164385ad49c0105f0dc6b1cc678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9a947a562a3b998a0aba690c28e71e7d9e5be8405d809b74fefccb1e55c72d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75d33397a7bf998519ddaa4c4d41f53ad0f8d6ff5e230ce1b1c050e11eafc58e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1791c3e4d2782744a03ad824b178438aa59548c27b0550e7089da91bc4ccb057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `168c4b4fb55d5317f3c3b88ecde621f18e12b6d75cfa5ec9c1f7957b582448ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `770f2dca903eed84ba257e493119505d8881ae74a93e4bae7cd810f582cfef6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37f0b1bad348ef26ea3c87f6eb5f434eb70c22e0863d6c926ad2c1f5ca7fd1e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8917cc437052e4213cb841441e5ce47dd767df95e2dece3c83389cb65d065448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `483e6cb8c9e3ab183423ae053f537bde71a7858c3ae143c474a29348e2cabf7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `640b6eeb20fdede2261eda19d21e0a6eb229fbe61c4e49ac5feb8330b31cd4ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77b957b860db3aa044127aed8e41c847fd780f5c772ba5d30e4d547876d7311a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4952626db4e48c46a78827865c9a97e43afcf406a1355bd8e02d2be9af4994f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68de26ffa31ace6815a9bb96d00a6d713af0909d0d3a9c6c5347fa69eed8221e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41f7f1ce9bf74d6c4af1a7b5c5cf892ea5762ec002c1a6cdff9240f3865145a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea802e93687a353ca4be013253d3191f69aa26e6213004ac2b9efd31953b3e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a7cb8b73ea706f696f9f4cde63a61f56a5b244b2078442c63601f1f9366ecf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d710e1615eca31e56105efb3100739772954a4f2dfac546d2f47860829aebb29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64b9749d7b9e6cb5f6a80306577ce9f794c3fcf6e27906e055478913b6e9d541`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10b1aa4b38e45ec02dfab3a828ae4f102e465545032743bb968ce299835cff86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bfa30a41c6a78ebb69bd3eaa5cb2129c95b404209a7f8305fa916239da2a945`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e325beffa7711e5202e74f5a681cd184d98d320354f1fdb0c1cf6b894d948f0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5c601ab96bbd5dce74dc1391bbc183157c2fb63075d11d0dbed51f372dbd852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c9e4712d04cac35030e9f44694e8790b1ac80fed94ec68df26385babc25bdb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0722d6a3ba91c8501f974c521eda357b00ac8a4ea63e58eb49ead214395b6ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c9c635020fd7b3be182375f748a0d8d999dde6f33f5466b7d8233447ca775e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ecd5d69871b313a40295714ee45d2b0efa1490d4d7eaac53c2e542a1bd8a5f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6761bcde40db61b233c2879c6e23f70902d204e51bb1f30952fb7a9b7399dec8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53fb90bb46997bab3aef6f3ce51c3e739f6bbc854d6c771e50cdece9791399e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb6ddb4e796a27e0334dc0cca49bbda7efffe9c1e58598ebbb9862e5e625ba9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d7ae7bd4b7aba486b2d3065a6efe936b0aed401a7a9582e7e0babd9b135b66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d014c5806afe54170f523951578230eda0d865be04a3fdfbb715ff7cc76bb73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cf48f9350a16fac2af2aeb6e0a6c77a7690ee9b83d567b002567c2275b8a5e0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e59e880f922452c4ca308741c29862866224f1f6a4b61ddb6798200dfea5d57e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `756e535c4107bd378c7d13c2deda6776d73136ee1cd829a6cd4b83963135b04c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42b1bb5fb23a593324f7dafe27decad35b28267ccf86fc6e8065d56d06ff2e05`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e35f8fb46a473ebf43879d335513a0467a7b9e4573edcc23a3a3363428fb1ac3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f1e354d0bd8533df493c76d27fb3df19a5c200ab198873e75ecf3e4fdc2719c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b92f8d6977d05ed29592c186654c10bba9775cf23ba0fbea50ba78bd8cabc9e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e012b3db3c39fbee6331e8941be1644e0a211a1db4b1c8b736e1d41235edeff1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56190a755189a6e6d5806555f89aaf50451c3ce17724118d17793098fdab9f14`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b13bc7ca6403a142b797c0e3c8c10180b2bd02c5c37fba2597fb1f4d47e771b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e0ef1cb6ebb258cbe8256a4c80af7b18d20d8fef2711f5132893e4522eb0b7b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f06bd2e7b2c09dc603bf9b1e8dda8ca2be5f85e62a1b5cdda805d9d1e4f5f7f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7cde2119731de419b8553efff788b11e73857ef24b3ec59a8b635324ac88ef86`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0ac9534a8a239fb13e85ec6ab07b386d3cf265d0bafe1b4ee34f44be7846914`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a05e36958d23babbba7024ca4791e08546c80570af670962d539954cbf61b617`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8fb0c874a2bede45fa247bd49623d10d1d719c4209ada10f0464f8c9cb6e6c7b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6afd6f96347a6f0e6dd7fb3227a03bd7e021dfe8f7f63a6794e1e25240768773`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64f9ca1bd10ea14150959046b30b79fa2f5fd9adb62ad721d8d1f457490929f6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff346f04fb9711262a8e2db321c1c735dd4c877fe6d94c87caec4091dd53f1f5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3bb46122eee2f8327108ecc04f5eacd8bae95c0827d4b5d2783a815c678481b3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08b8ba52688e0ed799a95751927147d52d6141c24e43021261518634501a9224`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84f597570cbf65646a0978807ddd17dbbb8c8dd656b8cc9a38cc0b0166b6d8b0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `71e51d5852776da2c437fd62801098dd8dc4e79107a056f147d3c335405c8728`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4354bd195762e971f0bff87ab984dd12e606026d15c707e5900d7580bc351895`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7898624863eaf62a089aad5e2f3fab2e1a5855239b1842980ececfd7a9efefbf`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5dff02f039e960b9a4e9617cd935d42a12f9c256997cf60c08102cf3e6c72b93`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44692ee7db32d99a99db43224034511d6682005cdd71eceb1c235628d596e3a3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b31f55459dbb55f909bba9c7e668b6fb7952a3dcba77c3b5301ccf4eb9e27a45`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f65423b9865a3907a16a7109585ad72a5088e6a4c048fb2394fe5daa87cd78f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba5863105ad93716e9c599f9f97323f1b0e261343168a0db987aea7452ed029c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1902861ef0229903852b3680d8a683e271cb1c345d608e806ae85bed4a6c83ea`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2cf54856817e2301a6491d59969feac7fcb0c2205c6feb514892ac949c53fc9c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97a1fcc1e241bad8fbff512958fdeec893903483fc417911d62091ed148576d9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dac62dbc2c1b33f685d5cf94ddd49da7112a206cf073bfc33d38f35abc2d9eae`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aa3b5ec8ecc0340809f7941308fb141875dab0ae5dc0eb179d4f299e8781a3a8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9dd86b82226a39ff0a2783ad0a5c01337183830751ba4e75de7bf460c4ac740d`.

The native wrapper calls Div64 on the covered 64-bit uint branch. The 32-bit uint wrapper is outside scope. The model abstracts the normalized long-division steps. The theorem checks the two panic conditions and reconstructs the double-width dividend as divisor times quotient plus remainder, with remainder strictly below divisor. These conditions uniquely determine the observable result. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L488-L499) · [Lean model](../../../../lean/GoLean/Math/Bits/Division.lean)

On Go 1.27.0 darwin/arm64, Lean and the arbitrary-precision Go oracle agreed on 1,728 boundary triples and 60,000 sampled triples per profile, using seeds 17, 2718, and 65537. Both profiles check exact quotient and remainder words. The panic comparison requires a runtime.Error with the corresponding exact message, either `runtime error: integer divide by zero` or `runtime error: integer overflow`. The fallback disables compiler intrinsics in the driver and math/bits package. [Differential comparison](../../../../difftest/math/bits/div/check.go)

Go passed seven independent fixtures in both profiles. Checking overflow before division by zero failed two, ignoring the high word failed four, and allowing equality of the high word and nonzero divisor failed one. [Reviewer control](controls/Div/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/Div/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/Div/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
