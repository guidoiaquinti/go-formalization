# Independent review of `cmd/compile/internal/ir.LabelStmt.Sym`

**Verdict: FAITHFUL**

Reviewed author commit `9a54fb9` against pinned Go 1.27.0. The controls distinguish exact label pointer identity and an empty label. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the projection oracle agree on 65,536 exhaustive assignments of four symbol identities. Three independent literal fixtures reject ten incorrect observations across the batch. The separate native control exercises live shared metadata and exact pointer identities. Scope is ordinary initialized node metadata.

Run the [reviewer control](../../../../../../difftest/cmd/compile/ir-symbols/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/ir-symbols/review`.
Evidence SHA-256: `e13fb0be8448350659271fa0d7ba6c81cdaa1ba70f931abb8410fd687da81c16`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `838592d95cea8d23f724700dcdafb8d3064d895998cc2aabf0f5a91abfc6a92c`.

I independently replayed all 65,536 symbol assignments in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `f03aaf6e4fa53fee30871ccce687dc90f1d6ebbc0c6c6285b9f60e5af5af78e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5d49ec4b0a2c433af2582328fc29c58c579b2ca54631e3908a480acffa0a030`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fac2df76f22922720f2ba50eb1ed6e57504447fa873b30ef8c685a6933cbba98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `663ef11541e30056be8995abf3f724b44c0d95b0cf9ed95ab7f04d9dc40e9359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `559fb48027ac4e0b5688e52e248762969560efd068ea7e93d835c88dccc42782`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `666a5c54d503b0659c9e57fb112155c6a5ba94cb748a970d51ab8c7a0e5d230a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec6a9de6507f8ccce374cde0372d93fea28a22ec7626473ce2b75ade134a83a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f01fc9f529b218667a171467d19f91de4ff59862d4b9c7df05ab866a6cd0dd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ff9aa225ed9bc91552e0c10a81a8322d0e99671a5def4ca70ee1dc6d41b7fa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8aab0cae12c0b509ecda41a3b77a5c11564a8ec73b835039c2561f2552ebde21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9093e6887bf22555822cd629180e3d70f6c937407015c653547f2377b2d21c31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `448a3657ef35e64f1f54af6f7665cc53f6fbb332da04cb3ba27036364be7ac49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b77c1e6be21cfc6a42dfbc9dd2479b378455d72c266fe3f348821ed949b35aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d370bea3758c06fdd1c594df3a6fd2e6f46bf514755be97b03e1b8d88f9afe2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `218ac7cf1a868bc094fa8bd6eeab8a1e7ffd9c8d2d1302c401845d69a917cac7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15e052c5a946146ec96e8e0e79c92091d7357955d925eccdc0b001ed771d4bf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c02bf7b97310a452b39811c3bcae3a637faeea7c0353a053e331f6d2cf5e03c`.
