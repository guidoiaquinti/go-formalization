# Independent review of `time.Time.IsZero`

**Verdict: FAITHFUL**

The source compares both storage words with zero, independent of location. The proof establishes exactly that condition. A synthetic unused wall bit gives zero decoded coordinates but a false IsZero result.

The review covers raw wall and ext words in the pinned Go 1.27.0 declarations, including strictly synthetic words and fixed native locations. It exercises 18,769 fixed rows, 60,000 sampled rows at seeds 17, 2718 and 65537, and 9 independent literal controls on darwin/arm64. Private methods run through a test-only bridge with nonnil receivers. The scoped Lean axiom audit found only permitted dependencies.

The shared reviewer control distinguishes four mutations. Decoding zero by instant coordinates disagrees on 1 row. Unsigned monotonic comparisons disagree on 1 row. Always comparing wall coordinates for marked pairs disagrees on 2 rows, and choosing ext when either operand is marked disagrees on 2 rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/time-compare/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimeCompare.lean) · [Comparison](../../../difftest/time/time-compare/check.go)

Evidence SHA-256: `673fdd90e8f36983eee8aa8c0df9b5c3558764232a484ca67f47fb0ae60bf1fc`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `985aa306d78816fb0be5ab5b6d7baf17c0dd88810ab6d7d13379d993ef82e34f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be2b31d404d2509427c78d3950dac979af3dd68745254930ba44562a1582f2b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7727aeb1612bf269299b79907bdf5f4cd89e89f8a5e1159f48fb0fc145a2cc9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `168f9c6a58cf4a25a5c254b1d27cb0eb7b89c52f6f304eb286a4df2a39f6f49c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02761d26c2598aa2a6c34ca243d19f58aaecc925597f29a9414bed2afb6b5dec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c6d477ddde4ef56210314ad145dae7beb9a69269a44998f84f83641a0e9216d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bf82b3fd1399cdb6b616b8682e01b9b691556d31826c5b65e2df652c65d192c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cb60b5498688cb64d3b50dac8ab9611fa14c4606bbaeabba696b7e7b07ddece`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d0bb5a1ff9a30c2b4e29512fa8e33e4749ad1fb4b267da570b609ee5b340418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `648cd26c15bc56ed280f66244e06a84bdd5cdf30e11a4daac3250100c37b37bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7111170c1fcfe20cc50ec23685994e3be5bf75331bda7d0151921a39bd6cac2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52946cc9ae9f022d57a3370ee6a49a2e0eafe70651d4824e82c6c86b49fb5421`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a397750678b701aa7b8402b92da5c7deda2cd59330383937dcf0f50b3256977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a48b66dfccbb1d585b1d3454370a7c397cf6f0676e8754ef4e71581153d89ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `779f6bccf4b96615de2353085d6e878c7a2f056a249b05a145ea74b685656adf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `545202b4578f86b236870e25d2d9970924775248fb23e2d6bded14929b1912db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6f432552401fd2f1856e35058dabd1e4b64216bfd12d94e4390696452b10f66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9221410231b09fcdf5c6977166020970016dbb43b7ff344c7b67247290d12e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c0a44e7b9238fe50f05c7a10aa8a2f7602abc7866a8bc24f937d57af3cb955b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `574f9946a11a07fbe9ae3cfda7ae105197631ba579a7786c17e963ef970ec996`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea42bd583752dd7ba6f0d5164422532fc049496a84a2074b6d70ad866bc8b61a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `251272f9a6c8cf1e6eb43143b456e6a27fbf18d16c1510b06a05fec35e96afab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c54416e94fec978ae4cc7826eee28aba85b6ccb69ea792f5d417a0d953f48ca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e069a559144778f866174b3a2bb6f1e3033958a17671524483465b96c495b78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8de987ba65432b503310cc925cd70e147be22a46679c27f6282e861f09c3631f`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. Go tests raw wall and ext words directly and ignores location. Decoding the fields first disagreed with the fixture whose unused wall bits are set. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 18,769 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `1f2523eba6b1ceeec3da89c4c2420fa8bcafa38bbc2b5b805c75172ceb9aa945`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
