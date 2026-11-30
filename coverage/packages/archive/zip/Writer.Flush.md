# Independent review of `archive/zip.Writer.Flush`

**Verdict: FAITHFUL**

Evidence SHA-256: `9c91b8a38676a254dedccc09c8da67df7ad4cb0f82b596a65f281cde93b20167`

The method delegates to the existing buffer and preserves the archive count. The controls check sticky errors on a second flush, unwritten bytes, and absence of repeated destination calls.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 60,672 rows using seeds 17, 2718 and 65537. Four fixed controls passed and rejected nine altered observations.

Previous fingerprint `d17a0cdc58d7eb1ec28dc1062537ec87214dafdffa337aeef04894b2310c8786`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b6fb9355b4c048e94abc20e3bb0ecbb2588ac074e3fae66dcc6678e917a26e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6603377079de061725fcff525cc0da7457cf5d0efb8f8a47e10eff9bf111c11c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2846c0b3b2f06a55064b08351bff21b1b3cb98eb69e364ad28cf75e8833a667a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35c046fa3f9bc1ce49448023e12e6f3a4c97b545cbf68695c927ec287175bf45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3f8b8f2c6509b98f369218cfe3e0f680aa2dd92d34f2133f01dc96bb6aa63d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6470c4a58f8a98bfdd81f2dee8d81a7c0f8360d588d97d8eb6c413608bb003c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c66b941d6dad35025a1b849d29da77dea16b11d0e01cf9cc0f2e281cd2c227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9ebf400db809eaf3bf97570acb97747e4a2cd85a5d7abb044c22873db3e0920`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04b9eba7759a2ea37da21a866b5f218262dc78577052a05b7efa30914eb51d50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8b4283dc35a36643fefd1ab8b10551cbd11104c02b3671690c518d092e301bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84dfd3d2234465bd4eeac119fe1a1f1c45082837312158f67d72b62956387710`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c97806d72bf3136554d1151e7a41cac76c0e0bec09835df3b83369b77ed1a90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dc64ed5c5225ad4033b33f205138191d0216845ee478904670a0895cec09326`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `470ac4b6fe134f5fe030e33c39bed03614dee3a85a8dc38337ac668d4e0f1dd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44ef752bafd03a796c9fe6b1c0d6c8656959e6e90623d1f85f0044a7ee79de2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e7eec7169792e6c1f1cb126358a7ffdc21537a8944846a734c18c3ceed09efb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e4de3035661a9e091507e8aa4dc79189ac2e25671d2e8c302ab1c2717ed9323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `032090d91e6d65e63364963aa36bb1f4fbb4bb6422b2e583ed59256c0c5ae6cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46fff8a89c4566564e15de6b279fe42bba6b1e8d2d6baacee8d1a863335f55db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `411703a23b1065a8c246c42214a7f74db2990334d816b151bff26dfe4c86bf20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51c436744dce55e96fe54f981b7630bc28fe19953eabe5e61daf8625edc6037e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c099dc30d95e3283580eae179362b11803e68c43051b2a5fc8f6ae1b749257e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d483a996a77e54d3605e7e825bb1bd7eef6307d5629605671df96a8ab994c69a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e4006318150afb52c232521b637e0f4fb679e18371f9b76d9c660340b1e7a75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a97b9c486ca2f9635f7d49847e36cb0b68c4cc5ed9cfb6f8c8dedf68dd0aaa79`.

I reviewed evidence commit `2f6cd5a` against Go 1.27.0 `src/archive/zip/writer.go` and the relevant buffer operations in `src/bufio/bufio.go`. Pinned Go forwards to bufio.Writer.Flush without changing the archive count. The native oracle checks exact payload and error identity. The controls distinguish partial-write residual length, write errors when no bytes remain, repeated sticky errors without another callback and successful empty reflush.

Pinned Go and Lean agreed on 672 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/archive/zip/writer-io`. Four independent fixtures passed with `go run ./difftest/archive/zip/writer-io/review` and rejected nine incorrect observations across the group. The scoped kernel audit passed. This review covers lawful in-memory writer replies, initialized states where needed and native error identity. Archive generation, invalid delegated replies, delegated panics and concurrent writes are outside scope. [Independent control](../../../../difftest/archive/zip/writer-io/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
