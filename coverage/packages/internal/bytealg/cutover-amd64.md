# Independent review of `internal/bytealg.Cutover`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem proves the signed addition wrap threshold and signed-magnitude division for every 64-bit input. Replacing truncation with floor division failed the new proof. The exact amd64 source-body overlay agreed on 62,112 Go and Lean rows, with 14 reviewer cases and four floor-division and two swapped-limit witnesses. Native amd64 execution remains unverified locally.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. The overlay extracts the pinned index_amd64.go Cutover body without changing its arithmetic and compares it to a signed-shift oracle with remainder correction. On amd64 it also directly calls the actual Cutover declaration.

Exhausts 2,112 boundary values and compares 60,000 samples at seeds 17, 2718 and 65537. The original pinned amd64 body runs on the native 64-bit Go host. Direct native amd64 execution is configured but not locally executed.

## Prior review history

Previous verdict was HOLLOW.

The registered theorems establish three concrete results for zero, a negative argument and maximum signed input. A general theorem must characterize wrapped signed addition and truncation toward zero for every signed 64-bit input and relate the model to an independent arithmetic expression.

The registered comparison and reviewer control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict records a theorem-coverage gap in the current evidence.

Evidence SHA-256: `2d35542b7109afa404cf3c5dfab6f2f66ebb8d496e4fa0fc59f42ef5bbc68579`

## Previous review history

Previous verdict was FAITHFUL.

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/IndexAMD64.lean) · [Comparison](../../../../difftest/internal/bytealg/index-amd64-profile/check.go)

Previous evidence digest `cdc9d2354db7eabd62794f93029cb9369ac7f5dbada2e6b52be3a0c8fae99a3d`.

## Independent review, 2026-11-28

The pinned amd64 function adds sixteen to a signed int then divides by eight, truncating toward zero. Lean uses wrapped 64-bit addition and signed truncation. The native arm64 replay compiles the original source body in a test wrapper, matching 2,112 boundaries and 60,000 samples. Four of fourteen fixed cases reject arithmetic shifting as a substitute for truncation. Direct native amd64 remains unexecuted locally.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `1e7be819ffcb8e7fff7d7bb18bf82b975b897a236678f1fcb609ff0f1211bd49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b03657b935f32641942a460aea7125f0a8f4edf669c292669980f57d6682b150`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f35a0e1cd3e774d07c1562f31b72f40865f17070615a1559a452e940dda13b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3980501deac01d2a60416263a83c21db8749ec9deb5dab2d2a0f99c05064b16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82f22b7f4f5591d676880f57e1becf949a9c1ec5b18ba4bb44292a5fc24dc37e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdf8208fc97462192628886f3dc4282b330e5064f2d7160c9d4a26f0b682f378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f6122f1c77aad0211fc24b91fc2445e7d8260bfaf0fdd6243a2965925b487eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6f07d6933333f66c25cbd1935f63a07cd76337ed95e240d12be992658b3ae5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf0b1b53c3c0465bacfab34e852ec29797d45d569dc481bf537e931884f22c11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b799dbade73bd3a243a950c50ecf727d357a8168be5baca5c7c1d56a626644ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bd055ef1a5e3f471f6b658b9390a16bc2afa98b870e50d26b606d6923b0a787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74c01880a8f3c336036e38b8299736f8bf73e4f566c6c314c3f7debd47fdcaa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79eac517140f7683f437e785f7348422e1405810f922f1d3a98bfcf6a6bcc6f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68f2caf73205189ec6e5b71516405b99486f32073c59134bee0e283972a11c7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45c8ffd790752a6391deec6332ce049c40285f5cc2d8be4e1786b04def1eb439`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffbb7886e39d7b41bafe35058964a3945e65974ce876fc1982cec79a02085b6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62a6caad096ada225dd1a1d0563acd3e1e510801e4eacea817e90713741e858e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d363aa482ec621256449b4463c6aa64514d0696137919a56825f1af27a34e53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `289f3d96d63683da1c7c2585b8ec1afd1b2eb6523b2e8ddf4c230cfbedd2e9ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bfb4ecd4a0ced5b703d297bc8d0facc5fcc1064c271e6827b6246674956b321`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c279f1414d43da1bb3ead17ef7dec61b0b28976afc98bdb09326dd65008ea8ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4cf0af8557837a210f21445a0cdd10fc0f54731416bfc2901771a173581bd69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91da22937563332bffdc7aa5deb4f3a47d11444b6959a3900e3c33d09c08e2f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ba3b400f9b1335528e349b442bba43e277649134ecfa7acead8212e7e903c08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50757b60f624c1e10b313a7f5eb05e436af2726d0b4984a8d1c8d4cd5811475b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d037462c5d4599336d761109ed7d381b635ad7792533f462761e2690340e675e`.

I compared the pinned amd64 body with the signed 64-bit model. The
addition wraps before division, and division rounds toward zero.
Fourteen independent Lean fixtures checked the signed extrema,
the first wraparound values and both sides of multiples of eight.

The author's unchanged pinned source-body check passed 2,112 boundary
values and 60,000 seeded cases with 17, 2718 and 65537. The extracted
body ran on darwin/arm64 with the same 64-bit integer width. Native
amd64 execution remains open.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
