# Independent review of `math/rand/v2.Float32`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-word/check.go)

Evidence SHA-256: `2bb4074ffea6d180bcafd725c71a2d7ec13b4242969ac7139b78487c25415f53`

## Independent review, 2026-11-28

Go delegates to the global Rand Float32 operation, which selects bits 32 through 55 and scales by 2^-24. Lean proves delegation to its exact numerator model. The injected-source overlay checks the returned binary32 bits, draw count and panic. The high-24-bit mutant fails 32 of 68 controls.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The comparison checked 1,152 boundaries and 60,000 samples. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `89d26212a298dda5d3811a25463f19d042c3424dd5e781c00c2baa258b8f9e6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d778ccde5c30910a7cc6604d20149eda936202fb86402f561f29031d216d812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `449dc7d2ff377eee89743b544bad5a2f96bfc694500a5fb29edca00dea7c545c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c2ad69fc5b05bc636ac182548cc6269387ecfbceab84eacdd83822f1cc1af18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96b7c99548971ebd8015c954b192a2ad72d4d85529282cad928da43c5dd8db87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `984842cc6c2f360fc3d9166e382ca88d4e7d811d8cee74bdacc20e17d0ba972c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa734b178a293468ed1c6bbcd21f9161efe3a077b94c716d719fcabc149b8a1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `067f7cf29a71a28c73d7fdd5425a1d25e986084d98c3c80769d150a26b5b0609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24b762f707f3e74cf52d301bc70cc1ca70f29842433d30807d8440d6eeb40cf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc2c86260c384db6cbb807995a4a780afe50eb2178f4e3fd09026b6b7fb85d60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7db6a07fe1e936fe354b190eb30bc48ee67f5e8b54a1927d420c0245520467d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ebc64a538743bf233092cb071624322be1b9dd6e7ac21e9a28be8885d150dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27d201c10bdccf5a9d42245bf8a0a9990ab63b6ee70a1271e501423d1cc9dafa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3096a851b9fc493043760a2f6bfa68d648bf1179513d44afd28b761232ef2531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2113c2f1e2218501d8a81cb785376869f74cc003c01a0dc2704b5c10e3ba3d83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66ffdb8725521a14f72518e95fde13fb254acf337f748005a59f19c61978177a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `438c037332469375f20685c9b969d6459e9ecc0717e42b1b9330d24ca3114916`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88f6c2af60029efe950d1c923ed3e6db2d939d009a05f7f3835725e5c1ef9ba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2af88e58d25fb2e7df186fcd1727240f4f684ad58bd3bc58cd17c35153cc505f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72656dcb29e04f83d8f3b55e4046e2e08060cdd3e977040a9f8717b4f3d572fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41914f6ea4fb0da3f87c6133cab243ab033ca34cc1e251f2f6e24b86c54ac950`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22930e973c3cf83b741d010d2994418bcccd0f9b6db82fbb18420d5dd9bc2bad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7cedc296e44f2fa14776ab7aea1d558fbca77df9572aeb9677339e2fa7f1093`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9f467add55578feafb2bedfe8df3dbbc22224ad2b9152fd2d2fe5fec35bc650`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4b05059c6cad96e3dea70fa2417f78146ae08e7ab794a15cd6eeb57077b3c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91227f008c4570437d9cb97fd51352c83e4ad3e9fec8e75b3070c954d7aa7e00`.

Uses bits 32 through 55 as a numerator scaled by 2^-24. The native observation checks the precise binary32 encoding. Direct native calls with a temporary serial test source verified one draw, exact source panic identity, and a nil source failure before drawing. The overlay restores the global source after the observation. All 61,152 author cases and 68 independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../difftest/math/rand/v2/global-word/check.go)

The review checks the delegated result and source effects on native 64-bit Go. Runtime generator output, concurrent mutation of the global source, and native 32-bit verification are outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
