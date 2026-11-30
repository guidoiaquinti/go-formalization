# Independent review of `net/url.unescape`

**Verdict: FAITHFUL**

Evidence SHA-256: `a0db1cc1f9893e8bd1554869ba1694db9a136d74f859453d8c28e484dfda1063`

I traced the validation pass before the write loop. Host and zone apply their own restrictions; malformed triples report the first clipped fragment. A second pass decodes only after validation succeeds.

The current replay passed 71,168 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Accepting percent-escaped ASCII in host mode and rejecting the allowed escaped zone space failed controls.

Previous fingerprint `48d4b6acd47c4e7ba5011a9852de74b847f988907e4854311326a92c48749daa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7b19ed8da45d452a79cf87fdc2b617c251c0c131d3fc229557406d627a00bb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b18305fa151208faa4cdedbf9dc5fd9dcc7649071ec42f23c60bba82795781ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1522ce909aa4e59b985c2ac441a40a821e39dd010f0992b98ef310780a9e003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1169e599dc28de1cfe434b2f4127ff009e5f42ec3137e6c5101162c715cf82fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a0394c226fcf2d52fedaa034ff9bcb7b919809190deef54fe22cbc0150aef09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edc7f670f717ef895ed9ab2823b60e0de0188ec2750e7135d03ab2da3b6540c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dbcccd246a4fed2bd4f6cdd539bc384bc2157be9048c6e2e6fbb28e48dfc377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38604825aaa9fde92474a39dd6bf912d8c8d8a9d99b544451c2d768c50d10d39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e095fd360f564b751d58cd1d920b3f4febb49559bef37b46fecb4b3d4c32dbf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81661c92afc1b54c0426708075b800a44ba78f2740efe4c9ac794e141d8e1a08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b17bd6ff8e00889e3967858835f8e90a3a63b13012c93f5fff45481a0a20cc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f75e70d0c1f1226c6246657e24362d8c968f3d6796c5f8a0df258d99ecf657ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91393cd0da2f5f9444c66548fe7165e7bd282bc70140c7d8f7876ac24a1fa173`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aee66b7b5999468c107caa0964f78600fec22bc968159e4fee02428de640e56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09a197445c1010683aafce15530677289cdfe497a7be0c82ea902e3a39cd7cf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7fad5e2232798c51b027b9594197c6711a6eafce2597f51bbc47b1c770bb6f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfdaa3d7fdb4e7125620d90c1779ca8c90311af541913ad21cb4d5e03c564a1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bddc2bf778f1d96e8014ad23987711eb699ecdfd33da9b4eac7ea566e2acb31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0084ec67dbf48f1f6b52cb442358515b42e022de904e02ec9f2a5e5ee1d921af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2de9f5cce2bb4d36fea8368ed4c965c45e1ff45b5aae50ab149e86445ba2f1f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c74aff865d28fe39db6c07185a5e4176c2248ab4794fc32c38c1e8b0be2ebcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd9490cb4fa9880e987b093284727a16bb86ee00c9112a82d494df5b2d4f36c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efe158b4d7bb32b8cc921f4f4a26f2cd328eba689b88993361de201c24acf9e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dbb378d82f7ae4877c631b14d47712f74cef623599fc04698d5369573d93b7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efd8861b2d7d866982a5bd503490582e50370a7dad46e14e220f9783bc557681`.

I checked the pinned Go 1.27.0 scanner and byte reconstruction against compiled Lean and the exact private or public Go call. The pinned helper returns the first failing escape or host byte as a typed raw payload. In host mode only percent itself can be introduced using an ASCII escape. Zone mode permits an encoded space but preserves its separate host-byte checks.

I ran `go run ./difftest/net/url/unescape/review` on darwin/arm64. Nine independent literal rows matched all three native outputs and compiled Lean, including typed errors and raw payloads. Four mutation witnesses distinguish converting a path plus, keeping too much error input, accepting forbidden host escapes, and rejecting an escaped zone space. The author comparison passed 71,168 boundaries and 60,000 samples at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/url/unescape/review/main.go)

The domain covers raw byte strings, observable decoded bytes and the first error type and payload. Error message formatting and allocation behavior are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
