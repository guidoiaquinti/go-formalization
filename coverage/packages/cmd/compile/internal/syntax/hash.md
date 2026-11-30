# Independent review of `cmd/compile/internal/syntax.hash`

**Verdict: FAITHFUL**

Hash combines the first two bytes and identifier length with the pinned XOR and addition precedence. Reassociating them fails three literal fixtures.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the lexical oracle on 8,514 fixed and 60,000 generated rows using seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures reject nine mutants. The scoped kernel axiom audit passed. The scope covers portable numeric IDs, valid fast-table accesses, signed rune carriers and ordinary ASCII identifiers with at least two characters.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/token-helpers/review
```

Evidence SHA-256: `d3368f7ccc1a95bdba7ec698095f22e15673f6802f2c82240520c66c9a30bd4f`

## Independent review, 2026-11-28

The source XORs the shifted first byte and second byte, adds identifier length, then masks the result to six bits. Moving the length addition inside the XOR fails three control cases.

The pinned same-package Go overlay, lexical oracle and Lean matched 8,514 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. Seven reviewer fixtures passed.

The preceding digest was `b1c0705a47a8ad80de6a4ec82fb53a348ba530d41da774ee01ea42a406fc005f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83991c775f9b19a8e43fd9620c1ea350536a19f962201ab20467a6d07ded6b7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba2977777f401df6d4886d613ccca0a8c2d792a89e19dd9716cb7d2b931a8c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6d753077ed4a0fede301a6516f26ea971e47d8dcd60f64b6de2f5b90add94bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5f34572f8aff6256352c4fcb20a2135f207774be73e46aa3993ee20ff59eb12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de0bb25b21766bce91d55cdccc06b450f7ff496a2281608b1c835353bdc680b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1039233345f520919e73b269e6239b7c3205967b307dfcdb8b2cae7777f8641a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94eed46ee7a69baaa72a3eb0649244ae4fb3202bd1e4921cc6e3672e369a2eb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d109406241f69e32e90a7294e69a5d0cf67bc1f9a18944595c79550dec6b5b8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `432777ab959f61f46472ffb32a96c0a57342168abe69d754ba84328c503a4ee4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b34fabdd05b330e5003ea1ff8e22560e7cd0cdf3e3bd6941a3e6aa0119a2f55e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff2f3c56cebf98aa16e69da1691d03ba1482fc0ec720f036e6a040f570762607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c40e76c2356fdb97227afd2335a61cf4a1b627131a4b6cb8a26ccfea44b3cf1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97688f2055750cff67e663df6135f188d8f8fb8604bb27650c4b49713ecb1c47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9da399bea7ea3f847aebd12075fb62441e9115e4c07827977a0d6c45a40b1bbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f878c20dc861265c56c835b7d196b1ac7d455d471302433c9f4e2616e5c81bca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6089354586980bb1ca6b8e9ac4b4eb3bdc4e07276520b03bd16a386e2de0ea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b6393e69bfb29e62ae1409c4a3b691471e5a5d6c1ea70728122e56eb583bec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7279b925b77d903b039f07d40232d89e09f4bee9646686dcf3c6e12f508aa2cc`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
