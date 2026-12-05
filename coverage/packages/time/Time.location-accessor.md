# Independent review of `time.Time.Location`

**Verdict: FAITHFUL**

The source returns the stored location as-is or the default UTC singleton when the stored pointer is nil. The theorem covers the nil branch. Native controls check return identity for two distinct locations both named UTC.

The author scope covers raw packed clock words, opaque location identity, nonnil private receivers and default UTC and Local globals. Zone lookup and concurrent mutation are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 1,000 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a separate native pointer-identity trace passed. The trace distinguishes canonicalization by name, retaining monotonic ext during stripping, and accepting nil in Time.In.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/location/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/Location.lean) · [Comparison](../../../difftest/time/location/check.go)

Evidence SHA-256: `0863c5a29ba01abcfde5af7a4293a7de5b9f1ed3338a00de41a19446d6c31ae0`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d886934e985f3e6001332deaed82acab460bf6f8aba736cdb425f49e5793020f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9846667b9b97d4a644ca0d16ed70f0c018b5a44d56e22554994d8fcf04b85d9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f61ba699daba7014e04e07ee930980c50a68f4c9d63aba428b6256c848bbca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfad21048fcca3ad42cbb2ab2adf321f9e8a3b47ab4b6e8d69162fef59278996`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdfc3df17865fa8f246bda1f9d92eed6cc9f37a264f555dd00fb300a735f7332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1dab682a55ab2baf462284b79d54fb4a50caa9f69cf6215461b0b99c627aab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ec5b55b049a725a4db8c2336134a8470989b792e0c9f63e38404eff7c45b52b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db38802632a916ef4e97a7d16fa1351534fd50c88f793be1479aa713318273d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c2a98c8752ba1c51314f25078fdf026457db26a3b00bb27d9bb246902774197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2174e7192354df826c054003e02837eff1ab83495401559efb9f5f50bb211d30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `540c46c0c536efc8e087246a126c890617de5f2d27036331eb774d09ba2bb5bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `985ca268d4ecf4cad192399a3245831e781c11ef675d00165558ad974f6e007a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccc3f3dfba5732753e20ed66b3b4c6168e17ae94c6611e949d053154457a0306`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b4df8254dfca277b4c70672742b678b06c4b068790e0b5022091239cbebc44e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b8c6e1a0802e65ab6d518e5b36febfbccbcf29d29b2756108fc7a3242eaac4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `130848048338c8cc89805e26ccecd3228ae551a8d60bc2dc98159d333ade8623`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ecbccdb69f710701588cbfd75e64ee0c92c5ead8114da24c385136761f877af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05b8ffffd4a70475451efc2e1264313f73c39708f1049554b37a34bc068e556d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0daa74a581709fc689f36746442e246909b9c53abc6acac7cf8e5dc84e018a7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed553a0b93b1c59c48bafe00ef5d77c78eceb083a5693b82d2f63fd9c73fa470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee367233c961e9ffa0424a615bf065b4497ef79e436abb66c48dd8d5f051e0ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be103663ab57d8fe80445177d5fed9dab9ccb83c604f03ca1b544baece2750dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bcb27c3639e5d7822207b34665697273bd804ca43016f82e2cd20dfb656dcad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fb01bb09f205c0f87b7e399ec2f7a1bdad86bcbc94d620a47e105bab46b3b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b83b89d1f4bfb04b532e877703aba2e39c971cba792357b0665e88f936ab4954`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The accessor returns stored location identity unchanged or the UTC pointer for a nil field. Controls distinguish distinct pointers even with equal names. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,000 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `87752f8f495a9a078f85788b842935eafeb046fc56fd1a5c81f3c3cadc5fce76`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
