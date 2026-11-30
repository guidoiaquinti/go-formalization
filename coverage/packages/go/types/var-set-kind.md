# Independent review of `go/types.Var.SetKind`

**Verdict: FAITHFUL**

Reviewed author commit `f0de01f` against Go 1.27.0 `src/go/types/object.go`. Changes only the kind byte. Native compares the remaining object, origin and embedding state, including synthetic origins. A nil receiver faults.

Pinned native and Lean matched 1,536 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The control detected skipping the assignment in 3 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/variable-state/review` after building `godiff-go-types-variable-state`.

Lean uses abstract pointer and type identity tokens. Native compares the actual constructor and origin pointers, exact type interfaces including typed nil, raw names and nil outcomes.

Evidence SHA-256: `38cea5faa3bcdae186946c67b75e42f343a66f54e6aeee22d38ab7ddf3d9849c`

The current Go 1.27.0 darwin/arm64 replay passed 61,536 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 2, 4, 3, 3, 3, 3, 3, 3]. The direct overlay distinguishes raw kind values, allocated pointer identity, embedded flags and origin fallback.

Previous fingerprint `1fab4f5fa13d251fea7d50bb0490832026a5ac937a3d96449a79c0603bf411c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88e1bd61b349162cb4dce3a0000a6ed59024e8af5ed77d8e508daa983b6d9060`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66ca22ec40134e811d2ad205f677ab3342a73b549f86c2d60de92211c606cede`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d219862bd98b7d136bc0b8fd5433b56443b27ffbdb12fbdd32808a4a4bdabc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e40f718d2e0ef640c2489e141f14c2e56c03744c051c37120d9c72de93a2e891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38b37c658c514a81132708c12f9ee44f7dd5c763d09e9e7c954654ad9f51dd2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ebc7d1b50eb7a24bcf58a1cd07df695e82633f0f91d2b3c89338ae50fe3880b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0903097eb8da83f5965f27214aac928afcfe95dd72c51f1e829c6922ecfcc13c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `777b044c23ac645e5ea1ec64b3d079fd642a36c0853a368cf8fe1c176768883a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca30b6e117f2ab17407ef8553e4a9a5397416d539cf47093234f6cab248f99b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22dcd70425b7003e8ef8f0267ad33e3bf9e373c42e853b58e242df306d6261ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a8ac299dfd243ada26dd935a7ffb14a71c9dab93c4f8cc4be885900098c363c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83194adf45da1e81ac9a1cb212fe33487d7e2b412d684fdbcc8499c8779d358e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `816ce4fdf5ecdd3bbcc802a6a65a70a8efe922c0072893b9b457de9fff21662b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87ed7fc6d240475cd378557182d19542758aaee95fedbb44218d29ed5edac1c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9fa8f93281c6b6e684ce8eabd6b10c6f00c4c249f1e0a84f2c0995c37af31bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8190c45f0c6e0169e221331047dec5c0d3f8caa10c86e5bf22492ee70bbe02fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `906dd6ed8a688a70dab9782a0ce92872b29ce24dffb6f67de62a5cf571033eed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `404231d7e924973690e1196baa314b3f986569247945b7868b1a5cf59f8b76a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af6cb64e2f15e26807c0d9fb60f7a45621f37d6bc075bee4a5bf988181448a5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `514fd2bafd60a4d8cdcc714867d1050223f52cb35b12e8beafca10071e868214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b36922448776e575945e62e52d7bec956762d34c57d1e1ff974cf62804b40db9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecf903b8e1ca4beaa5e79de7c5272afc421412226891ef4f4e9d7556804ff130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f9255e1736a48c6c1229b60368432d2e8f0623f82a7ca5fbf22b31356257e4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c95d18f2aaaa8561a4cab4e222634459941aad2820bda10182ca88feb0415c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bccdcb3991251798507c0a1b7bda8c58aa2ea799092d43774d5e4e7791854f14`.
