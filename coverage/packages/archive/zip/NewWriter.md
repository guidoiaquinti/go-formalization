# Independent review of `archive/zip.NewWriter`

**Verdict: FAITHFUL**

Evidence SHA-256: `6fc22acfa144455d485dc17cb87a63e9804fb672219b85651256ed374c057db8`

Construction passes through an existing sufficiently large buffer and replaces an undersized one. It performs no destination write and starts with zero state. Both buffer-reuse alternatives fail a fixed observation.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 60,672 rows using seeds 17, 2718 and 65537. Four fixed controls passed and rejected nine altered observations.

Previous fingerprint `ddabc3d8d9390e9f131b789a04dbd5f93d4a20abaa66b4ab9b81caa3eb041d44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a28e674d06f1f6de54a94ada7d6be369eb9c33cf9a5b9cfc510160f93f5534f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f94462dd083e38c4ea9612ad976ebcb6377d03710fadc2e54c19612cd44c45c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72bdebbe93f899ad405fdf48e848f0da8184f3c283433e83e7f23b60baea7ada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1e4001e27c7b2ae4fbf973d9459f1b9aedc2f64273829a8b03e8c750c1ca035`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ca3507aceae2407006451ab3dcbe69c4be48b35671d2299a104ed252a9a6e9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8567dbb25c2223c5cceddcd249e3152cf319ef6b5c17953ad5239b8efc8fe27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2c49080fa0e3a35b252ef4673e167fd69f1285ceba0c2c468688591bf99f849`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c039028ad0278724e59f67e8719370b248db47e0832e71aa398d52f00b542ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `850bc8411c5c9592e0b91665e39da330c63bbbf268e74b9bb75f01e77d5c2e94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01617d849e81e9049b613b198611975abc252a738c68b98398dee230f11f8508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51cfb7d0b3a5c9542b20e780ad54e70518b825d1499b7d84ea67c521657e9fe5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `640d016df8d939a315d631ac82075258dc992bf5306a66ef0a40d33b42faae9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dea31390c5638232f90b54c1cba8e2946e6fb29e91803906c8d8502ed2da3145`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `674344bb4d62d55e08cf8b28fec2228f47eee105538305ecd4ffdb1ffe3363a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `471e2f021dafe1f157e7709dae680cb424267aedc907d7c051b945db57aa5ff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e44e4d4171529f9192250da9cb36f48e9aa8206ef828fd8025edc050be1366b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d5550d6d72b9ad55db6676a91b8a453894cb42bbe62b7156a9dbe8b52d08e03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b7ad34e9ca775950cb708be4a59c793b56a07f26bb0ce0799fe828cf28b49fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45f6fda0f2db34f2f5458f022d7d3627f383ff5ca5135c6d9b0ce0c7d1fc8cc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dcc9f63b1f6b208083ceecec55b17d3d16b8e3c2ea55ea5f4854b0136e1cf0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c123a892181e9d4c6a409af76c033fc23da5fb48c4cc563a0255bc252f0f611`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e1a20adef38e981699239a1b73f735584b9fc59e3c3f52ef4e7c625cac83922`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fb569130379df775c1a4fb3789bb2ae79c04387e4e92c892d6159fa5542bba5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd511c08ae79a9f4198581a5ee98fb26a7e5256dd12e8b863ca28f58ed85307c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f159eeab60eb17cbaabdef5a614428a041dcb392c8dcf9ecfeb9b9967e49a6bc`.

I reviewed evidence commit `2f6cd5a` against Go 1.27.0 `src/archive/zip/writer.go` and the relevant buffer operations in `src/bufio/bufio.go`. Pinned Go initializes the outer ZIP writer and count wrapper and delegates internal buffer creation to bufio.NewWriter. The native tests check zero writer state, no callback and exact buffer identity. The fixed 4,095 and 4,096 capacities distinguish allocating a fresh buffer from retaining the existing one and its pending length.

Pinned Go and Lean agreed on 672 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/archive/zip/writer-io`. Four independent fixtures passed with `go run ./difftest/archive/zip/writer-io/review` and rejected nine incorrect observations across the group. The scoped kernel audit passed. This review covers lawful in-memory writer replies, initialized states where needed and native error identity. Archive generation, invalid delegated replies, delegated panics and concurrent writes are outside scope. [Independent control](../../../../difftest/archive/zip/writer-io/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
