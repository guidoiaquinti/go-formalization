# Independent review of `path/filepath.hasMeta`

**Verdict: FAITHFUL**

## Current revalidation

The model checks presence of each platform's literal metacharacter bytes without parsing. The fixtures cover backslashes, bracket markers and malformed UTF-8. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `c8484f3cb640c70417db7cf787574a62ec85ba9a22154ab9ea6615fe3fe4a140`

Previous evidence digest `0674f4afa9cab7c784a20ccc880f1c7382c401d03c9b9d6aa0a137d948e1adb0`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `5c931cdc7fe8261e51e5d116f924c76de78cd7f04e847bb2d22f43f3c416c78c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `5b3d7e71f334b406cbb209126760599ddb6fbb3bd4470ef8dc8d60e5856c5bbb`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `3364661d0d02f5477d760fd201ad62ebc5c9acd2d7f0298926b260dd1df84b59`.

## Independent review, 2026-11-28

Go uses ContainsAny with ASCII metacharacters and adds backslash outside Windows. Lean's byte membership preserves the same condition because malformed UTF-8 cannot hide these ASCII bytes. It proves the byte step and concatenation behavior. The overlay checked 520 boundaries and 60,000 seeded paths. Including a closing bracket, ignoring non-Windows backslash and interpreting escapes each failed two of thirteen controls.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `156e110a9bb1f7874b4458a2e77a73d4f6d6ac4430e6cd73718fa4f385a4b6c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27eb5c4173ba54855da37973df11894daafdc1e617cb184013153eaf6859090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c4c9aaddf28ecae2b414e387b22eb9dd99637129010298c162d3cf41fed8f77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c5e2e6358e986f7e394d7acc15e5ab7460a76a7a584a2a3cbc232ed38a59266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3d6e8f7eb7ecaea1dc0992437549868f9ebf07b0f4e04f73a0b9cd8f1bc5196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c54069e3edd2e428d9b348a83e1cf89b1ef6491b6a64bff1f462bb8a4de7b22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bab3050c8f9b82ce0440aee606319479ba7f33b9a8297f4220c9d123fbc02d20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54b76e36bfa69048bc508ac8234a149f2f8444c11d181b04ba822e031b8941f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ab53fea0b945646bd17ff8bad72ebff001c0ba7ee41f0a19cfe97546b23a5e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82bf9bb7699ccab6c50a67a6140637ed235d9e98024c1a536bec207371f788d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `838fa60840edef8feaf0b3a52efc579ccac66b2736181d211b640a617ccde4e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73653b6a7ed5ac584f8ca9c3596e2494a61df0d5544b6ff119c154f323640a32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c50e7f59effe04779038e135e8dbfdad09ea399f372639007e13c44401e1cc8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e120df86c9dd8eb6029df0dfea50f969bb2b20d8f41ba90c19cf00c1a72d0b40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7592e5f5f255efe73ca51f1be9c11188cf8b39bc198106680c23d500f52c90b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f68c06a2d215195d8b95d35a077e6bf26dba318465586c0a4486eeec8c7a188b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8c115d3608a4488e3ed63e86c814288326422f4c12e80211ce80834d34cf4ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f214ebfb014d5ba4ea3049b415f7aeedb5399fbc7dc294c6497ce42f6f4573d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9af2dd6d22891a009ce5ec44670392d0083904b3723c1bacdf875cfd323ec578`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c29759b9dbdbf222532ae0c6f3b6c26bedcb861770dc992875e277ba48faa1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c82a49b6eddc83dc35e2c94dba53d66946f9477aef3eaef44dbcc89e733b6fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c948a7ebb06fa302b78c5bef9c52aa46f2e45a630119d4a842763fed8435217c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17b16b4af4bfa18773700e75e21fef93e56b8cea36ec0378f530303697ff936d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3634b6d3d478ea4e9b906d190d71e1e6bac2c502df71ac92efa26c4636848ec6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55bd3f946b0696ada86c1a196e024f86b5d8a0845ce5ecaff76c1047b7c30746`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45426e1ba344873b37380d230a43102110b8f31b3e1a6e204fe212c5094ec5bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `232ec3433ce4b24291cd05a029546c6dd29775c0401a95f6553128c3a3744ce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11e97b2430c8aa0631479d4bece1d19f3be84e15ed9e1836e97018717200ea2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1c11c2a6a566e9f120c20f360f334e2aaf5ef6bd32525f4ad7107a52b8ab311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b827b8d8f03794dc6680b9cc7ee67d0453d92000ea45399a5b6be9f821fdfd35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01aa4a2734baf530075eb244df7ce977afd8c3aa83cf0a06cd7904ea51622070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `162d1bddb91613c5a96b8d5d9ef59fc35cd6d86c498c272b054b4d818e1c7b03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c03770560b1909bcbecc9cfdb503b959683691c7f7873ad4898010b8c071a99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b87e2613e60e2bff4accf8621f1abb4ad4dde50e1e90a1aaffad405413695ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `257df90dc7d1331bafe71d0e091f3270c35e7e2351e28925f0ccc966563f4652`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcf82aad7d9b5e4bed8ca06c80d8f69601a38df37034c65d7ff9211367515c86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6dc42103fe7551da2cf97b0b85aaee3f6b4640898ef2905664630547052a8e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dad940c493ff9506912b9a848f52a587995be944f56bd00034c004f299a5687c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d81a171080ce28ce45705a41f8541cbef677aff10642925308a455a6df9ec08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c77111fde8ada8a8a0e63d0fe22d3f0b34f534206a4ee2485c2e5a9f2ad7766c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68a77dc8b9f081979e3df8f728f15d51de57106cafac8071e00f64def5350f55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07a9cd347b3faadf01bdf0118f017d85e682041926fb079d45fd5651b25578af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6195f9c8784c3d1ceba5c4dd2381367e2ef56a688d19bd9657f2eaa003414326`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fb78fcc6e8a91f0d2646a6dad6e6cb3b16da213666b9c99790c4a67363dd360`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `454ca9bebc431727f4d1ffd3f17c71a1dce9848f3b0c30a72ca916ea1e858699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d656ce577d1220feb1a9c1d09ddeae949cd50db390aa971010f7e4a77746bc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8e4852b114f23d70cf964dd9ebb94f3d35df6a08bff6af82066447409da6bb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c0296f43f85d9b5c47f2b2c359b4dcc1905c57fc72497137f94f7a8f8f1ec35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ff6fbdea4d8590b42d861f5eda6e7c94e15622af5cd776315877d63b23daf88`.

Pinned Go 1.27.0 checks whether the path contains any of star,
question mark and left bracket, adding backslash on non-Windows
systems. Right bracket is absent from the set. The Go Unicode
search yields the same answer as the Lean raw-byte check because
all four accepted values are ASCII and cannot be embedded in the
bytes of a non-ASCII decoded rune. A malformed byte does not mask
an adjacent ASCII metacharacter. Backslash is a set member only
on the non-Windows profile and does not hide adjacent members.

The author comparison checks 520 boundaries and 60,000 samples with
seeds 17, 2718 and 65537. The independent control passed 13 fixed
direct private Go and dual-profile Lean fixtures. They cover right
brackets, lone backslashes, backslashes next to actual meta bytes,
ASCII meta appearing among malformed UTF-8 and NUL, and Unicode
lookalikes. Including right bracket, dropping the non-Windows
backslash and interpreting escapes each failed two cases. Native
Go ran on darwin/arm64. The Windows result was exercised in Lean
and checked against the pinned source. Native Windows remains open.

Run the installed control from the repository root with
`GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/path/filepath/has-meta/review`
after building the model executable.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
