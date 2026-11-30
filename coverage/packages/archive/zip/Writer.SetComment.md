# Independent review of `archive/zip.Writer.SetComment`

**Verdict: FAITHFUL**

The source checks string length in bytes against 65,535 before reading the receiver. A 65,535-byte comment is stored unchanged, with malformed bytes allowed. At 65,536 bytes the native error is returned even for a nil receiver. The theorem proves the oversize branch. A literal valid UTF-8 case contains 65,535 runes but is rejected because it has 65,536 bytes.

The author scope covers metadata configuration for nil or synthetic writer states, raw comment bytes, signed counters and failures. Archive output, I/O and concurrency are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 360 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal controls and a native state trace also passed. The trace checks fresh oversize errors, unaffected prior state and the guard on a repeated offset update.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/writer-config/review
```

Evidence SHA-256: `180d54c9fd089a578cbf80660fb64f4e74dde478fdeeb67a8a062f38e3ac516a`

The byte length is checked before the receiver is accessed. Fixed multibyte fixtures distinguish the 65,535-byte limit from rune counting and observe unchanged fields after failure.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 60,360 rows using seeds 17, 2718 and 65537. Seven fixed controls and native mutation traces passed.

Previous fingerprint `bc7fd132e43531ea48a4fbda0106b902b8af5ec1f97741a09a03eb1b2e8c00d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f94abc7f09ad6508e8740415e8b4ee368b3bfc956c9202b73684e21084a80e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c73c7eedaa9cf2f4ba1ed4ef0d131f0ff2e7eea09a0e7984c5e12ced27c7ce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62965b69b79ef93ed71ad477f1a3d9a9dbbf16d8469da968462f48064fd8bb62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6663f50a0b5184625c0fa95051b59b42f914d78b1fa5772342ac86dd7a88f14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbd396186fd643e7ab20ab0986936b2522243ce546b43a597b43c230b1ebaa58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d48f3e933db2e925e431de8b3cfd424d249320120d1cefbaf9e94bdf9c7b8e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31cc5a82c2bda20359857a48db3988fd9106c7bc24be45dcf57934d74c456157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dde3778a1dbb0fb181f953dc84cbb6d27654b3f811f202dbb1112ee916291ab9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcf71bba3715eb208ea023f129e2450879e35d5c8892cc82114a10cd849ea0b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ec6f646de0fd620827c15a811e70d2ec18246249a9ddc730d2ea9cf881f5bd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcfa68e226eb61dae1811a4df29e3dd9dab3514d5807c051f9e2fce046615cbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5095aaf9b40e38cb6c228c7b67d63b53777f39fe2377a473c217441939acc008`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c61c05345163762ae3982cbd2d2c4518f41a54513516d5d3bdd8df55829eb74a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59bf844ed43f96f259ad16a9a508ee5a0e1464fe1e66087efa1b27c5a0d991bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6774c2dd8c7d716e6a94c26f38aa23aa52ccd71a67804856af4f33a825808f94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8910334304b23ba53580ec4934a383cd39f3553a54253c10d407923f38364b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22ca27fb2e23253c0baa958892ce1c28c8ba4d23812c01b9f5dcc6465d9a17b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e744eb61d53537fd5c2233cf1c07399b90a5a26d367a442602f2f02271af257`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7dff31ab9174a9a4a93d37ea9d78e1b0a5542a213c5059d74076685c82e6225`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `719777e096b86accc897337438308742e05b5bc3b627b71159e96557d59b15df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1035ca95f088d364a9a0efb7841265e70c5b75472897a3a1d44d71a02d1e2685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f310f7a3f5adcc3aa825e068c9c959c2767eb7f364c08bf71636197ebdf79867`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a65a66a867f2c7b96d8dc5fa1a9ab74100d5157ecdb4835638bce9064123c2b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d105dbbb462352d78566f48d604480620a74f82dd94df42e05fd957576a2b461`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f21db7ab28b65eba8abdca34f245e6a2ec4a3e7b3426f7b9a1d7c03cc6c19b0d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
