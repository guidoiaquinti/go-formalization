# Independent review of `math/bits.Mul64`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The control detects an omitted final carry on 97 of 256 limb-boundary pairs. Both the 32-bit-limb source transcription and widened reconstruction are checked. The source guard independently verifies the transcribed Go declaration against pinned source.

Evidence SHA-256: `fd16c397532259d2c70b69fd026079c36d6b03f314c3ae3cd7b129eb2b998d4c`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean) · [Comparison](../../../../difftest/math/bits/mul64/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `e85f56afddff390a54c0a0489dd06937f49785437a793fea8ec546a46fe6dd4c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c5b5c37c1ad15dfd1b38c6cc8974729aeb8c6c5ea3b6c6cb378b4f7a22389867`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b849e063970b2a3d6505cf6b98cc4a37ed22240a98597c30ab18941c4fb0d93b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7591b5970724a3b9773aec4018ab56a39f161dced88fa3f197c243f289f5618e`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `fab16ca682b29afb92b450860e2007873cd8103485420ecb750f9242d55a493c`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `8227f4126ad95499d716793f27b4b20813ccb61e59ec356626e1d432801ea2c0`.

## Independent review, 2026-11-28

The pinned source guard passed with `go test ./scripts/coverage -run TestPinnedMul64Source`. I compared the 32-bit limb masks, width-preserving shifts, statement ordering, both cross-products, shadowing for the compound assignment, grouping of the high-word carry and wrapping low-word product. The Lean driver calls mul64Source, whose equivalence theorem covers every input pair and whose reconstruction theorem connects that source result to the exact product. The Go oracle accumulates shifted copies independently of the source limb calculation.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 144 boundary cases and 60,000 seeded cases, with 20,000 each from seeds 17, 2718 and 65537. The independent 16-bit-limb reconstruction control found zero Go failures on 256 cases. Omitting the final carry failed 97, first at x=0x80000000 and y=0x8000000000000000.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `dded43825ad6d1298798a959d7b9173f120e2a94ade743c2956a097f76c15c39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a09c5663e53fde61b6b623c551936a83f76253b8c0f9c4fd35ffc27162cf0e24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8baf045de518d45a78ec876521facf7729ae355680a4a925627e68a2567bd0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f37f69fb494c2eb2cd05508b0f38ed8e67030041b9c90f8e6a1cbffdac63308b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a2b4a21b64f0222542b28c78332e49986878a447d25247f0a9e84c3780c3979`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df00f35a0aef6579167e4d3543daad06eff4b8be79d233d1f82f825586fe59f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b49c1e767dfacec6d7839f0c5de771824793b8db8d32f7a8fed9267ca90ff08e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3a0d38076d621eb18bc3d9e13fb97b4c978cea1a397761678efa9c31abebdc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d2407c204652c907967b801fb665a7532421e0cc64c503ca38d66c7b7a3ebe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae11c68b5235d01109230f87c5d13f591ea70119023cf7915a4ef7f6eec10b95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee8a63e67e9255d7fd8bfb9dc439b4a4672afd721fa63ba476740a9164ede1b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c293eef442cf553ec3af178ab45b5a1ea427e32284b61ba820ac014cda49bd00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fad3a8a2a6b5a0f3c44a07f2a5ba5d74a44355ec35339c81b75957143f1461d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33ab55f4cb6096d73f8e8ecf973a62cf6250697509efee3f7f89d469a741965c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a15f04446c78584a09fca1af1dfcd348457f734f517eace9222aaf38d911b8a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10de81f33f31ab3c1081b50aed456b834478a22c501f894624e94210820db0df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c043480d8a49ecd7d6cd60890cb12c90b83a88a2aae5066e1a1e52181d6b7bf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1410641038701afca6bc282e173b7623add33546c0037dd3b5cf657b80c96114`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a26ac4c31dfa49e09820ceaf810ce89ac633dfb43d64187ecd24edc8a71bfc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e3a9c244cd9320f68cdf8fac167089120b91dc94de635b1876c180b761d0382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `378338a7d06a8e9bd3a2578f168742c9abe7a83f90c4c53d60edd6c2598d79dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3445eda8055cd2c9c00632905d89884dfae4760c40ca3b134252c5937988b244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5e8cc21304359621b000046b9c62e44f49ba6cbdf80a196a9b82ead9d14fb2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87ac9db426809ac778c64dd3e9ed9b2ee77636431411a8725186b6ec2bf44ca4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3da9971289d9a862169411193ae2e3be4df36d6ecefa3b34d8bc961febb22df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4197a24e94f6c274ff9cba012771e1ed8805f84e53915dab686477858932ba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `039e006b3bf562b7e517ef8c3995ac37aa8b995942793a9d79baa91ecf11ac2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e764435f6e6417406abed612c43731a6f837ffc5694e242a6673c90712101c10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `130cfd46cf827c056e3e7692d37a09c2ebf162cdf6b0a56d0fdac0906c3b6452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c29ab994e72dc16c8bf24723df7374cb30983b2c153d53c2718ddd00be9a520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e01a94d8c1e91f589a9617aaae38da2b402241c73f7f5b9acd3ad59214ddd65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf09653bb543a76c0b9a037ec14ae04dee718b5fb06fc975320a3a43e8836414`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d7fd8ce2052afdf0784797527b5378ff4ccf6f02da1a701f8ef83feb962c90e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08c14d2f16c9fd598742eed016e5775c8851e7a92a81019e5c6fa92fd87d8500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8969ae2173ba6e90eea294a9cd9e4198557fc470a8f92ae93704281b8f2904d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d8a860b10bf3af7c5e674ecb1c493d8d507177e7e1b579e333d0ed70def136a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38a89759944b025e9f5ec81e9113cce3f3035fb58a184a1c1a95ba6300d42b3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4d45dc5e1c7dcf9dc04e110bf99712764c024b985938556cf9524ffe7004a3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acc81124f9d73ff53902aedad72ea49c01cdc13cf2361cff8cfda5e141293b5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eadfbed33ba1a01f3c38bae6e13cfa5cb70dd0064469ca7906894390c3adca8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dd3df4e60c006d156faa610131a961245b1224680726171086467849b30e488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8fc733bce3c0b1ecefb238444b6bdb100e0bef1ba4267801d206042febfaa61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4874fbfaf34ab6ad117ad8e17910581a439ec7d4ba61a6c215685ec125534713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11d23a7378cb6ce1ef79f168bbff7bab7fdd1be32bb946991a443b275ecf2b4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e272faadec2decde40ca7b2e7a57f4e91dbcb87483d8db3252cad19aae19eb13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c5d4dd282b59f961844c0b98d5071b7c2ece365f8abcde0d06f0753a2900e11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df80bb988b8e22ec6fd50c492ac063b4c1b78275757d03421ec56fed6bbe831b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af9160d122bf4fdb8b80c025d3564be709d77363b59a073a2a28b7867a74fb47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efde21d44a6ea8c4cd25f933e0495602455367d0f0f3ee09d6a5be9f25642d13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6001c3b4cfce4e547d44be51e7de12434eea215e0d54890e8a99fb604b99b5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5ed2cc3a7e1d584660e001b8356132f1c79e7dcd7ad54a9e6d8ebf1927caa30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4c1ad685d6ec3d440087672ebf9ba090a92144c7b488f8a702a3fa30452844f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20ec9c91f9a14d72edb1e86d886a0f40473b4faa77cbb38569918613cfa12970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae5961616137475e685a1e360170f37197d9c8ef906b0e802565ed9882315f71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7305cb8b6fa59e0af4df223187c364d9d0ceea7e01b33d87c883a25f0db0f7c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff50e74eb0fd894fca75de8d189583ed1740e1ba010f8d1f37afd3d498ec34d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a17e9cfecee823c39a684f8f33c5abf52e1116deb5a4c87b793fb27c6405ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d8dca3b72cc4b1eade4f9217b7ac22e73cc2fda1a3fa3ce385eaad2e0b45a50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58ce5dc15cbf62e322d88f631fdb485d052bc88512229a98e6d1c0eea634f16f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f71c03c04b10a9b63ce39217f49f00ed4362a4408d460e9d754a6d1033ba10d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbb652a86f7991b98e7d6c513ee14948ab2687ca650a6f57bf7312ef0cc9e77f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca70327695f8835d9c03ae5da6f8bc5b401aa66a02d0d576894072c6a3d9c9cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2389309fea4524c311b83daf71eb101074f61b00c3aac4b2325f63b25b732148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5fc4d3e9536aace28e40e124486b533c9e7148ee15fa8f6de5f570fbbcb2769`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `843266053308ddf64e3912e3af7a06167ffb0793cfcd43ab29db9dfc935e471a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `269d549fdbbe6623024ce8bca8c586c853a27b04e37da7225ffb63dad9f044a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `581c57a74e498b8172465ce228bd54c4429570f787a6a901554359b7e9da4e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c8392bb4786612173b42de6bbce1db4dabddb773a429d62c6d435af189e3e72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d49b303d0252064cf6c8691b9b9e829904bbc810fd60bdd1ae8779fe66dbebc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c371c9a726e65312f30d0f697db4619f0c6eec1916c09dfb8fec7a05baf6b4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6902b05febfc1d88eda253eb1442e6980359ee497953eff1a79c25e0a99d9b95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b7577af9606b0d234af978de6c7f8d4aef2c32150080d40ec47817b4859380a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8788a4395dd2502567f6dc2191690e21426929a0b596fd10918ea6a61716bfc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2be8c7f5855af7a683d280cf289c2e17103d823d4d36f93e7ab1d75154ee0d06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79ed9ddfe7e095d155af4386c8f271e708d51fe9adac56203961b5d26f81bc2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `662d21a26e0e212c8e0d4772220e26f44296163d088c7bfa5c35c548227a8dcb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0230461b9fe8a7d085fb07186599f34477567c77d6e7d7e7eb745bf297508ee0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2dccfec217a5e0c5caa90bbee01acb1919ded1cc954657366f3ad134597d46c6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d00d91a29b5d7885ce03462aec2417ed545a7999ea613c6a49fb2ccb5d5b4fc9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `729326f07294c95182ab37c87ebe07d0fb4e8e416b6b45c60b75a8b02af678bc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b83d2d73afe545d7b26fcb164baa73634220ac4ce4e975c111f67543369c328`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cba221c883c8224eb6f3b339b0a04750d4c0d5150c41ce3190574856ff19ee4d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a895ed6e2c5b60a961d5fa9b39a32a0752e6aa5ef22b283f7a50c8776cc3b151`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45b634185d29eb2f68b20e49689313c44d7c6d52c695fa271d864174d40f0398`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a688ce2ecc2b323e9f8739689472f9ee3e307b7c6b32845403a3a59afcad390a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad807af907cfe4d074062a69df9600861663cbc22127b58b51b525fbdae9aea9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2794852a60ffa99f0b84409ec1d49c7a1356c6d0f97cc8b6567f8458cb3f8e6d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e3e69c324e1f05daeb61badfb61951d3c9a014df8bc1b6784d08fc9ccb21cbd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ab215c56be4efc0b80b8ceaedb350d6f0e9de2034f7a582c635033c86c74b61`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d00c73837df1dab5a3afbcbde1b17e4ea2ef72878ebe4777475cbaac527372dd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `71e6ae57b3515ae6d86281e634a9c178d451e8741c2e0df59971524361025cbc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a785dc7433c8fa6069d70a1f20dbdd18402e4e9919b10f38d230d1419fa9d2c1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8262bac2158e271242c972ce72a142694ae4e679bed7d481460a580aad2dde18`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ac58dc6f9a8935ddfbc314dab31110e904baf28444b43ba7ac8ebece432f3e3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd8f236b5a1b5a4b0aafbd611124f23c0fc690e1ebc5a6716c7cc759a432f886`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4371d171fd7333b083b8df4dd583d133092375307dcd323be3f9bb44951712e3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72d467af5e0473d5ad55c7af32bad7f37835b4746939f41bc04c9be338325f4a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52a1082b28f1a0fe64857571c57e8989e08fe0c893f7ef769582cdb6e6bfae3d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `018cff91ab6df353d890713615d6e26942107ee69ff5efc2b6ab02f2444b12d5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a17bb37de18831d1a16d3df812d67cf6ad68fd146b70301fce256cc905ed5c7b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6bed6f125708ebbd2ad966ce3c769ffa1b619deda2de040a79d7e0e3b47ccad1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bc6d17b093ac3170f5b88692d4d65d33711f343f473f2a82a654cebd8a9e19e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `43c787bff9b16106f6ca93761362d30a6b2f2a230a8d5cb0afa20639d9bdde68`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a20236f4c5918c11e27894d767419cc1a269efae351b2c4747fcc2de4debe9f6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b76c8d612ddba2d158ece106210c48b7e15f773dd0516a3417adc29be05cb304`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f05953544b1c8134d1ac3403cf874dfa1ee5f2025d9c1e4f018dae84bb56ae8a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0127588e628e986d0c43a53a224b0438976f2ac43fa6fc1b224f7aaf68f5f365`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c88d17fcf2f01fd4ef369ea71cbf6465734d104d8f5ff454b1162b5e29db0982`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08e12af3d874722dedab152e01922182d7778f7c21a964d7bfbab804d9ad2c7c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2222405609f6d77dd4813c4b9a6cb8424043a7e30e1efb83eae465761227cfe9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1c3faa4bd95725f759e9247919a1dcf34c7fd2ba45c07eae18fa1e74375bdb1c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aba79b36438cf72ffb7d5b4c7565245ccfa12625b45bea186d9c5c1e35393cd2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `828d1261fb00acbe0593c00bfc8046bbda353f1926a8e8195d5869c8632b26c4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `13740548a06277fd52cdf08824c386e1fb40386d17ccaaf717a4e313f48f39ea`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `98215eae61ce24e76dd56903a74a2f5464e24ae282da6722bf5cfc82c4b3b301`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ae89c6167358c78e00f251e1b774fa47588bfdfd07768b77bcde87936649562c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2a96254c9f596dd4a2449f9cfd419156f126cb2119502a9164dee8fecda1c57c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0571a8dd6bdc843b11007bff16faf1b29356d34608ca7cc3edb2221853941fa0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5516c6df2d75c5da2bf382e45f62be491508335d17671571b0ca7a57b4b8c6d2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3af1856cc6c924c76c35df632a096c42bd3cde3588517b7a69827b8a4c1d03cf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `84e9d7245414525bb720c41574a615117d4b156e8e4660aa4d986808c8ebf862`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `464eda86cf74ce8c1ccf275916440308ecbe581cc2fad68df4cb42f59fc1a6a2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `60ffd01a15b6b3c24169e0e53df3b62f3d47ce9d0a8d790b7f826e6448af22d5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `28f115eaf8ae442d4116438814849385dc560ded24afa8b3efee6478f8449eeb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a1f7775df803931dc502f70fd42b119c50f90ad3f90b43bcfec7966a4c7c6934`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bfb051f0b24380244aee3b4010f35e99a25d3b58a72c3fe8f08dc518cadab73b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b13c983c6af4f64865c1b845cfb77b55a579e5d42a23a96ecfc97ffa9e154b8b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `52b27a5110e2fd8e801ea59f3aff7e3cc1d5aabeaf6501a73f8a13f3b3775f08`.

## Current independent review, 2026-11-25

A separate Codex reviewer that did not author the evidence checked Go 1.27.0 and Lean 4.35.0. The reviewer ran `make proof` and `make diff TARGET=math/bits`, including the registered controls and both default lowering and the build with intrinsics disabled in the driver and `math/bits`. Hosted CI execution remains pending.

I compared the pinned Go declaration with `mul64Source` statement by statement. Go types the mask as `uint64` for the AND expressions, and the shifts bind before the surrounding additions. The Lean definition uses the same 64-bit mask, logical shifts and wrapping products and sums. Its second binding for `w1` consumes the first binding, matching Go's compound assignment. The source guard passed against the pinned declaration. Its checked transcription and the manual correspondence connect the Go source to Lean. [Source correspondence](Mul64-source.md)

The kernel checked `mul64Source_eq_mul64` and `mul64Source_spec` for every pair of words. The first proof reduces masks, shifts and wrapping operations to the corresponding natural-number arithmetic. The second requires that recombining the two bounded output words gives the full product, which determines their ordering and values uniquely.

On macOS/arm64, Go and the compiled Lean source model agreed with the shift-and-add oracle on 60,144 pairs in each mode. That includes 144 boundary pairs and 20,000 cases for each seed `17`, `2718` and `65537`. The independent reconstruction control found 0 failures on Go and 97 of 256 when omitting the last carry. At `x = 0x80000000` and `y = 0x8000000000000000`, the mutant returned zero for a product of `2^94`.

In the compiled driver I observed Go's `Mul64uhilo` substitution at the direct call, with `UMULH` on macOS/arm64 and in the Linux/arm64 cross-build and `MULQ` in the Linux/amd64 cross-build. The macOS fallback binary calls `math/bits.Mul64` directly. Host execution samples the compiler output. The universal theorems cover the Lean models and return values. Instruction semantics, compiler correctness and input-independent timing are outside their scope.

## Earlier review evidence

The earlier verdict was FAITHFUL for the high and low words returned for every pair of `uint64` inputs. Go's input-independent execution time is outside the scope of the value model.

I checked the model against the Go 1.27.0 source. For each input, the Lean remainder and quotient by `2^32` implement Go's low-word mask and right shift. The model follows the two cross products and their carries into the high word. The low word uses wrapping multiplication. The proof bounds both cross-product sums below `2^64`, so their unsigned reductions preserve the intermediate values used in the proof. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L465-L484) · [Model and proof](../../../../lean/GoLean/Math/Bits/Arithmetic.lean)

The theorem requires `2^64 * hi + lo = x * y` in natural-number arithmetic. Each output word is a `BitVec 64`, so the equation fixes both words uniquely. Lean 4.35.0 checked the proof and reported the axiom dependencies `propext`, `Classical.choice` and `Quot.sound`.

I ran the compiled Lean check on darwin/arm64. Pinned Go, Lean and a shift-and-add reference agreed on all 144 boundary pairs and 20,000 random pairs for each seed 17, 2718 and 65537. [Registered check](../../../../difftest/math/bits/mul64/check.go) · [Lean executable](../../../../lean/GoDiff/Math/Bits/Mul64.lean)

I separately exercised the theorem's reconstruction equation on 256 pairs. The reviewer program forms the reference product from sixteen 16-bit partial products. Each fits in 32 bits, and the program adds the shifted terms with arbitrary precision. The input grid includes zero, one, the top bit and the maximum value in each 32-bit limb. [Reviewer control](controls/Mul64/main.go)

| Implementation | Reconstruction failures |
| --- | ---: |
| Go 1.27.0 `bits.Mul64` | 0 of 256 |
| Omit the final carry into the high word | 97 of 256 |

At `x = 0x80000000` and `y = 0x8000000000000000`, the mutant returns two zero words. The true product is `2^94`, so the high word must be `0x40000000`.

Run from the repository root after `make build`.

```sh
GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off go run ./difftest/math/bits/mul64/check.go
GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off go run coverage/packages/math/bits/controls/Mul64/main.go
```

With the renamed Go module, I checked that restoring the prior module declaration and driver import reproduced the original evidence digest. Go and Lean agreed on all 60,144 input pairs. The independent control reproduced the 97 failures for the missing carry.

Earlier evidence digest SHA-256 was `6b2cef708cd16e644699c64fef7a517b015242e1945830bc4bd7ed67bc5a5701`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
