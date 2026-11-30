# Independent review of `encoding/json.appendHTMLEscape`

**Verdict: FAITHFUL**

Evidence SHA-256: `1b022b73a237fb717c943c1af7773d53cd22a8eca892ff2a8baa52131a375056`

The byte scan transforms the three ASCII characters and two complete separator sequences. Truncated or malformed sequences remain raw. The check distinguishes reused backing and mutations before detachment on a later append.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 67,056 rows using seeds 17, 2718 and 65537. Eight fixed paired controls passed and rejected six altered outcomes.

Previous fingerprint `e738c960ab4ae4a632c868dda4b5c0bfe2694ef42562727e76e595e776c6275f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4ac488c2510c27d361dd91f1addbbe8bea6f660e3a19b17b686c4de440a547c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb66362496215c1ae74183a2b5fc2eb674612b8801939473c0e9dd2363e1a16d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5b90114c22032dad59711495b662ad1977a384646c9f0aedcc6589e05b6359a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6108619a91804f18147291db211e6e82207ae10c4cee9659d11cb0a0319e37a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b99b7575239ede01b80140596627a7fcc037bbd78fbb6bb2bf7f795642353b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0b6ee3be6440c8e6a6935e4f733de64e5affd2f12b3be694d568f054c90e1cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fad1c7ec5dee5b2c943337a46e4d39a61c3a50d5fb0d892513ddd86d8a38118b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9129fe0a0c8e756ccb9e861779fe592b55f109cdba736af506ab47889a10bd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1d77d3d2292bb2aa4461f58253c32a14f2fa367fea94582f425f7b9906bcfe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f8ca79f46192d7340c68ec62035b8e6380b3f498138aba286c47f28fca3471e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d17c0201384dac32f188f7c4a38a68b7b55a4f9cb80000c0a882abc70cc12ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c837a55968dd7fe7785d1da88e645b1fa54e8e9a425b891a70bdfec6b96a9ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3b75ad5e68b229a841ed573d387fc4cb5d4a236d210f13075ae992252fcc1e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4ed8892429f2b8806c107382851d3a4ea6b1cba902df93871213894c1deafa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a3029b4305b8195cf19efe00ae9a2bb607f9f3dcd91a535cf931dd3d59c3399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52c23f068c1de9f0856b4d5492127cb9e140bd8c7edc5d220fede501e30a5a7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21cfd8dcace06e8445586540a7f9447f99dc4f77155f87a672a2939862b5dc71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f77258c04d778663c138695866a7949ff94ad12dab9a7266e72f75fa10f7e70b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `896b59db7aa7a85fb7613e118fcba4f5ff72f172f66b8d45d39a28a54ff1ed27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc31bd6048fe7a1c5342b6280ddb3d958dee87d5873ba9103604c6ca054b4db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e78c6d655d793b253481f4f3723b93b927860b09f2a3b8beed6b728af58df84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a18a88f67294a7e48d3ab82a914adaf08657d2d3ba9d90c4f269ecd6a4de9b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52e699ff9c334144e97366aa4bde3093d48441ab0cc34239af0453520901aab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eb06e1c97f0996ddb5934a3a82779dcd76b3236f7ebfe078521628b9103cae2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32663f712b0a065f504a07c1254b68ff59bea99ec7d3e3efa4aa9b6a31b97179`.

The private helper appends an ordinary span and its replacement as separate chunks. A fitting span remains in the original backing even when the next six-byte replacement forces growth. The controls distinguish failing an entire replacement chunk from retaining its partial bytes. Nil input and unchanged malformed bytes are preserved. The pinned default Go 1.27.0 profile passed 67,056 author cases, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Encoding/Json/HtmlEscape.lean) · [Comparison](../../../difftest/encoding/json/html-escape/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/html-escape/review` matched eight native and Lean fixtures and rejected six altered outcomes. The fixtures distinguish exact UTF-8 separator byte sequences and preserve pre-escaped, ordinary and malformed bytes. Source and destination are disjoint. The alternate legacy build and allocator behavior remain outside review scope. [Reviewer control](../../../difftest/encoding/json/html-escape/review/main.go)
