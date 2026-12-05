# Independent review of `slices.Reverse`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Reverse.lean) · [Comparison](../../../difftest/slices/reverse/check.go)

Evidence SHA-256: `f3d601ced02f50c81dfab0df6873bae41026c38f8b595ff1c9799bf3e25c6c76`

## Independent review, 2026-11-28

The source swaps endpoints inward. The theorem relates those swaps to reversal, and the control rejects a copy that leaves the original backing unchanged. Six boundaries and 60,000 samples passed. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `d3d7d485c2418289de5de38c07e53426b56c73806651c037b11d715b753b8602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `451a9bbef8caa4600d8f9055cafd45ea33299a2545bc4e276444b440da68a0f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73cd92f6e718cd5fd6ef472a0efb9a46fff9c0e3ed3e490280f40255932a010b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `434206129a165c16ff756da419ee29c58d9da00715d79d60fce481d36af8a9ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fac29641e91f83c044498f40e11c62ca48c95ab1c7c32348518575bd8fee8efc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea2a0c2a20ce3fe9728ea9f6b5d53ccef42c85f0e3ea6f39150a07007e38e0da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d028afa57fa30925ea75ae82f37a4f5d27b47f5c5af1158b7c1d30808783d237`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad5e0001c3da98aaacef6e796dd3643fdbd8bb5bf2b187c736f10ec99bc90c63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67277a563e23430378f3f01aa7e43c7a7991483494b4179a338ba473176b8bda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c98fed73e5bd77503cf9e868df4e5020ec2df8e254358ad12a1339bfd24a4435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15e876096efe8923e32c2ce12d997fe76a2afa28490293e68ca47181f0f7e292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40fc8ba3a3f91233b987a6c0ffa1d05e9932890f8177ece1398ac5e7e8b80b74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a687f1a287b2caaf2312f82d5037f88b11d4bc23cc71e14d3f65f3885be6ffd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f26eea258963e1ecab191f138aa0c43c0fed66bb01853af9a9a6c57d2a45ca35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70bddc9efd568db3b7123f6349ccc265778dc051b97b7465ef833faefc4db525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68c8a0f656e66931fa0f3f615afb1ebdf691e80d2ffcd6a7d27b75f3b552edea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `706335367de5dbd86541ab3eaa2f45682ca8a286558d85d86868aaad2d4f5188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22db238c31bf2b9a7d377b9957159602277921f9951b19339767cb6ec846a3fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ae1ab39dbea942c978f78d9e74c281959865dd5eb3290f5e8f672323e809255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd707ed31dbbaacf98bd8cc5c410ebee46fcc17dad7ef29cd7bcd2fe329ddaf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79cf92e3264c18438f9a6e436894c8a0ccf98560dacdaf17cc903936f342076f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2843a5ea935654ac214ca2cc5e9b1e242c2a4a141743021bf1fba99bac7e1f0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d574164d78552f7bbb4d80b9ee13b347927212111ea77191d17e623a8174f4a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe2fc76cf5c48ce4071c5b92275c477955ab7356d4bd7534982f45a00b4e96b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0accb7e2e7fe6bb841d3cead99f42fa8e1384d9359d11130cfaa68cd671ba75d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feeb265f88fd4fe7c8754dd567b5e6fdbe4ce95b694542dc4a8b617dc41bc276`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efe14005d7824e22b4c99bf63768194e8442dce1e47331cfd1ca00c2fcdc4e74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d19f76f804f71f6649ad73474b383a9d5bba5607cbbf2e9f4fab2f4a2acd836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40b76038da4b4705fd63fd0dda7f787891692305265cd9970bc79e15848fa4ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6b9f4994059332fd365c8175ac1f271befe1c0a866982831bc1a4256857f192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d65ba2bd9189915f842c73a591ea2dedf9db3f981bde57806fac7f460cf0a04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c8dce079aeed357db124646d44c940ea513b36706c339fe280277bb9dddd76c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c534895d5c24fcc8ad53d3b047a1c70ed239ed32a0c43be11c69e229cd660102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af1787895d0d48069795f8278e06768ca1d4cf343d0abd9395518da31ba555fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `722a7817f25a7496de48638a45475c2207459dbf4999b337005a75158706b380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11bc2d9a69621b69780898b36a004731138dc692aba794ab6709b1a2945ebb26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc7ad72a1633e15e678f2a7b93d84828ad01b585647d96eac8f9651ebdc82d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a787dd82d399433ce3ee9725202dcd377ac475ea3163835fa8255cae9c6ccc12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e14cb84afaebfe6da6055cce0df0c2c6067edfa9eb7aad75ca56f6e00d8cf2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c845f077a58721d032f8f0dfdd7469f15bf5675b433e132b8625003c81274a99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d8866f2941975b10dad91ae3703a97937627ec44504246fe75bf20853a9fdfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c9a5c71821b5e2251bc111e226e5779acc9754e237a9aae380a9fcf0b56a868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f36455279bd0b25feb3a042b431228186eb392fca22e09248c417b7ecca36261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b996a629d77837ca76264e459f9b0e2193961c7289d9dfdb07f370310a55394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcb791245dda7b3bf27b66496c02a1fbbd34a3d2f4d3d89f07d020463d4da763`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df02acf67bec241e69c87055bce6f5b09eb1940a99029fa1edebed54abf354a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2471eaba2b1d2f9cc6d98dec04ff6c618edc19e04506246434b9b5c7469eb51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8889e2443c17c30b54d6ed04a44bae1a747b47aee20a4e7765ed6d89cba404d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06d4045744b2ac41b9b6d7d26413664c3199fb5455f6710c4df6aa922a559738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85433feef6e7ecbe618a03637d6962b4c667170a24fe139f8f9404cda428e3c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c253d107717e4ef11f88321f510232f2f7155a433cbc4c472d78f471a1dcad90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15c51d17458527af57474aa6ab34558b61dc293982b1ee09a64dfd4738949d30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `640f82ddb9ebd543b5a21fbb753b86a019dffc707844d5060d933fe812f8fab6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eddeed9d67fe898ff229677260403b4ecda92c41dd3f7c74c0cc5b8fa28013dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c7e7e2ce75d519abd1cdd61a2eba25f3859374656a5d4523d1db8708360a210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed7aa76e754d801f3d684b35297e3c931e188671836d4e33e1a8a4084c91938f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ac476e19af10d0dd8f1b7008f7651e953c69cdf271c451e3dbc1d5f4818b592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf6f44c72c95688adf9959931083d2c8e3c1809cfa9ea30cd78fbd8a88d3262b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82aab9b50a8425df8b266f2d24c45c54c5edd3a47a6ff7ed08926ad56d72cddd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e539424b9ba779046bd77a088cccc6faee136374af1e083249ead25203bce9d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97b737e94e1f7a0ea1f7edeb21a268766241e69da144f0533187111633ff4325`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b68ad3359864a27b4265d75e4a6bc565b968021b9b28df00a0416885fe446f6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91fa0aaf2e73519ef214656f51cd46c88241ca27a02d99bb4d626a6c5e1d3bc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae2c3460fe882157efc7d4c26a2e0c476c11a26a7330df703717cd724f022a3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8103df69198398350ea55fe0c14f8cd80b16459d1b0f991e6ad5e600ef16897a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `112aaf9f5d3b433a9afe9630ad70f7fe45640572db60ce23bbc95d636c3a3480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca444236e904df7b297ddd2d30bd097ef8eb445499555ffefa397c691187e5af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15b5bddede39a0548b4e3647a8653066de28fef10c98c46802de85d6c524cbd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a271132afab267db502a931aacfca97d8bcbdfffbaa0dce5f6be9acbf016ecdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3efdcd7308a3e6672cbcfe55ea6067098a4f831ba75d37871625445ba68b2c98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4292a72b4bca92befae5d12a9f6c3e72e2bfd0d6e82f8e7d50cada00e2bc229d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03589ba345a3bfe8aab68eff5bc2247844ef13654131c283fabea5eb284a86af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc9fca20095f420d0e22ce3afb63d63b37756a2615eae5583b03b965f60b9578`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cdb8b7db823eb5ab391817edc79c99649fa0e3d5fd385a3029cd87e3ee37f7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ba9e50bcd84e023b330b521e887f1d408767337b9efb379ecc99baf9fcf3da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `076e094f7ba870a93fc0934b271f381683672200eef2c1a03a9f509c9b4c6eb8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7e5c97b2d8eb23c0da5c14d1d795bc22e1e6e590b9cf0e42b59bbe9f4ca05c7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d1938d793916761982b66b08934628e4419a4c8f6cb34f180cd9697075e71e5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d255fb2c9b8a71f790f249b465ada78b12db4525be5b993986e14b9c5ce8c0f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adabbf2d5892216801c2d4572f5f662d7defe7ec544b8ebfaa39f7b9bd206c8d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea8524cec30561c883286093c0fe92e6fe2e7c3eb14e6ab4779dfcc6289f8d28`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec791a84eb2fbea6f4e9a7f61991999104b54c037cb61308ba1a8280c86d83e3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a2e559327bb38300a78f3b6a25c09842e0b05f2b575b78713bbaf392b0942c3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9f39c550468ddd8badd38a7393eec50981aa15c9d71bc847337992d36e9cb2b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `990e5328b11f1963255ca05f3ef542778a559fccad0bfe74be12dfaca19557b5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1354bd003a8b48fbb510ec72b35d0c54d72bcd7f5c668fd13491bc9249df39c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f9687b551870f3a5b7c16c3c946a6fe00ac587000e017cb21e431614eb98790`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9626af7e027147228ebe3ed5075c301ab269ca0134fd99742293be83c9ac3ce5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3da7279198036a38ea67bb9adef3c986557df20ec43e7e40013773db99b31498`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74e77e1af68595152d3827dda3e9e71432df8241381aa09b75efd90f2182ad99`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a9de31a577f34e9e8a057f6142f697f2e0e558ba2ceb0efa4f18f22d2c4be5f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e461fbed3eceb9f581504f3acb181905a8a2142cb5edfd7b3895a50db4ddd4a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed6a9e358fcad320456e5362c295425bb3f9853204ea25a94f2efce2e18c3c53`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `179c1b6012fbb4c78dbb1e7d1bd1f980821a5afcd8288de5fadd4cdb586afab5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b1c889f39d506328345c248a3b780cc8230c749c49136a37eb16ae0b6b3ac8b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba37eecc86cb8732eff433ea58be3e60adac8735b4f7fd6fbad76f172a23c2e8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69234ab4eab73524618c70a857a8a47621248f0f655dc568dda1daaf440a7118`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2df994a1dd0b92fbefe3eabaa690db406e2e7be235ab821406efbac9ffa40774`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9315e1aae9b16c63dbd0c426c20c6457df5cdf71ac2049276ba5f95147203e5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b09adfeae44dd084ce9031ff3d761ee3448d920e76a4b15e5b485241b3d56b49`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37ffd2a0e387cccf4b3289c4e37ca48f5b1477a6d82db97403645a1fb6c9e4b8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8c889eed715273af0770ebb970ad1a5b70db778aeb04e27ce70576e13a294b5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9b018aa98ebe865b0d680b7646e6a4a4c0c3376520b7f1dd1de8b012e7417f2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c1953c80e1579c5f0f85b65f9820361b941d6ed08f63a4f56f6d16e07df0393`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14a75f3132f00696857963d9a2b378ba84488ffa87b31c6535802e04d0a2d112`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b74be6101b7ac3e07a88f05444e3fc0d10ab7d417b8e6906d31c34ad4e86b89`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `663ffff0f9239adc0195752b523bb6a6de645d0836eafd98c04ee78c3066739b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d567cd65c3368739a3d0e78583e2e2898e5664a4dd18d19a14fea17c37ed3c8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2478743c472695953705eddaad965a47fbabf3fee9b6665a1aa38572a31ee4ad`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d57aeacaaba9cfef245724cd87acfba3cc055966dbbd7d2804d665829bd8eb54`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2cb47aa6ac3da6b13e36806c5e64a814db1d2f69d37c5bb3f1aadc7c0ed79bf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97d7dd84be28d472041bcd2553a8c3578542af897582a59129c8533fc1f49709`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6bc64078d0c69106cdb9a7bd59944579727a40e19e37e3242399210ab54cdb2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5189780d04ae8dc66d0b9392372e7709d47f976ee81749ee09ac6800d6f660c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `272b8186dfe7f56632809224aed67ad99156598f6614d4912c46c7105a5239c1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c99ff14cb2595590b3a0dd2ce5fc3d65008d6ef201edeae5b3f24bb888c12273`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf149c1d261595c0890dbbdb16357dbd55960f4d3cad44085e66fcb3c971566c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7bf65510b3cb89df7bc3c91f555d2184ed171e6611c18f8033d5ef172d5c584`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a1fe6e12f3a19b66fac40e7dee256b47e717bdf09c047fdfa49ceb32a6e7161`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3558b61823994fbfcea2990a9456127e6f380ce10578138c5184fc845f86bed`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4eb1967b635ed345b43192343a881e90001de016e574206982bcfc542db1ec3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93c36dc59e02625e0d013894095040c99950959b714abe5b98ad0115a107ae40`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b863599683830dd53a44fbb392a7369cdca319caed4e81d0ce9028559d6b312`.

I checked the pinned Go 1.27.0 endpoint swaps in `src/slices/slices.go`. The model exchanges the two endpoints and recurses on the interior, which matches the shrinking index interval. Its theorem identifies the resulting sequence with list reversal. The Go driver additionally checks the original backing array, its guard cells, and the slice header.

I ran `go run difftest/slices/reverse/check.go` on Go 1.27.0, darwin/arm64. Native Go and Lean matched a reversed-index oracle on six boundaries and 20,000 cases per seed 17, 2718, and 65537. I ran the shared control, `go run coverage/packages/slices/controls/SequenceChanges/main.go`. Reversing the view [2, 3, 4] changes the backing array in place and preserves both surrounding guards. A mutant reverses a detached copy and leaves the input unchanged.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
